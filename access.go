package contracts

import "slices"

// Resource is what a verb touches: a connection, a folder, a mailbox, a
// repository, a project, or nothing at all.
type Resource string

// Resources lists the kinds of thing a verb may touch.
const (
	ResourceNone       Resource = "aucune"
	ResourceConnection Resource = "connexion"
	ResourceFolder     Resource = "dossier"
	ResourceMailbox    Resource = "boîte"
	ResourceRepo       Resource = "dépôt"
	ResourceProject    Resource = "projet"
)

// Level is how far a verb reaches into the resource it touches.
type Level string

// Levels lists how far a verb may reach into its resource.
const (
	LevelRead   Level = "lire"
	LevelWrite  Level = "écrire"
	LevelDraft  Level = "brouillon"
	LevelSend   Level = "envoyer"
	LevelPush   Level = "pousser"
	LevelOpenPR Level = "ouvrir une PR"
	LevelUse    Level = "utiliser"
	LevelSpeak  Level = "parler"
	LevelRun    Level = "lancer"
)

// Access is the declaration of one verb: the resource it touches and the level it reaches.
type Access struct {
	Resource Resource
	Level    Level
}

// AccessOf returns the declared access of a verb, written as its words
// separated by spaces, and whether the verb is declared at all.
func AccessOf(verb string) (Access, bool) {
	access, ok := accessTable()[verb]
	return access, ok
}

// Verbs lists the declared verbs of the table, sorted.
func Verbs() []string {
	table := accessTable()
	verbs := make([]string, 0, len(table))
	for verb := range table {
		verbs = append(verbs, verb)
	}
	slices.Sort(verbs)
	return verbs
}

func accessTable() map[string]Access {
	return map[string]Access{
		"drive read":     {ResourceFolder, LevelRead},
		"drive write":    {ResourceFolder, LevelWrite},
		"mail read":      {ResourceMailbox, LevelRead},
		"mail draft":     {ResourceMailbox, LevelDraft},
		"mail send":      {ResourceMailbox, LevelSend},
		"github read":    {ResourceRepo, LevelRead},
		"github push":    {ResourceRepo, LevelPush},
		"github pr open": {ResourceRepo, LevelOpenPR},
		"claude use":     {ResourceConnection, LevelUse},
		"identity speak": {ResourceConnection, LevelSpeak},
		"executor run":   {ResourceProject, LevelRun},
	}
}
