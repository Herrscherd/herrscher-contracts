package contracts

import (
	"errors"
	"slices"
)

// QueueOp is what a queue event says happened to one message waiting in a session's queue.
type QueueOp string

// The operations a queue event may carry.
const (
	QueueAdded   QueueOp = "added"
	QueueTaken   QueueOp = "taken"
	QueueDropped QueueOp = "dropped"
	QueueEdited  QueueOp = "edited"
)

// ErrInvalidQueueOp is returned for text, or a value, that names no queue operation.
var ErrInvalidQueueOp = errors.New("unknown queue operation")

// QueueOps lists every operation a queue event may carry, in declaration order.
func QueueOps() []QueueOp {
	return []QueueOp{QueueAdded, QueueTaken, QueueDropped, QueueEdited}
}

// ParseQueueOp reads an operation from its text form.
func ParseQueueOp(text string) (QueueOp, error) {
	if op := QueueOp(text); slices.Contains(QueueOps(), op) {
		return op, nil
	}
	return "", ErrInvalidQueueOp
}

// MarshalText writes the text form of the operation.
func (o QueueOp) MarshalText() ([]byte, error) {
	if !slices.Contains(QueueOps(), o) {
		return nil, ErrInvalidQueueOp
	}
	return []byte(o), nil
}

// UnmarshalText reads the text form of an operation, as [ParseQueueOp] does.
func (o *QueueOp) UnmarshalText(text []byte) error {
	parsed, err := ParseQueueOp(string(text))
	if err != nil {
		return err
	}
	*o = parsed
	return nil
}
