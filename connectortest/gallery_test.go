package connectortest

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func gallerySpecs() []contracts.OperationSpec {
	target := contracts.OperationParam{Name: "bank", Role: contracts.ParamTarget, Required: true}
	lot := contracts.OperationParam{Name: "lot", Role: contracts.ParamScopedPath, Required: true}
	value := func(required bool, names ...string) []contracts.OperationParam {
		var params []contracts.OperationParam
		for _, name := range names {
			params = append(params, contracts.OperationParam{Name: name, Role: contracts.ParamValue, Required: required})
		}
		return params
	}
	read, write := contracts.EffectRead, contracts.EffectWrite
	return []contracts.OperationSpec{
		{Name: "overview", Effect: read, Params: []contracts.OperationParam{target}},
		{Name: "search", Effect: read, Params: append(value(false, "order", "limit", "project", "collection", "status", "rating", "generator", "source", "tag", "find", "after"), target)},
		{Name: "show", Effect: read, Params: append(value(true, "entry"), target)},
		{Name: "content", Effect: read, Params: append(value(true, "hash"), target)},
		{Name: "annotate", Effect: write, Params: slices.Concat(value(true, "entry"), value(false, "status", "rating", "tag", "untag", "note"), []contracts.OperationParam{target, lot})},
		{Name: "store", Effect: write, Params: append(value(false, "name"), target, lot, contracts.OperationParam{Name: "file", Role: contracts.ParamLocalSource, Required: true})},
		{Name: "triage", Effect: write, Proposable: true, Params: slices.Concat(value(true, "changes"), value(false, "summary", "steps"), []contracts.OperationParam{target, lot, {Name: "author", Role: contracts.ParamValue, OperatorOnly: true}})},
	}
}

func galleryConnector(specs []contracts.OperationSpec) *contracts.Connector {
	operations := make([]contracts.Operation[*store], 0, len(specs))
	for _, spec := range specs {
		operations = append(operations, contracts.NewOperation(spec, func(context.Context, *store, contracts.OperationCall) (contracts.OperationOutput, error) {
			return contracts.OperationOutput{}, nil
		}))
	}
	return contracts.NewConnector("box", []contracts.ConnectorKind{vaultKind(false)},
		func(context.Context, contracts.ConnectorConfig, contracts.ConnectorSecrets) (*store, error) {
			return &store{}, nil
		}, operations...)
}

func TestCheckGalleryPassesAFamilyThatAnswersEveryCall(t *testing.T) {
	CheckGallery(t, galleryConnector(gallerySpecs()), contracts.GalleryWrites()...)
	CheckGallery(t, galleryConnector(gallerySpecs()[:len(contracts.GalleryReads())]))
}

func TestCheckGalleryNamesWhatTheClientCannotCall(t *testing.T) {
	cases := map[string]struct {
		breaks func([]contracts.OperationSpec) []contracts.OperationSpec
		want   string
	}{
		"a read is missing":           {func(specs []contracts.OperationSpec) []contracts.OperationSpec { return specs[1:] }, "overview: the family does not declare"},
		"a declared write is missing": {func(specs []contracts.OperationSpec) []contracts.OperationSpec { return specs[:6] }, "triage: the family does not declare"},
		"a read writes": {func(specs []contracts.OperationSpec) []contracts.OperationSpec {
			specs[1].Effect = contracts.EffectWrite
			return specs
		}, "search: effect"},
		"a triage nobody proposes": {func(specs []contracts.OperationSpec) []contracts.OperationSpec {
			specs[6].Proposable = false
			return specs
		}, "triage: effect"},
		"a filter is missing": {func(specs []contracts.OperationSpec) []contracts.OperationSpec {
			specs[1].Params = specs[1].Params[1:]
			return specs
		}, "search: no param order"},
		"an author open to a session": {func(specs []contracts.OperationSpec) []contracts.OperationSpec {
			specs[6].Params[len(specs[6].Params)-1].OperatorOnly = false
			return specs
		}, "triage --author: role"},
		"a lot that is no scoped path": {func(specs []contracts.OperationSpec) []contracts.OperationSpec {
			specs[4].Params[len(specs[4].Params)-1].Role = contracts.ParamValue
			return specs
		}, "annotate --lot: role"},
		"a param the client may leave out": {func(specs []contracts.OperationSpec) []contracts.OperationSpec {
			specs[1].Params[2].Required = true
			return specs
		}, "search --project: required"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var report recorder
			checkGallery(&report, galleryConnector(tc.breaks(gallerySpecs())), contracts.GalleryWrites())
			if len(report.failures) != 1 || !strings.HasPrefix(report.failures[0], tc.want) {
				t.Fatalf("failures = %q, want one starting with %q", report.failures, tc.want)
			}
		})
	}
}

