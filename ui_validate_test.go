package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const driveIcon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M3 3h18v18H3z" fill="url(#shade)"/><defs><linearGradient id="shade"><stop offset="0"/></linearGradient></defs></svg>`

func uiCatalogFS(t *testing.T) fstest.MapFS {
	t.Helper()
	keys := []string{"drive.rail", "drive.files", "drive.sync", "drive.empty", "drive.name", "drive.open", "drive.confirm", "drive.settings", "drive.remote", "drive.mode", "drive.mode.copy", "drive.mode.sync"}
	messages := make([]map[string]string, 0, len(keys))
	for _, key := range keys {
		messages = append(messages, map[string]string{"id": key, "other": key})
	}
	data, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("encode catalog: %v", err)
	}
	return fstest.MapFS{"en.json": {Data: data}, "fr.json": {Data: data}}
}

func uiDeclaration() UIDeclaration {
	return UIDeclaration{
		Rail: []UIRailEntry{{ID: "drive.rail", Label: "drive.rail", Description: "drive.open", Icon: "drive.svg", Opens: "drive.files", Badge: &UIBinding{Verb: []string{"drive", "pending"}}}},
		Views: []UIView{{
			ID: "drive.files", Title: "drive.files", Params: []string{"folder"},
			Root: UIBlock{Type: BlockStack, Children: []UIBlock{{
				Type:   BlockTable,
				Empty:  "drive.empty",
				Bind:   &UIBinding{Verb: []string{"drive", "list"}, Params: map[string]string{"folder": "$view.folder"}, Select: "/files", Refresh: UIRefresh{OnEvents: []string{"drive.synced"}, EverySeconds: 30}},
				Fields: []UIField{{Label: "drive.name", Path: "/name"}, {Path: "/size", Format: UIFormatBytes}},
				Actions: []UIAction{
					{Label: "drive.open", Opens: "drive.files", Params: map[string]string{"folder": "$row/path"}},
					{Label: "drive.sync", Icon: "refresh-cw", Run: []string{"drive", "sync"}, Params: map[string]string{"path": "$row/path"}, Confirm: "drive.confirm", Tone: UIToneWarning},
				},
			}, {Type: BlockLink, Text: "drive.open", Href: "https://drive.example.com/help"}}},
		}},
		Settings: []UISettingsPage{{ID: "drive.settings", Title: "drive.settings", Settings: []string{"remote"}}},
		Panels:   []UIPanel{{ID: "drive.session", Title: "drive.files", Object: UIObjectSession, Root: UIBlock{Type: BlockFields, Bind: &UIBinding{Verb: []string{"drive", "list"}, Params: map[string]string{"session": "$object/id"}}}}},
		Menus:    []UIMenuItem{{Object: UIObjectInstance, Action: UIAction{ID: "drive.menu-sync", Label: "drive.sync", Run: []string{"drive", "sync"}}}},
		Palette:  []UIAction{{ID: "drive.palette-open", Label: "drive.open", Opens: "drive.files"}},
		Status:   []UIStatusItem{{ID: "drive.status", Label: "drive.sync", Bind: UIBinding{Verb: []string{"drive", "pending"}}, Opens: "drive.files"}},
		Notices:  []UINoticeCategory{{ID: "drive.conflicts", Label: "drive.sync", Tone: UIToneDanger}},
		Widgets:  []UIWidget{{ID: "drive.widget", Title: "drive.files", Root: UIBlock{Type: BlockStat, Bind: &UIBinding{Verb: []string{"drive", "pending"}}}}},
		Editors:  []UIEditor{{ID: "drive.editor", Editor: UIEditorVSCode}},
	}
}

func uiFolder(t *testing.T, source *UISource) fstest.MapFS {
	t.Helper()
	folder, isMap := source.Folder.(fstest.MapFS)
	if !isMap {
		t.Fatalf("ui folder is %T, want fstest.MapFS", source.Folder)
	}
	return folder
}

func uiSource(t *testing.T, change func(*UIDeclaration)) *UISource {
	t.Helper()
	declaration := uiDeclaration()
	if change != nil {
		change(&declaration)
	}
	data, err := json.Marshal(declaration)
	if err != nil {
		t.Fatalf("encode declaration: %v", err)
	}
	return &UISource{
		Kind:     "drive",
		Settings: []Setting{{Key: "remote", Env: "DRIVE_REMOTE"}},
		Catalog:  uiCatalogFS(t),
		Folder: fstest.MapFS{
			UIDeclarationFile: {Data: data},
			"icons/drive.svg": {Data: []byte(driveIcon)},
		},
	}
}

