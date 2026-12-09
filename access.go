package contracts

import "strings"

// Resource is what a verb touches: a connection, a folder or a mailbox.
type Resource string

// Resources lists the kinds of thing a verb may touch.
const (
	ResourceConnection Resource = "connexion"
	ResourceFolder     Resource = "dossier"
	ResourceMailbox    Resource = "boîte"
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

const declaredVerbs = "calendar calendars|calendar create|calendar events|calendar free|calendar invite|calendar link|calendar remind|calendar reminders|calendar unlink|calendar unremind|channel post|channel read|drive ls|drive read|drive write|mail draft|mail labels|mail ls|mail read|mail send|message delete|message edit|message react|message reply|message unreact"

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
	case "calendar calendars", "calendar events", "calendar free", "calendar reminders", "channel read":
		return Access{ResourceConnection, LevelRead}, true
	case "calendar create", "calendar remind", "message react", "message unreact", "message edit", "message delete":
		return Access{ResourceConnection, LevelWrite}, true
	case "calendar invite", "calendar link", "calendar unlink", "calendar unremind":
		return Access{ResourceConnection, LevelAdmin}, true
	case "channel post", "message reply":
		return Access{ResourceConnection, LevelSend}, true
	}
	return Access{}, false
}

// Verbs lists the declared verbs of the table, sorted.
func Verbs() []string {
	return strings.Split(declaredVerbs, "|")
}
