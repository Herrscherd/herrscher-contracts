package contracts

import (
	"context"
	"testing"
)

func TestReadsDeclaresACommandReadOnly(t *testing.T) {
	run := func(context.Context, Input) (Result, error) { return Result{}, nil }
	read, err := New("x", "list").Reads().Do(run)
	if err != nil {
		t.Fatal(err)
	}
	if !read.ReadOnly {
		t.Fatal("Reads did not mark the command read only")
	}
	write, err := New("x", "add").Do(run)
	if err != nil {
		t.Fatal(err)
	}
	if write.ReadOnly {
		t.Fatal("a command is read only without saying so")
	}
}
