package connectortest

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/connector"
	"github.com/Herrscherd/herrscher-contracts/ui"
)

const maxGalleryRating = 5

var errGalleryAnswer = errors.New("the gallery cannot draw the answer")

type galleryCall struct {
	effect     contracts.Effect
	proposable bool
	given      []connector.OperationParam
	mayGive    []connector.OperationParam
}

func galleryValues(names ...string) []connector.OperationParam {
	params := make([]connector.OperationParam, 0, len(names))
	for _, name := range names {
		params = append(params, connector.OperationParam{Name: name, Role: connector.ParamValue})
	}
	return params
}

func galleryCallOf(operation ui.GalleryOperation) galleryCall {
	bank := connector.OperationParam{Name: "bank", Role: connector.ParamTarget}
	lot := connector.OperationParam{Name: "lot", Role: connector.ParamScopedPath}
	file := connector.OperationParam{Name: "file", Role: connector.ParamLocalSource}
	author := connector.OperationParam{Name: "author", Role: connector.ParamValue, OperatorOnly: true}
	switch operation {
	case ui.GallerySearchRead:
		return galleryCall{
			effect: contracts.EffectRead, given: append(galleryValues("order", "limit"), bank),
			mayGive: galleryValues("project", "collection", "status", "rating", "generator", "source", "tag", "find", "after"),
		}
	case ui.GalleryShowRead:
		return galleryCall{effect: contracts.EffectRead, given: append(galleryValues("entry"), bank)}
	case ui.GalleryContentRead:
		return galleryCall{effect: contracts.EffectRead, given: append(galleryValues("hash"), bank)}
	case ui.GalleryAnnotateWrite:
		return galleryCall{
			effect: contracts.EffectWrite, given: append(galleryValues("entry"), bank, lot),
			mayGive: galleryValues("status", "rating", "tag", "untag"),
		}
	case ui.GalleryStoreWrite:
		return galleryCall{effect: contracts.EffectWrite, given: []connector.OperationParam{bank, lot, file}, mayGive: galleryValues("name")}
	case ui.GalleryTriageWrite:
		return galleryCall{
			effect: contracts.EffectWrite, proposable: true, given: append(galleryValues("changes"), bank, lot),
			mayGive: append(galleryValues("summary", "steps"), author),
		}
	case ui.GalleryOverviewRead:
		return galleryCall{effect: contracts.EffectRead, given: []connector.OperationParam{bank}}
	default:
		return galleryCall{}
	}
}

// CheckGallery fails the test unless connector answers every call a gallery block makes to its family: the four reads, and the writes the block declares, each with the effect and the params the client gives, and no other required param.
func CheckGallery(tb testing.TB, connector *connector.Connector, writes ...ui.GalleryOperation) {
	tb.Helper()
	checkGallery(tb, connector, writes)
}

func checkGallery(report reporter, connector *connector.Connector, writes []ui.GalleryOperation) {
	report.Helper()
	for _, operation := range slices.Concat(ui.GalleryReads(), writes) {
		spec, declared := connector.Operation(string(operation))
		if !declared {
			report.Errorf("%s: the family does not declare the operation", operation)
			continue
		}
		call := galleryCallOf(operation)
		if spec.Effect != call.effect || spec.Proposable != call.proposable {
			report.Errorf("%s: effect %v and proposable %v, want %v and %v", operation, spec.Effect, spec.Proposable, call.effect, call.proposable)
		}
		checkGalleryParams(report, &spec, &call)
	}
}

func checkGalleryParams(report reporter, spec *connector.OperationSpec, call *galleryCall) {
	report.Helper()
	for _, want := range slices.Concat(call.given, call.mayGive) {
		index := slices.IndexFunc(spec.Params, func(param connector.OperationParam) bool { return param.Name == want.Name })
		if index < 0 {
			report.Errorf("%s: no param %s", spec.Name, want.Name)
			continue
		}
		if param := spec.Params[index]; param.Role != want.Role || param.OperatorOnly != want.OperatorOnly {
			report.Errorf("%s --%s: role %v and operator only %v, want %v and %v", spec.Name, want.Name, param.Role, param.OperatorOnly, want.Role, want.OperatorOnly)
		}
	}
	for _, param := range spec.Params {
		given := slices.ContainsFunc(call.given, func(known connector.OperationParam) bool { return known.Name == param.Name })
		if param.Required && !given {
			report.Errorf("%s --%s: required, but the client does not always give it", spec.Name, param.Name)
		}
	}
}

// CheckGalleryAnswer fails the test unless data, what a read or the annotate operation returned, is an answer the client can draw: the JSON of the matching type of the contract, with the values it needs.
func CheckGalleryAnswer(tb testing.TB, operation ui.GalleryOperation, data any) {
	tb.Helper()
	checkGalleryAnswer(tb, operation, data)
}