func TestCheckGalleryNamesEveryParamTheFamilyForgets(t *testing.T) {
	forgotten := 0
	for operation, spec := range gallerySpecs() {
		for param, given := range spec.Params {
			if given.Name == "note" {
				continue
			}
			forgotten++
			specs := gallerySpecs()
			specs[operation].Params = slices.Delete(specs[operation].Params, param, param+1)
			var report recorder
			checkGallery(&report, galleryConnector(specs), contracts.GalleryWrites())
			if want := spec.Name + ": no param " + given.Name; !slices.Equal(report.failures, []string{want}) {
				t.Errorf("failures = %q, want %q", report.failures, want)
			}
		}
	}
	if forgotten != 34 {
		t.Fatalf("%d params forgotten, want the 34 of the contract", forgotten)
	}
}

func galleryEntry(change func(*contracts.GalleryEntry)) contracts.GalleryEntry {
	entry := contracts.GalleryEntry{
		ID: 1, Project: "game", Collection: "heroes", Name: "knight", CreatedAt: time.Unix(1, 0),
		Image:      contracts.GalleryImage{Hash: "ab", Format: "png", Width: 16, Height: 16, Bytes: 80},
		Annotation: contracts.GalleryAnnotation{Status: contracts.GalleryKeep, Rating: 5},
	}
	if change != nil {
		change(&entry)
	}
	return entry
}

