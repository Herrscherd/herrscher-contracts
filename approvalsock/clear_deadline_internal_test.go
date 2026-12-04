package approvalsock

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

var errClearRefused = errors.New("read deadline cannot be cleared")

type clearRefusingConn struct {
	net.Conn

	resets int
}

func (c *clearRefusingConn) SetReadDeadline(deadline time.Time) error {
	c.resets++
	if c.resets == 2 {
		return errClearRefused
	}
	return c.Conn.SetReadDeadline(deadline)
}

func TestServeAnswersUnclassifiedWhenTheReadDeadlineCannotBeCleared(t *testing.T) {
	server, client := net.Pipe()
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close client: %v", err)
		}
		if err := server.Close(); err != nil {
			t.Errorf("close server: %v", err)
		}
	})
	if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("client deadline: %v", err)
	}
	asker := func(_ context.Context, req contracts.ApprovalRequest) contracts.ApprovalAnswer {
		t.Error("asker was called for a request whose deadline could not be cleared")
		return contracts.ApprovalAnswer{ID: req.ID, Decision: contracts.DecisionDeny}
	}
	request := fmt.Sprintf(`{"ID":"clear-1","Tool":"Bash","Subject":"ls","protocol":%d}`+"\n", protocol.Version)
	go func() {
		if _, err := client.Write([]byte(request)); err != nil {
			t.Errorf("write request: %v", err)
		}
	}()
	served := make(chan error, 1)
	go func() {
		served <- serveRequest(t.Context(), &clearRefusingConn{Conn: server}, asker)
	}()
	reply, err := bufio.NewReader(client).ReadBytes('\n')
	if err != nil {
		t.Fatalf("read refusal: %v", err)
	}
	var answer contracts.ApprovalAnswer
	if err := json.Unmarshal(reply, &answer); err != nil {
		t.Fatalf("refusal %q is not an approval answer: %v", reply, err)
	}
	if answer.Refusal != contracts.RefusalUnclassified || answer.Allowed() {
		t.Fatalf("refusal = %q (allowed %v), want unclassified", answer.Refusal, answer.Allowed())
	}
	if err := <-served; !errors.Is(err, errClearRefused) {
		t.Fatalf("serveRequest error = %v, want the clearing failure", err)
	}
}
