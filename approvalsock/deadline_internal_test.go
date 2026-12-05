package approvalsock

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestServeAnswersAnAskThatOutlivesTheDeadlineWithDeadline(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	path := filepath.Join(dir, "d.sock")
	asker := func(ctx context.Context, req contracts.ApprovalRequest) contracts.ApprovalAnswer {
		<-ctx.Done()
		return contracts.ApprovalAnswer{ID: req.ID, Decision: contracts.DecisionAllow}
	}
	serveCtx, stop := context.WithCancel(withAnswerDeadline(t.Context(), 50*time.Millisecond))
	served := make(chan error, 1)
	go func() {
		served <- Serve(serveCtx, path, asker, WithErrorHandler(func(err error) { t.Logf("approval connection: %v", err) }))
	}()
	t.Cleanup(func() {
		stop()
		if err := <-served; err != nil {
			t.Errorf("Serve returned %v after stop", err)
		}
	})
	answer, err := askOnceServed(t, path)
	if err != nil {
		t.Fatalf("Ask error = %v, want the refusal deadline as an answer", err)
	}
	if answer.Refusal != contracts.RefusalDeadline || answer.Allowed() {
		t.Fatalf("answer = %+v, want the refusal deadline and no allowance", answer)
	}
}

func askOnceServed(t *testing.T, path string) (contracts.ApprovalAnswer, error) {
	t.Helper()
	var answer contracts.ApprovalAnswer
	var err error
	for range 200 {
		answer, err = Ask(t.Context(), path, contracts.ApprovalRequest{ID: "d1", Tool: "Bash", Subject: "ls"})
		if err == nil {
			return answer, nil
		}
		select {
		case <-t.Context().Done():
			return answer, err
		case <-time.After(time.Millisecond):
		}
	}
	return answer, err
}
