package contracts

// Foot is what the foot of the session sidebar shows: the spend since the start of the local calendar day, and the name of the person linked to the connection.
type Foot struct {
	SpendToday   float64 `json:"SpendToday"`
	LinkedPerson string  `json:"LinkedPerson,omitempty"`
}
