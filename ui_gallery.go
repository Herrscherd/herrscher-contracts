package contracts

import (
	"fmt"
	"slices"
	"time"
)

// GalleryOperation names an operation the client calls on the connector family a gallery block draws.
type GalleryOperation string

// The operations a gallery calls. A family answers the four reads; the writes it answers are those its block declares.
const (
	GalleryOverviewRead  GalleryOperation = "overview"
	GallerySearchRead    GalleryOperation = "search"
	GalleryShowRead      GalleryOperation = "show"
	GalleryContentRead   GalleryOperation = "content"
	GalleryAnnotateWrite GalleryOperation = "annotate"
	GalleryStoreWrite    GalleryOperation = "store"
	GalleryTriageWrite   GalleryOperation = "triage"
)

const galleryListVerb = "list"

// GalleryReads lists the operations every gallery reads, in declaration order.
func GalleryReads() []GalleryOperation {
	return []GalleryOperation{GalleryOverviewRead, GallerySearchRead, GalleryShowRead, GalleryContentRead}
}

// GalleryWrites lists the operations a gallery may declare in the Writes of its block, in declaration order.
func GalleryWrites() []GalleryOperation {
	return []GalleryOperation{GalleryAnnotateWrite, GalleryStoreWrite, GalleryTriageWrite}
}

// GalleryVerdict is the decision a person took on an image.
type GalleryVerdict string

// The verdicts a gallery draws, GalleryUnreviewed being the one of an image nobody judged.
const (
	GalleryUnreviewed GalleryVerdict = "unreviewed"
	GalleryKeep       GalleryVerdict = "keep"
	GalleryMaybe      GalleryVerdict = "maybe"
	GalleryReject     GalleryVerdict = "reject"
)

// GalleryVerdicts lists every verdict, in declaration order.
func GalleryVerdicts() []GalleryVerdict {
	return []GalleryVerdict{GalleryUnreviewed, GalleryKeep, GalleryMaybe, GalleryReject}
}

// GalleryOverview is what the overview operation answers. Generators counts the images of no generator under an empty name.
type GalleryOverview struct {
	Version    string             `json:"version"`
	Total      int                `json:"total"`
	Counts     GalleryCounts      `json:"counts"`
	Projects   []GalleryProject   `json:"projects"`
	Generators []GalleryGenerator `json:"generators"`
}

// GalleryCounts is how many images hold each verdict.
type GalleryCounts struct {
	Unreviewed int `json:"unreviewed"`
	Keep       int `json:"keep"`
	Maybe      int `json:"maybe"`
	Reject     int `json:"reject"`
}

// GalleryProject is a first level folder of a gallery.
type GalleryProject struct {
	Name        string              `json:"name"`
	Count       int                 `json:"count"`
	Collections []GalleryCollection `json:"collections"`
}

// GalleryCollection is a second level folder of a gallery. Cover is the hash of the image that stands for it, empty when it holds none.
type GalleryCollection struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Cover string `json:"cover"`
}

// GalleryGenerator is how many images a generator made.
type GalleryGenerator struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// GalleryPage is what the search operation answers. Total counts every match and is needed on the first page only; Next is the value the after param takes for the next page, nil on the last one.
type GalleryPage struct {
	Entries []GalleryEntry `json:"entries"`
	Total   *int           `json:"total"`
	Next    *string        `json:"next"`
}

// MaxGalleryID is the highest ID of an entry, the last whole number a client written in JavaScript reads exactly.
const MaxGalleryID = 1<<53 - 1

// GalleryEntry is one image of a gallery, filed under a project and a collection whose names hold no slash. ID runs from 1 to MaxGalleryID.
type GalleryEntry struct {
	ID         int64              `json:"id"`
	Project    string             `json:"project"`
	Collection string             `json:"collection"`
	Name       string             `json:"name"`
	CreatedAt  time.Time          `json:"created_at"`
	Image      GalleryImage       `json:"image"`
	Generation *GalleryGeneration `json:"generation,omitempty"`
	Annotation GalleryAnnotation  `json:"annotation"`
}

// GalleryImage is the file of an entry. Hash is what the content operation takes, Width and Height are in pixels.
type GalleryImage struct {
	Hash   string `json:"hash"`
	Format string `json:"format"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int64  `json:"bytes"`
}

// GalleryGeneration is how an entry was made, absent for an image no generator made.
type GalleryGeneration struct {
	Generator string                   `json:"generator"`
	Model     string                   `json:"model,omitempty"`
	Prompt    string                   `json:"prompt,omitempty"`
	Seed      *int64                   `json:"seed,omitempty"`
	Size      *uint32                  `json:"size,omitempty"`
	Options   GalleryGenerationOptions `json:"options,omitzero"`
}

// GalleryGenerationOptions is what the client reads of the options of a generation. Session is the session that made the image.
type GalleryGenerationOptions struct {
	Session string `json:"session,omitempty"`
}

// GalleryAnnotation is what people and agents wrote on an entry. Rating runs from 1 to 5, 0 when there is none.
type GalleryAnnotation struct {
	Status GalleryVerdict `json:"status"`
	Rating int            `json:"rating"`
	Note   string         `json:"note"`
	Tags   []string       `json:"tags"`
}

// GalleryDetail is what the show operation answers, and the annotate operation once it wrote. Near holds the other entries of the same prompt.
type GalleryDetail struct {
	Entry   GalleryEntry         `json:"entry"`
	Journal []GalleryJournalLine `json:"journal"`
	Near    []GalleryEntry       `json:"near"`
}

// GalleryJournalLine is one change of an entry, the oldest first in a journal. Actor starts with agent: for a session. Field is added, status, rating, note or tag, and Via the way the change came in, empty when the family does not know it.
type GalleryJournalLine struct {
	At     time.Time `json:"at"`
	Actor  string    `json:"actor"`
	Field  string    `json:"field"`
	Before string    `json:"before,omitempty"`
	After  string    `json:"after,omitempty"`
	Via    string    `json:"via,omitempty"`
}

// GalleryContent is what the content operation answers. Format is png, jpeg, webp or gif, and Data is base64 on the wire.
type GalleryContent struct {
	Format string `json:"format"`
	Data   []byte `json:"data"`
}

// GalleryTriageChange is one item of the JSON list the changes param of the triage operation takes.
type GalleryTriageChange struct {
	ID     int64          `json:"id"`
	Status GalleryVerdict `json:"status"`
	Reason string         `json:"reason"`
	Tags   []string       `json:"tags"`
}

// GalleryTriageStep is one item of the JSON list the steps param of the triage operation takes, what a session did before it proposed. Kind is search, look or compare.
type GalleryTriageStep struct {
	Kind   string `json:"kind"`
	Text   string `json:"text"`
	Detail string `json:"detail,omitempty"`
}

func (b *UIBlock) gallery(wholeView bool) error {
	if b.Type != BlockGallery {
		if len(b.Writes) > 0 {
			return ErrUIGallery
		}
		return nil
	}
	if !wholeView || b.Bind == nil || len(b.Bind.Verb) != 2 || b.Bind.Verb[1] != galleryListVerb {
		return ErrUIGallery
	}
	for index, write := range b.Writes {
		if !slices.Contains(GalleryWrites(), write) || slices.Contains(b.Writes[:index], write) {
			return fmt.Errorf("write %q: %w", write, ErrUIGallery)
		}
	}
	return nil
}

func (b *UIBlock) galleryVerb(operation GalleryOperation) []string {
	return []string{b.Bind.Verb[0], string(operation)}
}
