package contracts

import "context"

type principalKey struct{}

// WithPrincipal marks a context as carrying who is asking.
func WithPrincipal(ctx context.Context, principal string) context.Context {
	if principal == "" {
		return ctx
	}
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFrom returns the principal a context carries, empty when none does.
func PrincipalFrom(ctx context.Context) string {
	if principal, isString := ctx.Value(principalKey{}).(string); isString {
		return principal
	}
	return ""
}
