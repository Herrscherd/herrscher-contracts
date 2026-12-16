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

func TestAStalledAnswerAfterAFailedWriteEndsAtTheReadDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const wantReadDeadline = 5 * time.Second
		conn := &stalledWriteConn{
			release:  make(chan struct{}),
			writeErr: &net.OpError{Op: "write", Net: "unix", Err: syscall.EPIPE},
		}
		t.Cleanup(func() {
			if err := conn.Close(); err != nil {
				t.Errorf("close unanswered connection: %v", err)
			}
		})
		type result struct {
			answer contracts.ApprovalAnswer
			err    error
		}
		done := make(chan result, 1)
		start := time.Now()
		go func() {
			answer, err := roundTrip(conn, []byte("{}\n"), "stalled")
			done <- result{answer, err}
		}()
		select {
		case got := <-done:
			if elapsed := time.Since(start); elapsed != wantReadDeadline {
				t.Fatalf("roundTrip returned after %v; want exactly the read deadline %v", elapsed, wantReadDeadline)
			}
			if !errors.Is(got.err, syscall.EPIPE) || !errors.Is(got.err, os.ErrDeadlineExceeded) {
				t.Fatalf("roundTrip error = %v; want the write error EPIPE joined with the read deadline", got.err)
			}
			if got.answer.ID != "" || got.answer.Refusal != "" {
				t.Fatalf("roundTrip answer = %+v; want no answer", got.answer)
			}
		case <-time.After(2*wantReadDeadline + time.Second):
			t.Fatal("roundTrip waited past its read deadline for an answer that never came after a failed write")
		}
	})
}
