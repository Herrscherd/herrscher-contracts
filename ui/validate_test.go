package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	contracts "github.com/Herrscherd/herrscher-contracts"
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

func uiDeclaration() Declaration {
	return Declaration{
		Rail: []RailEntry{{ID: "drive.rail", Label: "drive.rail", Description: "drive.open", Icon: "drive.svg", Opens: "drive.files", Badge: &Binding{Verb: []string{"drive", "pending"}}}},
		Views: []View{{
			ID: "drive.files", Title: "drive.files", Params: []string{"folder"},
			Root: Block{Type: BlockStack, Children: []Block{{
				Type:   BlockTable,
				Empty:  "drive.empty",
				Bind:   &Binding{Verb: []string{"drive", "list"}, Params: map[string]string{"folder": "$view.folder"}, Select: "/files", Refresh: Refresh{OnEvents: []string{"drive.synced"}, EverySeconds: 30}},
				Fields: []Field{{Label: "drive.name", Path: "/name"}, {Path: "/size", Format: FormatBytes}},
				Actions: []Action{
					{Label: "drive.open", Opens: "drive.files", Params: map[string]string{"folder": "$row/path"}},
					{Label: "drive.sync", Icon: "refresh-cw", Run: []string{"drive", "sync"}, Params: map[string]string{"path": "$row/path"}, Confirm: "drive.confirm", Tone: contracts.ToneWarning},
				},
			}, {Type: BlockLink, Text: "drive.open", Href: "https://drive.example.com/help"}}},
		}},
		Settings: []SettingsPage{{ID: "drive.settings", Title: "drive.settings", Settings: []string{"remote"}}},
		Panels:   []Panel{{ID: "drive.session", Title: "drive.files", Object: ObjectSession, Root: Block{Type: BlockFields, Bind: &Binding{Verb: []string{"drive", "list"}, Params: map[string]string{"session": "$object/id"}}}}},
		Menus:    []MenuItem{{Object: ObjectInstance, Action: Action{ID: "drive.menu-sync", Label: "drive.sync", Run: []string{"drive", "sync"}}}},
		Palette:  []Action{{ID: "drive.palette-open", Label: "drive.open", Opens: "drive.files"}},
		Status:   []StatusItem{{ID: "drive.status", Label: "drive.sync", Bind: Binding{Verb: []string{"drive", "pending"}}, Opens: "drive.files"}},
		Notices:  []NoticeCategory{{ID: "drive.conflicts", Label: "drive.sync", Tone: contracts.ToneDanger}},
		Widgets:  []Widget{{ID: "drive.widget", Title: "drive.files", Root: Block{Type: BlockStat, Bind: &Binding{Verb: []string{"drive", "pending"}}}}},
		Editors:  []Editor{{ID: "drive.editor", Editor: EditorVSCode}},
	}
}

func uiFolder(t *testing.T, source *Source) fstest.MapFS {
	t.Helper()
	folder, isMap := source.Folder.(fstest.MapFS)
	if !isMap {
		t.Fatalf("ui folder is %T, want fstest.MapFS", source.Folder)
	}
	return folder
}

func uiSource(t *testing.T, change func(*Declaration)) *Source {
	t.Helper()
	declaration := uiDeclaration()
	if change != nil {
		change(&declaration)
	}
	data, err := json.Marshal(declaration)
	if err != nil {
		t.Fatalf("encode declaration: %v", err)
	}
	return &Source{
		Kind:     "drive",
		Settings: []contracts.Setting{{Key: "remote", Env: "DRIVE_REMOTE"}},
		Catalog:  uiCatalogFS(t),
		Folder: fstest.MapFS{
			DeclarationFile:   {Data: data},
			"icons/drive.svg": {Data: []byte(driveIcon)},
		},
	}
}

func TestLoadUIAcceptsACompleteDeclaration(t *testing.T) {
	bundle, err := Load(uiSource(t, nil))
	if err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
	if bundle.Kind != "drive" || bundle.Icons["drive.svg"] != driveIcon || len(bundle.Declaration.Views) != 1 {
		t.Fatalf("Load = %+v, want the drive bundle with its icon", bundle)
	}
}

func TestLoadUIAcceptsAGalleryAsAWholeView(t *testing.T) {
	source := uiSource(t, func(d *Declaration) {
		d.Views[0].Root = Block{Type: BlockGallery, Bind: &Binding{Verb: []string{"drive", "list"}}, Writes: GalleryWrites()}
	})
	if _, err := Load(source); err != nil {
		t.Fatalf("Load with a gallery view = %v, want nil", err)
	}
}

