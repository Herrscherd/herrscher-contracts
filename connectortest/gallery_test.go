package connectortest

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/connector"
	"github.com/Herrscherd/herrscher-contracts/ui"
)

func gallerySpecs() []connector.OperationSpec {
	target := connector.OperationParam{Name: "bank", Role: connector.ParamTarget, Required: true}
	lot := connector.OperationParam{Name: "lot", Role: connector.ParamScopedPath, Required: true}
	value := func(required bool, names ...string) []connector.OperationParam {
		var params []connector.OperationParam
		for _, name := range names {
			params = append(params, connector.OperationParam{Name: name, Role: connector.ParamValue, Required: required})
		}
		return params
	}
	read, write := contracts.EffectRead, contracts.EffectWrite
	return []connector.OperationSpec{
		{Name: "overview", Effect: read, Params: []connector.OperationParam{target}},
		{Name: "search", Effect: read, Params: append(value(false, "order", "limit", "project", "collection", "status", "rating", "generator", "source", "tag", "find", "after"), target)},
		{Name: "show", Effect: read, Params: append(value(true, "entry"), target)},
		{Name: "content", Effect: read, Params: append(value(true, "hash"), target)},
		{Name: "annotate", Effect: write, Params: slices.Concat(value(true, "entry"), value(false, "status", "rating", "tag", "untag", "note"), []connector.OperationParam{target, lot})},
		{Name: "store", Effect: write, Params: append(value(false, "name"), target, lot, connector.OperationParam{Name: "file", Role: connector.ParamLocalSource, Required: true})},
		{Name: "triage", Effect: write, Proposable: true, Params: slices.Concat(value(true, "changes"), value(false, "summary", "steps"), []connector.OperationParam{target, lot, {Name: "author", Role: connector.ParamValue, OperatorOnly: true}})},
	}
}

func galleryConnector(specs []connector.OperationSpec) *connector.Connector {
	operations := make([]connector.Operation[*store], 0, len(specs))
	for _, spec := range specs {
		operations = append(operations, connector.NewOperation(spec, func(context.Context, *store, connector.OperationCall) (connector.OperationOutput, error) {
			return connector.OperationOutput{}, nil
		}))
	}
	return connector.New("box", []connector.Kind{vaultKind(false)},
		func(context.Context, connector.Config, connector.Secrets) (*store, error) {
			return &store{}, nil
		}, operations...)
}

func TestCheckGalleryPassesAFamilyThatAnswersEveryCall(t *testing.T) {
	CheckGallery(t, galleryConnector(gallerySpecs()), ui.GalleryWrites()...)
	CheckGallery(t, galleryConnector(gallerySpecs()[:len(ui.GalleryReads())]))
}

func TestCheckGalleryNamesWhatTheClientCannotCall(t *testing.T) {
	cases := map[string]struct {
		breaks func([]connector.OperationSpec) []connector.OperationSpec
		want   string
	}{
		"a read is missing":           {func(specs []connector.OperationSpec) []connector.OperationSpec { return specs[1:] }, "overview: the family does not declare"},
		"a declared write is missing": {func(specs []connector.OperationSpec) []connector.OperationSpec { return specs[:6] }, "triage: the family does not declare"},
		"a read writes": {func(specs []connector.OperationSpec) []connector.OperationSpec {
			specs[1].Effect = contracts.EffectWrite
			return specs
		}, "search: effect"},
		"a triage nobody proposes": {func(specs []connector.OperationSpec) []connector.OperationSpec {
			specs[6].Proposable = false
			return specs
		}, "triage: effect"},
		"a filter is missing": {func(specs []connector.OperationSpec) []connector.OperationSpec {
			specs[1].Params = specs[1].Params[1:]
			return specs
		}, "search: no param order"},
		"an author open to a session": {func(specs []connector.OperationSpec) []connector.OperationSpec {
			specs[6].Params[len(specs[6].Params)-1].OperatorOnly = false
			return specs
		}, "triage --author: role"},
		"a lot that is no scoped path": {func(specs []connector.OperationSpec) []connector.OperationSpec {
			specs[4].Params[len(specs[4].Params)-1].Role = connector.ParamValue
			return specs
		}, "annotate --lot: role"},
		"a param the client may leave out": {func(specs []connector.OperationSpec) []connector.OperationSpec {
			specs[1].Params[2].Required = true
			return specs
		}, "search --project: required"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var report recorder
			checkGallery(&report, galleryConnector(tc.breaks(gallerySpecs())), ui.GalleryWrites())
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
			checkGallery(&report, galleryConnector(specs), ui.GalleryWrites())
			if want := spec.Name + ": no param " + given.Name; !slices.Equal(report.failures, []string{want}) {
				t.Errorf("failures = %q, want %q", report.failures, want)
			}
		}
	}
	if forgotten != 34 {
		t.Fatalf("%d params forgotten, want the 34 of the contract", forgotten)
	}
}

