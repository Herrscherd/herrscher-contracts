// Command schemagen writes the JSON Schema of the herrscher protocol, generated from the types of package protocol.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Herrscherd/herrscher-contracts/internal/schemagen"
)

func main() {
	out := flag.String("o", "schema/protocol.schema.json", "file the schema is written to")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "schemagen:", err)
		os.Exit(1)
	}
}

func run(path string) error {
	data, err := schemagen.Marshal()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
