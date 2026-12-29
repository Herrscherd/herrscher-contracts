package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/internal/catalogkeys"
	"github.com/Herrscherd/herrscher-contracts/internal/controlchar"
	"github.com/Herrscherd/herrscher-contracts/internal/weburl"
)

// Errors returned by Load, matched with errors.Is.
var (
	ErrAbsent         = errors.New("plugin has no ui folder")
	ErrDeclaration    = errors.New("ui declaration is not a valid ui.json")
	ErrTooLarge       = errors.New("ui declaration exceeds its limits")
	ErrText           = errors.New("ui text is not a key of the plugin's catalog")
	ErrID             = errors.New("ui identifier must be the plugin kind, a dot, then lowercase letters, digits, dots and hyphens")
	ErrRepeated       = errors.New("ui identifier declared twice")
	ErrIcon           = errors.New("ui icon is neither a checked icon of the plugin nor an icon name")
	ErrBrand          = errors.New("ui brand is not a checked icon file of the plugin")
	ErrBlock          = errors.New("ui block is of an unknown type or holds blocks it cannot hold")
	ErrGallery        = errors.New("ui gallery block is not the whole of a view, does not read the list verb of a family, or declares an unknown write")
	ErrValue          = errors.New("ui tone, format or object is not one of its closed set")
	ErrPointer        = errors.New("ui path is not a JSON pointer")
	ErrReference      = errors.New("ui param refers to a value out of its reach")
	ErrParam          = errors.New("ui view param is not a lowercase name, or is declared twice")
	ErrOpens          = errors.New("ui element opens no view of its plugin, or with params the view does not take")
	ErrAction         = errors.New("ui action must run a verb or open a view, and only one")
	ErrBinding        = errors.New("ui binding has no verb or refreshes too often")
	ErrLink           = errors.New("ui link is not an https URL or a reference, or is on a block that is not a link")
	ErrSetting        = errors.New("ui settings page lists a setting the manifest does not declare")
	ErrEditor         = errors.New("ui editor is not one of the editors of the closed set")
	ErrEditorRepeated = errors.New("ui editor declared twice")
)

// Errors returned by Bundle.CheckVerbs, matched with errors.Is.
var (
	ErrVerb  = errors.New("ui runs or reads a verb that is not declared")
	ErrWrite = errors.New("ui binding reads through a verb that writes")
	ErrReach = errors.New("ui runs or reads a verb whose reach does not include its plugin")
)

const (
	uiMaxDeclarationBytes = 256 << 10
	uiMaxBlocks           = 1024
	uiMaxDepth            = 8
	uiMaxIDLength         = 96
	uiMaxIconNameLength   = 48
	uiMinRefreshSeconds   = 5
	uiMaxRefreshSeconds   = 86400
	uiViewReference       = "$view."
	uiRowReference        = "$row/"
	uiObjectReference     = "$object/"
)

// Source is what a ui folder is checked against: the kind of the plugin it belongs to, the plugin's catalog and the settings its manifest declares. Folder is the ui folder itself, nil when the plugin has none.
type Source struct {
	Kind     string
	Folder   fs.FS
	Catalog  fs.FS
	Settings []contracts.Setting
}

// Load reads and checks the ui folder of a plugin, returning [ErrAbsent] when it has none.
func Load(source *Source) (Bundle, error) {
	if source.Folder == nil {
		return Bundle{}, ErrAbsent
	}
	declaration, err := readUIDeclaration(source.Folder)
	if err != nil {
		return Bundle{}, err
	}
	icons, err := readUIIcons(source.Folder)
	if err != nil {
		return Bundle{}, err
	}
	texts, err := catalogkeys.Load(source.Catalog, ErrText)
	if err != nil {
		return Bundle{}, err
	}
	check := uiCheck{
		kind:     source.Kind,
		texts:    texts,
		icons:    icons,
		views:    make(map[string][]string, len(declaration.Views)),
		ids:      make(map[string]bool),
		settings: source.Settings,
	}
	if err := check.declaration(&declaration); err != nil {
		return Bundle{}, err
	}
	return Bundle{Kind: source.Kind, Declaration: declaration, Icons: icons}, nil
}

