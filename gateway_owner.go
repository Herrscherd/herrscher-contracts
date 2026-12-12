package contracts

// OwnerDeclarer is the optional port of a gateway that names the identity of the person who runs it, such as chat:189234; the host links that identity to its local person the first time it acts, unless it already belongs to someone else.
type OwnerDeclarer interface {
	OwnerIdentity() string
}

// OwnerIdentityOf returns the owner identity a gateway declares, looking through any wrapper that names the gateway it wraps with an Unwrap method.
func OwnerIdentityOf(gateway Gateway) string {
	declarer, ok := innermostGateway(gateway).(OwnerDeclarer)
	if !ok {
		return ""
	}
	return declarer.OwnerIdentity()
}
