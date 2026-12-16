// Package approvalsock carries one tool approval between the hook a CLI agent spawns and the backend process that asks the daemon about it, over a Unix domain socket on the same machine.
package approvalsock

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

// EnvApprovalSocket names the environment variable that carries the socket path from the backend to the hook it spawns.
const EnvApprovalSocket = "HERRSCHER_APPROVAL_SOCKET"

// MaxConcurrentConnections bounds how many connections Serve answers at once.
const MaxConcurrentConnections = 16

const (
	maxMessageBytes              = 64 << 10
	messageDeadline              = 5 * time.Second
	readAfterFailedWriteDeadline = messageDeadline
	probeTimeout                 = time.Second
	minAcceptDelay               = 5 * time.Millisecond
	maxAcceptDelay               = time.Second
	backoffFactor                = 2
)

const answerDeadline = 10 * time.Minute

type answerDeadlineKey struct{}

func withAnswerDeadline(ctx context.Context, deadline time.Duration) context.Context {
	return context.WithValue(ctx, answerDeadlineKey{}, deadline)
}

func answerDeadlineOf(ctx context.Context) time.Duration {
	if deadline, ok := ctx.Value(answerDeadlineKey{}).(time.Duration); ok {
		return deadline
	}
	return answerDeadline
}

var (
	// ErrNoAsker is returned by Serve when it is given no asker to answer with.
	ErrNoAsker = errors.New("no approval asker to answer with")
	// ErrNoErrorHandler is returned by Serve when it is given no WithErrorHandler, so that no connection failure could go unseen.
	ErrNoErrorHandler = errors.New("no error handler to report connection errors to")
	// ErrInsecureDirectory is returned when the directory of the socket is not a directory owned by the current user with mode 0700.
	ErrInsecureDirectory = errors.New("approval socket directory is not private to this user")
	// ErrPathInUse is returned by Serve when the socket path holds something other than a stale socket, or a socket that still answers.
	ErrPathInUse = errors.New("approval socket path is held by something other than a stale socket")
	// ErrDirectoryChanged is returned by Serve when the directory of the socket was replaced while the socket was being created.
	ErrDirectoryChanged = errors.New("approval socket directory changed while the socket was created")
	// ErrMissingRequestID is returned by Ask when the request has an empty ID, so no answer could be matched to it.
	ErrMissingRequestID = errors.New("approval request has no ID")
	// ErrRequestTooLarge is returned when a message exceeds 64 KiB.
	ErrRequestTooLarge = errors.New("approval message exceeds its size bound")
	// ErrAnswerMismatch is returned by Ask when the answer carries another ID than the request it answers.
	ErrAnswerMismatch = errors.New("approval answer does not match its request")
	// ErrUnreadableAnswer is returned by Ask when the answer line is not one JSON object that decodes as an approval answer, or when it exceeds 64 KiB.
	ErrUnreadableAnswer = errors.New("approval answer is unreadable")
	// ErrForeignPeer is returned by Ask when the process listening on the socket does not run as the current user.
	ErrForeignPeer = errors.New("approval socket is answered by another user")
	// ErrBusy is the cause Serve reports for a connection refused because MaxConcurrentConnections are already being answered.
	ErrBusy = errors.New("approval socket is answering the maximum number of connections")
	// ErrReportsDropped is the cause of a ReportsDroppedError.
	ErrReportsDropped = errors.New("approval connection errors were dropped while the error handler was busy")
	// ErrProtocolMismatch is returned when a request or an answer speaks an approval protocol version other than the one this module speaks.
	ErrProtocolMismatch = errors.New("approval socket speaks another protocol version")
)

// Op names the step of a connection that failed.
type Op string

const (
	// OpAccept is a failed accept on the socket.
	OpAccept Op = "accept"
	// OpRead is a request that could not be read or decoded.
	OpRead Op = "read"
	// OpAnswer is an answer that could not be encoded or written.
	OpAnswer Op = "answer"
	// OpClose is a connection that failed to close.
	OpClose Op = "close"
	// OpBusy is a connection refused because MaxConcurrentConnections are taken.
	OpBusy Op = "busy"
)

// ConnectionError reports a failure that Serve met on one connection, or on its accept loop.
type ConnectionError struct {
	Op  Op
	Err error
}

// Error renders the operation and its cause.
func (e *ConnectionError) Error() string {
	return fmt.Sprintf("approval connection %s: %v", e.Op, e.Err)
}

// Unwrap returns the cause of the failure.
func (e *ConnectionError) Unwrap() error {
	return e.Err
}