func readUIDeclaration(folder fs.FS) (Declaration, error) {
	data, err := readCapped(folder, DeclarationFile, uiMaxDeclarationBytes)
	if err != nil {
		return Declaration{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var declaration Declaration
	if err := decoder.Decode(&declaration); err != nil {
		return Declaration{}, fmt.Errorf("%w: %w", ErrDeclaration, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Declaration{}, fmt.Errorf("%w: data after the declaration", ErrDeclaration)
	}
	return declaration, nil
}

func readCapped(folder fs.FS, name string, limit int64) ([]byte, error) {
	file, err := folder.Open(name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	data, readErr := io.ReadAll(io.LimitReader(file, limit+1))
	closeErr := file.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s: %w", name, ErrTooLarge)
	}
	return data, nil
}

type uiCheck struct {
	kind     string
	texts    catalogkeys.Keys
	icons    map[string]string
	views    map[string][]string
	ids      map[string]bool
	settings []contracts.Setting
	blocks   int
}

type uiScope struct {
	viewParams []string
	wholeView  bool
	rows       bool
	object     bool
}

func (c *uiCheck) declaration(declaration *Declaration) error {
	for index := range declaration.Views {
		view := &declaration.Views[index]
		if err := c.id(view.ID); err != nil {
			return err
		}
		if err := viewParams(view); err != nil {
			return err
		}
		c.views[view.ID] = view.Params
	}
	steps := []func(*Declaration) error{c.brand, c.rail, c.viewScreens, c.settingsPages, c.panels, c.menus, c.palette, c.status, c.notices, c.widgets, c.editors}
	for _, step := range steps {
		if err := step(declaration); err != nil {
			return err
		}
	}
	return nil
}

func viewParams(view *View) error {
	seen := make(map[string]bool, len(view.Params))
	for _, name := range view.Params {
		if !validUIName(name, "-") || seen[name] {
			return fmt.Errorf("view %q param %q: %w", view.ID, name, ErrParam)
		}
		seen[name] = true
	}
	return nil
}

func (c *uiCheck) rail(declaration *Declaration) error {
	for _, entry := range declaration.Rail {
		if err := c.element(entry.ID, entry.Label, entry.Icon); err != nil {
			return err
		}
		if err := c.texts.Allow("rail "+entry.ID, entry.Description); err != nil {
			return err
		}
		if err := c.opens(entry.Opens, nil); err != nil {
			return fmt.Errorf("rail %q: %w", entry.ID, err)
		}
		if entry.Badge != nil {
			if err := c.binding(entry.Badge, uiScope{}); err != nil {
				return fmt.Errorf("rail %q: %w", entry.ID, err)
			}
		}
	}
	return nil
}

func (c *uiCheck) viewScreens(declaration *Declaration) error {
	for index := range declaration.Views {
		view := &declaration.Views[index]
		if err := c.texts.Need("view "+view.ID, view.Title); err != nil {
			return err
		}
		if err := c.screen(&view.Root, uiScope{viewParams: view.Params, wholeView: true}); err != nil {
			return fmt.Errorf("view %q: %w", view.ID, err)
		}
	}
	return nil
}

func (c *uiCheck) settingsPages(declaration *Declaration) error {
	for index := range declaration.Settings {
		page := &declaration.Settings[index]
		if err := c.element(page.ID, page.Title, page.Icon); err != nil {
			return err
		}
		for _, key := range page.Settings {
			if !slices.ContainsFunc(c.settings, func(setting contracts.Setting) bool { return setting.Key == key }) {
				return fmt.Errorf("settings %q, setting %q: %w", page.ID, key, ErrSetting)
			}
		}
		if page.Root != nil {
			if err := c.screen(page.Root, uiScope{}); err != nil {
				return fmt.Errorf("settings %q: %w", page.ID, err)
			}
		}
	}
	return nil
}

func (c *uiCheck) panels(declaration *Declaration) error {
	for index := range declaration.Panels {
		panel := &declaration.Panels[index]
		if err := c.element(panel.ID, panel.Title, panel.Icon); err != nil {
			return err
		}
		if !slices.Contains(Objects(), panel.Object) {
			return fmt.Errorf("panel %q: %w", panel.ID, ErrValue)
		}
		if err := c.screen(&panel.Root, uiScope{object: true}); err != nil {
			return fmt.Errorf("panel %q: %w", panel.ID, err)
		}
	}
	return nil
}

func (c *uiCheck) menus(declaration *Declaration) error {
	for index := range declaration.Menus {
		item := &declaration.Menus[index]
		if !slices.Contains(Objects(), item.Object) {
			return fmt.Errorf("menu %q: %w", item.Action.ID, ErrValue)
		}
		if err := c.namedAction(&item.Action, uiScope{object: true}); err != nil {
			return err
		}
	}
	return nil
}

func (c *uiCheck) palette(declaration *Declaration) error {
	for index := range declaration.Palette {
		if err := c.namedAction(&declaration.Palette[index], uiScope{}); err != nil {
			return err
		}
	}
	return nil
}

func (c *uiCheck) status(declaration *Declaration) error {
	for index := range declaration.Status {
		item := &declaration.Status[index]
		if err := c.element(item.ID, item.Label, item.Icon); err != nil {
			return err
		}
		if err := c.binding(&item.Bind, uiScope{}); err != nil {
			return fmt.Errorf("status %q: %w", item.ID, err)
		}
		if item.Opens != "" {
			if err := c.opens(item.Opens, nil); err != nil {
				return fmt.Errorf("status %q: %w", item.ID, err)
			}
		}
	}
	return nil
}

func (c *uiCheck) notices(declaration *Declaration) error {
	for _, notice := range declaration.Notices {
		if err := c.element(notice.ID, notice.Label, notice.Icon); err != nil {
			return err
		}
		if !slices.Contains(contracts.Tones(), notice.Tone) {
			return fmt.Errorf("notice %q: %w", notice.ID, ErrValue)
		}
	}
	return nil
}

func (c *uiCheck) widgets(declaration *Declaration) error {
	for index := range declaration.Widgets {
		widget := &declaration.Widgets[index]
		if err := c.element(widget.ID, widget.Title, widget.Icon); err != nil {
			return err
		}
		if err := c.screen(&widget.Root, uiScope{}); err != nil {
			return fmt.Errorf("widget %q: %w", widget.ID, err)
		}
	}
	return nil
}

func (c *uiCheck) editors(declaration *Declaration) error {
	launched := make(map[EditorName]bool)
	for _, editor := range declaration.Editors {
		if err := c.id(editor.ID); err != nil {
			return err
		}
		if err := c.texts.Allow("editor "+editor.ID, editor.Description); err != nil {
			return err
		}
		if !slices.Contains(EditorNames(), editor.Editor) {
			return fmt.Errorf("editor %q: %w", editor.ID, ErrEditor)
		}
		if launched[editor.Editor] {
			return fmt.Errorf("editor %q: %w", editor.ID, ErrEditorRepeated)
		}
		launched[editor.Editor] = true
	}
	return nil
}

func (c *uiCheck) element(identifier, label string, icon Icon) error {
	if err := c.id(identifier); err != nil {
		return err
	}
	if err := c.texts.Need(identifier, label); err != nil {
		return err
	}
	return c.icon(identifier, icon)
}

func (c *uiCheck) id(identifier string) error {
	name, prefixed := strings.CutPrefix(identifier, c.kind+".")
	if c.kind == "" || !prefixed || len(identifier) > uiMaxIDLength || !validUIName(name, ".-") {
		return fmt.Errorf("%q: %w", identifier, ErrID)
	}
	if c.ids[identifier] {
		return fmt.Errorf("%q: %w", identifier, ErrRepeated)
	}
	c.ids[identifier] = true
	return nil
}

func (c *uiCheck) brand(declaration *Declaration) error {
	name := string(declaration.Brand)
	if name == "" {
		return nil
	}
	if _, checked := c.icons[name]; !checked {
		return fmt.Errorf("brand %q: %w", name, ErrBrand)
	}
	return nil
}

func (c *uiCheck) icon(where string, icon Icon) error {
	name := string(icon)
	if name == "" {
		return nil
	}
	if path.Ext(name) == iconExtension {
		if _, checked := c.icons[name]; checked {
			return nil
		}
	} else if len(name) <= uiMaxIconNameLength && validUIName(name, "-") {
		return nil
	}
	return fmt.Errorf("%s icon %q: %w", where, name, ErrIcon)
}

func (c *uiCheck) opens(view string, params map[string]string) error {
	declared, known := c.views[view]
	if !known {
		return ErrOpens
	}
	for name := range params {
		if !slices.Contains(declared, name) {
			return ErrOpens
		}
	}
	return nil
}

func (c *uiCheck) screen(root *Block, scope uiScope) error {
	return c.block(root, scope, 1)
}

func (c *uiCheck) block(block *Block, scope uiScope, depth int) error {
	c.blocks++
	if depth > uiMaxDepth || c.blocks > uiMaxBlocks {
		return ErrTooLarge
	}
	if err := c.blockSelf(block, scope); err != nil {
		return err
	}
	inner := scope
	inner.wholeView = false
	inner.rows = scope.rows || block.Type.repeatsRows()
	for index := range block.Actions {
		if err := c.action(&block.Actions[index], inner); err != nil {
			return err
		}
	}
	for index := range block.Children {
		if err := c.block(&block.Children[index], inner, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (c *uiCheck) blockSelf(block *Block, scope uiScope) error {
	where := "block " + string(block.Type)
	if !slices.Contains(BlockTypes(), block.Type) || (len(block.Children) > 0 && !block.Type.holdsBlocks()) {
		return fmt.Errorf("%s: %w", where, ErrBlock)
	}
	if err := block.gallery(scope.wholeView); err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	if !slices.Contains(contracts.Tones(), block.Tone) {
		return fmt.Errorf("%s: %w", where, ErrValue)
	}
	if err := c.texts.Allow(where, block.Title, block.Text, block.Empty); err != nil {
		return err
	}
	if err := c.icon(where, block.Icon); err != nil {
		return err
	}
	if block.Bind != nil {
		if err := c.binding(block.Bind, scope); err != nil {
			return err
		}
	}
	if err := c.link(block, scope); err != nil {
		return err
	}
	return c.fields(block.Fields)
}

func (c *uiCheck) link(block *Block, scope uiScope) error {
	if block.Href == "" {
		return nil
	}
	if block.Type != BlockLink {
		return ErrLink
	}
	if strings.HasPrefix(block.Href, "$") {
		if reference(block.Href, scope) != nil {
			return ErrLink
		}
		return nil
	}
	if !weburl.IsHTTPS(block.Href) {
		return ErrLink
	}
	return nil
}

func (c *uiCheck) fields(fields []Field) error {
	for _, field := range fields {
		if !validPointer(field.Path) || field.Path == "" {
			return fmt.Errorf("field %q: %w", field.Path, ErrPointer)
		}
		if !slices.Contains(Formats(), field.Format) {
			return fmt.Errorf("field %q: %w", field.Path, ErrValue)
		}
		if err := c.texts.Allow("field "+field.Path, field.Label); err != nil {
			return err
		}
	}
	return nil
}

func (c *uiCheck) namedAction(action *Action, scope uiScope) error {
	if action.ID == "" {
		return fmt.Errorf("action %q: %w", action.Label, ErrID)
	}
	return c.action(action, scope)
}

func (c *uiCheck) action(action *Action, scope uiScope) error {
	if (len(action.Run) == 0) == (action.Opens == "") {
		return fmt.Errorf("action %q: %w", action.Label, ErrAction)
	}
	if action.ID != "" {
		if err := c.id(action.ID); err != nil {
			return err
		}
	}
	if err := c.texts.Need("action", action.Label); err != nil {
		return err
	}
	if err := c.texts.Allow("action "+action.Label, action.Confirm); err != nil {
		return err
	}
	if err := c.icon("action "+action.Label, action.Icon); err != nil {
		return err
	}
	if !slices.Contains(contracts.Tones(), action.Tone) {
		return fmt.Errorf("action %q: %w", action.Label, ErrValue)
	}
	if action.Opens != "" {
		if err := c.opens(action.Opens, action.Params); err != nil {
			return fmt.Errorf("action %q: %w", action.Label, err)
		}
	} else if !validArgv(action.Run) {
		return fmt.Errorf("action %q: %w", action.Label, ErrAction)
	}
	return params(action.Params, scope)
}

func (c *uiCheck) binding(binding *Binding, scope uiScope) error {
	if !validArgv(binding.Verb) {
		return ErrBinding
	}
	every := binding.Refresh.EverySeconds
	if every != 0 && (every < uiMinRefreshSeconds || every > uiMaxRefreshSeconds) {
		return ErrBinding
	}
	if slices.ContainsFunc(binding.Refresh.OnEvents, func(event string) bool { return !validUIName(event, "._") }) {
		return ErrBinding
	}
	if !validPointer(binding.Select) {
		return fmt.Errorf("select %q: %w", binding.Select, ErrPointer)
	}
	return params(binding.Params, scope)
}

func params(values map[string]string, scope uiScope) error {
	for name, value := range values {
		if name == "" || controlchar.In(name) {
			return ErrReference
		}
		if strings.HasPrefix(value, "$") {
			if err := reference(value, scope); err != nil {
				return fmt.Errorf("param %q: %w", name, err)
			}
		}
	}
	return nil
}

func reference(value string, scope uiScope) error {
	if name, ok := strings.CutPrefix(value, uiViewReference); ok && slices.Contains(scope.viewParams, name) {
		return nil
	}
	if pointer, ok := strings.CutPrefix(value, uiRowReference); ok && scope.rows && validPointer("/"+pointer) {
		return nil
	}
	if pointer, ok := strings.CutPrefix(value, uiObjectReference); ok && scope.object && validPointer("/"+pointer) {
		return nil
	}
	return ErrReference
}

func (t BlockType) holdsBlocks() bool {
	return slices.Contains([]BlockType{BlockStack, BlockColumns, BlockTabs, BlockSplit, BlockCard, BlockList, BlockForm}, t)
}

func (t BlockType) repeatsRows() bool {
	return t == BlockList || t == BlockTable || t == BlockTimeline
}

func validArgv(argv []string) bool {
	return len(argv) > 0 && !slices.ContainsFunc(argv, func(arg string) bool { return arg == "" || controlchar.In(arg) })
}

func validPointer(pointer string) bool {
	if pointer == "" {
		return true
	}
	if pointer[0] != '/' || controlchar.In(pointer) {
		return false
	}
	for index := range len(pointer) {
		if pointer[index] == '~' && (index+1 == len(pointer) || (pointer[index+1] != '0' && pointer[index+1] != '1')) {
			return false
		}
	}
	return true
}

func validUIName(name, punctuation string) bool {
	if name == "" || !isLowerAlnum(rune(name[0])) {
		return false
	}
	for _, char := range name {
		if !isLowerAlnum(char) && !strings.ContainsRune(punctuation, char) {
			return false
		}
	}
	return true
}

func isLowerAlnum(char rune) bool {
	return (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9')
}

// CheckVerbs checks the verbs a bundle runs and reads once the host knows them, each with its owner, its reach and whether it only reads: an action runs only a verb whose reach allows the bundle's plugin, a binding reads only a read only verb whose reach allows it, and the family of a gallery answers its four reads and the writes its block declares.
func (b *Bundle) CheckVerbs(verbs []contracts.UIVerb) error {
	var failure error
	read := func(argv []string) { failure = errors.Join(failure, b.checkRead(argv, verbs)) }
	run := func(argv []string) { failure = errors.Join(failure, b.checkRun(argv, verbs)) }
	b.Declaration.eachBinding(func(binding *Binding) { read(binding.Verb) })
	b.Declaration.eachAction(func(action *Action) {
		if len(action.Run) > 0 {
			run(action.Run)
		}
	})
	b.Declaration.eachBlock(func(block *Block) {
		if block.Type != BlockGallery {
			return
		}
		for _, operation := range GalleryReads() {
			read(block.galleryVerb(operation))
		}
		for _, operation := range block.Writes {
			run(block.galleryVerb(operation))
		}
	})
	return failure
}

func (b *Bundle) checkRead(argv []string, verbs []contracts.UIVerb) error {
	verb, err := b.reachableVerb(argv, verbs)
	if err == nil && !verb.ReadOnly {
		err = ErrWrite
	}
	if err != nil {
		return fmt.Errorf("read %q: %w", strings.Join(argv, " "), err)
	}
	return nil
}

func (b *Bundle) checkRun(argv []string, verbs []contracts.UIVerb) error {
	if _, err := b.reachableVerb(argv, verbs); err != nil {
		return fmt.Errorf("run %q: %w", strings.Join(argv, " "), err)
	}
	return nil
}

func (b *Bundle) reachableVerb(argv []string, verbs []contracts.UIVerb) (contracts.UIVerb, error) {
	verb, found := findVerb(argv, verbs)
	if !found {
		return contracts.UIVerb{}, ErrVerb
	}
	if !verb.Reach.Allows(verb.Owner, b.Kind) {
		return contracts.UIVerb{}, ErrReach
	}
	return verb, nil
}

func findVerb(argv []string, verbs []contracts.UIVerb) (contracts.UIVerb, bool) {
	index := slices.IndexFunc(verbs, func(verb contracts.UIVerb) bool { return slices.Equal(verb.Path, argv) })
	if index < 0 {
		return contracts.UIVerb{}, false
	}
	return verbs[index], true
}

func (d *Declaration) eachBinding(visit func(*Binding)) {
	for index := range d.Rail {
		if d.Rail[index].Badge != nil {
			visit(d.Rail[index].Badge)
		}
	}
	for index := range d.Status {
		visit(&d.Status[index].Bind)
	}
	d.eachBlock(func(block *Block) {
		if block.Bind != nil {
			visit(block.Bind)
		}
	})
}

func (d *Declaration) eachAction(visit func(*Action)) {
	for index := range d.Menus {
		visit(&d.Menus[index].Action)
	}
	for index := range d.Palette {
		visit(&d.Palette[index])
	}
	d.eachBlock(func(block *Block) {
		for index := range block.Actions {
			visit(&block.Actions[index])
		}
	})
}

func (d *Declaration) eachBlock(visit func(*Block)) {
	roots := make([]*Block, 0, len(d.Views)+len(d.Settings)+len(d.Panels)+len(d.Widgets))
	for index := range d.Views {
		roots = append(roots, &d.Views[index].Root)
	}
	for index := range d.Settings {
		if d.Settings[index].Root != nil {
			roots = append(roots, d.Settings[index].Root)
		}
	}
	for index := range d.Panels {
		roots = append(roots, &d.Panels[index].Root)
	}
	for index := range d.Widgets {
		roots = append(roots, &d.Widgets[index].Root)
	}
	for _, root := range roots {
		walkBlock(root, visit)
	}
}

func walkBlock(block *Block, visit func(*Block)) {
	visit(block)
	for index := range block.Children {
		walkBlock(&block.Children[index], visit)
	}
}
