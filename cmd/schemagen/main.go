// Command schemagen writes the JSON Schema of the herrscher protocol, generated from the types of package protocol.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Herrscherd/herrscher-contracts/internal/schemagen"
)

const fileMode = 0o600

func main() {
	out := flag.String("o", "schema/protocol.schema.json", "file the schema is written to")
	flag.Parse()
	if err := run(*out); err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, "schemagen:", err); writeErr != nil {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func run(path string) error {
	data, err := schemagen.Marshal()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, fileMode)
}
