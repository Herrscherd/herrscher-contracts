// Package ui declares what a plugin adds to a client's interface, and checks the ui folder that says it.
package ui

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
)

// DeclarationFile is the file of a plugin's ui folder that declares what the plugin adds to a client's interface.
const DeclarationFile = "ui.json"

// IconDir is the folder of a plugin's ui folder that holds the plugin's own SVG icons.
const IconDir = "icons"

// Bundle is what a plugin adds to a client's interface, as the daemon serves it: the kind of the plugin, its declaration, and its icons by file name, already checked.
type Bundle struct {
	Kind        string            `json:"kind"`
	Declaration Declaration       `json:"declaration"`
	Icons       map[string]string `json:"icons,omitempty"`
}

// Declaration is the content of a plugin's ui.json: one list per place of the interface a plugin may fill. Every identifier starts with the plugin's kind and a dot, and every text is a key of the plugin's catalog.
type Declaration struct {
	Brand    Icon             `json:"brand,omitempty"`
	Rail     []RailEntry      `json:"rail,omitempty"`
	Views    []View           `json:"views,omitempty"`
	Settings []SettingsPage   `json:"settings,omitempty"`
	Panels   []Panel          `json:"panels,omitempty"`
	Menus    []MenuItem       `json:"menus,omitempty"`
	Palette  []Action         `json:"palette,omitempty"`
	Status   []StatusItem     `json:"status,omitempty"`
	Notices  []NoticeCategory `json:"notices,omitempty"`
	Widgets  []Widget         `json:"widgets,omitempty"`
	Editors  []Editor         `json:"editors,omitempty"`
}

// RailEntry is an entry of the client's rail. Description, when set, is a key of the plugin's catalog shown under the label. Opens is the identifier of a view of the same plugin, and Badge, when set, reads the number shown on the entry.
type RailEntry struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Icon        Icon     `json:"icon,omitempty"`
	Order       int      `json:"order,omitempty"`
	Badge       *Binding `json:"badge,omitempty"`
	Opens       string   `json:"opens"`
}

// Editor is an editor a person may open a session's worktree in: the host shows its own name and logo, and Description, when set, is a key of the plugin's catalog.
type Editor struct {
	ID          string     `json:"id"`
	Description string     `json:"description,omitempty"`
	Editor      EditorName `json:"editor"`
}

// View is a screen of the plugin. Params names the values the view is opened with, which its bindings read as $view.<name>.
type View struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Params []string `json:"params,omitempty"`
	Root   Block    `json:"root"`
}

// SettingsPage is a page of the client's settings. Settings lists the keys of the manifest settings it edits, in order, and Root, when set, is shown above them.
type SettingsPage struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Icon     Icon     `json:"icon,omitempty"`
	Order    int      `json:"order,omitempty"`
	Settings []string `json:"settings,omitempty"`
	Root     *Block   `json:"root,omitempty"`
}

// Panel is a tab the plugin adds to the side panel of an object, whose fields its bindings read as $object/<pointer>.
type Panel struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Icon   Icon   `json:"icon,omitempty"`
	Object Object `json:"object"`
	Root   Block  `json:"root"`
}

// MenuItem is an action the plugin adds to the menu of an object.
type MenuItem struct {
	Object Object `json:"object"`
	Action Action `json:"action"`
}

// StatusItem is an item of the client's status bar: Bind reads the value shown, and Opens, when set, is a view of the same plugin.
type StatusItem struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	Icon  Icon    `json:"icon,omitempty"`
	Bind  Binding `json:"bind"`
	Opens string  `json:"opens,omitempty"`
}

// NoticeCategory names a category of the notices the plugin raises, so a person can mute or route it.
type NoticeCategory struct {
	ID    string         `json:"id"`
	Label string         `json:"label"`
	Icon  Icon           `json:"icon,omitempty"`
	Tone  contracts.Tone `json:"tone,omitempty"`
}

// Widget is a card a person may place on the client's home.
type Widget struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Icon  Icon   `json:"icon,omitempty"`
	Root  Block  `json:"root"`
}

// Block is one node of a screen. Type picks how the client draws it from a closed set, Bind the read that feeds it, Fields what it shows of each value read, Actions what it offers, and Children the blocks it holds. Href is the target of a link block: either an absolute https URL, or a $view, $row or $object reference that the client resolves to a value only it can see. The declaration checks the reference's scope but never its value, so a client that resolves a reference opens only the absolute https URL it obtains and refuses every other value.
type Block struct {
	Type     BlockType      `json:"type"`
	Title    string         `json:"title,omitempty"`
	Text     string         `json:"text,omitempty"`
	Empty    string         `json:"empty,omitempty"`
	Icon     Icon           `json:"icon,omitempty"`
	Tone     contracts.Tone `json:"tone,omitempty"`
	Href     string         `json:"href,omitempty"`
	Bind     *Binding       `json:"bind,omitempty"`
	Fields   []Field        `json:"fields,omitempty"`
	Actions  []Action       `json:"actions,omitempty"`
	Children []Block        `json:"children,omitempty"`
	// Writes lists the writes the family of a gallery block answers, so the client draws no control for the others.
	Writes []GalleryOperation `json:"writes,omitempty"`
}

