package contracts

import "errors"

var (
	// ErrConnectorNotFound reports that the service holds nothing under the
	// path or the value given. A plugin returns it wrapped.
	ErrConnectorNotFound = errors.New("the connector's service holds nothing there")
	// ErrConnectorUnauthorized reports that the service refused the
	// instance's credential: the operator signs in again. A plugin returns it
	// wrapped.
	ErrConnectorUnauthorized = errors.New("the connector's service refused the credential")
	// ErrConnectorForbidden reports that the credential lacks a permission
	// the call needs. A plugin returns it wrapped.
	ErrConnectorForbidden = errors.New("the connector's credential lacks a permission this call needs")
	// ErrConnectorUnsent reports a write that failed before anything left the
	// machine. A plugin wraps it so the host journals the write as never sent;
	// a failed write without it counts as having reached the service.
	ErrConnectorUnsent = errors.New("the write failed before anything reached the service")
	// ErrConnectorTooLarge reports a stream or a local source past its cap,
	// data whose JSON encoding is past MaxDataBytes, or a call whose cap lies
	// outside 1 to the operation's MaxBytes.
	ErrConnectorTooLarge = errors.New("larger than the cap of this operation")
	// ErrMissingParam reports a call without a parameter its operation
	// requires, or with a required scoped path at the root of the instance.
	// [ConnectorInstance.Run] never sees a [ParamLocalSink], which the host
	// owns, so the host checks a required sink itself.
	ErrMissingParam = errors.New("the call lacks a required parameter")
	// ErrUnknownOperation reports an operation the connector does not
	// declare.
	ErrUnknownOperation = errors.New("the connector declares no such operation")
	// ErrUnknownConnectorKind reports a kind the connector does not declare.
	ErrUnknownConnectorKind = errors.New("the connector declares no such kind")
	// ErrWrongInstance reports a call whose target is not the instance it was
	// run on.
	ErrWrongInstance = errors.New("the call targets another instance")
	// ErrUndeclaredStream reports an operation that returned a stream
	// without declaring Stream. The host closes the stream unread.
	ErrUndeclaredStream = errors.New("the operation returned a stream it does not declare")
)

// Reasons [ValidateFamily] refuses the family of a connector the host is about
// to register.
var (
	// ErrReservedFamily reports a family that is a verb family of the host
	// itself, such as session or approve.
	ErrReservedFamily = errors.New("the family is a verb family of the host")
	// ErrFamilyTaken reports a family another registered connector already
	// declares. The host registers the first and refuses the next.
	ErrFamilyTaken = errors.New("another connector already declares this family")
)

// Reasons a connector declaration is refused, each wrapped in a
// [*ConnectorDeclarationError] by [Connector.Validate].
var (
	// ErrDuplicateDeclaration reports two operations, parameters, kinds or
	// settings of one name.
	ErrDuplicateDeclaration = errors.New("declared twice")
	// ErrMissingHelp reports an operation, a parameter or a kind without a
	// help key.
	ErrMissingHelp = errors.New("no help key")
	// ErrMissingRun reports an operation bound to no function, or a connector
	// with no factory.
	ErrMissingRun = errors.New("no function")
	// ErrUnknownEffect reports an effect outside the closed set.
	ErrUnknownEffect = errors.New("effect is none of read, write, send and admin")
	// ErrUnknownParamRole reports a parameter role outside the closed set.
	ErrUnknownParamRole = errors.New("parameter role is none of target, scoped_path, local_source, local_sink and value")
	// ErrReservedOperation reports an operation named like a verb the host
	// gives every family itself, one of [ReservedOperations].
	ErrReservedOperation = errors.New("the operation name is a verb the host gives every family")
	// ErrReservedSetting reports a setting keyed like a flag of the host's add
	// verb, one of [ReservedSettings].
	ErrReservedSetting = errors.New("the setting key is a flag of the host's add verb")
	// ErrReservedParam reports a parameter named json, which the host keeps
	// for its machine output flag.
	ErrReservedParam = errors.New("json is reserved for the host")
	// ErrTargetCount reports an operation that does not declare exactly one
	// target, or declares it optional.
	ErrTargetCount = errors.New("an operation declares exactly one required target")
	// ErrWriteWithoutScopedPath reports a write that names no scoped path, so
	// no folder rule could bound it.
	ErrWriteWithoutScopedPath = errors.New("a write declares at least one required scoped path")
	// ErrSinkWithoutStream reports a local sink on an operation that returns
	// no stream, or more than one sink.
	ErrSinkWithoutStream = errors.New("a local sink needs a stream, and an operation has one at most")
	// ErrMissingSizeCap reports an operation that streams or reads a local
	// source without a positive MaxBytes, or declares one it never uses.
	ErrMissingSizeCap = errors.New("MaxBytes is positive exactly when the operation streams or reads a local source")
	// ErrInvalidDataCap reports an operation whose MaxDataBytes is negative.
	ErrInvalidDataCap = errors.New("MaxDataBytes is zero, for the default, or positive")
	// ErrSizeCapTooLarge reports a MaxBytes above [MaxOperationBytes] or a
	// MaxDataBytes above [MaxOperationDataBytes].
	ErrSizeCapTooLarge = errors.New("a size cap is above its ceiling: 1 GiB for MaxBytes, 16 MiB for MaxDataBytes")
	// ErrReadWithLocalSource reports a read that declares a local source:
	// sending a file of the worktree changes the service, so it is a write
	// and is put to the operator.
	ErrReadWithLocalSource = errors.New("a read declares no local source: sending a file is a write")
	// ErrNoConnectorKind reports a connector that declares no kind.
	ErrNoConnectorKind = errors.New("a connector declares at least one kind")
	// ErrSignInMismatch reports a kind whose sign in does not match what it
	// declares: secrets on a kind that needs none, no secret on a keys kind,
	// an OAuth endpoint that is incomplete or not https, an interactive kind
	// without its function, a setting under the reserved key of the access
	// token, a sign in only setting that is not a secret of an interactive
	// kind, or a linked kind that is not interactive or declares a secret.
	ErrSignInMismatch = errors.New("the sign in does not match the settings declared")
)

// ConnectorDeclarationError reports a connector declaration that
// [Connector.Validate] refuses. Kind, Operation and Param name where the fault
// is, empty when it is not there, and Err is the reason, one of the
// declaration sentinels or [ErrInvalidConnectorWord]. Match the reason with
// errors.Is, and the location with errors.AsType.
type ConnectorDeclarationError struct {
	Kind      string
	Operation string
	Param     string
	Err       error
}

// Error names where the fault is, then the reason.
func (e *ConnectorDeclarationError) Error() string {
	where := "connector"
	if e.Kind != "" {
		where += " kind " + e.Kind
	}
	if e.Operation != "" {
		where += " operation " + e.Operation
	}
	if e.Param != "" {
		where += " param " + e.Param
	}
	return where + ": " + e.Err.Error()
}

// Unwrap returns the reason.
func (e *ConnectorDeclarationError) Unwrap() error { return e.Err }
