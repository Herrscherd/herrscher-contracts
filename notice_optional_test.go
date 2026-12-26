package contracts

import (
	"errors"
	"slices"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestOptionalArgsMayBeOmittedOrGiven(t *testing.T) {
	cases := []struct {
		name   string
		notice Notice
	}{
		{"merged without title", Notice{Code: CodeSessionPRMerged, Args: []Arg{Text("Name", "s"), Text("Number", "4")}}},
		{"merged with title", Notice{Code: CodeSessionPRMerged, Args: []Arg{Text("Name", "s"), Text("Number", "4"), Text("Title", "fix")}}},
		{"checks red without facts", Notice{Code: CodeSessionChecksRed, Args: []Arg{Text("Name", "s"), Text("Number", "4")}}},
		{"checks red with facts", Notice{Code: CodeSessionChecksRed, Args: []Arg{Text("Name", "s"), Text("Number", "4"), Text("Check", "t"), Text("Failed", "1"), Text("Total", "9")}}},
		{"ceiling without host", Notice{Code: CodeMemoryCeiling, Args: []Arg{Text("Name", "s")}}},
		{"ceiling with command and host", Notice{Code: CodeMemoryCeiling, Args: []Arg{Text("Name", "s"), Text("Command", "go"), Text("Host", "h")}}},
		{"ceiling limit with command and host", Notice{Code: CodeMemoryCeilingLimit, Args: []Arg{Text("Name", "s"), Text("Limit", "10"), Text("Command", "go"), Text("Host", "h")}}},
	}
	renderer := NewRenderer()
	for _, tc := range cases {
		if _, err := renderer.Render(i18n.English, tc.notice); err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

func TestRequiredArgStaysRequired(t *testing.T) {
	cases := []struct {
		name   string
		notice Notice
	}{
		{"checks red without number", Notice{Code: CodeSessionChecksRed, Args: []Arg{Text("Name", "s"), Text("Check", "t")}}},
		{"merged without number", Notice{Code: CodeSessionPRMerged, Args: []Arg{Text("Name", "s"), Text("Title", "fix")}}},
		{"limit without limit", Notice{Code: CodeMemoryCeilingLimit, Args: []Arg{Text("Name", "s"), Text("Host", "h")}}},
	}
	renderer := NewRenderer()
	for _, tc := range cases {
		if _, err := renderer.Render(i18n.English, tc.notice); !errors.Is(err, ErrNoticeArgs) {
			t.Errorf("%s: got %v, want ErrNoticeArgs", tc.name, err)
		}
	}
}

func TestOptionalArgKindAndNameAreChecked(t *testing.T) {
	renderer := NewRenderer()
	wrongKind := Notice{Code: CodeSessionPRMerged, Args: []Arg{Text("Name", "s"), Text("Number", "4"), Ref("Title", "x")}}
	if _, err := renderer.Render(i18n.English, wrongKind); !errors.Is(err, ErrNoticeArgs) {
		t.Errorf("optional title as ref: got %v, want ErrNoticeArgs", err)
	}
	undeclared := Notice{Code: CodeSessionPRMerged, Args: []Arg{Text("Name", "s"), Text("Number", "4"), Text("Branch", "b")}}
	if _, err := renderer.Render(i18n.English, undeclared); !errors.Is(err, ErrNoticeArgs) {
		t.Errorf("undeclared argument: got %v, want ErrNoticeArgs", err)
	}
}

func TestOptionalParamsAreListedApart(t *testing.T) {
	if got, want := CodeSessionChecksRed.OptionalParams(), []string{"Check", "Failed", "Total"}; !slices.Equal(got, want) {
		t.Errorf("checks red optional params = %v, want %v", got, want)
	}
	if got := CodeSessionPRClosed.OptionalParams(); len(got) != 0 {
		t.Errorf("merged-closed optional params = %v, want none", got)
	}
	if got, want := CodeSessionChecksRed.Params(), []string{"Name", "Number"}; !slices.Equal(got, want) {
		t.Errorf("checks red required params = %v, want %v", got, want)
	}
}
