package ui

import (
	"errors"
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func driveVerbs(pending contracts.UIReach) []contracts.UIVerb {
	return []contracts.UIVerb{
		{Path: []string{"drive", "list"}, Owner: "drive", ReadOnly: true},
		{Path: []string{"drive", "sync"}, Owner: "drive"},
		{Path: []string{"drive", "pending"}, Reach: pending, ReadOnly: true},
	}
}

func galleryVerbs(without GalleryOperation) []contracts.UIVerb {
	verbs := driveVerbs(contracts.UIReachAll())
	for _, operation := range slices.Concat(GalleryReads(), GalleryWrites()) {
		if operation != without {
			verbs = append(verbs, contracts.UIVerb{Path: []string{"drive", string(operation)}, Owner: "drive", ReadOnly: slices.Contains(GalleryReads(), operation)})
		}
	}
	return verbs
}

func galleryDeclaring(writes ...GalleryOperation) func(*Declaration) {
	return func(d *Declaration) {
		d.Views[0].Root = Block{Type: BlockGallery, Bind: &Binding{Verb: []string{"drive", "list"}}, Writes: writes}
	}
}

func TestCheckVerbsAsksAGalleryForItsReadsAndDeclaredWrites(t *testing.T) {
	for _, missing := range slices.Concat(GalleryReads(), GalleryWrites()) {
		bundle, err := Load(uiSource(t, galleryDeclaring(GalleryWrites()...)))
		if err != nil {
			t.Fatalf("Load = %v", err)
		}
		if err := bundle.CheckVerbs(galleryVerbs(missing)); !errors.Is(err, ErrVerb) {
			t.Errorf("CheckVerbs without %s = %v, want ErrVerb", missing, err)
		}
		if err := bundle.CheckVerbs(galleryVerbs("")); err != nil {
			t.Errorf("CheckVerbs = %v, want nil", err)
		}
	}
	readOnly, err := Load(uiSource(t, galleryDeclaring()))
	if err != nil {
		t.Fatalf("Load = %v", err)
	}
	if err := readOnly.CheckVerbs(galleryVerbs(GalleryStoreWrite)); err != nil {
		t.Errorf("CheckVerbs of a read only gallery = %v, want nil", err)
	}
	verbs := galleryVerbs(GallerySearchRead)
	verbs = append(verbs, contracts.UIVerb{Path: []string{"drive", string(GallerySearchRead)}, Owner: "drive"})
	if err := readOnly.CheckVerbs(verbs); !errors.Is(err, ErrWrite) {
		t.Errorf("CheckVerbs with a search that writes = %v, want ErrWrite", err)
	}
}

func TestCheckVerbsEnforcesReachAndReadOnly(t *testing.T) {
	cases := map[string]struct {
		change func(*Declaration)
		verbs  []contracts.UIVerb
		want   error
	}{
		"own verbs and a native read opened to all": {
			verbs: driveVerbs(contracts.UIReachAll()),
		},
		"native read not opened": {
			verbs: driveVerbs(contracts.UIReach{}),
			want:  ErrReach,
		},
		"native read opened to another plugin": {
			verbs: driveVerbs(contracts.UIReachPlugins("mail")),
			want:  ErrReach,
		},
		"native read opened to this plugin by name": {
			verbs: driveVerbs(contracts.UIReachPlugins("drive")),
		},
		"native read opened to nobody": {
			verbs: driveVerbs(contracts.UIReachNone()),
			want:  ErrReach,
		},
		"binding reads an undeclared verb": {
			change: func(d *Declaration) { d.Status[0].Bind.Verb = []string{"drive", "purge"} },
			verbs:  driveVerbs(contracts.UIReachAll()),
			want:   ErrVerb,
		},
		"binding reads a write": {
			change: func(d *Declaration) { d.Status[0].Bind.Verb = []string{"drive", "sync"} },
			verbs:  driveVerbs(contracts.UIReachAll()),
			want:   ErrWrite,
		},
		"binding reads a verb of another plugin": {
			verbs: []contracts.UIVerb{
				{Path: []string{"drive", "list"}, Owner: "mail", ReadOnly: true},
				{Path: []string{"drive", "sync"}, Owner: "drive"},
				{Path: []string{"drive", "pending"}, Reach: contracts.UIReachAll(), ReadOnly: true},
			},
			want: ErrReach,
		},
		"action runs a native write not opened": {
			change: func(d *Declaration) { d.Menus[0].Action.Run = []string{"sweep"} },
			verbs:  append(driveVerbs(contracts.UIReachAll()), contracts.UIVerb{Path: []string{"sweep"}}),
			want:   ErrReach,
		},
		"action runs a native write opened to all": {
			change: func(d *Declaration) { d.Menus[0].Action.Run = []string{"sweep"} },
			verbs:  append(driveVerbs(contracts.UIReachAll()), contracts.UIVerb{Path: []string{"sweep"}, Reach: contracts.UIReachAll()}),
		},
		"action runs an undeclared verb": {
			change: func(d *Declaration) { d.Menus[0].Action.Run = []string{"drive", "purge"} },
			verbs:  driveVerbs(contracts.UIReachAll()),
			want:   ErrVerb,
		},
		"action runs a verb of another plugin": {
			verbs: []contracts.UIVerb{
				{Path: []string{"drive", "list"}, Owner: "drive", ReadOnly: true},
				{Path: []string{"drive", "sync"}, Owner: "mail"},
				{Path: []string{"drive", "pending"}, Reach: contracts.UIReachAll(), ReadOnly: true},
			},
			want: ErrReach,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bundle, err := Load(uiSource(t, tc.change))
			if err != nil {
				t.Fatalf("Load = %v", err)
			}
			if err := bundle.CheckVerbs(tc.verbs); !errors.Is(err, tc.want) {
				t.Fatalf("CheckVerbs = %v, want %v", err, tc.want)
			}
		})
	}
}
