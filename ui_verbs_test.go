package contracts

import (
	"errors"
	"slices"
	"testing"
)

func driveVerbs(pending UIReach) []UIVerb {
	return []UIVerb{
		{Path: []string{"drive", "list"}, Owner: "drive", ReadOnly: true},
		{Path: []string{"drive", "sync"}, Owner: "drive"},
		{Path: []string{"drive", "pending"}, Reach: pending, ReadOnly: true},
	}
}

func galleryVerbs(without GalleryOperation) []UIVerb {
	verbs := driveVerbs(UIReachAll())
	for _, operation := range slices.Concat(GalleryReads(), GalleryWrites()) {
		if operation != without {
			verbs = append(verbs, UIVerb{Path: []string{"drive", string(operation)}, Owner: "drive", ReadOnly: slices.Contains(GalleryReads(), operation)})
		}
	}
	return verbs
}

func galleryDeclaring(writes ...GalleryOperation) func(*UIDeclaration) {
	return func(d *UIDeclaration) {
		d.Views[0].Root = UIBlock{Type: BlockGallery, Bind: &UIBinding{Verb: []string{"drive", "list"}}, Writes: writes}
	}
}

func TestCheckVerbsAsksAGalleryForItsReadsAndDeclaredWrites(t *testing.T) {
	for _, missing := range slices.Concat(GalleryReads(), GalleryWrites()) {
		bundle, err := LoadUISource(uiSource(t, galleryDeclaring(GalleryWrites()...)))
		if err != nil {
			t.Fatalf("LoadUISource = %v", err)
		}
		if err := bundle.CheckVerbs(galleryVerbs(missing)); !errors.Is(err, ErrUIVerb) {
			t.Errorf("CheckVerbs without %s = %v, want ErrUIVerb", missing, err)
		}
		if err := bundle.CheckVerbs(galleryVerbs("")); err != nil {
			t.Errorf("CheckVerbs = %v, want nil", err)
		}
	}
	readOnly, err := LoadUISource(uiSource(t, galleryDeclaring()))
	if err != nil {
		t.Fatalf("LoadUISource = %v", err)
	}
	if err := readOnly.CheckVerbs(galleryVerbs(GalleryStoreWrite)); err != nil {
		t.Errorf("CheckVerbs of a read only gallery = %v, want nil", err)
	}
	verbs := galleryVerbs(GallerySearchRead)
	verbs = append(verbs, UIVerb{Path: []string{"drive", string(GallerySearchRead)}, Owner: "drive"})
	if err := readOnly.CheckVerbs(verbs); !errors.Is(err, ErrUIWrite) {
		t.Errorf("CheckVerbs with a search that writes = %v, want ErrUIWrite", err)
	}
}

func TestCheckVerbsEnforcesReachAndReadOnly(t *testing.T) {
	cases := map[string]struct {
		change func(*UIDeclaration)
		verbs  []UIVerb
		want   error
	}{
		"own verbs and a native read opened to all": {
			verbs: driveVerbs(UIReachAll()),
		},
		"native read not opened": {
			verbs: driveVerbs(UIReach{}),
			want:  ErrUIReach,
		},
		"native read opened to another plugin": {
			verbs: driveVerbs(UIReachPlugins("mail")),
			want:  ErrUIReach,
		},
		"native read opened to this plugin by name": {
			verbs: driveVerbs(UIReachPlugins("drive")),
		},
		"native read opened to nobody": {
			verbs: driveVerbs(UIReachNone()),
			want:  ErrUIReach,
		},
		"binding reads an undeclared verb": {
			change: func(d *UIDeclaration) { d.Status[0].Bind.Verb = []string{"drive", "purge"} },
			verbs:  driveVerbs(UIReachAll()),
			want:   ErrUIVerb,
		},
		"binding reads a write": {
			change: func(d *UIDeclaration) { d.Status[0].Bind.Verb = []string{"drive", "sync"} },
			verbs:  driveVerbs(UIReachAll()),
			want:   ErrUIWrite,
		},
		"binding reads a verb of another plugin": {
			verbs: []UIVerb{
				{Path: []string{"drive", "list"}, Owner: "mail", ReadOnly: true},
				{Path: []string{"drive", "sync"}, Owner: "drive"},
				{Path: []string{"drive", "pending"}, Reach: UIReachAll(), ReadOnly: true},
			},
			want: ErrUIReach,
		},
		"action runs a native write not opened": {
			change: func(d *UIDeclaration) { d.Menus[0].Action.Run = []string{"sweep"} },
			verbs:  append(driveVerbs(UIReachAll()), UIVerb{Path: []string{"sweep"}}),
			want:   ErrUIReach,
		},
		"action runs a native write opened to all": {
			change: func(d *UIDeclaration) { d.Menus[0].Action.Run = []string{"sweep"} },
			verbs:  append(driveVerbs(UIReachAll()), UIVerb{Path: []string{"sweep"}, Reach: UIReachAll()}),
		},
		"action runs an undeclared verb": {
			change: func(d *UIDeclaration) { d.Menus[0].Action.Run = []string{"drive", "purge"} },
			verbs:  driveVerbs(UIReachAll()),
			want:   ErrUIVerb,
		},
		"action runs a verb of another plugin": {
			verbs: []UIVerb{
				{Path: []string{"drive", "list"}, Owner: "drive", ReadOnly: true},
				{Path: []string{"drive", "sync"}, Owner: "mail"},
				{Path: []string{"drive", "pending"}, Reach: UIReachAll(), ReadOnly: true},
			},
			want: ErrUIReach,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bundle, err := LoadUISource(uiSource(t, tc.change))
			if err != nil {
				t.Fatalf("LoadUISource = %v", err)
			}
			if err := bundle.CheckVerbs(tc.verbs); !errors.Is(err, tc.want) {
				t.Fatalf("CheckVerbs = %v, want %v", err, tc.want)
			}
		})
	}
}
