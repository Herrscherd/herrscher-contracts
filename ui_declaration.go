package contracts

// UIDeclarationFile is the file of a plugin's ui folder that declares what the plugin adds to a client's interface.
const UIDeclarationFile = "ui.json"

// UIIconDir is the folder of a plugin's ui folder that holds the plugin's own SVG icons.
const UIIconDir = "icons"

// UIBundle is what a plugin adds to a client's interface, as the daemon serves it: the kind of the plugin, its declaration, and its icons by file name, already checked.
type UIBundle struct {
	Kind        string            `json:"kind"`
	Declaration UIDeclaration     `json:"declaration"`
	Icons       map[string]string `json:"icons,omitempty"`
}

// UIDeclaration is the content of a plugin's ui.json: one list per place of the interface a plugin may fill. Every identifier starts with the plugin's kind and a dot, and every text is a key of the plugin's catalog.
type UIDeclaration struct {
	Brand    UIIcon             `json:"brand,omitempty"`
	Rail     []UIRailEntry      `json:"rail,omitempty"`
	Views    []UIView           `json:"views,omitempty"`
	Settings []UISettingsPage   `json:"settings,omitempty"`
	Panels   []UIPanel          `json:"panels,omitempty"`
	Menus    []UIMenuItem       `json:"menus,omitempty"`
	Palette  []UIAction         `json:"palette,omitempty"`
	Status   []UIStatusItem     `json:"status,omitempty"`
	Notices  []UINoticeCategory `json:"notices,omitempty"`
	Widgets  []UIWidget         `json:"widgets,omitempty"`
	Editors  []UIEditor         `json:"editors,omitempty"`
}

// UIRailEntry is an entry of the client's rail. Description, when set, is a key of the plugin's catalog shown under the label. Opens is the identifier of a view of the same plugin, and Badge, when set, reads the number shown on the entry.
type UIRailEntry struct {
	ID          string     `json:"id"`
	Label       string     `json:"label"`
	Description string     `json:"description,omitempty"`
	Icon        UIIcon     `json:"icon,omitempty"`
	Order       int        `json:"order,omitempty"`
	Badge       *UIBinding `json:"badge,omitempty"`
	Opens       string     `json:"opens"`
}

// UIEditor is an editor a person may open a session's worktree in: the host shows its own name and logo, and Description, when set, is a key of the plugin's catalog.
type UIEditor struct {
	ID          string       `json:"id"`
	Description string       `json:"description,omitempty"`
	Editor      UIEditorName `json:"editor"`
}

// UIView is a screen of the plugin. Params names the values the view is opened with, which its bindings read as $view.<name>.
type UIView struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Params []string `json:"params,omitempty"`
	Root   UIBlock  `json:"root"`
}

// UISettingsPage is a page of the client's settings. Settings lists the keys of the manifest settings it edits, in order, and Root, when set, is shown above them.
type UISettingsPage struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Icon     UIIcon   `json:"icon,omitempty"`
	Order    int      `json:"order,omitempty"`
	Settings []string `json:"settings,omitempty"`
	Root     *UIBlock `json:"root,omitempty"`
}

// UIPanel is a tab the plugin adds to the side panel of an object, whose fields its bindings read as $object/<pointer>.
type UIPanel struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Icon   UIIcon   `json:"icon,omitempty"`
	Object UIObject `json:"object"`
	Root   UIBlock  `json:"root"`
}

// UIMenuItem is an action the plugin adds to the menu of an object.
type UIMenuItem struct {
	Object UIObject `json:"object"`
	Action UIAction `json:"action"`
}

// UIStatusItem is an item of the client's status bar: Bind reads the value shown, and Opens, when set, is a view of the same plugin.
type UIStatusItem struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Icon  UIIcon    `json:"icon,omitempty"`
	Bind  UIBinding `json:"bind"`
	Opens string    `json:"opens,omitempty"`
}

// UINoticeCategory names a category of the notices the plugin raises, so a person can mute or route it.
type UINoticeCategory struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  UIIcon `json:"icon,omitempty"`
	Tone  UITone `json:"tone,omitempty"`
}