func galleryEntry(change func(*ui.GalleryEntry)) ui.GalleryEntry {
	entry := ui.GalleryEntry{
		ID: 1, Project: "game", Collection: "heroes", Name: "knight", CreatedAt: time.Unix(1, 0),
		Image:      ui.GalleryImage{Hash: "ab", Format: "png", Width: 16, Height: 16, Bytes: 80},
		Annotation: ui.GalleryAnnotation{Status: ui.GalleryKeep, Rating: 5},
	}
	if change != nil {
		change(&entry)
	}
	return entry
}

func TestCheckGalleryAnswerTellsWhatTheClientCannotDraw(t *testing.T) {
	page := func(change func(*ui.GalleryEntry)) ui.GalleryPage {
		return ui.GalleryPage{Entries: []ui.GalleryEntry{galleryEntry(change)}}
	}
	line := ui.GalleryJournalLine{At: time.Unix(1, 0), Actor: "agent:one", Field: "status"}
	unknownField, undated, empty := line, line, ""
	unknownField.Field = "colour"
	undated.At = time.Time{}
	detail := func(lines ...ui.GalleryJournalLine) ui.GalleryDetail {
		return ui.GalleryDetail{Entry: galleryEntry(nil), Journal: lines, Near: []ui.GalleryEntry{}}
	}
	changed := func(field string) ui.GalleryJournalLine {
		return ui.GalleryJournalLine{At: line.At, Actor: line.Actor, Field: field}
	}
	folders := func(project, collection string) ui.GalleryOverview {
		return ui.GalleryOverview{Generators: []ui.GalleryGenerator{}, Projects: []ui.GalleryProject{
			{Name: project, Collections: []ui.GalleryCollection{{Name: collection}}},
		}}
	}
	overview, search, show, content := ui.GalleryOverviewRead, ui.GallerySearchRead, ui.GalleryShowRead, ui.GalleryContentRead
	cases := map[string]struct {
		operation ui.GalleryOperation
		data      any
		drawn     bool
	}{
		"overview":               {overview, ui.GalleryOverview{Total: 2, Counts: ui.GalleryCounts{Unreviewed: 1, Keep: 1}, Projects: []ui.GalleryProject{}, Generators: []ui.GalleryGenerator{}}, true},
		"overview no projects":   {overview, ui.GalleryOverview{Generators: []ui.GalleryGenerator{}}, false},
		"overview no generators": {overview, ui.GalleryOverview{Projects: []ui.GalleryProject{}}, false},
		"overview wrong total":   {overview, ui.GalleryOverview{Total: 2, Projects: []ui.GalleryProject{}, Generators: []ui.GalleryGenerator{}}, false},
		"page":                   {search, page(nil), true},
		"page of nothing":        {search, ui.GalleryPage{Entries: []ui.GalleryEntry{}}, true},
		"page no entries":        {search, ui.GalleryPage{}, false},
		"page empty next":        {search, ui.GalleryPage{Entries: []ui.GalleryEntry{}, Next: &empty}, false},
		"entry no id":            {search, page(func(e *ui.GalleryEntry) { e.ID = 0 }), false},
		"entry no lot":           {search, page(func(e *ui.GalleryEntry) { e.Collection = "" }), false},
		"entry no project":       {search, page(func(e *ui.GalleryEntry) { e.Project = "" }), false},
		"entry no hash":          {search, page(func(e *ui.GalleryEntry) { e.Image.Hash = "" }), false},
		"entry no size":          {search, page(func(e *ui.GalleryEntry) { e.Image.Width = 0 }), false},
		"entry no height":        {search, page(func(e *ui.GalleryEntry) { e.Image.Height = 0 }), false},
		"entry no date":          {search, page(func(e *ui.GalleryEntry) { e.CreatedAt = time.Time{} }), false},
		"entry unknown verdict":  {search, page(func(e *ui.GalleryEntry) { e.Annotation.Status = "good" }), false},
		"entry rated six":        {search, page(func(e *ui.GalleryEntry) { e.Annotation.Rating = 6 }), false},
		"entry rated below zero": {search, page(func(e *ui.GalleryEntry) { e.Annotation.Rating = -1 }), false},
		"entry highest id":       {search, page(func(e *ui.GalleryEntry) { e.ID = 9007199254740991 }), true},
		"entry id too high":      {search, page(func(e *ui.GalleryEntry) { e.ID = 9007199254740992 }), false},
		"entry project slash":    {search, page(func(e *ui.GalleryEntry) { e.Project = "a/b" }), false},
		"entry collection slash": {search, page(func(e *ui.GalleryEntry) { e.Collection = "a/b" }), false},
		"overview folders":       {overview, folders("game", "heroes"), true},
		"overview project slash": {overview, folders("a/b", "heroes"), false},
		"overview lot slash":     {overview, folders("game", "a/b"), false},
		"detail":                 {show, detail(line), true},
		"detail every field":     {show, detail(changed("added"), changed("status"), changed("rating"), changed("note"), changed("tag")), true},
		"detail of no entry":     {show, ui.GalleryDetail{Journal: []ui.GalleryJournalLine{line}, Near: []ui.GalleryEntry{}}, false},
		"annotated":              {ui.GalleryAnnotateWrite, detail(line), true},
		"annotated nothing":      {ui.GalleryAnnotateWrite, map[string]int{"changed": 1}, false},
		"detail unknown field":   {show, detail(unknownField), false},
		"detail undated line":    {show, detail(undated), false},
		"detail no journal":      {show, ui.GalleryDetail{Entry: galleryEntry(nil), Near: []ui.GalleryEntry{}}, false},
		"detail no near":         {show, ui.GalleryDetail{Entry: galleryEntry(nil), Journal: []ui.GalleryJournalLine{line}}, false},
		"detail near no name": {show, ui.GalleryDetail{Entry: galleryEntry(nil), Journal: []ui.GalleryJournalLine{line}, Near: []ui.GalleryEntry{
			galleryEntry(func(e *ui.GalleryEntry) { e.Name = "" }),
		}}, false},
		"content":               {content, ui.GalleryContent{Format: "png", Data: []byte{1}}, true},
		"content jpeg":          {content, ui.GalleryContent{Format: "jpeg", Data: []byte{1}}, true},
		"content webp":          {content, ui.GalleryContent{Format: "webp", Data: []byte{1}}, true},
		"content gif":           {content, ui.GalleryContent{Format: "gif", Data: []byte{1}}, true},
		"content format":        {content, ui.GalleryContent{Format: "svg", Data: []byte{1}}, false},
		"content empty":         {content, ui.GalleryContent{Format: "png"}, false},
		"content not base64":    {content, map[string]string{"format": "png", "data": "?"}, false},
		"store":                 {ui.GalleryStoreWrite, page(nil), false},
		"triage":                {ui.GalleryTriageWrite, detail(line), false},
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
