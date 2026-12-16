package i18n_test

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestMessagesCarryEachPluralFormOfTheRequestedLanguage(t *testing.T) {
	source := fstest.MapFS{
		"en.json": {Data: []byte(`[{"id":"session.count","one":"{{.Count}} session","other":"{{.Count}} sessions"}]`)},
		"fr.json": {Data: []byte(`[{"id":"session.count","zero":"aucune session","one":"{{.Count}} session","few":"{{.Count}} sessions","other":"{{.Count}} sessions de test"}]`)},
	}
	got, err := i18n.Messages(i18n.French, source)
	if err != nil {
		t.Fatalf("Messages(French) error = %v", err)
	}
	want := i18n.Plurals{Zero: "aucune session", One: "{{.Count}} session", Few: "{{.Count}} sessions", Other: "{{.Count}} sessions de test"}
	if got["session.count"] != want {
		t.Fatalf("Messages(French)[session.count] = %+v, want %+v", got["session.count"], want)
	}
}

func TestMessagesReadOnlyTheLanguageAsked(t *testing.T) {
	source := fstest.MapFS{
		"en.json": {Data: []byte(`[{"id":"session.archived","other":"Session archived"}]`)},
		"fr.json": {Data: []byte(`[{"id":"session.archived","other":"Session archivée"}]`)},
	}
	got, err := i18n.Messages(i18n.English, source)
	if err != nil {
		t.Fatalf("Messages(English) error = %v", err)
	}
	if text := got["session.archived"].Other; text != "Session archived" {
		t.Fatalf("Messages(English) = %q, want the English text", text)
	}
	if len(got) != 1 {
		t.Fatalf("Messages(English) holds %d messages, want 1", len(got))
	}
}

func TestMessagesOfALanguageWithNoFileAreEmpty(t *testing.T) {
	source := fstest.MapFS{"en.json": {Data: []byte(`[{"id":"session.archived","other":"Session archived"}]`)}}
	got, err := i18n.Messages(i18n.French, source)
	if err != nil {
		t.Fatalf("Messages(French) error = %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("Messages(French) = %v, want an empty non-nil map", got)
	}
}

func TestMessagesRefuseAFileNamedAfterNoLanguage(t *testing.T) {
	source := fstest.MapFS{"xx.json": {Data: []byte(`[{"id":"a","other":"b"}]`)}}
	if _, err := i18n.Messages(i18n.English, source); err == nil {
		t.Fatal("Messages accepted a catalog file named after no supported language")
	}
}

func TestMessagesRefuseAMessageWithoutOtherWithItsSentinel(t *testing.T) {
	source := fstest.MapFS{"fr.json": {Data: []byte(`[{"id":"session.count","one":"{{.Count}} session"}]`)}}
	_, err := i18n.Messages(i18n.French, source)
	if !errors.Is(err, i18n.ErrMessageWithoutOther) {
		t.Fatalf("Messages(French) error = %v, want ErrMessageWithoutOther", err)
	}
}

func TestMessagesRefuseAnEmptyOtherForm(t *testing.T) {
	source := fstest.MapFS{"fr.json": {Data: []byte(`[{"id":"session.count","other":""}]`)}}
	_, err := i18n.Messages(i18n.French, source)
	if !errors.Is(err, i18n.ErrMessageWithoutOther) {
		t.Fatalf("Messages(French) error = %v, want ErrMessageWithoutOther", err)
	}
}
