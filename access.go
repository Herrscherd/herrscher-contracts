package contracts

// Resource names what a verb touches. A plugin names its own: the host gives two, a connection and a folder.
type Resource string

// The host gives two resources: a connection and a folder.
const (
	ResourceConnection Resource = "connexion"
	ResourceFolder     Resource = "dossier"
)

// Level is how far a verb reaches into the resource it touches.
type Level string

// Levels lists how far a verb may reach into its resource.
const (
	LevelRead  Level = "lire"
	LevelWrite Level = "écrire"
	LevelSend  Level = "envoyer"
	LevelAdmin Level = "administrer"
)

// Access is the declaration of one verb: the resource it touches and the level it reaches.
type Access struct {
	Resource Resource
	Level    Level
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
	return ""
}

// Access is the access an operation declares: the resource it names and the level its effect implies.
func (s *OperationSpec) Access() Access {
	return Access{Resource: s.Resource, Level: s.Effect.Level()}
}
