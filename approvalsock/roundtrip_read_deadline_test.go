package approvalsock

import (
	"errors"
	"net"
	"os"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const afterFailedWriteReadDeadline = 5 * time.Second

type stalledAnswer struct {
	answer contracts.ApprovalAnswer
	err    error
}

func TestAStalledAnswerAfterAFailedWriteEndsAtTheReadDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := &stalledWriteConn{
			release:  make(chan struct{}),
			writeErr: &net.OpError{Op: "write", Net: "unix", Err: syscall.EPIPE},
		}
		t.Cleanup(func() {
			if err := conn.Close(); err != nil {
				t.Errorf("close unanswered connection: %v", err)
			}
		})
		done := make(chan stalledAnswer, 1)
		start := time.Now()
		go func() {
			answer, err := roundTrip(conn, []byte("{}\n"), "stalled")
			done <- stalledAnswer{answer, err}
		}()
		awaitStalledAnswer(t, done, start)
	})
}

func awaitStalledAnswer(t *testing.T, done <-chan stalledAnswer, start time.Time) {
	t.Helper()
	select {
	case got := <-done:
		requireStalledAnswer(t, got, time.Since(start))
	case <-time.After(2*afterFailedWriteReadDeadline + time.Second):
		t.Fatal("roundTrip waited past its read deadline for an answer that never came after a failed write")
	}
}

func requireStalledAnswer(t *testing.T, got stalledAnswer, elapsed time.Duration) {
	t.Helper()
	if elapsed != afterFailedWriteReadDeadline {
		t.Fatalf("roundTrip returned after %v; want exactly the read deadline %v", elapsed, afterFailedWriteReadDeadline)
	}
	if !errors.Is(got.err, syscall.EPIPE) || !errors.Is(got.err, os.ErrDeadlineExceeded) {
		t.Fatalf("roundTrip error = %v; want the write error EPIPE joined with the read deadline", got.err)
	}
	if got.answer.ID != "" || got.answer.Refusal != "" {
		t.Fatalf("roundTrip answer = %+v; want no answer", got.answer)
	}
}