// ReportsDroppedError reports how many failures could not be queued for the error handler, because the handler was still busy with earlier ones.
type ReportsDroppedError struct {
	Count uint64
}

// Error renders the number of dropped failures.
func (e *ReportsDroppedError) Error() string {
	return fmt.Sprintf("%d approval connection errors dropped while the error handler was busy", e.Count)
}

// Unwrap returns ErrReportsDropped.
func (e *ReportsDroppedError) Unwrap() error {
	return ErrReportsDropped
}

// Option tunes Serve.
type Option func(*serveSettings)

type serveSettings struct {
	report func(error)
}

// WithErrorHandler sends every failure that ends a connection, every refused connection and every failed accept to report as a *ConnectionError.
func WithErrorHandler(report func(error)) Option {
	return func(settings *serveSettings) {
		settings.report = report
	}
}

// Serve listens on the Unix socket at path and answers each approval request with asker, until ctx ends.
func Serve(ctx context.Context, path string, asker contracts.ApprovalAsker, opts ...Option) error {
	if asker == nil {
		return ErrNoAsker
	}
	var settings serveSettings
	for _, apply := range opts {
		apply(&settings)
	}
	if settings.report == nil {
		return ErrNoErrorHandler
	}
	directory, err := checkPrivateDirectory(filepath.Dir(path))
	if err != nil {
		return err
	}
	listener, err := bindSocket(ctx, path, directory)
	if err != nil {
		return err
	}
	return serveListener(ctx, listener, asker, settings.report)
}

// Ask sends req to the approval socket at path and waits for its answer.
func Ask(ctx context.Context, path string, req contracts.ApprovalRequest) (contracts.ApprovalAnswer, error) {
	if req.ID == "" {
		return contracts.ApprovalAnswer{}, ErrMissingRequestID
	}
	if _, err := checkPrivateDirectory(filepath.Dir(path)); err != nil {
		return contracts.ApprovalAnswer{}, err
	}
	req.Protocol = protocol.Version
	line, err := encodeLine(req)
	if err != nil {
		return contracts.ApprovalAnswer{}, err
	}
	if len(line) > maxMessageBytes {
		return contracts.ApprovalAnswer{}, fmt.Errorf("%w: request is %d bytes", ErrRequestTooLarge, len(line))
	}
	var dialer net.Dialer
	connection, err := dialer.DialContext(ctx, "unix", path)
	if err != nil {
		return contracts.ApprovalAnswer{}, fmt.Errorf("dial approval socket: %w", err)
	}
	var closeErr error
	closeOnce := sync.OnceFunc(func() { closeErr = connection.Close() })
	answer, exchangeErr := exchange(ctx, connection, closeOnce, line, req.ID)
	closeOnce()
	if joined := errors.Join(exchangeErr, connectionError(OpClose, closeErr)); joined != nil {
		return contracts.ApprovalAnswer{}, joined
	}
	return answer, nil
}

func serveListener(ctx context.Context, listener net.Listener, asker contracts.ApprovalAsker, report func(error)) error {
	closed := make(chan error, 1)
	stopOnCancel := context.AfterFunc(ctx, func() { closed <- listener.Close() })
	var connections sync.WaitGroup
	slots := make(chan struct{}, MaxConcurrentConnections)
	failures := newReporter()
	delivered := make(chan struct{})
	go func() {
		failures.deliver(report)
		close(delivered)
	}()
	acceptErr := acceptConnections(ctx, listener, asker, failures, slots, &connections)
	var closeErr error
	if stopOnCancel() {
		closeErr = listener.Close()
	} else {
		closeErr = <-closed
	}
	connections.Wait()
	close(failures.queue)
	<-delivered
	if ctx.Err() != nil {
		return closeErr
	}
	return errors.Join(acceptErr, closeErr)
}

func acceptConnections(ctx context.Context, listener net.Listener, asker contracts.ApprovalAsker, failures *reporter, slots chan struct{}, connections *sync.WaitGroup) error {
	var delay time.Duration
	for {
		connection, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return fmt.Errorf("accept on approval socket: %w", err)
			}
			failures.send(&ConnectionError{Op: OpAccept, Err: err})
			delay = nextAcceptDelay(delay)
			if !pause(ctx, delay) {
				return nil
			}
			continue
		}
		delay = 0
		select {
		case slots <- struct{}{}:
			connections.Go(func() { answerConnection(ctx, connection, asker, failures, slots) })
		default:
			failures.send(refuseBusy(connection))
		}
	}
}

