package approvalsock_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/approvalsock"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func requireRefusal(t *testing.T, connection net.Conn, want contracts.ApprovalRefusal) {
	t.Helper()
	defer closeQuietly(t, connection)
	if err := connection.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}
	reply, err := bufio.NewReader(connection).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read refusal: %v", err)
	}
	var answer contracts.ApprovalAnswer
	if decodeErr := json.Unmarshal(reply, &answer); decodeErr != nil {
		t.Fatalf("refusal %q is not an approval answer: %v", reply, decodeErr)
	}
	if answer.Refusal != want || answer.Allowed() {
		t.Fatalf("refusal = %q (allowed %v), want %q", answer.Refusal, answer.Allowed(), want)
	}
	rest, err := io.ReadAll(connection)
	if err != nil && !errors.Is(err, syscall.ECONNRESET) {
		t.Fatalf("read after the refusal: %v", err)
	}
	if len(rest) != 0 {
		t.Fatalf("connection carried %q after the refusal, want it closed", rest)
	}
}

func dialLine(t *testing.T, path, line string) net.Conn {
	t.Helper()
	var dialer net.Dialer
	connection, err := dialer.DialContext(t.Context(), "unix", path)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	if _, err := connection.Write([]byte(line)); err != nil {
		t.Fatalf("write: %v", err)
	}
	return connection
}

func TestServeAnswersMalformedRequestWithInvalidWithoutAsking(t *testing.T) {
	t.Parallel()
	for name, line := range map[string]string{
		"text that is not json": "not json\n",
		"empty line":            "\n",
	} {
		var asked atomic.Bool
		path := startServer(t, func(ctx context.Context, req contracts.ApprovalRequest) contracts.ApprovalAnswer {
			asked.Store(true)
			return allowAll(ctx, req)
		})
		requireRefusal(t, dialLine(t, path, line), contracts.RefusalInvalid)
		if asked.Load() {
			t.Fatalf("%s: asker was called for a malformed request", name)
		}
	}
}

func TestServeAnswersSilentConnectionWithDeadline(t *testing.T) {
	t.Parallel()
	var asked atomic.Bool
	path := startServer(t, func(ctx context.Context, req contracts.ApprovalRequest) contracts.ApprovalAnswer {
		asked.Store(true)
		return allowAll(ctx, req)
	})
	var dialer net.Dialer
	connection, err := dialer.DialContext(t.Context(), "unix", path)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	requireRefusal(t, connection, contracts.RefusalDeadline)
	if asked.Load() {
		t.Fatal("asker was called for a silent connection")
	}
}

func TestServeAnswersClientThatClosesBeforeLineWithStreamClosed(t *testing.T) {
	t.Parallel()
	path := startServer(t, allowAll)
	var dialer net.Dialer
	connection, err := dialer.DialContext(t.Context(), "unix", path)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	unixConnection, isUnix := connection.(*net.UnixConn)
	if !isUnix {
		t.Fatalf("client connection is %T, want *net.UnixConn", connection)
	}
	if err := unixConnection.CloseWrite(); err != nil {
		t.Fatalf("half-close: %v", err)
	}
	requireRefusal(t, connection, contracts.RefusalStreamClosed)
}

func TestAskReturnsTheRefusalTheDaemonWrote(t *testing.T) {
	t.Parallel()
	path := fakeServer(t, fmt.Sprintf(`{"ID":"","Decision":"deny","Reason":"","Refusal":"too_many","protocol":%d}`+"\n", protocol.Version))
	answer, err := approvalsock.Ask(t.Context(), path, contracts.ApprovalRequest{ID: "21"})
	if err != nil {
		t.Fatalf("Ask error = %v, want the refusal as an answer", err)
	}
	if answer.Refusal != contracts.RefusalTooMany || answer.Allowed() {
		t.Fatalf("Ask = %+v, want the refusal too_many and no allowance", answer)
	}
}
