// Package schema holds the committed JSON Schema of the herrscher protocol.
package schema

import _ "embed"

//go:embed protocol.schema.json
var protocolDocument []byte

// Protocol returns the committed JSON Schema of the herrscher protocol.
func Protocol() []byte {
	return protocolDocument
}