func TestLoadUIAcceptsACompleteDeclaration(t *testing.T) {
	bundle, err := LoadUISource(uiSource(t, nil))
	if err != nil {
		t.Fatalf("LoadUISource = %v, want nil", err)
	}
	if bundle.Kind != "drive" || bundle.Icons["drive.svg"] != driveIcon || len(bundle.Declaration.Views) != 1 {
		t.Fatalf("LoadUISource = %+v, want the drive bundle with its icon", bundle)
	}
}

func TestLoadUIAcceptsAGalleryAsAWholeView(t *testing.T) {
	source := uiSource(t, func(d *UIDeclaration) {
		d.Views[0].Root = UIBlock{Type: BlockGallery, Bind: &UIBinding{Verb: []string{"drive", "list"}}, Writes: GalleryWrites()}
	})
	if _, err := LoadUISource(source); err != nil {
		t.Fatalf("LoadUISource with a gallery view = %v, want nil", err)
	}
}

func TestLoadUIAcceptsEveryEditorName(t *testing.T) {
	for _, name := range UIEditorNames() {
		source := uiSource(t, func(d *UIDeclaration) { d.Editors = []UIEditor{{ID: "drive.editor", Editor: name}} })
		if _, err := LoadUISource(source); err != nil {
			t.Fatalf("LoadUISource with editor %q = %v, want nil", name, err)
		}
	}
}

func TestUIEditorNamesAreTheClosedSet(t *testing.T) {
	want := []UIEditorName{"code", "codium", "cursor", "zed", "subl", "idea", "goland", "webstorm", "pycharm"}
	if got := UIEditorNames(); !slices.Equal(got, want) {
		t.Fatalf("UIEditorNames() = %v, want %v", got, want)
	}
}

func TestLoadUIKeepsTheBrand(t *testing.T) {
	bundle, err := LoadUISource(uiSource(t, func(d *UIDeclaration) { d.Brand = "drive.svg" }))
	if err != nil {
		t.Fatalf("LoadUISource = %v, want nil", err)
	}
	if bundle.Declaration.Brand != "drive.svg" {
		t.Fatalf("LoadUISource brand = %q, want drive.svg", bundle.Declaration.Brand)
	}
}

func TestValidateUIRefusesABrandOutsideTheIcons(t *testing.T) {
	for _, brand := range []UIIcon{"other.svg", "refresh-cw", "../drive.svg"} {
		if _, err := LoadUISource(uiSource(t, func(d *UIDeclaration) { d.Brand = brand })); !errors.Is(err, ErrUIBrand) {
			t.Fatalf("LoadUISource with brand %q = %v, want ErrUIBrand", brand, err)
		}
	}
}

func TestLoadRefusesASourceWithoutAFolder(t *testing.T) {
	if _, err := LoadUISource(&UISource{}); !errors.Is(err, ErrUIAbsent) {
		t.Fatalf("LoadUISource without a ui folder = %v, want ErrUIAbsent", err)
	}
}

