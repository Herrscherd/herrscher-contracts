package approvalsock

import (
	"errors"
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type unansweredConn struct {
	net.Conn

	readDeadline time.Time
	released     chan struct{}
}

func (c *unansweredConn) SetWriteDeadline(time.Time) error {
	return nil
}

func (c *unansweredConn) Write([]byte) (int, error) {
	return 0, &net.OpError{Op: "write", Net: "unix", Err: syscall.EPIPE}
}

func (c *unansweredConn) SetReadDeadline(deadline time.Time) error {
	c.readDeadline = deadline
	return nil
}

func (c *unansweredConn) Read([]byte) (int, error) {
	if c.readDeadline.IsZero() {
		<-c.released
		return 0, net.ErrClosed
	}
	timer := time.NewTimer(time.Until(c.readDeadline))
	defer timer.Stop()
	select {
	case <-timer.C:
		return 0, &net.OpError{Op: "read", Net: "unix", Err: os.ErrDeadlineExceeded}
	case <-c.released:
		return 0, net.ErrClosed
	}
}

func (c *unansweredConn) Close() error {
	close(c.released)
	return nil
}

func TestAStalledAnswerAfterAFailedWriteEndsAtTheReadDeadline(t *testing.T) {
	conn := &unansweredConn{released: make(chan struct{})}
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
	go func() {
		answer, err := roundTrip(conn, []byte("{}\n"), "stalled")
		done <- result{answer, err}
	}()
	select {
	case got := <-done:
		if !errors.Is(got.err, syscall.EPIPE) || !errors.Is(got.err, os.ErrDeadlineExceeded) {
			t.Fatalf("roundTrip error = %v; want the write error EPIPE joined with the read deadline", got.err)
		}
		if got.answer.ID != "" || got.answer.Refusal != "" {
			t.Fatalf("roundTrip answer = %+v; want no answer", got.answer)
		}
	case <-time.After(2*readAfterFailedWriteDeadline + time.Second):
		t.Fatal("roundTrip waited past its read deadline for an answer that never came after a failed write")
	}
}
