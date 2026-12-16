package contracts

// AccountProjects is how many projects use one vendor account, the count the provider settings show as "N projets" on the account.
type AccountProjects struct {
	Vendor       string `json:"Vendor"`
	Account      string `json:"Account,omitempty"`
	ProjectCount int    `json:"ProjectCount,omitempty"`
}
