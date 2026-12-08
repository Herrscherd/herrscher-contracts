package contracts

import (
	"slices"
	"strings"
)

// Resource is what a verb touches: a connection, a folder, a mailbox, a repository or a project.
type Resource string

// Resources lists the kinds of thing a verb may touch.
const (
	ResourceConnection Resource = "connexion"
	ResourceFolder     Resource = "dossier"
	ResourceMailbox    Resource = "boîte"
	ResourceRepository Resource = "dépôt"
	ResourceProject    Resource = "projet"
)

// Level is how far a verb reaches into the resource it touches.
type Level string

// Levels lists how far a verb may reach into its resource.
const (
	LevelRead   Level = "lire"
	LevelWrite  Level = "écrire"
	LevelSend   Level = "envoyer"
	LevelAdmin  Level = "administrer"
	LevelPush   Level = "pousser"
	LevelOpenPR Level = "ouvrir une PR"
	LevelLaunch Level = "lancer"
)

// Access is the declaration of one verb: the resource it touches and the level it reaches.
type Access struct {
	Resource Resource
	Level    Level
}

func ladderOf(resource Resource) []Level {
	switch resource {
	case ResourceFolder:
		return []Level{LevelRead, LevelWrite}
	case ResourceMailbox:
		return []Level{LevelRead, LevelWrite, LevelSend}
	case ResourceConnection:
		return []Level{LevelRead, LevelWrite, LevelSend, LevelAdmin}
	case ResourceRepository:
		return []Level{LevelRead, LevelPush, LevelOpenPR}
	case ResourceProject:
		return []Level{LevelLaunch}
	}
	return nil
}

func resourcesOf() []Resource {
	return []Resource{ResourceConnection, ResourceFolder, ResourceMailbox, ResourceRepository, ResourceProject}
}

// Covers reports whether a grant of access a is enough to run a verb declared as declared.
func (a Access) Covers(declared Access) bool {
	if a == declared {
		return true
	}
	if a.Resource != declared.Resource {
		return false
	}
	ladder := ladderOf(a.Resource)
	granted := slices.Index(ladder, a.Level)
	need := slices.Index(ladder, declared.Level)
	return granted >= 0 && need >= 0 && granted >= need
}

const declaredVerbs = "calendar calendars|calendar create|calendar events|calendar free|calendar invite|channel post|channel read|drive ls|drive read|drive write|mail draft|mail labels|mail ls|mail read|mail send|message delete|message edit|message react|message reply|message unreact|session create|session pr checks|session pr comments|session pr open|session pr reply|session pr status"

// AccessOf returns the declared access of a verb, written as its words separated by spaces, and whether the verb is declared at all.
func AccessOf(verb string) (Access, bool) {
	switch verb {
	case "drive ls", "drive read":
		return Access{ResourceFolder, LevelRead}, true
	case "drive write":
		return Access{ResourceFolder, LevelWrite}, true
	case "mail ls", "mail labels", "mail read":
		return Access{ResourceMailbox, LevelRead}, true
	case "mail draft":
		return Access{ResourceMailbox, LevelWrite}, true
	case "mail send":
		return Access{ResourceMailbox, LevelSend}, true
	case "calendar calendars", "calendar events", "calendar free", "channel read":
		return Access{ResourceConnection, LevelRead}, true
	case "calendar create", "message react", "message unreact", "message edit", "message delete":
		return Access{ResourceConnection, LevelWrite}, true
	case "calendar invite":
		return Access{ResourceConnection, LevelAdmin}, true
	case "channel post", "message reply":
		return Access{ResourceConnection, LevelSend}, true
	case "session pr status", "session pr checks", "session pr comments":
		return Access{ResourceRepository, LevelRead}, true
	case "session pr reply":
		return Access{ResourceRepository, LevelPush}, true
	case "session pr open":
		return Access{ResourceRepository, LevelOpenPR}, true
	case "session create":
		return Access{ResourceProject, LevelLaunch}, true
	}
	return Access{}, false
}

// Verbs lists the declared verbs of the table, sorted.
func Verbs() []string {
	return strings.Split(declaredVerbs, "|")
}