func TestLoadUIAcceptsEveryEditorName(t *testing.T) {
	for _, name := range EditorNames() {
		source := uiSource(t, func(d *Declaration) { d.Editors = []Editor{{ID: "drive.editor", Editor: name}} })
		if _, err := Load(source); err != nil {
			t.Fatalf("Load with editor %q = %v, want nil", name, err)
		}
	}
}

func TestUIEditorNamesAreTheClosedSet(t *testing.T) {
	want := []EditorName{"code", "codium", "cursor", "zed", "subl", "idea", "goland", "webstorm", "pycharm"}
	if got := EditorNames(); !slices.Equal(got, want) {
		t.Fatalf("EditorNames() = %v, want %v", got, want)
	}
}

func TestLoadUIKeepsTheBrand(t *testing.T) {
	bundle, err := Load(uiSource(t, func(d *Declaration) { d.Brand = "drive.svg" }))
	if err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
	if bundle.Declaration.Brand != "drive.svg" {
		t.Fatalf("Load brand = %q, want drive.svg", bundle.Declaration.Brand)
	}
}

func TestValidateUIRefusesABrandOutsideTheIcons(t *testing.T) {
	for _, brand := range []Icon{"other.svg", "refresh-cw", "../drive.svg"} {
		if _, err := Load(uiSource(t, func(d *Declaration) { d.Brand = brand })); !errors.Is(err, ErrBrand) {
			t.Fatalf("Load with brand %q = %v, want ErrBrand", brand, err)
		}
	}
}

func TestLoadRefusesASourceWithoutAFolder(t *testing.T) {
	if _, err := Load(&Source{}); !errors.Is(err, ErrAbsent) {
		t.Fatalf("Load without a ui folder = %v, want ErrAbsent", err)
	}
}

