package contracts

import (
	"errors"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestIssueTaskUndeliveredRefusesMalformedArgs(t *testing.T) {
	cases := []struct {
		name   string
		notice Notice
	}{
		{"zero count", Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Count(0)}}},
		{"negative count", Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Count(-2)}}},
		{"absent count", Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12")}}},
		{"absent issue", Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Count(2)}}},
		{"absent args", Notice{Code: CodeIssueTaskUndelivered}},
		{"count given as text", Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Text("Count", "3")}}},
		{"extra param", Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Count(2), Text("Name", "x")}}},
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

func TestIssueTaskUndeliveredAcceptsAPositiveCount(t *testing.T) {
	renderer := NewRenderer()
	for _, count := range []int{1, 2, 40} {
		notice := Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Count(count)}}
		if _, err := renderer.Render(i18n.English, notice); err != nil {
			t.Fatalf("Count(%d): %v", count, err)
		}
	}
}

func TestIssueTaskUndeliveredRendersTheSingularAndThePlural(t *testing.T) {
	cases := []struct {
		lang  i18n.Language
		count int
		want  string
	}{
		{i18n.English, 1, "task of issue 12 not delivered after 1 attempt, no session will be opened for it again"},
		{i18n.English, 3, "task of issue 12 not delivered after 3 attempts, no session will be opened for it again"},
		{i18n.French, 1, "Tâche de l'issue 12 non livrée après 1 essai, plus aucune session ne sera ouverte pour elle."},
		{i18n.French, 3, "Tâche de l'issue 12 non livrée après 3 essais, plus aucune session ne sera ouverte pour elle."},
	}
	renderer := NewRenderer()
	for _, tc := range cases {
		notice := Notice{Code: CodeIssueTaskUndelivered, Args: []Arg{Text("Issue", "12"), Count(tc.count)}}
		got, err := renderer.Render(tc.lang, notice)
		if err != nil {
			t.Fatalf("Render in %v of %d: %v", tc.lang, tc.count, err)
		}
		if got != tc.want {
			t.Errorf("Render in %v of %d = %q, want %q", tc.lang, tc.count, got, tc.want)
		}
	}
}
