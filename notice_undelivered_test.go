package contracts

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestNoticesUndeliveredRefusesMalformedArgs(t *testing.T) {
	cases := []struct {
		name   string
		notice Notice
	}{
		{"zero count", Notice{Code: CodeNoticesUndelivered, Args: []Arg{Count(0)}}},
		{"negative count", Notice{Code: CodeNoticesUndelivered, Args: []Arg{Count(-2)}}},
		{"absent count", Notice{Code: CodeNoticesUndelivered}},
		{"count given as text", Notice{Code: CodeNoticesUndelivered, Args: []Arg{Text("Count", "3")}}},
		{"extra param", Notice{Code: CodeNoticesUndelivered, Args: []Arg{Count(2), Text("Name", "x")}}},
	}
	renderer := NewRenderer()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text, err := renderer.Render(i18n.English, tc.notice)
			if !errors.Is(err, ErrNoticeArgs) || text != "" {
				t.Fatalf("Render = %q, %v; want an error matching ErrNoticeArgs", text, err)
			}
		})
	}
}

func TestNoticesUndeliveredAcceptsAPositiveCount(t *testing.T) {
	renderer := NewRenderer()
	for _, count := range []int{1, 2, 40} {
		if _, err := renderer.Render(i18n.English, Notice{Code: CodeNoticesUndelivered, Args: []Arg{Count(count)}}); err != nil {
			t.Fatalf("Count(%d): %v", count, err)
		}
	}
}

func TestNoticesUndeliveredRendersTheSingularAndThePlural(t *testing.T) {
	cases := []struct {
		lang  i18n.Language
		count int
		want  string
	}{
		{i18n.English, 1, "1 notice could not be delivered, the gateway's queue was full"},
		{i18n.English, 3, "3 notices could not be delivered, the gateway's queue was full"},
		{i18n.French, 1, "1 notification n'a pas pu être livrée, la file de la passerelle était pleine."},
		{i18n.French, 3, "3 notifications n'ont pas pu être livrées, la file de la passerelle était pleine."},
	}
	renderer := NewRenderer()
	for _, tc := range cases {
		got, err := renderer.Render(tc.lang, Notice{Code: CodeNoticesUndelivered, Args: []Arg{Count(tc.count)}})
		if err != nil {
			t.Fatalf("Render in %v of %d: %v", tc.lang, tc.count, err)
		}
		if got != tc.want {
			t.Errorf("Render in %v of %d = %q, want %q", tc.lang, tc.count, got, tc.want)
		}
	}
}

func TestNoticesUndeliveredRoundTripKeepsCodeAndCount(t *testing.T) {
	notice := Notice{Code: CodeNoticesUndelivered, Args: []Arg{Count(5)}}
	raw, err := json.Marshal(notice)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if want := `{"code":135,"args":[{"name":"Count","kind":2,"value":5}]}`; string(raw) != want {
		t.Fatalf("marshal = %s, want %s", raw, want)
	}
	var decoded Notice
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal %s: %v", raw, err)
	}
	if decoded.Code != CodeNoticesUndelivered || !equalArgs(decoded.Args, notice.Args) {
		t.Fatalf("decoded = %+v, want %+v", decoded, notice)
	}
}
