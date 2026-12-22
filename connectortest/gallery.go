package connectortest

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const maxGalleryRating = 5

var errGalleryAnswer = errors.New("the gallery cannot draw the answer")

type galleryCall struct {
	effect     contracts.Effect
	proposable bool
	given      []contracts.OperationParam
	mayGive    []contracts.OperationParam
}

func galleryValues(names ...string) []contracts.OperationParam {
	params := make([]contracts.OperationParam, 0, len(names))
	for _, name := range names {
		params = append(params, contracts.OperationParam{Name: name, Role: contracts.ParamValue})
	}
	return params
}

func galleryCallOf(operation contracts.GalleryOperation) galleryCall {
	bank := contracts.OperationParam{Name: "bank", Role: contracts.ParamTarget}
	lot := contracts.OperationParam{Name: "lot", Role: contracts.ParamScopedPath}
	file := contracts.OperationParam{Name: "file", Role: contracts.ParamLocalSource}
	author := contracts.OperationParam{Name: "author", Role: contracts.ParamValue, OperatorOnly: true}
	switch operation {
	case contracts.GallerySearchRead:
		return galleryCall{
			effect: contracts.EffectRead, given: append(galleryValues("order", "limit"), bank),
			mayGive: galleryValues("project", "collection", "status", "rating", "generator", "source", "tag", "find", "after"),
		}
	case contracts.GalleryShowRead:
		return galleryCall{effect: contracts.EffectRead, given: append(galleryValues("entry"), bank)}
	case contracts.GalleryContentRead:
		return galleryCall{effect: contracts.EffectRead, given: append(galleryValues("hash"), bank)}
	case contracts.GalleryAnnotateWrite:
		return galleryCall{
			effect: contracts.EffectWrite, given: append(galleryValues("entry"), bank, lot),
			mayGive: galleryValues("status", "rating", "tag", "untag"),
		}
	case contracts.GalleryStoreWrite:
		return galleryCall{effect: contracts.EffectWrite, given: []contracts.OperationParam{bank, lot, file}, mayGive: galleryValues("name")}
	case contracts.GalleryTriageWrite:
		return galleryCall{
			effect: contracts.EffectWrite, proposable: true, given: append(galleryValues("changes"), bank, lot),
			mayGive: append(galleryValues("summary", "steps"), author),
		}
	case contracts.GalleryOverviewRead:
		return galleryCall{effect: contracts.EffectRead, given: []contracts.OperationParam{bank}}
	default:
		return galleryCall{}
	}
}

// CheckGallery fails the test unless connector answers every call a gallery block makes to its family: the four reads, and the writes the block declares, each with the effect and the params the client gives, and no other required param.
func CheckGallery(tb testing.TB, connector *contracts.Connector, writes ...contracts.GalleryOperation) {
	tb.Helper()
	checkGallery(tb, connector, writes)
}

func checkGallery(report reporter, connector *contracts.Connector, writes []contracts.GalleryOperation) {
	report.Helper()
	for _, operation := range slices.Concat(contracts.GalleryReads(), writes) {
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

func checkGalleryParams(report reporter, spec *contracts.OperationSpec, call *galleryCall) {
	report.Helper()
	for _, want := range slices.Concat(call.given, call.mayGive) {
		index := slices.IndexFunc(spec.Params, func(param contracts.OperationParam) bool { return param.Name == want.Name })
		if index < 0 {
			report.Errorf("%s: no param %s", spec.Name, want.Name)
			continue
		}
		if param := spec.Params[index]; param.Role != want.Role || param.OperatorOnly != want.OperatorOnly {
			report.Errorf("%s --%s: role %v and operator only %v, want %v and %v", spec.Name, want.Name, param.Role, param.OperatorOnly, want.Role, want.OperatorOnly)
		}
	}
	for _, param := range spec.Params {
		given := slices.ContainsFunc(call.given, func(known contracts.OperationParam) bool { return known.Name == param.Name })
		if param.Required && !given {
			report.Errorf("%s --%s: required, but the client does not always give it", spec.Name, param.Name)
		}
	}
}

// CheckGalleryAnswer fails the test unless data, what a read or the annotate operation returned, is an answer the client can draw: the JSON of the matching type of the contract, with the values it needs.
func CheckGalleryAnswer(tb testing.TB, operation contracts.GalleryOperation, data any) {
	tb.Helper()
	checkGalleryAnswer(tb, operation, data)
}

func checkGalleryAnswer(report reporter, operation contracts.GalleryOperation, data any) {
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

func galleryAnswerError(operation contracts.GalleryOperation, encoded []byte) error {
	switch operation {
	case contracts.GalleryOverviewRead:
		overview, err := decoded[contracts.GalleryOverview](encoded)
		return errors.Join(err, overviewError(&overview))
	case contracts.GallerySearchRead:
		page, err := decoded[contracts.GalleryPage](encoded)
		return errors.Join(err, pageError(&page))
	case contracts.GalleryShowRead, contracts.GalleryAnnotateWrite:
		detail, err := decoded[contracts.GalleryDetail](encoded)
		return errors.Join(err, detailError(&detail))
	case contracts.GalleryContentRead:
		content, err := decoded[contracts.GalleryContent](encoded)
		if len(content.Data) == 0 || !slices.Contains([]string{"png", "jpeg", "webp", "gif"}, content.Format) {
			return errors.Join(err, fmt.Errorf("format %q with %d bytes: %w", content.Format, len(content.Data), errGalleryAnswer))
		}
		return err
	case contracts.GalleryStoreWrite, contracts.GalleryTriageWrite:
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

func overviewError(overview *contracts.GalleryOverview) error {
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

func pageError(page *contracts.GalleryPage) error {
	if page.Entries == nil {
		return fmt.Errorf("no list of entries: %w", errGalleryAnswer)
	}
	if page.Next != nil && *page.Next == "" {
		return fmt.Errorf("an empty next, which reads the first page again: %w", errGalleryAnswer)
	}
	return entriesError(page.Entries)
}

func detailError(detail *contracts.GalleryDetail) error {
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

func entriesError(entries []contracts.GalleryEntry) error {
	var failure error
	for index := range entries {
		failure = errors.Join(failure, entryError(&entries[index]))
	}
	return failure
}

func galleryFolder(name string) bool {
	return name != "" && !strings.Contains(name, "/")
}

func entryError(entry *contracts.GalleryEntry) error {
	named := entry.ID > 0 && entry.ID <= contracts.MaxGalleryID && galleryFolder(entry.Project) && galleryFolder(entry.Collection) && entry.Name != "" && !entry.CreatedAt.IsZero()
	drawn := entry.Image.Hash != "" && entry.Image.Width > 0 && entry.Image.Height > 0
	judged := slices.Contains(contracts.GalleryVerdicts(), entry.Annotation.Status) &&
		entry.Annotation.Rating >= 0 && entry.Annotation.Rating <= maxGalleryRating
	if !named || !drawn || !judged {
		return fmt.Errorf("entry %d %q: %w", entry.ID, entry.Name, errGalleryAnswer)
	}
	return nil
}