// Field is one value a block shows: Path is a JSON pointer into the value read, Label a key of the plugin's catalog.
type Field struct {
	Label  string `json:"label,omitempty"`
	Path   string `json:"path"`
	Format Format `json:"format,omitempty"`
}

// Binding is a read the client runs to feed a block. Verb is the argv of a read only verb, Params its params, each a literal or a reference, Select a JSON pointer into its JSON output, and Refresh when the client reads again.
type Binding struct {
	Verb    []string          `json:"verb"`
	Params  map[string]string `json:"params,omitempty"`
	Select  string            `json:"select,omitempty"`
	Refresh Refresh           `json:"refresh,omitzero"`
}

// Refresh is when a binding is read again: on any of the named events, and every EverySeconds seconds when it is not zero.
type Refresh struct {
	OnEvents     []string `json:"onEvents,omitempty"`
	EverySeconds int      `json:"everySeconds,omitempty"`
}

// Action is something a person may do. Run is the argv of a verb of the same plugin, the only way an action writes, and Opens a view of the same plugin; exactly one is set. Confirm, when set, is the question the client asks first. ID is required in the palette and in menus.
type Action struct {
	ID      string            `json:"id,omitempty"`
	Label   string            `json:"label"`
	Icon    Icon              `json:"icon,omitempty"`
	Run     []string          `json:"run,omitempty"`
	Opens   string            `json:"opens,omitempty"`
	Params  map[string]string `json:"params,omitempty"`
	Confirm string            `json:"confirm,omitempty"`
	Tone    contracts.Tone    `json:"tone,omitempty"`
}

// Icon names an icon: the name of a file of the plugin's icons folder, ending in .svg, or the name of an icon of the client's own set. A person may replace any icon in their interface profile.
type Icon string

// BlockType is how the client draws a block.
type BlockType string

// The block types a client draws.
const (
	BlockStack    BlockType = "stack"
	BlockColumns  BlockType = "columns"
	BlockTabs     BlockType = "tabs"
	BlockSplit    BlockType = "split"
	BlockList     BlockType = "list"
	BlockTable    BlockType = "table"
	BlockFields   BlockType = "fields"
	BlockCard     BlockType = "card"
	BlockStat     BlockType = "stat"
	BlockTimeline BlockType = "timeline"
	BlockMarkdown BlockType = "markdown"
	BlockDiff     BlockType = "diff"
	BlockForm     BlockType = "form"
	BlockEmpty    BlockType = "empty"
	BlockNotice   BlockType = "notice"
	BlockButton   BlockType = "button"
	BlockLink     BlockType = "link"
	BlockCode     BlockType = "code"

	// BlockGallery is an image bank drawn as a whole screen: only the root of a view may be one. Its Bind is the list verb of a connector family, whose other verbs the client calls by the names of [GalleryReads] and, for those the Writes of the block hold, of [GalleryWrites].
	BlockGallery BlockType = "gallery"
)

// BlockTypes lists every block type, in declaration order.
func BlockTypes() []BlockType {
	return []BlockType{
		BlockStack, BlockColumns, BlockTabs, BlockSplit, BlockList, BlockTable, BlockFields, BlockCard, BlockStat,
		BlockTimeline, BlockMarkdown, BlockDiff, BlockForm, BlockEmpty, BlockNotice, BlockButton, BlockLink, BlockCode,
		BlockGallery,
	}
}

// Format is how a client writes a value, FormatText being the zero value.
type Format string

// The formats a client writes values in.
const (
	FormatText     Format = ""
	FormatNumber   Format = "number"
	FormatBytes    Format = "bytes"
	FormatDuration Format = "duration"
	FormatTime     Format = "time"
	FormatRelative Format = "relative"
	FormatBadge    Format = "badge"
	FormatCode     Format = "code"
)

// Formats lists every format, in declaration order.
func Formats() []Format {
	return []Format{FormatText, FormatNumber, FormatBytes, FormatDuration, FormatTime, FormatRelative, FormatBadge, FormatCode}
}

// Object is a kind of object of the daemon a plugin may add a panel or a menu item to.
type Object string

// The objects a plugin may extend.
const (
	ObjectSession  Object = "session"
	ObjectInstance Object = "instance"
	ObjectAccount  Object = "account"
	ObjectApproval Object = "approval"
)

// Objects lists every object, in declaration order.
func Objects() []Object {
	return []Object{ObjectSession, ObjectInstance, ObjectAccount, ObjectApproval}
}

// EditorName names an editor of the closed set the host knows how to launch on a worktree.
type EditorName string

// The editors a plugin may offer. The host resolves each command and launches it without a shell.
const (
	EditorVSCode   EditorName = "code"
	EditorCodium   EditorName = "codium"
	EditorCursor   EditorName = "cursor"
	EditorZed      EditorName = "zed"
	EditorSublime  EditorName = "subl"
	EditorIntelliJ EditorName = "idea"
	EditorGoLand   EditorName = "goland"
	EditorWebStorm EditorName = "webstorm"
	EditorPyCharm  EditorName = "pycharm"
)

// EditorNames lists every editor name, in declaration order.
func EditorNames() []EditorName {
	return []EditorName{EditorVSCode, EditorCodium, EditorCursor, EditorZed, EditorSublime, EditorIntelliJ, EditorGoLand, EditorWebStorm, EditorPyCharm}
}