// UIWidget is a card a person may place on the client's home.
type UIWidget struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Icon  UIIcon  `json:"icon,omitempty"`
	Root  UIBlock `json:"root"`
}

// UIBlock is one node of a screen. Type picks how the client draws it from a closed set, Bind the read that feeds it, Fields what it shows of each value read, Actions what it offers, and Children the blocks it holds. Href is the target of a link block: either an absolute https URL, or a $view, $row or $object reference that the client resolves to a value only it can see. The declaration checks the reference's scope but never its value, so a client that resolves a reference opens only the absolute https URL it obtains and refuses every other value.
type UIBlock struct {
	Type     UIBlockType `json:"type"`
	Title    string      `json:"title,omitempty"`
	Text     string      `json:"text,omitempty"`
	Empty    string      `json:"empty,omitempty"`
	Icon     UIIcon      `json:"icon,omitempty"`
	Tone     UITone      `json:"tone,omitempty"`
	Href     string      `json:"href,omitempty"`
	Bind     *UIBinding  `json:"bind,omitempty"`
	Fields   []UIField   `json:"fields,omitempty"`
	Actions  []UIAction  `json:"actions,omitempty"`
	Children []UIBlock   `json:"children,omitempty"`
	// Writes lists the writes the family of a gallery block answers, so the client draws no control for the others.
	Writes []GalleryOperation `json:"writes,omitempty"`
}

// UIField is one value a block shows: Path is a JSON pointer into the value read, Label a key of the plugin's catalog.
type UIField struct {
	Label  string   `json:"label,omitempty"`
	Path   string   `json:"path"`
	Format UIFormat `json:"format,omitempty"`
}

// UIBinding is a read the client runs to feed a block. Verb is the argv of a read only verb, Params its params, each a literal or a reference, Select a JSON pointer into its JSON output, and Refresh when the client reads again.
type UIBinding struct {
	Verb    []string          `json:"verb"`
	Params  map[string]string `json:"params,omitempty"`
	Select  string            `json:"select,omitempty"`
	Refresh UIRefresh         `json:"refresh,omitzero"`
}

// UIRefresh is when a binding is read again: on any of the named events, and every EverySeconds seconds when it is not zero.
type UIRefresh struct {
	OnEvents     []string `json:"onEvents,omitempty"`
	EverySeconds int      `json:"everySeconds,omitempty"`
}

// UIAction is something a person may do. Run is the argv of a verb of the same plugin, the only way an action writes, and Opens a view of the same plugin; exactly one is set. Confirm, when set, is the question the client asks first. ID is required in the palette and in menus.
type UIAction struct {
	ID      string            `json:"id,omitempty"`
	Label   string            `json:"label"`
	Icon    UIIcon            `json:"icon,omitempty"`
	Run     []string          `json:"run,omitempty"`
	Opens   string            `json:"opens,omitempty"`
	Params  map[string]string `json:"params,omitempty"`
	Confirm string            `json:"confirm,omitempty"`
	Tone    UITone            `json:"tone,omitempty"`
}

// UIIcon names an icon: the name of a file of the plugin's icons folder, ending in .svg, or the name of an icon of the client's own set. A person may replace any icon in their interface profile.
type UIIcon string

// UIBlockType is how the client draws a block.
type UIBlockType string

// The block types a client draws.
const (
	BlockStack    UIBlockType = "stack"
	BlockColumns  UIBlockType = "columns"
	BlockTabs     UIBlockType = "tabs"
	BlockSplit    UIBlockType = "split"
	BlockList     UIBlockType = "list"
	BlockTable    UIBlockType = "table"
	BlockFields   UIBlockType = "fields"
	BlockCard     UIBlockType = "card"
	BlockStat     UIBlockType = "stat"
	BlockTimeline UIBlockType = "timeline"
	BlockMarkdown UIBlockType = "markdown"
	BlockDiff     UIBlockType = "diff"
	BlockForm     UIBlockType = "form"
	BlockEmpty    UIBlockType = "empty"
	BlockNotice   UIBlockType = "notice"
	BlockButton   UIBlockType = "button"
	BlockLink     UIBlockType = "link"
	BlockCode     UIBlockType = "code"

	// BlockGallery is an image bank drawn as a whole screen: only the root of a view may be one. Its Bind is the list verb of a connector family, whose other verbs the client calls by the names of [GalleryReads] and, for those the Writes of the block hold, of [GalleryWrites].
	BlockGallery UIBlockType = "gallery"
)