func refuseBusy(connection net.Conn) error {
	return errors.Join(connectionError(OpBusy, ErrBusy), refuse(connection, "", contracts.RefusalTooMany), closeConnection(connection))
}

func refuse(connection net.Conn, requestID string, refusal contracts.ApprovalRefusal) error {
	return connectionError(OpAnswer, writeRefusal(connection, requestID, refusal))
}

func writeRefusal(connection net.Conn, requestID string, refusal contracts.ApprovalRefusal) error {
	answer, err := contracts.RefusedAnswer(requestID, refusal)
	if err != nil {
		return err
	}
	answer.Protocol = protocol.Version
	return writeMessage(connection, answer)
}

func answerConnection(ctx context.Context, connection net.Conn, asker contracts.ApprovalAsker, failures *reporter, slots <-chan struct{}) {
	err := serveRequest(ctx, connection, asker)
	<-slots
	if err != nil {
		failures.send(err)
	}
}

func serveRequest(ctx context.Context, connection net.Conn, asker contracts.ApprovalAsker) error {
	request, refusal, err := readRequest(connection)
	if err != nil {
		return errors.Join(err, refuse(connection, "", refusal), closeConnection(connection))
	}
	if err = connection.SetReadDeadline(time.Time{}); err != nil {
		return errors.Join(connectionError(OpRead, fmt.Errorf("clear read deadline: %w", err)), refuse(connection, request.ID, contracts.RefusalUnclassified), closeConnection(connection))
	}
	return answerRequest(ctx, connection, asker, request)
}

func answerRequest(ctx context.Context, connection net.Conn, asker contracts.ApprovalAsker, request contracts.ApprovalRequest) error {
	askCtx, cancel := context.WithTimeout(ctx, answerDeadlineOf(ctx))
	defer cancel()
	var gate sync.Mutex
	var left bool
	departed := make(chan error, 1)
	go func() {
		departed <- readUntilDeparture(connection, func() {
			gate.Lock()
			defer gate.Unlock()
			left = true
			cancel()
		})
	}()
	answer := asker(askCtx, request)
	gate.Lock()
	var writeErr error
	if !left {
		writeErr = writeVerdict(ctx, askCtx, connection, request.ID, answer)
	}
	gate.Unlock()
	err := connectionError(OpAnswer, writeErr)
	err = errors.Join(err, closeConnection(connection))
	return errors.Join(err, <-departed)
}

func writeVerdict(ctx, askCtx context.Context, connection net.Conn, requestID string, answer contracts.ApprovalAnswer) error {
	switch {
	case askCtx.Err() == nil:
		answer.Protocol = protocol.Version
		return writeMessage(connection, answer)
	case ctx.Err() != nil:
		return writeRefusal(connection, requestID, contracts.RefusalCancelled)
	}
	return writeRefusal(connection, requestID, contracts.RefusalDeadline)
}

func readUntilDeparture(connection net.Conn, depart func()) error {
	defer depart()
	var scratch [1]byte
	for {
		if _, err := connection.Read(scratch[:]); err != nil {
			return departureError(err)
		}
	}
}

func departureError(err error) error {
	if errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF) || errors.Is(err, syscall.ECONNRESET) {
		return nil
	}
	return connectionError(OpRead, fmt.Errorf("watch approval client: %w", err))
}

func exchange(ctx context.Context, connection net.Conn, closeOnce func(), line []byte, requestID string) (contracts.ApprovalAnswer, error) {
	if err := checkPeer(connection); err != nil {
		return contracts.ApprovalAnswer{}, err
	}
	stopOnCancel := context.AfterFunc(ctx, closeOnce)
	answer, err := roundTrip(connection, line, requestID)
	if stopOnCancel() {
		return answer, err
	}
	return contracts.ApprovalAnswer{}, interrupted(ctx, err)
}

func roundTrip(connection net.Conn, line []byte, requestID string) (contracts.ApprovalAnswer, error) {
	writeErr := writeLine(connection, line)
	if errors.Is(writeErr, os.ErrDeadlineExceeded) {
		return contracts.ApprovalAnswer{}, writeErr
	}
	if writeErr != nil {
		if err := connection.SetReadDeadline(time.Now().Add(readAfterFailedWriteDeadline)); err != nil {
			return contracts.ApprovalAnswer{}, errors.Join(writeErr, fmt.Errorf("set approval read deadline: %w", err))
		}
	}
	answer, err := readAnswer(connection)
	if err != nil {
		return contracts.ApprovalAnswer{}, errors.Join(writeErr, err)
	}
	if answer.Refusal != "" {
		return answer, nil
	}
	if writeErr != nil {
		return contracts.ApprovalAnswer{}, writeErr
	}
	if answer.ID != requestID {
		return contracts.ApprovalAnswer{}, ErrAnswerMismatch
	}
	return answer, nil
}

