package contracts

import "slices"

type uiReachMode uint8

const (
	uiReachOwn uiReachMode = iota
	uiReachAll
	uiReachPlugins
	uiReachNone
)

// UIReach is the set of plugin interfaces that may use a verb: the zero value is the owning plugin alone, and the constructors build the other three choices.
type UIReach struct {
	mode    uiReachMode
	plugins []string
}

// UIVerb is a verb as the host knows it when it checks a plugin interface: its argv, the plugin kind that contributes it ("" for a native verb), its reach and whether it only reads.
type UIVerb struct {
	Path     []string
	Owner    string
	Reach    UIReach
	ReadOnly bool
}

// UIReachAll lets the interface of every plugin use the verb.
func UIReachAll() UIReach { return UIReach{mode: uiReachAll} }

// UIReachPlugins lets the interfaces of the named plugin kinds use the verb.
func UIReachPlugins(kinds ...string) UIReach {
	return UIReach{mode: uiReachPlugins, plugins: slices.Clone(kinds)}
}

// UIReachNone lets no plugin interface use the verb, its owner included.
func UIReachNone() UIReach { return UIReach{mode: uiReachNone} }

// All reports whether the reach opens the verb to the interface of every plugin, which is what UIReachAll builds and nothing else.
func (r UIReach) All() bool { return r.mode == uiReachAll }

// Allows reports whether the interface of the plugin kind caller may use a verb owned by the plugin kind owner, "" for a native verb.
func (r UIReach) Allows(owner, caller string) bool {
	if caller == "" {
		return false
	}
	switch r.mode {
	case uiReachAll:
		return true
	case uiReachPlugins:
		return slices.Contains(r.plugins, caller)
	case uiReachNone:
		return false
	case uiReachOwn:
		return owner == caller
	}
	return false
}
