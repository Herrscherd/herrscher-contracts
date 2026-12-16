package approvalsock

import (
	"errors"
	"net"
	"os"
	"testing"
	"time"
)

type stalledWriteConn struct {
	net.Conn

	release chan struct{}
}

func (c *stalledWriteConn) SetWriteDeadline(time.Time) error {
	return nil
}

func (c *stalledWriteConn) Write([]byte) (int, error) {
	return 0, &net.OpError{Op: "write", Net: "unix", Err: os.ErrDeadlineExceeded}
}

func (c *stalledWriteConn) Read([]byte) (int, error) {
	<-c.release
	return 0, net.ErrClosed
}

func (c *stalledWriteConn) Close() error {
	close(c.release)
	return nil
}

func TestAWriteTimeoutEndsTheExchangeWithoutReadingTheAnswer(t *testing.T) {
	conn := &stalledWriteConn{release: make(chan struct{})}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close stalled connection: %v", err)
		}
	})
	done := make(chan error, 1)
	go func() {
		_, err := roundTrip(conn, []byte("{}\n"), "extra")
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("roundTrip error = %v; want the write deadline", err)
		}
	case <-time.After(time.Second):
		t.Fatal("roundTrip waited for an answer after a timed out write; want it to return at once")
	}
}