// UIBlockTypes lists every block type, in declaration order.
func UIBlockTypes() []UIBlockType {
	return []UIBlockType{
		BlockStack, BlockColumns, BlockTabs, BlockSplit, BlockList, BlockTable, BlockFields, BlockCard, BlockStat,
		BlockTimeline, BlockMarkdown, BlockDiff, BlockForm, BlockEmpty, BlockNotice, BlockButton, BlockLink, BlockCode,
		BlockGallery,
	}
}

// UITone is the emphasis of an element.
type UITone string

// The tones a client draws, UIToneDefault being the zero value.
const (
	UIToneDefault UITone = ""
	UIToneInfo    UITone = "info"
	UIToneSuccess UITone = "success"
	UIToneWarning UITone = "warning"
	UIToneDanger  UITone = "danger"
)

// UITones lists every tone, in declaration order.
func UITones() []UITone {
	return []UITone{UIToneDefault, UIToneInfo, UIToneSuccess, UIToneWarning, UIToneDanger}
}

// UIFormat is how a client writes a value, UIFormatText being the zero value.
type UIFormat string

// The formats a client writes values in.
const (
	UIFormatText     UIFormat = ""
	UIFormatNumber   UIFormat = "number"
	UIFormatBytes    UIFormat = "bytes"
	UIFormatDuration UIFormat = "duration"
	UIFormatTime     UIFormat = "time"
	UIFormatRelative UIFormat = "relative"
	UIFormatBadge    UIFormat = "badge"
	UIFormatCode     UIFormat = "code"
)

// UIFormats lists every format, in declaration order.
func UIFormats() []UIFormat {
	return []UIFormat{UIFormatText, UIFormatNumber, UIFormatBytes, UIFormatDuration, UIFormatTime, UIFormatRelative, UIFormatBadge, UIFormatCode}
}

// UIObject is a kind of object of the daemon a plugin may add a panel or a menu item to.
type UIObject string

// The objects a plugin may extend.
const (
	UIObjectSession  UIObject = "session"
	UIObjectInstance UIObject = "instance"
	UIObjectAccount  UIObject = "account"
	UIObjectApproval UIObject = "approval"
)

// UIObjects lists every object, in declaration order.
func UIObjects() []UIObject {
	return []UIObject{UIObjectSession, UIObjectInstance, UIObjectAccount, UIObjectApproval}
}

// UIEditorName names an editor of the closed set the host knows how to launch on a worktree.
type UIEditorName string

// The editors a plugin may offer. The host resolves each command and launches it without a shell.
const (
	UIEditorVSCode   UIEditorName = "code"
	UIEditorCodium   UIEditorName = "codium"
	UIEditorCursor   UIEditorName = "cursor"
	UIEditorZed      UIEditorName = "zed"
	UIEditorSublime  UIEditorName = "subl"
	UIEditorIntelliJ UIEditorName = "idea"
	UIEditorGoLand   UIEditorName = "goland"
	UIEditorWebStorm UIEditorName = "webstorm"
	UIEditorPyCharm  UIEditorName = "pycharm"
)

// UIEditorNames lists every editor name, in declaration order.
func UIEditorNames() []UIEditorName {
	return []UIEditorName{UIEditorVSCode, UIEditorCodium, UIEditorCursor, UIEditorZed, UIEditorSublime, UIEditorIntelliJ, UIEditorGoLand, UIEditorWebStorm, UIEditorPyCharm}
}
