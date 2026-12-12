package i18n

import (
	"io/fs"

	"github.com/Herrscherd/herrscher-contracts/i18n/internal/catalogfile"
)

// Plurals is one message of a catalog in one language: the text of each CLDR plural form the message defines, Other being the form every message has.
type Plurals struct {
	Zero, One, Two, Few, Many, Other string
}

// Messages returns the messages of lang read from the sources, keyed by message ID, with the plural forms go-i18n reads from each file and without any template rendered. A source with no file for lang contributes nothing.
func Messages(lang Language, sources ...fs.FS) (map[string]Plurals, error) {
	byLanguage, err := catalogfile.Read(sources, languageOfFile)
	if err != nil {
		return nil, err
	}
	messages := make(map[string]Plurals, len(byLanguage[lang]))
	for id, message := range byLanguage[lang] {
		messages[id] = Plurals{Zero: message.Zero, One: message.One, Two: message.Two, Few: message.Few, Many: message.Many, Other: message.Other}
	}
	return messages, nil
}
