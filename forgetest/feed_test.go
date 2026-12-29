package forgetest

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-contracts/forge"
)

type scriptedFeed struct {
	run func(ctx context.Context, signals chan<- forge.PullRequestSignal)
}

func (f scriptedFeed) PullRequestEvents(ctx context.Context, _ forge.PullRequestRef) (<-chan forge.PullRequestSignal, error) {
	signals := make(chan forge.PullRequestSignal)
	go func() {
		defer close(signals)
		f.run(ctx, signals)
	}()
	return signals, nil
}

type refusingFeed struct{}

func (refusingFeed) PullRequestEvents(context.Context, forge.PullRequestRef) (<-chan forge.PullRequestSignal, error) {
	return nil, fmt.Errorf("feed refused: %w", forge.ErrFeedRefused)
}

type brokenOpenFeed struct{}

func (brokenOpenFeed) PullRequestEvents(context.Context, forge.PullRequestRef) (<-chan forge.PullRequestSignal, error) {
	return nil, errors.New("connection reset")
}

type nilChannelFeed struct{}

func (nilChannelFeed) PullRequestEvents(context.Context, forge.PullRequestRef) (<-chan forge.PullRequestSignal, error) {
	var none <-chan forge.PullRequestSignal
	return none, nil
}

type openForeverFeed struct{}

func (openForeverFeed) PullRequestEvents(context.Context, forge.PullRequestRef) (<-chan forge.PullRequestSignal, error) {
	return make(chan forge.PullRequestSignal), nil
}

func checkScripted(run func(ctx context.Context, signals chan<- forge.PullRequestSignal)) *recorder {
	rec := &recorder{}
	checkPullRequestFeed(rec, scriptedFeed{run: run}, forge.PullRequestRef{}, callTimeout)
	return rec
}

func expectFailures(t *testing.T, rec *recorder, want int) {
	t.Helper()
	if len(rec.failures) != want {
		t.Fatalf("reported %d failures, want %d: %q", len(rec.failures), want, rec.failures)
	}
}

func TestCheckPullRequestFeedPassesAFeedThatClosesOnCancel(t *testing.T) {
	rec := checkScripted(func(ctx context.Context, _ chan<- forge.PullRequestSignal) {
		<-ctx.Done()
	})
	expectFailures(t, rec, 0)
}

func TestCheckPullRequestFeedPassesARefusalAtOpen(t *testing.T) {
	rec := &recorder{}
	checkPullRequestFeed(rec, refusingFeed{}, forge.PullRequestRef{}, callTimeout)
	expectFailures(t, rec, 0)
}

func TestCheckPullRequestFeedFailsAnOpenErrorThatIsNotARefusal(t *testing.T) {
	rec := &recorder{}
	checkPullRequestFeed(rec, brokenOpenFeed{}, forge.PullRequestRef{}, callTimeout)
	expectFailures(t, rec, 1)
}

func TestCheckPullRequestFeedFailsANilChannel(t *testing.T) {
	rec := &recorder{}
	checkPullRequestFeed(rec, nilChannelFeed{}, forge.PullRequestRef{}, callTimeout)
	expectFailures(t, rec, 1)
}

func TestCheckPullRequestFeedFailsAChannelOpenAfterCancel(t *testing.T) {
	rec := &recorder{}
	checkPullRequestFeed(rec, openForeverFeed{}, forge.PullRequestRef{}, 10*time.Millisecond)
	expectFailures(t, rec, 1)
}

func TestCheckPullRequestFeedPassesAnErrorSignalBeforeClose(t *testing.T) {
	rec := checkScripted(func(_ context.Context, signals chan<- forge.PullRequestSignal) {
		signals <- forge.PullRequestSignal{Err: fmt.Errorf("stream dropped: %w", forge.ErrFeedRefused)}
	})
	expectFailures(t, rec, 0)
}

func TestCheckPullRequestFeedFailsASignalAfterAnErrorSignal(t *testing.T) {
	rec := checkScripted(func(ctx context.Context, signals chan<- forge.PullRequestSignal) {
		<-ctx.Done()
		signals <- forge.PullRequestSignal{Err: forge.ErrFeedRefused}
		signals <- forge.PullRequestSignal{Kind: forge.PullRequestNewCommit}
	})
	expectFailures(t, rec, 1)
}

func TestCheckPullRequestFeedFailsAnErrorSignalWithAKind(t *testing.T) {
	rec := checkScripted(func(ctx context.Context, signals chan<- forge.PullRequestSignal) {
		<-ctx.Done()
		signals <- forge.PullRequestSignal{Kind: forge.PullRequestNewCommit, Err: forge.ErrFeedRefused}
	})
	expectFailures(t, rec, 1)
}

func TestCheckPullRequestFeedFailsAZeroKindSignal(t *testing.T) {
	rec := checkScripted(func(ctx context.Context, signals chan<- forge.PullRequestSignal) {
		<-ctx.Done()
		signals <- forge.PullRequestSignal{}
	})
	expectFailures(t, rec, 1)
}
