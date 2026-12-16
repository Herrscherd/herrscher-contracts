package contracts

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestBuilderProducesCmd(t *testing.T) {
	c, err := New("session", "create").
		Help("start a session").
		Param("name", "session name", true).
		Param("shared", "use main checkout", false).
		Do(func(_ context.Context, in Input) (Result, error) {
			return DataResult("ok " + in.Get("name")), nil
		})
	if err != nil {
		t.Fatal(err)
	}

	if got := c.Path; len(got) != 2 || got[0] != "session" || got[1] != "create" {
		t.Fatalf("path = %v, want [session create]", got)
	}
	if c.Help != "start a session" {
		t.Fatalf("help = %q", c.Help)
	}
	if len(c.Params) != 2 || c.Params[0].Name != "name" || !c.Params[0].Required {
		t.Fatalf("params = %+v", c.Params)
	}
	if c.Params[1].Required {
		t.Fatal("shared must be optional")
	}
	result, err := c.Run(context.Background(), Input{Args: map[string]string{"name": "x"}})
	if err != nil || result.Data() != "ok x" {
		t.Fatalf("run = %v, %v", result.Data(), err)
	}
}

func TestBuilderDeclaresOptionalValueParam(t *testing.T) {
	c, err := New("session", "seed").
		ValueParam("turn_id", "turn identity", false).
		Do(func(context.Context, Input) (Result, error) { return Result{}, nil })
	if err != nil {
		t.Fatal(err)
	}

	if len(c.Params) != 1 {
		t.Fatalf("params = %+v, want one", c.Params)
	}
	got := c.Params[0]
	if got.Name != "turn_id" || got.Required || !got.ValueRequired {
		t.Fatalf("optional value param = %+v", got)
	}
}

func TestInputAccessors(t *testing.T) {
	in := Input{Args: map[string]string{"name": "x", "flag": "true"}, Rest: []string{"a"}}
	if v, ok := in.Lookup("name"); !ok || v != "x" {
		t.Fatalf("Lookup name = %q,%v", v, ok)
	}
	if _, ok := in.Lookup("missing"); ok {
		t.Fatal("missing must report ok=false")
	}
	if in.Get("name") != "x" {
		t.Fatal("Get")
	}
	if !in.Bool("flag") || in.Bool("name") {
		t.Fatal("Bool: flag true, name not a bool")
	}
	if len(in.Rest) != 1 || in.Rest[0] != "a" {
		t.Fatal("Rest")
	}
}

func TestBuilderMarksTheLastDeclaredParam(t *testing.T) {
	run := func(context.Context, Input) (Result, error) { return Result{}, nil }
	cases := []struct {
		name  string
		build func(*Builder) *Builder
		want  Shown
	}{
		{"secret", (*Builder).Secret, ShownSecret},
		{"credential url", (*Builder).CredentialURL, ShownCredentialURL},
		{"command line", (*Builder).CommandLine, ShownCommand},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := tc.build(New("x", "y").Param("name", "h", true).Param("token", "h", true)).Do(run)
			if err != nil {
				t.Fatal(err)
			}
			if len(cmd.Params) != 2 || cmd.Params[0].Shown != ShownPlain || cmd.Params[1].Shown != tc.want {
				t.Errorf("params = %+v, want only the last shown as %v", cmd.Params, tc.want)
			}
		})
	}
}

func TestBuilderRefusesAMarkWithoutADeclaredParam(t *testing.T) {
	run := func(context.Context, Input) (Result, error) { return Result{}, nil }
	for _, b := range []*Builder{
		New("x", "y").Secret(),
		New("x", "y").CredentialURL(),
		New("x", "y").CommandLine(),
		New("x", "y").Secret().Param("token", "h", true),
	} {
		_, err := b.Do(run)
		if !errors.Is(err, ErrParam) {
			t.Errorf("Do() error = %v, want ErrParam", err)
		}
		if err != nil && !strings.Contains(err.Error(), "command x y:") {
			t.Errorf("Do() error = %q, want it to name the command x y", err)
		}
	}
}