func checkGalleryAnswer(report reporter, operation ui.GalleryOperation, data any) {
	report.Helper()
	encoded, err := json.Marshal(data)
	if err != nil {
		report.Errorf("%s: encode the answer: %v", operation, err)
		return
	}
	if err := galleryAnswerError(operation, encoded); err != nil {
		report.Errorf("%s: %v", operation, err)
	}
}

func galleryAnswerError(operation ui.GalleryOperation, encoded []byte) error {
	switch operation {
	case ui.GalleryOverviewRead:
		overview, err := decoded[ui.GalleryOverview](encoded)
		return errors.Join(err, overviewError(&overview))
	case ui.GallerySearchRead:
		page, err := decoded[ui.GalleryPage](encoded)
		return errors.Join(err, pageError(&page))
	case ui.GalleryShowRead, ui.GalleryAnnotateWrite:
		detail, err := decoded[ui.GalleryDetail](encoded)
		return errors.Join(err, detailError(&detail))
	case ui.GalleryContentRead:
		content, err := decoded[ui.GalleryContent](encoded)
		if len(content.Data) == 0 || !slices.Contains([]string{"png", "jpeg", "webp", "gif"}, content.Format) {
			return errors.Join(err, fmt.Errorf("format %q with %d bytes: %w", content.Format, len(content.Data), errGalleryAnswer))
		}
		return err
	case ui.GalleryStoreWrite, ui.GalleryTriageWrite:
		return fmt.Errorf("the client draws no answer of it: %w", errGalleryAnswer)
	default:
		return fmt.Errorf("no operation of a gallery: %w", errGalleryAnswer)
	}
}

func decoded[T any](encoded []byte) (T, error) {
	var answer T
	err := json.Unmarshal(encoded, &answer)
	return answer, err
}

func overviewError(overview *ui.GalleryOverview) error {
	if overview.Projects == nil || overview.Generators == nil {
		return fmt.Errorf("no list of projects or no list of generators: %w", errGalleryAnswer)
	}
	for _, project := range overview.Projects {
		if !galleryFolder(project.Name) {
			return fmt.Errorf("project %q: %w", project.Name, errGalleryAnswer)
		}
		for _, collection := range project.Collections {
			if !galleryFolder(collection.Name) {
				return fmt.Errorf("collection %q of %q: %w", collection.Name, project.Name, errGalleryAnswer)
			}
		}
	}
	counted := overview.Counts.Unreviewed + overview.Counts.Keep + overview.Counts.Maybe + overview.Counts.Reject
	if counted != overview.Total {
		return fmt.Errorf("total %d with %d verdicts counted: %w", overview.Total, counted, errGalleryAnswer)
	}
	return nil
}

func pageError(page *ui.GalleryPage) error {
	if page.Entries == nil {
		return fmt.Errorf("no list of entries: %w", errGalleryAnswer)
	}
	if page.Next != nil && *page.Next == "" {
		return fmt.Errorf("an empty next, which reads the first page again: %w", errGalleryAnswer)
	}
	return entriesError(page.Entries)
}

func detailError(detail *ui.GalleryDetail) error {
	failure := errors.Join(entryError(&detail.Entry), entriesError(detail.Near))
	if detail.Journal == nil || detail.Near == nil {
		failure = errors.Join(failure, fmt.Errorf("no journal or no list of near entries: %w", errGalleryAnswer))
	}
	for _, line := range detail.Journal {
		if line.At.IsZero() || !slices.Contains([]string{"added", "status", "rating", "note", "tag"}, line.Field) {
			failure = errors.Join(failure, fmt.Errorf("journal line %q at %v: %w", line.Field, line.At, errGalleryAnswer))
		}
	}
	return failure
}

func entriesError(entries []ui.GalleryEntry) error {
	var failure error
	for index := range entries {
		failure = errors.Join(failure, entryError(&entries[index]))
	}
	return failure
}

func galleryFolder(name string) bool {
	return name != "" && !strings.Contains(name, "/")
}

func entryError(entry *ui.GalleryEntry) error {
	named := entry.ID > 0 && entry.ID <= ui.MaxGalleryID && galleryFolder(entry.Project) && galleryFolder(entry.Collection) && entry.Name != "" && !entry.CreatedAt.IsZero()
	drawn := entry.Image.Hash != "" && entry.Image.Width > 0 && entry.Image.Height > 0
	judged := slices.Contains(ui.GalleryVerdicts(), entry.Annotation.Status) &&
		entry.Annotation.Rating >= 0 && entry.Annotation.Rating <= maxGalleryRating
	if !named || !drawn || !judged {
		return fmt.Errorf("entry %d %q: %w", entry.ID, entry.Name, errGalleryAnswer)
	}
	return nil
}
