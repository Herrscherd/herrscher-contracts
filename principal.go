package contracts

import "context"

type principalKey struct{}

type principalGroupsKey struct{}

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

// WithPrincipalGroups attaches the opaque group names the principal belongs to, copied.
func WithPrincipalGroups(ctx context.Context, groups []string) context.Context {
	if len(groups) == 0 {
		return ctx
	}
	return context.WithValue(ctx, principalGroupsKey{}, append([]string(nil), groups...))
}

// PrincipalGroupsFrom returns a copy of the principal's groups, nil when none are attached.
func PrincipalGroupsFrom(ctx context.Context) []string {
	groups, isSlice := ctx.Value(principalGroupsKey{}).([]string)
	if !isSlice {
		return nil
	}
	return append([]string(nil), groups...)
}
