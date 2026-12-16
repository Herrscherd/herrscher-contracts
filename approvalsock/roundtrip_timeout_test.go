package approvalsock

import (
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

type stalledWriteConn struct {
	net.Conn

	reads int
}

func (c *stalledWriteConn) SetWriteDeadline(time.Time) error {
	return nil
}

func (c *stalledWriteConn) Write([]byte) (int, error) {
	return 0, &net.OpError{Op: "write", Net: "unix", Err: os.ErrDeadlineExceeded}
}

func (c *stalledWriteConn) Read([]byte) (int, error) {
	c.reads++
	return 0, io.EOF
}

func TestAWriteTimeoutEndsTheExchangeWithoutReadingTheAnswer(t *testing.T) {
	conn := &stalledWriteConn{}
	_, err := roundTrip(conn, []byte("{}\n"), "extra")
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("roundTrip error = %v; want the write deadline", err)
	}
	if conn.reads != 0 {
		t.Fatalf("roundTrip read %d time(s) after a timed out write; want none, the read being unbounded", conn.reads)
	}
}
