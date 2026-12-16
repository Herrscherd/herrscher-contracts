package contracts

import (
	"errors"
	"fmt"
)

// Resource names what a verb touches. A plugin names its own: the host gives two, a connection and a folder.
type Resource string

// The two resources the host names.
const (
	ResourceConnection Resource = "connexion"
	ResourceFolder     Resource = "dossier"
)

// Level is how far a verb reaches into the resource it touches.
type Level uint8

// The four levels, from the least to the most reach.
const (
	LevelRead Level = iota + 1
	LevelWrite
	LevelSend
	LevelAdmin
)

// ErrUnknownLevel reports a level name that is none of the four levels.
var ErrUnknownLevel = errors.New("unknown level")

// ParseLevel returns the level named by its French text, and an error wrapping ErrUnknownLevel for any other text.
func ParseLevel(name string) (Level, error) {
	for _, level := range []Level{LevelRead, LevelWrite, LevelSend, LevelAdmin} {
		if level.text() == name {
			return level, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownLevel, name)
}

// String renders the level as its French text.
func (l Level) String() string {
	if !l.known() {
		return fmt.Sprintf("Level(%d)", uint8(l))
	}
	return l.text()
}

// MarshalText encodes the level as its French text, and refuses a value that is not one of the four levels.
func (l Level) MarshalText() ([]byte, error) {
	if !l.known() {
		return nil, fmt.Errorf("%w: %s", ErrUnknownLevel, l)
	}
	return []byte(l.text()), nil
}

// UnmarshalText decodes the French text of a level and refuses any other text.
func (l *Level) UnmarshalText(text []byte) error {
	parsed, err := ParseLevel(string(text))
	if err != nil {
		return err
	}
	*l = parsed
	return nil
}

func (l Level) text() string {
	switch l {
	case LevelRead:
		return "lire"
	case LevelWrite:
		return "écrire"
	case LevelSend:
		return "envoyer"
	case LevelAdmin:
		return "administrer"
	}
	return ""
}

// Access is the declaration of one verb: the resource it touches and the level it reaches.
type Access struct {
	Resource Resource `json:"Resource"`
	Level    Level    `json:"Level"`
}

// Valid reports whether the declaration names a resource and one of the four levels.
func (a Access) Valid() bool {
	return a.Resource != "" && a.Level.known()
}

func (l Level) known() bool {
	switch l {
	case LevelRead, LevelWrite, LevelSend, LevelAdmin:
		return true
	}
	return false
}

// Level is the level an effect reaches: a read reads, a write writes, a send sends and an admin operation administers.
func (e Effect) Level() Level {
	switch e {
	case EffectRead:
		return LevelRead
	case EffectWrite:
		return LevelWrite
	case EffectSend:
		return LevelSend
	case EffectAdmin:
		return LevelAdmin
	}
	return 0
}

// Access is the access an operation declares: the resource it names and the level its effect implies.
func (s *OperationSpec) Access() Access {
	return Access{Resource: s.Resource, Level: s.Effect.Level()}
}
