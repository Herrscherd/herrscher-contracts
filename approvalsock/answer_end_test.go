package approvalsock_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/approvalsock"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func TestServeAnswersARequestPendingWhenItStopsWithCancelled(t *testing.T) {
	t.Parallel()
	pending := make(chan struct{})
	asker := func(ctx context.Context, req contracts.ApprovalRequest) contracts.ApprovalAnswer {
		close(pending)
		<-ctx.Done()
		return allowAll(ctx, req)
	}
	path := filepath.Join(privateDir(t), "a.sock")
	serveCtx, stop := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- approvalsock.Serve(serveCtx, path, asker, logErrors(t)) }()
	waitForServer(t, path)
	answered := make(chan contracts.ApprovalAnswer, 1)
	failed := make(chan error, 1)
	go func() {
		answer, err := approvalsock.Ask(t.Context(), path, contracts.ApprovalRequest{ID: "pending-1", Tool: "Bash", Subject: "ls"})
		if err != nil {
			failed <- err
			return
		}
		answered <- answer
	}()
	<-pending
	stop()
	select {
	case answer := <-answered:
		if answer.Refusal != contracts.RefusalCancelled || answer.Allowed() {
			t.Fatalf("answer = %+v, want the refusal cancelled and no allowance", answer)
		}
		if answer.ID != "pending-1" {
			t.Fatalf("answer ID = %q, want the request ID", answer.ID)
		}
	case err := <-failed:
		t.Fatalf("Ask error = %v, want the refusal cancelled as an answer", err)
	}
	if err := <-served; err != nil {
		t.Fatalf("Serve returned %v after stop", err)
	}
}

func TestServeRefusesARequestOfAnotherProtocolWithoutAsking(t *testing.T) {
	t.Parallel()
	for name, line := range map[string]string{
		"absent version": `{"ID":"v1","Tool":"Bash","Subject":"ls"}` + "\n",
		"other version":  fmt.Sprintf(`{"ID":"v2","Tool":"Bash","Subject":"ls","protocol":%d}`+"\n", protocol.Version+1),
	} {
		var asked atomic.Bool
		path := startServer(t, func(ctx context.Context, req contracts.ApprovalRequest) contracts.ApprovalAnswer {
			asked.Store(true)
			return allowAll(ctx, req)
		})
		requireRefusal(t, dialLine(t, path, line), contracts.RefusalInvalid)
		if asked.Load() {
			t.Fatalf("%s: asker was called for a request of another protocol", name)
		}
	}
}

func TestServeSendsItsProtocolOnEveryAnswer(t *testing.T) {
	t.Parallel()
	path := startServer(t, allowAll)
	var dialer net.Dialer
	connection, err := dialer.DialContext(t.Context(), "unix", path)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer closeQuietly(t, connection)
	request := fmt.Sprintf(`{"ID":"p1","Tool":"Bash","Subject":"ls","protocol":%d}`+"\n", protocol.Version)
	if _, writeErr := connection.Write([]byte(request)); writeErr != nil {
		t.Fatalf("write: %v", writeErr)
	}
	reply, err := bufio.NewReader(connection).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read answer: %v", err)
	}
	var answer contracts.ApprovalAnswer
	if err := json.Unmarshal(reply, &answer); err != nil {
		t.Fatalf("decode answer %q: %v", reply, err)
	}
	if answer.Protocol != protocol.Version {
		t.Fatalf("answer protocol = %d, want %d", answer.Protocol, protocol.Version)
	}
}

func TestAskSendsItsProtocolVersion(t *testing.T) {
	t.Parallel()
	var seen atomic.Int64
	path := startServer(t, func(ctx context.Context, req contracts.ApprovalRequest) contracts.ApprovalAnswer {
		seen.Store(int64(req.Protocol))
		return allowAll(ctx, req)
	})
	if _, err := approvalsock.Ask(t.Context(), path, contracts.ApprovalRequest{ID: "sent-1"}); err != nil {
		t.Fatalf("Ask: %v", err)
	}
	if seen.Load() != int64(protocol.Version) {
		t.Fatalf("server saw protocol %d, want %d", seen.Load(), protocol.Version)
	}
}

func TestAskRefusesAnAnswerOfAnotherProtocol(t *testing.T) {
	t.Parallel()
	path := fakeServer(t, fmt.Sprintf(`{"ID":"7","Decision":"allow","protocol":%d}`+"\n", protocol.Version+1))
	answer, err := approvalsock.Ask(t.Context(), path, contracts.ApprovalRequest{ID: "7"})
	if !errors.Is(err, approvalsock.ErrProtocolMismatch) {
		t.Fatalf("Ask = %+v, error %v; want ErrProtocolMismatch", answer, err)
	}
	if answer.Allowed() {
		t.Fatal("Ask returned an allowance for an answer of another protocol")
	}
}

func TestAskRefusesAnAnswerWithoutProtocol(t *testing.T) {
	t.Parallel()
	path := fakeServer(t, `{"ID":"8","Decision":"allow"}`+"\n")
	_, err := approvalsock.Ask(t.Context(), path, contracts.ApprovalRequest{ID: "8"})
	if !errors.Is(err, approvalsock.ErrProtocolMismatch) {
		t.Fatalf("Ask error = %v, want ErrProtocolMismatch", err)
	}
}
