package contracts

// SecretShape is a token form a plugin issues: its fixed prefix, then at least sixteen letters, digits, underscores or hyphens.
type SecretShape struct {
	Prefix string
}