func readAnswer(connection net.Conn) (contracts.ApprovalAnswer, error) {
	answerLine, err := readAnswerLine(connection)
	if err != nil {
		return contracts.ApprovalAnswer{}, err
	}
	if err := requireObject(answerLine); err != nil {
		return contracts.ApprovalAnswer{}, err
	}
	var answer contracts.ApprovalAnswer
	if err := json.Unmarshal(answerLine, &answer); err != nil {
		return contracts.ApprovalAnswer{}, decodeAnswerError(err)
	}
	if answer.Protocol != protocol.Version {
		return contracts.ApprovalAnswer{}, ErrProtocolMismatch
	}
	if _, err := contracts.ParseApprovalDecision(string(answer.Decision)); err != nil {
		return contracts.ApprovalAnswer{}, fmt.Errorf("read approval answer: %w", err)
	}
	return answer, nil
}

func readAnswerLine(connection net.Conn) ([]byte, error) {
	answerLine, err := readLine(connection)
	if errors.Is(err, ErrRequestTooLarge) {
		return nil, fmt.Errorf("%w: the answer exceeds %d bytes", ErrUnreadableAnswer, maxMessageBytes)
	}
	return answerLine, err
}

func requireObject(answerLine []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(answerLine), []byte("{")) {
		return fmt.Errorf("%w: the answer is not a JSON object", ErrUnreadableAnswer)
	}
	return nil
}

func decodeAnswerError(err error) error {
	if errors.Is(err, contracts.ErrInvalidDecision) {
		return fmt.Errorf("read approval answer: %w", err)
	}
	return fmt.Errorf("%w: the answer is not an approval answer", ErrUnreadableAnswer)
}

func interrupted(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("wait for approval answer: %w", ctxErr)
	}
	return err
}

func readRequest(connection net.Conn) (contracts.ApprovalRequest, contracts.ApprovalRefusal, error) {
	var request contracts.ApprovalRequest
	if err := connection.SetReadDeadline(time.Now().Add(messageDeadline)); err != nil {
		return request, contracts.RefusalUnclassified, connectionError(OpRead, fmt.Errorf("set approval read deadline: %w", err))
	}
	line, err := readLine(connection)
	if err != nil {
		return request, refusalForUnreadRequest(err), connectionError(OpRead, err)
	}
	if err := json.Unmarshal(line, &request); err != nil {
		return request, contracts.RefusalInvalid, connectionError(OpRead, fmt.Errorf("decode approval request: %w", err))
	}
	if request.Protocol != protocol.Version {
		return request, contracts.RefusalInvalid, connectionError(OpRead, ErrProtocolMismatch)
	}
	return request, "", nil
}

func refusalForUnreadRequest(err error) contracts.ApprovalRefusal {
	switch {
	case errors.Is(err, ErrRequestTooLarge):
		return contracts.RefusalTooLarge
	case errors.Is(err, os.ErrDeadlineExceeded):
		return contracts.RefusalDeadline
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return contracts.RefusalStreamClosed
	}
	return contracts.RefusalUnclassified
}

func readLine(reader io.Reader) ([]byte, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(nil, maxMessageBytes)
	if scanner.Scan() {
		return scanner.Bytes(), nil
	}
	err := scanner.Err()
	if errors.Is(err, bufio.ErrTooLong) {
		return nil, ErrRequestTooLarge
	}
	if err == nil {
		err = io.ErrUnexpectedEOF
	}
	return nil, fmt.Errorf("read approval message: %w", err)
}

func encodeLine(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode approval message: %w", err)
	}
	return append(encoded, '\n'), nil
}

func writeMessage(connection net.Conn, value any) error {
	line, err := encodeLine(value)
	if err != nil {
		return err
	}
	return writeLine(connection, line)
}

func writeLine(connection net.Conn, line []byte) error {
	if err := connection.SetWriteDeadline(time.Now().Add(messageDeadline)); err != nil {
		return fmt.Errorf("set approval write deadline: %w", err)
	}
	if _, err := connection.Write(line); err != nil {
		return fmt.Errorf("write approval message: %w", err)
	}
	return nil
}

func closeConnection(connection net.Conn) error {
	return connectionError(OpClose, connection.Close())
}

func connectionError(operation Op, err error) error {
	if err == nil {
		return nil
	}
	return &ConnectionError{Op: operation, Err: err}
}
