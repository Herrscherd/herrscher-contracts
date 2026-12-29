package i18n

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestOperatorLanguageReadsASupportedLanguage(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	if got := OperatorLanguage("fr_FR.UTF-8", log); got != French {
		t.Fatalf("OperatorLanguage(fr_FR.UTF-8) = %v, want French", got)
	}
	if logs.Len() != 0 {
		t.Fatalf("a supported language logged %q", logs.String())
	}
}

func TestOperatorLanguageFallsBackToEnglishWithAWarning(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	if got := OperatorLanguage("xx", log); got != English {
		t.Fatalf("OperatorLanguage(xx) = %v, want English", got)
	}
	if !strings.Contains(logs.String(), EnvVar) || !strings.Contains(logs.String(), "xx") {
		t.Fatalf("the warning %q does not name %s and the ignored value", logs.String(), EnvVar)
	}
}

func TestOperatorLanguageIsEnglishWhenUnset(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	if got := OperatorLanguage("", log); got != English {
		t.Fatalf("OperatorLanguage(\"\") = %v, want English", got)
	}
	if logs.Len() != 0 {
		t.Fatalf("an unset language logged %q", logs.String())
	}
}

func TestEnvVarNamesTheOperatorLanguageVariable(t *testing.T) {
	if EnvVar != "HERRSCHER_LANG" {
		t.Fatalf("EnvVar = %q, want HERRSCHER_LANG", EnvVar)
	}
}
