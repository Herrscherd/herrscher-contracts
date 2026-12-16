//go:build unix

package approvalsock

import (
	"errors"
	"net"
	"os"
	"syscall"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func TestAnAnswerReadAfterAFailedWriteIsTheRefusalTheServerSent(t *testing.T) {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	client, err := unixConn(pair[0], "client")
	if err != nil {
		t.Fatalf("client conn: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := client.Close(); closeErr != nil {
			t.Errorf("close client: %v", closeErr)
		}
	})
	server, err := unixConn(pair[1], "server")
	if err != nil {
		t.Fatalf("server conn: %v", err)
	}
	refusal, err := encodeLine(contracts.ApprovalAnswer{Decision: contracts.DecisionDeny, Refusal: contracts.RefusalTooMany, Protocol: protocol.Version})
	if err != nil {
		t.Fatalf("encode refusal: %v", err)
	}
	if _, err = server.Write(refusal); err != nil {
		t.Fatalf("write refusal: %v", err)
	}
	if err = closeConnection(server); err != nil {
		t.Fatalf("close server: %v", err)
	}
	request, err := encodeLine(contracts.ApprovalRequest{ID: "extra", Protocol: protocol.Version})
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}
	if err = writeLine(client, request); !errors.Is(err, syscall.EPIPE) {
		t.Fatalf("write request = %v; want EPIPE, the server having closed without reading it", err)
	}
	answer, err := roundTrip(client, request, "extra")
	if err != nil || answer.Refusal != contracts.RefusalTooMany {
		t.Fatalf("roundTrip = %+v, error %v; want the too_many refusal the server sent", answer, err)
	}
}

func TestAWriteErrorIsReturnedWhenTheAnswerIsNotARefusal(t *testing.T) {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	client, err := unixConn(pair[0], "client")
	if err != nil {
		t.Fatalf("client conn: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := client.Close(); closeErr != nil {
			t.Errorf("close client: %v", closeErr)
		}
	})
	server, err := unixConn(pair[1], "server")
	if err != nil {
		t.Fatalf("server conn: %v", err)
	}
	allow, err := encodeLine(contracts.ApprovalAnswer{ID: "extra", Decision: contracts.DecisionAllow, Protocol: protocol.Version})
	if err != nil {
		t.Fatalf("encode answer: %v", err)
	}
	if _, err = server.Write(allow); err != nil {
		t.Fatalf("write answer: %v", err)
	}
	if err = closeConnection(server); err != nil {
		t.Fatalf("close server: %v", err)
	}
	request, err := encodeLine(contracts.ApprovalRequest{ID: "extra", Protocol: protocol.Version})
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}
	if _, err := roundTrip(client, request, "extra"); !errors.Is(err, syscall.EPIPE) {
		t.Fatalf("roundTrip error = %v; want the write error EPIPE, the answer being no refusal", err)
	}
}

func unixConn(fd int, name string) (net.Conn, error) {
	file := os.NewFile(uintptr(fd), name)
	conn, err := net.FileConn(file)
	return conn, errors.Join(err, file.Close())
}

func TestAWriteErrorIsKeptWhenTheAnswerIsUnreadable(t *testing.T) {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	client, err := unixConn(pair[0], "client")
	if err != nil {
		t.Fatalf("client conn: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := client.Close(); closeErr != nil {
			t.Errorf("close client: %v", closeErr)
		}
	})
	server, err := unixConn(pair[1], "server")
	if err != nil {
		t.Fatalf("server conn: %v", err)
	}
	if _, err = server.Write([]byte("not json\n")); err != nil {
		t.Fatalf("write unreadable answer: %v", err)
	}
	if err = closeConnection(server); err != nil {
		t.Fatalf("close server: %v", err)
	}
	request, err := encodeLine(contracts.ApprovalRequest{ID: "extra", Protocol: protocol.Version})
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}
	if _, err = roundTrip(client, request, "extra"); !errors.Is(err, syscall.EPIPE) {
		t.Fatalf("roundTrip error = %v; want the EPIPE of the request write kept beside the unreadable answer", err)
	}
}