func TestValidateUIRefusesEachBrokenPart(t *testing.T) {
	view := func(d *Declaration) *Block { return &d.Views[0].Root.Children[0] }
	gallery := Block{Type: BlockGallery, Bind: &Binding{Verb: []string{"drive", "list"}}}
	galleryWriting := func(writes ...GalleryOperation) func(*Declaration) {
		return func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockGallery, Bind: gallery.Bind, Writes: writes}
		}
	}
	cases := map[string]struct {
		breaks func(*Declaration)
		want   error
	}{
		"id of another kind":             {func(d *Declaration) { d.Rail[0].ID = "mail.rail" }, ErrID},
		"id with capitals":               {func(d *Declaration) { d.Rail[0].ID = "drive.Rail" }, ErrID},
		"id declared twice":              {func(d *Declaration) { d.Status[0].ID = "drive.rail" }, ErrRepeated},
		"action id of an element":        {func(d *Declaration) { view(d).Actions[0].ID = "drive.rail" }, ErrRepeated},
		"palette action without an id":   {func(d *Declaration) { d.Palette[0].ID = "" }, ErrID},
		"label of no catalog":            {func(d *Declaration) { d.Rail[0].Label = "drive.nope" }, ErrText},
		"view without a title":           {func(d *Declaration) { d.Views[0].Title = "" }, ErrText},
		"icon file not shipped":          {func(d *Declaration) { d.Rail[0].Icon = "other.svg" }, ErrIcon},
		"icon name with a path":          {func(d *Declaration) { d.Rail[0].Icon = "../x" }, ErrIcon},
		"rail opening no view":           {func(d *Declaration) { d.Rail[0].Opens = "drive.none" }, ErrOpens},
		"rail description of no catalog": {func(d *Declaration) { d.Rail[0].Description = "drive.nope" }, ErrText},
		"editor outside the closed set":  {func(d *Declaration) { d.Editors[0].Editor = "notepad" }, ErrEditor},
		"editor given as a path":         {func(d *Declaration) { d.Editors[0].Editor = "/usr/bin/code" }, ErrEditor},
		"editor declared twice": {func(d *Declaration) {
			d.Editors = append(d.Editors, Editor{ID: "drive.editor-two", Editor: EditorVSCode})
		}, ErrEditorRepeated},
		"editor id declared twice": {func(d *Declaration) {
			d.Editors = append(d.Editors, Editor{ID: "drive.editor", Editor: EditorZed})
		}, ErrRepeated},
		"editor id without the prefix":     {func(d *Declaration) { d.Editors[0].ID = "mail.editor" }, ErrID},
		"editor description of no catalog": {func(d *Declaration) { d.Editors[0].Description = "drive.nope" }, ErrText},
		"open with an unknown param":       {func(d *Declaration) { d.Palette[0].Params = map[string]string{"x": "1"} }, ErrOpens},
		"unknown block":                    {func(d *Declaration) { view(d).Type = "iframe" }, ErrBlock},
		"leaf holding blocks":              {func(d *Declaration) { d.Views[0].Root.Children[1].Children = []Block{{Type: BlockEmpty}} }, ErrBlock},
		"gallery inside another block":     {func(d *Declaration) { *view(d) = gallery }, ErrGallery},
		"gallery outside a view":           {func(d *Declaration) { d.Widgets[0].Root = gallery }, ErrGallery},
		"gallery reading nothing":          {func(d *Declaration) { d.Views[0].Root = Block{Type: BlockGallery} }, ErrGallery},
		"gallery of a verb that is no list": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockGallery, Bind: &Binding{Verb: []string{"drive", "pending"}}}
		}, ErrGallery},
		"gallery of a verb of one word": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockGallery, Bind: &Binding{Verb: []string{"list"}}}
		}, ErrGallery},
		"gallery of a longer verb": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockGallery, Bind: &Binding{Verb: []string{"drive", "list", "all"}}}
		}, ErrGallery},
		"gallery writing a read":          {galleryWriting(GallerySearchRead), ErrGallery},
		"gallery writing twice":           {galleryWriting(GalleryStoreWrite, GalleryStoreWrite), ErrGallery},
		"writes of another block":         {func(d *Declaration) { view(d).Writes = GalleryWrites() }, ErrGallery},
		"gallery holding blocks":          {func(d *Declaration) { d.Views[0].Root.Type = BlockGallery }, ErrBlock},
		"unknown tone":                    {func(d *Declaration) { view(d).Tone = "neon" }, ErrValue},
		"unknown format":                  {func(d *Declaration) { view(d).Fields[0].Format = "html" }, ErrValue},
		"unknown object":                  {func(d *Declaration) { d.Panels[0].Object = "planet" }, ErrValue},
		"field path not a pointer":        {func(d *Declaration) { view(d).Fields[0].Path = "name" }, ErrPointer},
		"select with a bad escape":        {func(d *Declaration) { view(d).Bind.Select = "/a~2" }, ErrPointer},
		"view param out of the view":      {func(d *Declaration) { d.Widgets[0].Root.Bind.Params = map[string]string{"f": "$view.folder"} }, ErrReference},
		"row param outside rows":          {func(d *Declaration) { view(d).Bind.Params["folder"] = "$row/path" }, ErrReference},
		"object param outside a panel":    {func(d *Declaration) { d.Status[0].Bind.Params = map[string]string{"s": "$object/id"} }, ErrReference},
		"action running and opening":      {func(d *Declaration) { view(d).Actions[0].Run = []string{"drive", "x"} }, ErrAction},
		"action doing nothing":            {func(d *Declaration) { view(d).Actions[1].Run = nil }, ErrAction},
		"binding without a verb":          {func(d *Declaration) { d.Status[0].Bind.Verb = nil }, ErrBinding},
		"binding refreshing too often":    {func(d *Declaration) { view(d).Bind.Refresh.EverySeconds = 1 }, ErrBinding},
		"link to plain http":              {func(d *Declaration) { d.Views[0].Root.Children[1].Href = "http://example.com" }, ErrLink},
		"link running script":             {func(d *Declaration) { d.Views[0].Root.Children[1].Href = "javascript:alert(1)" }, ErrLink},
		"href on a block not a link":      {func(d *Declaration) { view(d).Href = "https://example.com" }, ErrLink},
		"settings page of no setting":     {func(d *Declaration) { d.Settings[0].Settings = []string{"token"} }, ErrSetting},
		"view param without a name":       {func(d *Declaration) { d.Views[0].Params = []string{""} }, ErrParam},
		"view param not a lowercase name": {func(d *Declaration) { d.Views[0].Params = []string{"Folder"} }, ErrParam},
		"view param declared twice":       {func(d *Declaration) { d.Views[0].Params = []string{"folder", "folder"} }, ErrParam},
		"screen nested too deep":          {func(d *Declaration) { d.Widgets[0].Root = nested(9) }, ErrTooLarge},
		"menu on an unknown object":       {func(d *Declaration) { d.Menus[0].Object = "" }, ErrValue},
		"notice of an unknown tone":       {func(d *Declaration) { d.Notices[0].Tone = "loud" }, ErrValue},
		"event name with a space":         {func(d *Declaration) { view(d).Bind.Refresh.OnEvents = []string{"a b"} }, ErrBinding},
		"verb argument with a newline":    {func(d *Declaration) { view(d).Actions[1].Run = []string{"drive", "a\nb"} }, ErrAction},
		"param named with a control ch":   {func(d *Declaration) { view(d).Bind.Params["\x00"] = "x" }, ErrReference},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(uiSource(t, tc.breaks)); !errors.Is(err, tc.want) {
				t.Fatalf("Load = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateUILinkReferencesOnlyWhereTheyReach(t *testing.T) {
	linkTo := func(href string) Block {
		return Block{Type: BlockLink, Text: "drive.open", Href: href}
	}
	cases := map[string]struct {
		root func(*Declaration)
		want error
	}{
		"row link under a list": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockList, Children: []Block{linkTo("$row/url")}}
		}, nil},
		"row link outside a list": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockStack, Children: []Block{linkTo("$row/url")}}
		}, ErrLink},
		"row link at the root of a view": {func(d *Declaration) { d.Views[0].Root = linkTo("$row/url") }, ErrLink},
		"view link with a view param": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockStack, Children: []Block{linkTo("$view.folder")}}
		}, nil},
		"view link without the param": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockStack, Children: []Block{linkTo("$view.nope")}}
		}, ErrLink},
		"object link in a panel": {func(d *Declaration) {
			d.Panels[0].Root = Block{Type: BlockStack, Children: []Block{linkTo("$object/url")}}
		}, nil},
		"object link in a view": {func(d *Declaration) {
			d.Views[0].Root = Block{Type: BlockStack, Children: []Block{linkTo("$object/url")}}
		}, ErrLink},
		"object link in a widget": {func(d *Declaration) { d.Widgets[0].Root = linkTo("$object/url") }, ErrLink},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Load(uiSource(t, tc.root))
			if tc.want == nil && err != nil {
				t.Fatalf("Load = %v, want nil", err)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("Load = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateUIAcceptsAScreenAtTheDepthLimit(t *testing.T) {
	source := uiSource(t, func(d *Declaration) { d.Widgets[0].Root = nested(8) })
	if _, err := Load(source); err != nil {
		t.Fatalf("Load with a screen 8 blocks deep = %v, want nil", err)
	}
}

func screenOfBlocks(total int) func(*Declaration) {
	return func(d *Declaration) {
		d.Panels, d.Widgets = nil, nil
		children := make([]Block, total-1)
		for index := range children {
			children[index] = Block{Type: BlockEmpty}
		}
		d.Views[0].Root = Block{Type: BlockStack, Children: children}
	}
}

func TestValidateUIBlockCountLimit(t *testing.T) {
	cases := map[string]struct {
		change func(*Declaration)
		want   error
	}{
		"1024 blocks in all": {screenOfBlocks(1024), nil},
		"1025 blocks in all": {screenOfBlocks(1025), ErrTooLarge},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(uiSource(t, tc.change)); !errors.Is(err, tc.want) {
				t.Fatalf("Load = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateUIRefreshLimits(t *testing.T) {
	cases := map[string]struct {
		seconds int
		want    error
	}{
		"refresh every 4 seconds":     {4, ErrBinding},
		"refresh every 5 seconds":     {5, nil},
		"refresh every 86400 seconds": {86400, nil},
		"refresh every 86401 seconds": {86401, ErrBinding},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			change := func(d *Declaration) { d.Views[0].Root.Children[0].Bind.Refresh.EverySeconds = tc.seconds }
			if _, err := Load(uiSource(t, change)); !errors.Is(err, tc.want) {
				t.Fatalf("Load = %v, want %v", err, tc.want)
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
		"129 icons in all": {128, ErrIconFile},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			source := uiSource(t, nil)
			folder := uiFolder(t, source)
			for index := range tc.extra {
				folder[fmt.Sprintf("icons/icon-%03d.svg", index)] = &fstest.MapFile{Data: []byte(driveIcon)}
			}
			if _, err := Load(source); !errors.Is(err, tc.want) {
				t.Fatalf("Load = %v, want %v", err, tc.want)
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
	if err != nil || name != IconDir {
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
	if _, err := Load(source); err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
	if asked != 129 {
		t.Fatalf("icons folder asked for %d entries, want 129", asked)
	}
}

func TestValidateUIAcceptsXMLSpaceAndLang(t *testing.T) {
	source := uiSource(t, nil)
	uiFolder(t, source)["icons/bad.svg"] = &fstest.MapFile{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" xml:lang="en" xml:space="preserve"/>`)}
	if _, err := Load(source); err != nil {
		t.Fatalf("Load with xml:lang and xml:space = %v, want nil", err)
	}
}

func nested(depth int) Block {
	block := Block{Type: BlockEmpty}
	for range depth - 1 {
		block = Block{Type: BlockStack, Children: []Block{block}}
	}
	return block
}

func TestValidateUIRefusesABrokenFolder(t *testing.T) {
	cases := map[string]struct {
		breaks func(fstest.MapFS)
		want   error
	}{
		"unknown field": {func(f fstest.MapFS) { f[DeclarationFile] = &fstest.MapFile{Data: []byte(`{"script":"x"}`)} }, ErrDeclaration},
		"two documents": {func(f fstest.MapFS) { f[DeclarationFile] = &fstest.MapFile{Data: []byte(`{} {}`)} }, ErrDeclaration},
		"declaration too large": {func(f fstest.MapFS) {
			f[DeclarationFile] = &fstest.MapFile{Data: []byte(strings.Repeat(" ", uiMaxDeclarationBytes+1))}
		}, ErrTooLarge},
		"no declaration":                          {func(f fstest.MapFS) { delete(f, DeclarationFile) }, fs.ErrNotExist},
		"stray file in icons":                     {func(f fstest.MapFS) { f["icons/notes.txt"] = &fstest.MapFile{} }, ErrIconFile},
		"icon named in capitals":                  {func(f fstest.MapFS) { f["icons/Drive.svg"] = &fstest.MapFile{Data: []byte(driveIcon)} }, ErrIconFile},
		"icon too large":                          {func(f fstest.MapFS) { f["icons/big.svg"] = &fstest.MapFile{Data: svgOfSize(32769)} }, ErrIconFile},
		"icon running a script":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), ErrIconFile},
		"icon with a handler":                     {icon(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`), ErrIconFile},
		"icon loading an image":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg"><use href="https://x.test/a.svg#a"/></svg>`), ErrIconFile},
		"icon with an xlink href":                 {icon(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="data:x"/></svg>`), ErrIconFile},
		"icon with a remote fill":                 {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path fill="url(#a) url( https://x.test/b)"/></svg>`), ErrIconFile},
		"icon with an escaped url in a mask":      {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path mask="\75rl(https://x.test/a.svg#a)"/></svg>`), ErrIconFile},
		"icon with an escaped url in a clip path": {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path clip-path="\75rl(https://x.test/a.svg#a)"/></svg>`), ErrIconFile},
		"icon with a char ref to a backslash":     {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path clip-path="&#x5c;75rl(https://x.test/a.svg#a)"/></svg>`), ErrIconFile},
		"icon with a style":                       {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path style="fill:red"/></svg>`), ErrIconFile},
		"icon with html inside":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject/></svg>`), ErrIconFile},
		"icon with an entity":                     {icon(`<!DOCTYPE svg [<!ENTITY a "b">]><svg xmlns="http://www.w3.org/2000/svg"/>`), ErrIconFile},
		"icon not rooted in svg":                  {icon(`<g xmlns="http://www.w3.org/2000/svg"/>`), ErrIconFile},
		"icon empty":                              {icon(``), ErrIconFile},
		"icon with two roots":                     {icon(`<svg xmlns="http://www.w3.org/2000/svg"/><svg xmlns="http://www.w3.org/2000/svg"/>`), ErrIconFile},
		"icon not well formed":                    {icon(`<svg xmlns="http://www.w3.org/2000/svg">`), ErrIconFile},
		"icon element in an unbound namespace":    {icon(`<svg xmlns="http://www.w3.org/2000/svg"><h:g/></svg>`), ErrIconFile},
		"icon with a processing instruction":      {icon(`<?xml-stylesheet href="x.css"?><svg xmlns="http://www.w3.org/2000/svg"/>`), ErrIconFile},
		"icon with an xml base":                   {icon(`<svg xmlns="http://www.w3.org/2000/svg" xml:base="https://x.test/"/>`), ErrIconFile},
		"icon with javascript in a value":         {icon(`<svg xmlns="http://www.w3.org/2000/svg"><path fill="javascript:alert(1)"/></svg>`), ErrIconFile},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			source := uiSource(t, nil)
			folder, ok := source.Folder.(fstest.MapFS)
			if !ok {
				t.Fatal("ui folder is not a MapFS")
			}
			tc.breaks(folder)
			if _, err := Load(source); !errors.Is(err, tc.want) {
				t.Fatalf("Load = %v, want %v", err, tc.want)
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
	if _, err := Load(source); err != nil {
		t.Fatalf("Load with an icon of 32768 bytes = %v, want nil", err)
	}
}
