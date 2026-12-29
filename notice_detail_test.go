package contracts

import "testing"

func TestDetailReturnsTheDetailArgument(t *testing.T) {
	notice := Notice{Code: CodeUnexpected, Args: []Arg{Text("Detail", "boom")}}
	if got := notice.Detail(); got != "boom" {
		t.Fatalf("Detail() = %q, want boom", got)
	}
}

func TestDetailIsEmptyWithoutADetailArgument(t *testing.T) {
	notice := Notice{Code: CodeSessionCreated, Args: []Arg{Text("Name", "alpha")}}
	if got := notice.Detail(); got != "" {
		t.Fatalf("Detail() = %q, want empty", got)
	}
}
