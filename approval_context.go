package contracts

import "context"

type approvalAskerKey struct{}

// ApprovalAsker asks the daemon for one tool approval and waits for the answer.
type ApprovalAsker func(ctx context.Context, req ApprovalRequest) ApprovalAnswer

// WithApprovalAsker returns a context that carries asker for the turn it is passed to.
func WithApprovalAsker(ctx context.Context, asker ApprovalAsker) context.Context {
	return context.WithValue(ctx, approvalAskerKey{}, asker)
}

// ApprovalAskerFrom returns the asker a context carries.
func ApprovalAskerFrom(ctx context.Context) (ApprovalAsker, bool) {
	asker, isAsker := ctx.Value(approvalAskerKey{}).(ApprovalAsker)
	return asker, isAsker && asker != nil
}