func TestCheckGalleryAnswerTellsWhatTheClientCannotDraw(t *testing.T) {
	page := func(change func(*contracts.GalleryEntry)) contracts.GalleryPage {
		return contracts.GalleryPage{Entries: []contracts.GalleryEntry{galleryEntry(change)}}
	}
	line := contracts.GalleryJournalLine{At: time.Unix(1, 0), Actor: "agent:one", Field: "status"}
	unknownField, undated, empty := line, line, ""
	unknownField.Field = "colour"
	undated.At = time.Time{}
	detail := func(lines ...contracts.GalleryJournalLine) contracts.GalleryDetail {
		return contracts.GalleryDetail{Entry: galleryEntry(nil), Journal: lines, Near: []contracts.GalleryEntry{}}
	}
	changed := func(field string) contracts.GalleryJournalLine {
		return contracts.GalleryJournalLine{At: line.At, Actor: line.Actor, Field: field}
	}
	folders := func(project, collection string) contracts.GalleryOverview {
		return contracts.GalleryOverview{Generators: []contracts.GalleryGenerator{}, Projects: []contracts.GalleryProject{
			{Name: project, Collections: []contracts.GalleryCollection{{Name: collection}}},
		}}
	}
	overview, search, show, content := contracts.GalleryOverviewRead, contracts.GallerySearchRead, contracts.GalleryShowRead, contracts.GalleryContentRead
	cases := map[string]struct {
		operation contracts.GalleryOperation
		data      any
		drawn     bool
	}{
		"overview":               {overview, contracts.GalleryOverview{Total: 2, Counts: contracts.GalleryCounts{Unreviewed: 1, Keep: 1}, Projects: []contracts.GalleryProject{}, Generators: []contracts.GalleryGenerator{}}, true},
		"overview no projects":   {overview, contracts.GalleryOverview{Generators: []contracts.GalleryGenerator{}}, false},
		"overview no generators": {overview, contracts.GalleryOverview{Projects: []contracts.GalleryProject{}}, false},
		"overview wrong total":   {overview, contracts.GalleryOverview{Total: 2, Projects: []contracts.GalleryProject{}, Generators: []contracts.GalleryGenerator{}}, false},
		"page":                   {search, page(nil), true},
		"page of nothing":        {search, contracts.GalleryPage{Entries: []contracts.GalleryEntry{}}, true},
		"page no entries":        {search, contracts.GalleryPage{}, false},
		"page empty next":        {search, contracts.GalleryPage{Entries: []contracts.GalleryEntry{}, Next: &empty}, false},
		"entry no id":            {search, page(func(e *contracts.GalleryEntry) { e.ID = 0 }), false},
		"entry no lot":           {search, page(func(e *contracts.GalleryEntry) { e.Collection = "" }), false},
		"entry no project":       {search, page(func(e *contracts.GalleryEntry) { e.Project = "" }), false},
		"entry no hash":          {search, page(func(e *contracts.GalleryEntry) { e.Image.Hash = "" }), false},
		"entry no size":          {search, page(func(e *contracts.GalleryEntry) { e.Image.Width = 0 }), false},
		"entry no height":        {search, page(func(e *contracts.GalleryEntry) { e.Image.Height = 0 }), false},
		"entry no date":          {search, page(func(e *contracts.GalleryEntry) { e.CreatedAt = time.Time{} }), false},
		"entry unknown verdict":  {search, page(func(e *contracts.GalleryEntry) { e.Annotation.Status = "good" }), false},
		"entry rated six":        {search, page(func(e *contracts.GalleryEntry) { e.Annotation.Rating = 6 }), false},
		"entry rated below zero": {search, page(func(e *contracts.GalleryEntry) { e.Annotation.Rating = -1 }), false},
		"entry highest id":       {search, page(func(e *contracts.GalleryEntry) { e.ID = 9007199254740991 }), true},
		"entry id too high":      {search, page(func(e *contracts.GalleryEntry) { e.ID = 9007199254740992 }), false},
		"entry project slash":    {search, page(func(e *contracts.GalleryEntry) { e.Project = "a/b" }), false},
		"entry collection slash": {search, page(func(e *contracts.GalleryEntry) { e.Collection = "a/b" }), false},
		"overview folders":       {overview, folders("game", "heroes"), true},
		"overview project slash": {overview, folders("a/b", "heroes"), false},
		"overview lot slash":     {overview, folders("game", "a/b"), false},
		"detail":                 {show, detail(line), true},
		"detail every field":     {show, detail(changed("added"), changed("status"), changed("rating"), changed("note"), changed("tag")), true},
		"detail of no entry":     {show, contracts.GalleryDetail{Journal: []contracts.GalleryJournalLine{line}, Near: []contracts.GalleryEntry{}}, false},
		"annotated":              {contracts.GalleryAnnotateWrite, detail(line), true},
		"annotated nothing":      {contracts.GalleryAnnotateWrite, map[string]int{"changed": 1}, false},
		"detail unknown field":   {show, detail(unknownField), false},
		"detail undated line":    {show, detail(undated), false},
		"detail no journal":      {show, contracts.GalleryDetail{Entry: galleryEntry(nil), Near: []contracts.GalleryEntry{}}, false},
		"detail no near":         {show, contracts.GalleryDetail{Entry: galleryEntry(nil), Journal: []contracts.GalleryJournalLine{line}}, false},
		"detail near no name": {show, contracts.GalleryDetail{Entry: galleryEntry(nil), Journal: []contracts.GalleryJournalLine{line}, Near: []contracts.GalleryEntry{
			galleryEntry(func(e *contracts.GalleryEntry) { e.Name = "" }),
		}}, false},
		"content":               {content, contracts.GalleryContent{Format: "png", Data: []byte{1}}, true},
		"content jpeg":          {content, contracts.GalleryContent{Format: "jpeg", Data: []byte{1}}, true},
		"content webp":          {content, contracts.GalleryContent{Format: "webp", Data: []byte{1}}, true},
		"content gif":           {content, contracts.GalleryContent{Format: "gif", Data: []byte{1}}, true},
		"content format":        {content, contracts.GalleryContent{Format: "svg", Data: []byte{1}}, false},
		"content empty":         {content, contracts.GalleryContent{Format: "png"}, false},
		"content not base64":    {content, map[string]string{"format": "png", "data": "?"}, false},
		"store":                 {contracts.GalleryStoreWrite, page(nil), false},
		"triage":                {contracts.GalleryTriageWrite, detail(line), false},
		"value of another type": {search, map[string]any{"entries": []any{}, "total": "two"}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var report recorder
			checkGalleryAnswer(&report, tc.operation, tc.data)
			if drawn := len(report.failures) == 0; drawn != tc.drawn {
				t.Fatalf("failures = %q, want drawn = %v", report.failures, tc.drawn)
			}
		})
	}
}