func TestValidateUIRefusesEachBrokenPart(t *testing.T) {
	view := func(d *UIDeclaration) *UIBlock { return &d.Views[0].Root.Children[0] }
	gallery := UIBlock{Type: BlockGallery, Bind: &UIBinding{Verb: []string{"drive", "list"}}}
	galleryWriting := func(writes ...GalleryOperation) func(*UIDeclaration) {
		return func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockGallery, Bind: gallery.Bind, Writes: writes}
		}
	}
	cases := map[string]struct {
		breaks func(*UIDeclaration)
		want   error
	}{
		"id of another kind":             {func(d *UIDeclaration) { d.Rail[0].ID = "mail.rail" }, ErrUIID},
		"id with capitals":               {func(d *UIDeclaration) { d.Rail[0].ID = "drive.Rail" }, ErrUIID},
		"id declared twice":              {func(d *UIDeclaration) { d.Status[0].ID = "drive.rail" }, ErrUIRepeated},
		"action id of an element":        {func(d *UIDeclaration) { view(d).Actions[0].ID = "drive.rail" }, ErrUIRepeated},
		"palette action without an id":   {func(d *UIDeclaration) { d.Palette[0].ID = "" }, ErrUIID},
		"label of no catalog":            {func(d *UIDeclaration) { d.Rail[0].Label = "drive.nope" }, ErrUIText},
		"view without a title":           {func(d *UIDeclaration) { d.Views[0].Title = "" }, ErrUIText},
		"icon file not shipped":          {func(d *UIDeclaration) { d.Rail[0].Icon = "other.svg" }, ErrUIIcon},
		"icon name with a path":          {func(d *UIDeclaration) { d.Rail[0].Icon = "../x" }, ErrUIIcon},
		"rail opening no view":           {func(d *UIDeclaration) { d.Rail[0].Opens = "drive.none" }, ErrUIOpens},
		"rail description of no catalog": {func(d *UIDeclaration) { d.Rail[0].Description = "drive.nope" }, ErrUIText},
		"editor outside the closed set":  {func(d *UIDeclaration) { d.Editors[0].Editor = "notepad" }, ErrUIEditor},
		"editor given as a path":         {func(d *UIDeclaration) { d.Editors[0].Editor = "/usr/bin/code" }, ErrUIEditor},
		"editor declared twice": {func(d *UIDeclaration) {
			d.Editors = append(d.Editors, UIEditor{ID: "drive.editor-two", Editor: UIEditorVSCode})
		}, ErrUIEditorRepeated},
		"editor id declared twice": {func(d *UIDeclaration) {
			d.Editors = append(d.Editors, UIEditor{ID: "drive.editor", Editor: UIEditorZed})
		}, ErrUIRepeated},
		"editor id without the prefix":     {func(d *UIDeclaration) { d.Editors[0].ID = "mail.editor" }, ErrUIID},
		"editor description of no catalog": {func(d *UIDeclaration) { d.Editors[0].Description = "drive.nope" }, ErrUIText},
		"open with an unknown param":       {func(d *UIDeclaration) { d.Palette[0].Params = map[string]string{"x": "1"} }, ErrUIOpens},
		"unknown block":                    {func(d *UIDeclaration) { view(d).Type = "iframe" }, ErrUIBlock},
		"leaf holding blocks":              {func(d *UIDeclaration) { d.Views[0].Root.Children[1].Children = []UIBlock{{Type: BlockEmpty}} }, ErrUIBlock},
		"gallery inside another block":     {func(d *UIDeclaration) { *view(d) = gallery }, ErrUIGallery},
		"gallery outside a view":           {func(d *UIDeclaration) { d.Widgets[0].Root = gallery }, ErrUIGallery},
		"gallery reading nothing":          {func(d *UIDeclaration) { d.Views[0].Root = UIBlock{Type: BlockGallery} }, ErrUIGallery},
		"gallery of a verb that is no list": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockGallery, Bind: &UIBinding{Verb: []string{"drive", "pending"}}}
		}, ErrUIGallery},
		"gallery of a verb of one word": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockGallery, Bind: &UIBinding{Verb: []string{"list"}}}
		}, ErrUIGallery},
		"gallery of a longer verb": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockGallery, Bind: &UIBinding{Verb: []string{"drive", "list", "all"}}}
		}, ErrUIGallery},
		"gallery writing a read":          {galleryWriting(GallerySearchRead), ErrUIGallery},
		"gallery writing twice":           {galleryWriting(GalleryStoreWrite, GalleryStoreWrite), ErrUIGallery},
		"writes of another block":         {func(d *UIDeclaration) { view(d).Writes = GalleryWrites() }, ErrUIGallery},
		"gallery holding blocks":          {func(d *UIDeclaration) { d.Views[0].Root.Type = BlockGallery }, ErrUIBlock},
		"unknown tone":                    {func(d *UIDeclaration) { view(d).Tone = "neon" }, ErrUIValue},
		"unknown format":                  {func(d *UIDeclaration) { view(d).Fields[0].Format = "html" }, ErrUIValue},
		"unknown object":                  {func(d *UIDeclaration) { d.Panels[0].Object = "planet" }, ErrUIValue},
		"field path not a pointer":        {func(d *UIDeclaration) { view(d).Fields[0].Path = "name" }, ErrUIPointer},
		"select with a bad escape":        {func(d *UIDeclaration) { view(d).Bind.Select = "/a~2" }, ErrUIPointer},
		"view param out of the view":      {func(d *UIDeclaration) { d.Widgets[0].Root.Bind.Params = map[string]string{"f": "$view.folder"} }, ErrUIReference},
		"row param outside rows":          {func(d *UIDeclaration) { view(d).Bind.Params["folder"] = "$row/path" }, ErrUIReference},
		"object param outside a panel":    {func(d *UIDeclaration) { d.Status[0].Bind.Params = map[string]string{"s": "$object/id"} }, ErrUIReference},
		"action running and opening":      {func(d *UIDeclaration) { view(d).Actions[0].Run = []string{"drive", "x"} }, ErrUIAction},
		"action doing nothing":            {func(d *UIDeclaration) { view(d).Actions[1].Run = nil }, ErrUIAction},
		"binding without a verb":          {func(d *UIDeclaration) { d.Status[0].Bind.Verb = nil }, ErrUIBinding},
		"binding refreshing too often":    {func(d *UIDeclaration) { view(d).Bind.Refresh.EverySeconds = 1 }, ErrUIBinding},
		"link to plain http":              {func(d *UIDeclaration) { d.Views[0].Root.Children[1].Href = "http://example.com" }, ErrUILink},
		"link running script":             {func(d *UIDeclaration) { d.Views[0].Root.Children[1].Href = "javascript:alert(1)" }, ErrUILink},
		"href on a block not a link":      {func(d *UIDeclaration) { view(d).Href = "https://example.com" }, ErrUILink},
		"settings page of no setting":     {func(d *UIDeclaration) { d.Settings[0].Settings = []string{"token"} }, ErrUISetting},
		"view param without a name":       {func(d *UIDeclaration) { d.Views[0].Params = []string{""} }, ErrUIParam},
		"view param not a lowercase name": {func(d *UIDeclaration) { d.Views[0].Params = []string{"Folder"} }, ErrUIParam},
		"view param declared twice":       {func(d *UIDeclaration) { d.Views[0].Params = []string{"folder", "folder"} }, ErrUIParam},
		"screen nested too deep":          {func(d *UIDeclaration) { d.Widgets[0].Root = nested(9) }, ErrUITooLarge},
		"menu on an unknown object":       {func(d *UIDeclaration) { d.Menus[0].Object = "" }, ErrUIValue},
		"notice of an unknown tone":       {func(d *UIDeclaration) { d.Notices[0].Tone = "loud" }, ErrUIValue},
		"event name with a space":         {func(d *UIDeclaration) { view(d).Bind.Refresh.OnEvents = []string{"a b"} }, ErrUIBinding},
		"verb argument with a newline":    {func(d *UIDeclaration) { view(d).Actions[1].Run = []string{"drive", "a\nb"} }, ErrUIAction},
		"param named with a control ch":   {func(d *UIDeclaration) { view(d).Bind.Params["\x00"] = "x" }, ErrUIReference},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadUISource(uiSource(t, tc.breaks)); !errors.Is(err, tc.want) {
				t.Fatalf("LoadUISource = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateUILinkReferencesOnlyWhereTheyReach(t *testing.T) {
	linkTo := func(href string) UIBlock {
		return UIBlock{Type: BlockLink, Text: "drive.open", Href: href}
	}
	cases := map[string]struct {
		root func(*UIDeclaration)
		want error
	}{
		"row link under a list": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockList, Children: []UIBlock{linkTo("$row/url")}}
		}, nil},
		"row link outside a list": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockStack, Children: []UIBlock{linkTo("$row/url")}}
		}, ErrUILink},
		"row link at the root of a view": {func(d *UIDeclaration) { d.Views[0].Root = linkTo("$row/url") }, ErrUILink},
		"view link with a view param": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockStack, Children: []UIBlock{linkTo("$view.folder")}}
		}, nil},
		"view link without the param": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockStack, Children: []UIBlock{linkTo("$view.nope")}}
		}, ErrUILink},
		"object link in a panel": {func(d *UIDeclaration) {
			d.Panels[0].Root = UIBlock{Type: BlockStack, Children: []UIBlock{linkTo("$object/url")}}
		}, nil},
		"object link in a view": {func(d *UIDeclaration) {
			d.Views[0].Root = UIBlock{Type: BlockStack, Children: []UIBlock{linkTo("$object/url")}}
		}, ErrUILink},
		"object link in a widget": {func(d *UIDeclaration) { d.Widgets[0].Root = linkTo("$object/url") }, ErrUILink},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := LoadUISource(uiSource(t, tc.root))
			if tc.want == nil && err != nil {
				t.Fatalf("LoadUISource = %v, want nil", err)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("LoadUISource = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateUIAcceptsAScreenAtTheDepthLimit(t *testing.T) {
	source := uiSource(t, func(d *UIDeclaration) { d.Widgets[0].Root = nested(8) })
	if _, err := LoadUISource(source); err != nil {
		t.Fatalf("LoadUISource with a screen 8 blocks deep = %v, want nil", err)
	}
}

func screenOfBlocks(total int) func(*UIDeclaration) {
	return func(d *UIDeclaration) {
		d.Panels, d.Widgets = nil, nil
		children := make([]UIBlock, total-1)
		for index := range children {
			children[index] = UIBlock{Type: BlockEmpty}
		}
		d.Views[0].Root = UIBlock{Type: BlockStack, Children: children}
	}
}

func TestValidateUIBlockCountLimit(t *testing.T) {
	cases := map[string]struct {
		change func(*UIDeclaration)
		want   error
	}{
		"1024 blocks in all": {screenOfBlocks(1024), nil},
		"1025 blocks in all": {screenOfBlocks(1025), ErrUITooLarge},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadUISource(uiSource(t, tc.change)); !errors.Is(err, tc.want) {
				t.Fatalf("LoadUISource = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateUIRefreshLimits(t *testing.T) {
	cases := map[string]struct {
		seconds int
		want    error
	}{
		"refresh every 4 seconds":     {4, ErrUIBinding},
		"refresh every 5 seconds":     {5, nil},
		"refresh every 86400 seconds": {86400, nil},
		"refresh every 86401 seconds": {86401, ErrUIBinding},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			change := func(d *UIDeclaration) { d.Views[0].Root.Children[0].Bind.Refresh.EverySeconds = tc.seconds }
			if _, err := LoadUISource(uiSource(t, change)); !errors.Is(err, tc.want) {
				t.Fatalf("LoadUISource = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateUIIconsFolderCountLimit(t *testing.T) {
	cases := map[string]struct {
		extra int
		want  error
	}{
		"128 icons in all": {127, nil},
		"129 icons in all": {128, ErrUIIconFile},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			source := uiSource(t, nil)
			folder := uiFolder(t, source)
			for index := range tc.extra {
				folder[fmt.Sprintf("icons/icon-%03d.svg", index)] = &fstest.MapFile{Data: []byte(driveIcon)}
			}
			if _, err := LoadUISource(source); !errors.Is(err, tc.want) {
				t.Fatalf("LoadUISource = %v, want %v", err, tc.want)
			}
		})
	}
}

type recordingFS struct {
	fs.FS

	asked *int
}

func (f recordingFS) Open(name string) (fs.File, error) {
	file, err := f.FS.Open(name)
	if err != nil || name != UIIconDir {
		return file, err
	}
	return recordingDir{File: file, asked: f.asked}, nil
}

type recordingDir struct {
	fs.File

	asked *int
}

func (d recordingDir) ReadDir(count int) ([]fs.DirEntry, error) {
	*d.asked = count
	dir, isDir := d.File.(fs.ReadDirFile)
	if !isDir {
		return nil, fs.ErrInvalid
	}
	return dir.ReadDir(count)
}

func TestValidateUIAsksForAtMostOneMoreIconThanTheLimit(t *testing.T) {
	source := uiSource(t, nil)
	asked := 0
	source.Folder = recordingFS{FS: source.Folder, asked: &asked}
	if _, err := LoadUISource(source); err != nil {
		t.Fatalf("LoadUISource = %v, want nil", err)
	}
	if asked != 129 {
		t.Fatalf("icons folder asked for %d entries, want 129", asked)
	}
}

func TestValidateUIAcceptsXMLSpaceAndLang(t *testing.T) {
	source := uiSource(t, nil)
	uiFolder(t, source)["icons/bad.svg"] = &fstest.MapFile{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" xml:lang="en" xml:space="preserve"/>`)}
	if _, err := LoadUISource(source); err != nil {
		t.Fatalf("LoadUISource with xml:lang and xml:space = %v, want nil", err)
	}
}

func nested(depth int) UIBlock {
	block := UIBlock{Type: BlockEmpty}
	for range depth - 1 {
		block = UIBlock{Type: BlockStack, Children: []UIBlock{block}}
	}
	return block
}

func TestValidateUIRefusesABrokenFolder(t *testing.T) {
	cases := map[string]struct {
		breaks func(fstest.MapFS)
		want   error
	}{
		"unknown field": {func(f fstest.MapFS) { f[UIDeclarationFile] = &fstest.MapFile{Data: []byte(`{"script":"x"}`)} }, ErrUIDeclaration},
		"two documents": {func(f fstest.MapFS) { f[UIDeclarationFile] = &fstest.MapFile{Data: []byte(`{} {}`)} }, ErrUIDeclaration},
		"declaration too large": {func(f fstest.MapFS) {
			f[UIDeclarationFile] = &fstest.MapFile{Data: []byte(strings.Repeat(" ", uiMaxDeclarationBytes+1))}
		}, ErrUITooLarge},
		"no declaration":                          {func(f fstest.MapFS) { delete(f, UIDeclarationFile) }, fs.ErrNotExist},
		"stray file in icons":                     {func(f fstest.MapFS) { f["icons/notes.txt"] = &fstest.MapFile{} }, ErrUIIconFile},
		"icon named in capitals":                  {func(f fstest.MapFS) { f["icons/Drive.svg"] = &fstest.MapFile{Data: []byte(driveIcon)} }, ErrUIIconFile},
		"icon too large":                          {func(f fstest.MapFS) { f["icons/big.svg"] = &fstest.MapFile{Data: svgOfSize(32769)} }, ErrUIIconFile},
		"icon running a script":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), ErrUIIconFile},
		"icon with a handler":                     {icon(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`), ErrUIIconFile},
		"icon loading an image":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg"><use href="https://x.test/a.svg#a"/></svg>`), ErrUIIconFile},
		"icon with an xlink href":                 {icon(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="data:x"/></svg>`), ErrUIIconFile},
		"icon with a remote fill":                 {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path fill="url(#a) url( https://x.test/b)"/></svg>`), ErrUIIconFile},
		"icon with an escaped url in a mask":      {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path mask="\75rl(https://x.test/a.svg#a)"/></svg>`), ErrUIIconFile},
		"icon with an escaped url in a clip path": {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path clip-path="\75rl(https://x.test/a.svg#a)"/></svg>`), ErrUIIconFile},
		"icon with a char ref to a backslash":     {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path clip-path="&#x5c;75rl(https://x.test/a.svg#a)"/></svg>`), ErrUIIconFile},
		"icon with a style":                       {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path style="fill:red"/></svg>`), ErrUIIconFile},
		"icon with html inside":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject/></svg>`), ErrUIIconFile},
		"icon with an entity":                     {icon(`<!DOCTYPE svg [<!ENTITY a "b">]><svg xmlns="http://www.w3.org/2000/svg"/>`), ErrUIIconFile},
		"icon not rooted in svg":                  {icon(`<g xmlns="http://www.w3.org/2000/svg"/>`), ErrUIIconFile},
		"icon empty":                              {icon(``), ErrUIIconFile},
		"icon with two roots":                     {icon(`<svg xmlns="http://www.w3.org/2000/svg"/><svg xmlns="http://www.w3.org/2000/svg"/>`), ErrUIIconFile},
		"icon not well formed":                    {icon(`<svg xmlns="http://www.w3.org/2000/svg">`), ErrUIIconFile},
		"icon element in an unbound namespace":    {icon(`<svg xmlns="http://www.w3.org/2000/svg"><h:g/></svg>`), ErrUIIconFile},
		"icon with a processing instruction":      {icon(`<?xml-stylesheet href="x.css"?><svg xmlns="http://www.w3.org/2000/svg"/>`), ErrUIIconFile},
		"icon with an xml base":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg" xml:base="https://x.test/"/>`), ErrUIIconFile},
		"icon with javascript in a value":         {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path fill="javascript:alert(1)"/></svg>`), ErrUIIconFile},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			source := uiSource(t, nil)
			folder, ok := source.Folder.(fstest.MapFS)
			if !ok {
				t.Fatal("ui folder is not a MapFS")
			}
			tc.breaks(folder)
			if _, err := LoadUISource(source); !errors.Is(err, tc.want) {
				t.Fatalf("LoadUISource = %v, want %v", err, tc.want)
			}
		})
	}
}

func icon(svg string) func(fstest.MapFS) {
	return func(folder fstest.MapFS) { folder["icons/bad.svg"] = &fstest.MapFile{Data: []byte(svg)} }
}

func svgOfSize(size int) []byte {
	head := `<svg xmlns="http://www.w3.org/2000/svg">`
	tail := `</svg>`
	return []byte(head + strings.Repeat(" ", size-len(head)-len(tail)) + tail)
}

func TestValidateUIAcceptsAnIconAtTheSizeLimit(t *testing.T) {
	source := uiSource(t, nil)
	folder := uiFolder(t, source)
	folder["icons/big.svg"] = &fstest.MapFile{Data: svgOfSize(32768)}
	if _, err := LoadUISource(source); err != nil {
		t.Fatalf("LoadUISource with an icon of 32768 bytes = %v, want nil", err)
	}
}
