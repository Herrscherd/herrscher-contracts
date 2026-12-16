package contracts

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestChannelKindUnderShowsEveryKindInEveryLanguage(t *testing.T) {
	renderer := NewRenderer()
	kindSets := [][]string{{"category"}, {"category", "forum"}, {"category", "forum", "thread"}}
	for _, lang := range i18n.Languages() {
		for _, kinds := range kindSets {
			notice := channelKindUnder(kinds)
			text, err := renderer.Render(lang, notice)
			if err != nil {
				t.Fatalf("Render in %v of %v: %v", lang, kinds, err)
			}
			for _, kind := range kinds {
				if !strings.Contains(text, kind) {
					t.Fatalf("Render in %v of %v = %q, misses %q", lang, kinds, text, kind)
				}
			}
		}
	}
}

func TestChannelKindUnderListSurvivesTheWire(t *testing.T) {
	renderer := NewRenderer()
	encoded, err := json.Marshal(channelKindUnder([]string{"category", "forum"}))
	if err != nil {
		t.Fatal(err)
	}
	var decoded Notice
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	want, err := renderer.Render(i18n.French, channelKindUnder([]string{"category", "forum"}))
	if err != nil {
		t.Fatal(err)
	}
	got, err := renderer.Render(i18n.French, decoded)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("decoded notice renders %q, want %q", got, want)
	}
}

func TestChannelKindUnderRefusesAnEmptyList(t *testing.T) {
	_, err := NewRenderer().Render(i18n.English, channelKindUnder(nil))
	if !errors.Is(err, ErrNoticeArgs) {
		t.Fatalf("error = %v, want ErrNoticeArgs", err)
	}
}

func TestChannelKindUnderRefusesAListWhereTextIsDeclared(t *testing.T) {
	notice := Notice{Code: CodeChannelKindUnder, Args: []Arg{Ref("Channel", "123"), List("Kind", []string{"voice"}), List("Kinds", []string{"category"})}}
	_, err := NewRenderer().Render(i18n.English, notice)
	if !errors.Is(err, ErrNoticeArgs) {
		t.Fatalf("error = %v, want ErrNoticeArgs", err)
	}
}

func TestAlternativesListsInEachLanguage(t *testing.T) {
	cases := []struct {
		lang  i18n.Language
		items []string
		want  string
	}{
		{i18n.English, nil, ""},
		{i18n.English, []string{"a"}, "a"},
		{i18n.English, []string{"a", "b"}, "a or b"},
		{i18n.English, []string{"a", "b", "c"}, "a, b or c"},
		{i18n.French, []string{"a", "b"}, "a ou b"},
		{i18n.French, []string{"a", "b", "c"}, "a, b ou c"},
	}
	for _, tt := range cases {
		if got := i18n.Alternatives(tt.lang, tt.items); got != tt.want {
			t.Errorf("Alternatives(%v, %v) = %q, want %q", tt.lang, tt.items, got, tt.want)
		}
	}
}

func channelKindUnder(kinds []string) Notice {
	return Notice{Code: CodeChannelKindUnder, Args: []Arg{Ref("Channel", "123"), Text("Kind", "voice"), List("Kinds", kinds)}}
}
