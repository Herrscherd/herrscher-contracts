package i18n

import "testing"

func TestAlternativesListsInEachLanguage(t *testing.T) {
	cases := []struct {
		lang  Language
		items []string
		want  string
	}{
		{English, nil, ""},
		{English, []string{"a"}, "a"},
		{English, []string{"a", "b"}, "a or b"},
		{English, []string{"a", "b", "c"}, "a, b or c"},
		{French, []string{"a", "b"}, "a ou b"},
		{French, []string{"a", "b", "c"}, "a, b ou c"},
	}
	for _, tt := range cases {
		if got := Alternatives(tt.lang, tt.items); got != tt.want {
			t.Errorf("Alternatives(%v, %v) = %q, want %q", tt.lang, tt.items, got, tt.want)
		}
	}
}

func TestEveryLanguageHasAnAlternativeWord(t *testing.T) {
	for _, lang := range Languages() {
		if lang.alternativeWord() == "" {
			t.Errorf("language %v has no alternative word", lang)
		}
	}
}
