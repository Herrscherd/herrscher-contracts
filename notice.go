package contracts

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"unicode/utf8"
)

// Code names one message a human reads: the host emits the code and its arguments, and each gateway or front end renders the text in the language it serves.
type Code uint16

const (
	// CodeSessionNotFound reports that no session carries the name Name.
	CodeSessionNotFound Code = iota + 1
	// CodeSessionExists reports that a session named Name already exists.
	CodeSessionExists
	// CodeUnknownAgent reports that no agent is named Name.
	CodeUnknownAgent
	// CodeSessionCreated reports that the session Name was created and is live.
	CodeSessionCreated
	// CodeSessionClosed reports that the session Name was closed.
	CodeSessionClosed
	// CodeUnexpected reports a failure that has no code of its own.
	CodeUnexpected
	// CodeSettingInvalid reports that the setting Setting holds the value Value, which it does not accept.
	CodeSettingInvalid
	// CodeSettingMissing reports that the settings named in Settings must be set.
	CodeSettingMissing
	// CodeNodeMerged reports that a node is folded into an umbrella and must be detached before it can be restored.
	CodeNodeMerged
	// CodeCompactUnavailable reports that a context compaction cannot run.
	CodeCompactUnavailable
	// CodeCompacted reports that the context of the session was compacted.
	CodeCompacted
	// CodeAddressPlaintextRefused reports that a plaintext connection to Address was refused, because Address is not a loopback address and TLS is not set.
	CodeAddressPlaintextRefused
	// CodeCompactTimeoutInvalid reports that the compaction timeout is not a positive duration.
	CodeCompactTimeoutInvalid
	// CodeCompactInstructionRefused reports that the backend cannot take an instruction for a compaction.
	CodeCompactInstructionRefused
	// CodeCompactNoThread reports that no turn has run yet, so there is no context to compact.
	CodeCompactNoThread
	// CodeSessionLimit reports that no session can be created because Count sessions already run.
	CodeSessionLimit
	// CodeNoHome reports that a session cannot be created before a home channel is set.
	CodeNoHome
	// CodeNoHostRegistered reports that a remote host is requested but none is registered.
	CodeNoHostRegistered
	// CodeServiceControlUnavailable reports that the host cannot control its own service.
	CodeServiceControlUnavailable
	// CodeModelRequired reports that a session under the gateway-only route policy names no model.
	CodeModelRequired
	// CodeExplicitCmdRefused reports that a session names a cmd under the gateway-only route policy.
	CodeExplicitCmdRefused
	// CodeInvalidValue reports that the value Value is malformed or out of range for the field Field.
	CodeInvalidValue
	// CodeSharedAgent reports that the agent Agent cannot run in a session that shares the main checkout.
	CodeSharedAgent
	// CodeUnknownApprovalMode reports that the approval mode Mode is not one the host knows, and that Modes lists the modes it knows.
	CodeUnknownApprovalMode
	// CodeAgentExists reports that an agent named Name already exists.
	CodeAgentExists
	// CodeAgentInvalidName reports that Name is not a usable agent name.
	CodeAgentInvalidName
	// CodeAgentNotFound reports that no agent is named Name.
	CodeAgentNotFound
	// CodeUnsupportedHomeType reports that the home channel kind Type cannot host sessions.
	CodeUnsupportedHomeType
	// CodeEntityNotFound reports that no Kind named Name exists.
	CodeEntityNotFound
	// CodeEntityUnknown reports that Name is not a known Kind.
	CodeEntityUnknown
	// CodeScheduleNotFound reports that no schedule is named Name.
	CodeScheduleNotFound
	// CodeChannelKindUnder reports that the channel Channel has the kind Kind, which cannot hold an under placement, and that Kinds lists the kinds that can.
	CodeChannelKindUnder
	// CodeChannelKindHome reports that the channel Channel has the kind Kind, which cannot be the home, and that Kinds lists the kinds that can.
	CodeChannelKindHome
	// CodeInvalidValueHint reports that the value Value is malformed or out of range for the field Field, and that Hint says why.
	CodeInvalidValueHint
	// CodeSessionCloseDirty reports that the session Name was not closed, because its worktree holds uncommitted changes.
	CodeSessionCloseDirty
	// CodeHealthConnected reports that the account is logged in and answered the check.
	CodeHealthConnected
	// CodeHealthSignedInAs reports that the service answered as the identity Name, such as a bot name.
	CodeHealthSignedInAs
	// CodeHealthNotLoggedIn reports that the account is not logged in.
	CodeHealthNotLoggedIn
	// CodeHealthRateLimited reports that the vendor answered with a rate limit.
	CodeHealthRateLimited
	// CodeHealthCredentialsRefused reports that the service refused the credentials it was given.
	CodeHealthCredentialsRefused
	// CodeHealthUnreachable reports that the service could not be reached.
	CodeHealthUnreachable
	// CodeHealthEnvMissing reports that the environment variable Name is not set.
	CodeHealthEnvMissing
	// CodeHealthRemedyRun tells the operator to run the command Command, shown as it is.
	CodeHealthRemedyRun
	// CodeHealthRemedyEnvRestart tells the operator to add the variable Name to the service environment and restart the service.
	CodeHealthRemedyEnvRestart
	// CodeAccountFallback reports that a new session starts on To instead of From, whose quota is spent.
	CodeAccountFallback
	// CodeAccountNoQuota reports that no account of Backend has quota left, so the session keeps Account.
	CodeAccountNoQuota
	// CodeTurnInterrupted reports a session turn that ended without a reply.
	CodeTurnInterrupted
	// CodeResumeLost reports that the earlier conversation of the session could not be resumed, so the turn runs on a new session without its context.
	CodeResumeLost
	// CodeHealthRepoAccessUnreadable reports that the permission on the repository Repo could not be read.
	CodeHealthRepoAccessUnreadable
	// CodeProjectNotFound reports that no project is named Name.
	CodeProjectNotFound
	// CodeProjectExists reports that a project named Name already exists.
	CodeProjectExists
	// CodeRepoNotInProject reports that the repository Repo does not belong to the project Project.
	CodeRepoNotInProject
	// CodeRepoAmbiguous reports that the project Project has several repositories, so Repos must be chosen one of them.
	CodeRepoAmbiguous
	// CodeRepoNotFound reports that no repository is named Name in the workspace.
	CodeRepoNotFound
	// CodeMCPSignInRequired reports that the turn waits until the OAuth MCP server Name is signed in again, and that Command signs it in.
	CodeMCPSignInRequired
	// CodeMCPSignInExpired reports that the OAuth MCP servers Names were not signed in again in time, so the turn was cancelled.
	CodeMCPSignInExpired
	// CodeTurnTokenCeiling reports that the turn was interrupted at the token ceiling after Spent tokens, Margin being the headroom it had left.
	CodeTurnTokenCeiling
	// CodeConnectorSignIn reports that a session asked to connect the instance Instance of the connector family Family, of kind Kind, and that the operator must sign in at Link.
	CodeConnectorSignIn
	// CodeConnectorSignInOAuth reports that a session asked to connect the instance Instance of the connector family Family, of kind Kind, and that the operator must sign in at Link through the provider's OAuth page.
	CodeConnectorSignInOAuth
	// CodeConnectorSignInLinkStays reports that the sign in of the instance Instance of the family Family ended, but the message that carried its link could not be removed.
	CodeConnectorSignInLinkStays
	// CodeConnectorReconnect reports that the provider refused to renew the access of the instance Instance of the family Family, of kind Kind, which must be signed in again.
	CodeConnectorReconnect
	// CodeSessionPRMerged reports that the pull request of the session Name was merged, Number being its number, and Title, when known, its title.
	CodeSessionPRMerged
	// CodeSessionPRClosed reports that the pull request of the session Name was closed without merging, Number being its number.
	CodeSessionPRClosed
	// CodeSessionPrepareFailed reports that the session Name did not start because its remote host could not be prepared, Detail being the cause.
	CodeSessionPrepareFailed
	// CodeSessionLaunchFailed reports that the session Name did not start because its bridge could not be launched, Detail being the cause.
	CodeSessionLaunchFailed
	// CodeSelfToolsRefused reports that the session asked for the self tool call Subject and that the operator refused it, Detail being the reason.
	CodeSelfToolsRefused
	// CodeSelfToolsRanAsked reports that the session ran the self tool call Subject, allowed by the operator.
	CodeSelfToolsRanAsked
	// CodeSelfToolsRanSteward reports that the session ran the self tool call Subject as its steward.
	CodeSelfToolsRanSteward
	// CodeSelfToolsRanDirect reports that the session ran the self tool call Subject directly.
	CodeSelfToolsRanDirect
	// CodeSelfToolsFailedAsked reports that the session ran the self tool call Subject, allowed by the operator, and that it failed with Detail.
	CodeSelfToolsFailedAsked
	// CodeSelfToolsFailedSteward reports that the session ran the self tool call Subject as its steward, and that it failed with Detail.
	CodeSelfToolsFailedSteward
	// CodeSelfToolsFailedDirect reports that the session ran the self tool call Subject directly, and that it failed with Detail.
	CodeSelfToolsFailedDirect
	// CodeDaemonEnvRequested reports that the session asks the operator to set Key in the settings file of the daemon, Reason being the session's own explanation.
	CodeDaemonEnvRequested
	// CodeConnectorLinkUnrecorded reports that a sign in link was sent to the operator but its entry in the ledger of posts could not be written.
	CodeConnectorLinkUnrecorded
	// CodeOperatorLedgerUnreadable reports that the ledger of posts for the operator of the connector family Family is unreadable, so its sign in is refused.
	CodeOperatorLedgerUnreadable
	// CodeConnectorAddRequested reports that the session asks the operator to connect the instance Instance of the connector family Family, of kind Kind, and that Command connects it from a terminal.
	CodeConnectorAddRequested
	// CodeDaemonRestartResumed reports that the daemon is back after a restart the operator asked for, so the session carries on with its task.
	CodeDaemonRestartResumed
	// CodeSessionBannerWorktree reports the new session's greeting with its isolated worktree.
	CodeSessionBannerWorktree
	// CodeSessionBannerWorktreeModel greets a new session with its isolated worktree and the model it runs.
	CodeSessionBannerWorktreeModel
	// CodeSessionBannerShared greets a new session that runs on the main checkout.
	CodeSessionBannerShared
	// CodeSessionBannerSharedModel greets a new session that runs on the main checkout and the model it runs.
	CodeSessionBannerSharedModel
	// CodeSessionBannerNotGit greets a new session whose directory is not a git repository.
	CodeSessionBannerNotGit
	// CodeSessionBannerNotGitModel greets a new session whose directory is not a git repository and the model it runs.
	CodeSessionBannerNotGitModel
	// CodeSessionMCPProfile tells which MCP servers the profile of the session's role loads and which it leaves out.
	CodeSessionMCPProfile
	// CodeSessionMCPProfileKeptNone tells that the profile of the session's role loads no MCP server and which it leaves out.
	CodeSessionMCPProfileKeptNone
	// CodeSessionMCPProfileDroppedNone tells which MCP servers the profile of the session's role loads and that it leaves none out.
	CodeSessionMCPProfileDroppedNone
	// CodeSessionMCPProfileNone tells that the profile of the session's role loads and leaves out no MCP server.
	CodeSessionMCPProfileNone
	// CodeSessionBaseIgnored reports that the requested base was not applied to a session that has its own worktree.
	CodeSessionBaseIgnored
	// CodeSessionBaseIgnoredShared reports that the requested base is ignored because the session is shared.
	CodeSessionBaseIgnoredShared
	// CodeSessionWorkdirGone reports that the session Name is paused and its bridge did not start because its folder is gone, Detail giving the missing path.
	CodeSessionWorkdirGone
	// CodeSessionBannerNoRepoWorktree reports the greeting of a new session with no project and its isolated worktree.
	CodeSessionBannerNoRepoWorktree
	// CodeSessionBannerNoRepoWorktreeModel greets a new session with no project, its isolated worktree and the model it runs.
	CodeSessionBannerNoRepoWorktreeModel
	// CodeSessionBannerNoRepoShared greets a new session with no project that runs on the main checkout.
	CodeSessionBannerNoRepoShared
	// CodeSessionBannerNoRepoSharedModel greets a new session with no project that runs on the main checkout and the model it runs.
	CodeSessionBannerNoRepoSharedModel
	// CodeSessionBannerNoRepoNotGit greets a new session with no project whose directory is not a git repository.
	CodeSessionBannerNoRepoNotGit
	// CodeSessionBannerNoRepoNotGitModel greets a new session with no project whose directory is not a git repository and the model it runs.
	CodeSessionBannerNoRepoNotGitModel
	// CodeConnectorNotice relays the text a connector wrote for the operator, Text being that text in the operator language, at most 1000 characters.
	CodeConnectorNotice
	// CodeConnectorWithdrawStuck reports that the reminder of the instance Instance of the connector family Family could not be withdrawn after several refusals in a row, so it stays visible and is not posted again.
	CodeConnectorWithdrawStuck
	// CodeOperatorPostUndrawn reports that a post for the operator of the connector family Family could not be withdrawn after repeated refusals, and that the ledger no longer tracks it.
	CodeOperatorPostUndrawn
	// CodeMemoryRestored reports that the memory node Key was reactivated.
	CodeMemoryRestored
	// CodeSkillApproved reports that the skill Key is approved for sharing with the project's other agents.
	CodeSkillApproved
	// CodeSkillRevoked reports that the approval of the skill Key was cleared.
	CodeSkillRevoked
	// CodeProjectNoRepo reports that the project Name holds no repository yet, so no session can be placed in it.
	CodeProjectNoRepo
	// CodeSessionProjectSet reports that the session Name is now in the project Project.
	CodeSessionProjectSet
	// CodeAccessRefused reports that the host refused the access asked for, Reason being the refusal and the remedy that lifts it.
	CodeAccessRefused
	// CodeAgentVendorDown reports that the provider Vendor is down, so a new session of an agent starts on Model, the fallback model of the agent.
	CodeAgentVendorDown
	// CodeAgentFallbackDown reports that the provider Vendor is down and so is FallbackVendor, the provider of the fallback model, so a new session keeps the model of its agent.
	CodeAgentFallbackDown
	// CodeHealthInterfaceDeclaration reports that the plugin interface named by the check is left out: its ui.json is not a valid declaration.
	CodeHealthInterfaceDeclaration
	// CodeHealthInterfaceIcon reports that the plugin interface named by the check is left out: one of its icons is not a checked icon of the plugin.
	CodeHealthInterfaceIcon
	// CodeHealthInterfaceText reports that the plugin interface named by the check is left out: one of its texts is not a key of the plugin catalog.
	CodeHealthInterfaceText
	// CodeHealthInterfaceCatalog reports that the plugin interface named by the check is left out: the catalog of its plugin is unreadable or too large.
	CodeHealthInterfaceCatalog
	// CodeHealthInterfaceVerb reports that the plugin interface named by the check is left out: it runs or reads a verb that is not declared or that its plugin may not use.
	CodeHealthInterfaceVerb
	// CodeRequestNotWaiting reports that the tool request Request is no longer waiting for an answer: it was already answered or its deadline passed.
	CodeRequestNotWaiting
	// CodeChoiceRefused reports that the session Name did not take the choice made on it.
	CodeChoiceRefused
	// CodeSessionNotCheckpointable reports that the session Name has no checkpoints: it runs in no worktree of its own, is a scratch session, or runs on another host.
	CodeSessionNotCheckpointable
	// CodeApprovalPickMalformed reports that the session Name sent an answer to a tool request that does not read as one.
	CodeApprovalPickMalformed
	// CodeApprovalPickNotOwned reports that the session Name tried to answer a tool request that belongs to another session.
	CodeApprovalPickNotOwned
	// CodeApproveAskUnauthenticated reports that the caller does not hold the approval token of the session Name, so it cannot ask for an approval on its behalf.
	CodeApproveAskUnauthenticated
	// CodeMCPHeaderUnauthenticated reports that the caller does not hold the token of the session Name, so it cannot read the MCP headers on its behalf.
	CodeMCPHeaderUnauthenticated
	// CodeMCPHeaderNotYours reports that the MCP server Name is not an OAuth server of the session's person, or is not signed in, so it has no headers to give.
	CodeMCPHeaderNotYours
	// CodeMCPHeaderUnavailable reports that the provider of the OAuth MCP server Name did not answer in time, so no header is given.
	CodeMCPHeaderUnavailable
	// CodeMCPHeaderInsecure reports that the MCP server Name is reached over plain HTTP, which would receive the token, so no token is given to it.
	CodeMCPHeaderInsecure
	// CodeAccountTokenRefused reports that the backend refused the token of the connection Name, which has expired or was revoked, Command being the setup command of the backend.
	CodeAccountTokenRefused
	// CodeAccountTokenExhausted reports that the account of the connection Name has no quota left in its current window, so the session did not start.
	CodeAccountTokenExhausted
	// CodeHostOffline reports that the host Host, which answered its reachability check, no longer answers it.
	CodeHostOffline
	// CodeQuotaLow reports that the account Account of the backend Backend has used Percent percent of its quota in the current window.
	CodeQuotaLow
	// CodeSkillPending reports that the skill Key was learned and waits for its validation before it is shared.
	CodeSkillPending
	// CodeSessionChecksRed reports that the checks of the pull request Number of the session Name are red, Check being the name of the failed check, and Failed and Total, when known, the number of failed checks and of checks on the head commit.
	CodeSessionChecksRed
	// CodeMCPImportTracked reports that the MCP import from the file From was refused: git tracks it and the import did not trust it.
	CodeMCPImportTracked
	// CodeApprovalReminder reports that the approval Approval of the session Name still waits for an answer.
	CodeApprovalReminder
	// CodeMemoryCeiling reports that the process of the session Name was killed with SIGKILL after the kernel counted an out-of-memory kill in its cgroup, which sets no finite memory limit, Command being the command running when it was stopped and Host, when known, the host of the session.
	CodeMemoryCeiling
	// CodeMemoryCeilingLimit reports that the process of the session Name reached its memory limit Limit, in bytes, and was killed with SIGKILL after the kernel counted an out-of-memory kill in its cgroup, Command being the command running when it was stopped and Host, when known, the host of the session.
	CodeMemoryCeilingLimit
	// CodeHeldNoticesLost reports that Count notices held by the quiet window could not be delivered.
	CodeHeldNoticesLost
	// CodeIssueTaskUndelivered reports that the task of the issue Issue could not be delivered to its session after Count refusals in a row, so no session is opened for the issue again.
	CodeIssueTaskUndelivered
	// CodeNoticesUndelivered reports that Count notices could not be delivered because the gateway's queue was full.
	CodeNoticesUndelivered
	// CodeHostExists reports that a host named Name is already registered.
	CodeHostExists
	// CodeHostKeyMismatch reports that the key given for the host Host does not match the key the host presents.
	CodeHostKeyMismatch
	// CodeHostProvisionFailed reports that the host Host could not be provisioned; Reason is the cause.
	CodeHostProvisionFailed
	// CodeHostKeyStoreFailed reports that the host key could not be written to the known_hosts file Path; Reason is the cause.
	CodeHostKeyStoreFailed
	// CodeHostRegisterFailed reports that the host Host could not be recorded in the host registry; Reason is the cause.
	CodeHostRegisterFailed
	// CodeHostKeyWeak reports that the RSA host key of the host Host is shorter than the minimum, so the key is refused.
	CodeHostKeyWeak
)

// Codes returns every code, in declaration order.
func Codes() []Code {
	return []Code{
		CodeSessionNotFound, CodeSessionExists, CodeUnknownAgent, CodeSessionCreated, CodeSessionClosed, CodeUnexpected,
		CodeSettingInvalid, CodeSettingMissing, CodeNodeMerged, CodeCompactUnavailable, CodeCompacted,
		CodeAddressPlaintextRefused,
		CodeCompactTimeoutInvalid, CodeCompactInstructionRefused, CodeCompactNoThread,
		CodeSessionLimit, CodeNoHome, CodeNoHostRegistered, CodeServiceControlUnavailable,
		CodeModelRequired, CodeExplicitCmdRefused, CodeInvalidValue, CodeSharedAgent,
		CodeUnknownApprovalMode, CodeAgentExists, CodeAgentInvalidName, CodeAgentNotFound,
		CodeUnsupportedHomeType,
		CodeEntityNotFound, CodeEntityUnknown, CodeScheduleNotFound,
		CodeChannelKindUnder, CodeChannelKindHome, CodeInvalidValueHint, CodeSessionCloseDirty,
		CodeHealthConnected, CodeHealthSignedInAs, CodeHealthNotLoggedIn, CodeHealthRateLimited, CodeHealthCredentialsRefused,
		CodeHealthUnreachable, CodeHealthEnvMissing, CodeHealthRemedyRun, CodeHealthRemedyEnvRestart,
		CodeAccountFallback, CodeAccountNoQuota, CodeTurnInterrupted, CodeResumeLost,
		CodeHealthRepoAccessUnreadable,
		CodeProjectNotFound, CodeProjectExists, CodeRepoNotInProject, CodeRepoAmbiguous, CodeRepoNotFound,
		CodeMCPSignInRequired, CodeMCPSignInExpired, CodeTurnTokenCeiling,
		CodeConnectorSignIn, CodeConnectorSignInOAuth, CodeConnectorSignInLinkStays, CodeConnectorReconnect,
		CodeSessionPRMerged, CodeSessionPRClosed, CodeSessionPrepareFailed, CodeSessionLaunchFailed,
		CodeSelfToolsRefused, CodeSelfToolsRanAsked, CodeSelfToolsRanSteward, CodeSelfToolsRanDirect,
		CodeSelfToolsFailedAsked, CodeSelfToolsFailedSteward, CodeSelfToolsFailedDirect, CodeDaemonEnvRequested,
		CodeConnectorLinkUnrecorded, CodeOperatorLedgerUnreadable, CodeConnectorAddRequested, CodeDaemonRestartResumed,
		CodeSessionBannerWorktree, CodeSessionBannerWorktreeModel, CodeSessionBannerShared, CodeSessionBannerSharedModel, CodeSessionBannerNotGit, CodeSessionBannerNotGitModel, CodeSessionMCPProfile, CodeSessionMCPProfileKeptNone, CodeSessionMCPProfileDroppedNone, CodeSessionMCPProfileNone, CodeSessionBaseIgnored, CodeSessionBaseIgnoredShared, CodeSessionWorkdirGone,
		CodeSessionBannerNoRepoWorktree, CodeSessionBannerNoRepoWorktreeModel, CodeSessionBannerNoRepoShared, CodeSessionBannerNoRepoSharedModel, CodeSessionBannerNoRepoNotGit, CodeSessionBannerNoRepoNotGitModel,
		CodeConnectorNotice, CodeConnectorWithdrawStuck, CodeOperatorPostUndrawn,
		CodeMemoryRestored, CodeSkillApproved, CodeSkillRevoked,
		CodeProjectNoRepo, CodeSessionProjectSet, CodeAccessRefused,
		CodeAgentVendorDown, CodeAgentFallbackDown,
		CodeHealthInterfaceDeclaration, CodeHealthInterfaceIcon, CodeHealthInterfaceText, CodeHealthInterfaceCatalog, CodeHealthInterfaceVerb,
		CodeRequestNotWaiting, CodeChoiceRefused, CodeSessionNotCheckpointable,
		CodeApprovalPickMalformed, CodeApprovalPickNotOwned, CodeApproveAskUnauthenticated, CodeMCPHeaderUnauthenticated, CodeMCPHeaderNotYours, CodeMCPHeaderUnavailable, CodeMCPHeaderInsecure, CodeAccountTokenRefused, CodeAccountTokenExhausted,
		CodeHostOffline, CodeHostExists, CodeHostKeyMismatch, CodeHostProvisionFailed, CodeHostKeyStoreFailed, CodeHostRegisterFailed, CodeHostKeyWeak, CodeQuotaLow, CodeSkillPending, CodeSessionChecksRed, CodeMCPImportTracked,
		CodeApprovalReminder, CodeMemoryCeiling, CodeMemoryCeilingLimit,
		CodeHeldNoticesLost, CodeIssueTaskUndelivered, CodeNoticesUndelivered,
	}
}

// Key returns the catalog key of the code.
func (c Code) Key() string {
	switch c {
	case CodeSessionNotFound:
		return "session.not_found"
	case CodeSessionExists:
		return "session.exists"
	case CodeUnknownAgent:
		return "agent.unknown"
	case CodeSessionCreated:
		return "session.created"
	case CodeSessionClosed:
		return "session.closed"
	case CodeUnexpected:
		return "internal.unexpected"
	case CodeSettingInvalid:
		return "setting.invalid"
	case CodeSettingMissing:
		return "setting.missing"
	case CodeNodeMerged:
		return "node.merged"
	case CodeCompactUnavailable:
		return "compact.unavailable"
	case CodeCompacted:
		return "compaction.done"
	case CodeAddressPlaintextRefused:
		return "address.plaintext_refused"
	case CodeCompactTimeoutInvalid:
		return "compact.timeout_invalid"
	case CodeCompactInstructionRefused:
		return "compact.instruction_refused"
	case CodeCompactNoThread:
		return "compact.no_thread"
	case CodeSessionLimit:
		return "session.limit"
	case CodeNoHome:
		return "home.missing"
	case CodeNoHostRegistered:
		return "host.none_registered"
	case CodeServiceControlUnavailable:
		return "service.control_unavailable"
	case CodeModelRequired:
		return "model.required"
	case CodeExplicitCmdRefused:
		return "cmd.explicit_refused"
	case CodeInvalidValue:
		return "value.invalid"
	case CodeSharedAgent:
		return "agent.shared_refused"
	case CodeUnknownApprovalMode:
		return "approval.mode_unknown"
	case CodeAgentExists:
		return "agent.exists"
	case CodeAgentInvalidName:
		return "agent.invalid_name"
	case CodeAgentNotFound:
		return "agent.not_found"
	case CodeUnsupportedHomeType:
		return "home.type_unsupported"
	case CodeEntityNotFound:
		return "entity.not_found"
	case CodeEntityUnknown:
		return "entity.unknown"
	case CodeScheduleNotFound:
		return "schedule.not_found"
	case CodeChannelKindUnder:
		return "channel.kind_under"
	case CodeChannelKindHome:
		return "channel.kind_home"
	case CodeInvalidValueHint:
		return "value.invalid_hint"
	case CodeSessionCloseDirty:
		return "session.close_dirty"
	case CodeHealthConnected:
		return "health.connected"
	case CodeHealthSignedInAs:
		return "health.signed_in_as"
	case CodeHealthNotLoggedIn:
		return "health.not_logged_in"
	case CodeHealthRateLimited:
		return "health.rate_limited"
	case CodeHealthCredentialsRefused:
		return "health.credentials_refused"
	case CodeHealthUnreachable:
		return "health.unreachable"
	case CodeHealthEnvMissing:
		return "health.env_missing"
	case CodeHealthRemedyRun:
		return "health.remedy_run"
	case CodeHealthRemedyEnvRestart:
		return "health.remedy_env_restart"
	case CodeAccountFallback:
		return "account.fallback"
	case CodeAccountNoQuota:
		return "account.no_quota"
	case CodeTurnInterrupted:
		return "turn.interrupted"
	case CodeResumeLost:
		return "session.resume_lost"
	case CodeHealthRepoAccessUnreadable:
		return "health.repo_access_unreadable"
	case CodeProjectNotFound:
		return "project.not_found"
	case CodeProjectExists:
		return "project.exists"
	case CodeRepoNotInProject:
		return "repo.not_in_project"
	case CodeRepoAmbiguous:
		return "repo.ambiguous"
	case CodeRepoNotFound:
		return "repo.not_found"
	case CodeMCPSignInRequired:
		return "turn.mcp_signin_required"
	case CodeMCPSignInExpired:
		return "turn.mcp_signin_expired"
	case CodeTurnTokenCeiling:
		return "turn.token_ceiling"
	case CodeConnectorSignIn:
		return "connector.sign_in"
	case CodeConnectorSignInOAuth:
		return "connector.sign_in_oauth"
	case CodeConnectorSignInLinkStays:
		return "connector.sign_in_link_stays"
	case CodeConnectorReconnect:
		return "connector.reconnect"
	case CodeSessionPRMerged:
		return "session.pr_merged"
	case CodeSessionPRClosed:
		return "session.pr_closed"
	case CodeSessionPrepareFailed:
		return "session.prepare_failed"
	case CodeSessionLaunchFailed:
		return "session.launch_failed"
	case CodeSelfToolsRefused:
		return "selftools.refused"
	case CodeSelfToolsRanAsked:
		return "selftools.ran_asked"
	case CodeSelfToolsRanSteward:
		return "selftools.ran_steward"
	case CodeSelfToolsRanDirect:
		return "selftools.ran_direct"
	case CodeSelfToolsFailedAsked:
		return "selftools.failed_asked"
	case CodeSelfToolsFailedSteward:
		return "selftools.failed_steward"
	case CodeSelfToolsFailedDirect:
		return "selftools.failed_direct"
	case CodeDaemonEnvRequested:
		return "daemon.env_requested"
	case CodeConnectorLinkUnrecorded:
		return "connector.link_unrecorded"
	case CodeOperatorLedgerUnreadable:
		return "operator.ledger_unreadable"
	case CodeConnectorAddRequested:
		return "connector.add_requested"
	case CodeDaemonRestartResumed:
		return "daemon.restart_resumed"
	case CodeSessionBannerWorktree:
		return "session.banner.worktree"
	case CodeSessionBannerWorktreeModel:
		return "session.banner.worktree_model"
	case CodeSessionBannerShared:
		return "session.banner.shared"
	case CodeSessionBannerSharedModel:
		return "session.banner.shared_model"
	case CodeSessionBannerNotGit:
		return "session.banner.not_git"
	case CodeSessionBannerNotGitModel:
		return "session.banner.not_git_model"
	case CodeSessionMCPProfile:
		return "session.mcp_profile"
	case CodeSessionMCPProfileKeptNone:
		return "session.mcp_profile.kept_none"
	case CodeSessionMCPProfileDroppedNone:
		return "session.mcp_profile.dropped_none"
	case CodeSessionMCPProfileNone:
		return "session.mcp_profile.none"
	case CodeSessionBaseIgnored:
		return "session.base_ignored"
	case CodeSessionBaseIgnoredShared:
		return "session.base_ignored_shared"
	case CodeSessionWorkdirGone:
		return "session.workdir_gone"
	case CodeSessionBannerNoRepoWorktree:
		return "session.banner.no_repo_worktree"
	case CodeSessionBannerNoRepoWorktreeModel:
		return "session.banner.no_repo_worktree_model"
	case CodeSessionBannerNoRepoShared:
		return "session.banner.no_repo_shared"
	case CodeSessionBannerNoRepoSharedModel:
		return "session.banner.no_repo_shared_model"
	case CodeSessionBannerNoRepoNotGit:
		return "session.banner.no_repo_not_git"
	case CodeSessionBannerNoRepoNotGitModel:
		return "session.banner.no_repo_not_git_model"
	case CodeConnectorNotice:
		return "connector.notice"
	case CodeConnectorWithdrawStuck:
		return "connector.withdraw_stuck"
	case CodeOperatorPostUndrawn:
		return "operator.post_undrawn"
	case CodeMemoryRestored:
		return "memory.restored"
	case CodeSkillApproved:
		return "skill.approved"
	case CodeSkillRevoked:
		return "skill.revoked"
	case CodeProjectNoRepo:
		return "project.no_repo"
	case CodeSessionProjectSet:
		return "session.project_set"
	case CodeAccessRefused:
		return "session.access_refused"
	case CodeAgentVendorDown:
		return "agent.vendor_down"
	case CodeAgentFallbackDown:
		return "agent.fallback_down"
	case CodeHealthInterfaceDeclaration:
		return "health.interface_declaration"
	case CodeHealthInterfaceIcon:
		return "health.interface_icon"
	case CodeHealthInterfaceText:
		return "health.interface_text"
	case CodeHealthInterfaceCatalog:
		return "health.interface_catalog"
	case CodeHealthInterfaceVerb:
		return "health.interface_verb"
	case CodeRequestNotWaiting:
		return "approval.request_not_waiting"
	case CodeChoiceRefused:
		return "session.choice_refused"
	case CodeSessionNotCheckpointable:
		return "session.not_checkpointable"
	case CodeApprovalPickMalformed:
		return "approval.pick_malformed"
	case CodeApprovalPickNotOwned:
		return "approval.pick_not_owned"
	case CodeApproveAskUnauthenticated:
		return "approve.ask_unauthenticated"
	case CodeMCPHeaderUnauthenticated:
		return "mcp.header_unauthenticated"
	case CodeMCPHeaderNotYours:
		return "mcp.header_not_yours"
	case CodeMCPHeaderUnavailable:
		return "mcp.header_unavailable"
	case CodeMCPHeaderInsecure:
		return "mcp.header_insecure"
	case CodeAccountTokenRefused:
		return "account.token_refused"
	case CodeAccountTokenExhausted:
		return "account.token_exhausted"
	case CodeHostOffline:
		return "host.offline"
	case CodeHostExists:
		return "host.exists"
	case CodeHostKeyMismatch:
		return "host.key_mismatch"
	case CodeHostProvisionFailed:
		return "host.provision_failed"
	case CodeHostKeyStoreFailed:
		return "host.key_store_failed"
	case CodeHostRegisterFailed:
		return "host.register_failed"
	case CodeHostKeyWeak:
		return "host.key_weak"
	case CodeQuotaLow:
		return "quota.low"
	case CodeSkillPending:
		return "skill.pending"
	case CodeSessionChecksRed:
		return "session.checks_red"
	case CodeMCPImportTracked:
		return "mcp.import_tracked"
	case CodeApprovalReminder:
		return "approval.reminder"
	case CodeMemoryCeiling:
		return "memory.ceiling"
	case CodeMemoryCeilingLimit:
		return "memory.ceiling_limit"
	case CodeHeldNoticesLost:
		return "notices.held_lost"
	case CodeIssueTaskUndelivered:
		return "issue.task_undelivered"
	case CodeNoticesUndelivered:
		return "notices.undelivered"
	}
	return "code." + strconv.FormatUint(uint64(c), 10)
}

// Params returns the names of the parameters the code takes, sorted by name, or nil when it takes none.
func (c Code) Params() []string {
	declared, _ := c.params()
	return slices.Sorted(maps.Keys(declared))
}

// OptionalParams returns the names of the parameters the code takes only when the host knows them, sorted by name, or nil when it takes none.
func (c Code) OptionalParams() []string {
	return slices.Sorted(maps.Keys(c.optionalParams()))
}

func (c Code) optionalParams() map[string]ArgKind {
	if c == CodeSessionChecksRed {
		return map[string]ArgKind{"Check": ArgText, "Failed": ArgText, "Total": ArgText}
	}
	if c == CodeSessionPRMerged {
		return map[string]ArgKind{"Title": ArgText}
	}
	if c == CodeMemoryCeiling || c == CodeMemoryCeilingLimit {
		return map[string]ArgKind{commandParam: ArgText, hostParam: ArgText}
	}
	return nil
}

func (c Code) params() (map[string]ArgKind, bool) {
	switch c {
	case CodeSessionNotFound, CodeSessionExists, CodeUnknownAgent, CodeSessionCreated, CodeSessionClosed:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeUnexpected:
		return map[string]ArgKind{detailParam: ArgText}, true
	case CodeSettingInvalid:
		return map[string]ArgKind{"Setting": ArgText, valueParam: ArgText}, true
	case CodeSettingMissing:
		return map[string]ArgKind{"Settings": ArgText}, true
	case CodeCompactUnavailable, CodeAccessRefused:
		return map[string]ArgKind{wireReason: ArgText}, true
	case CodeAgentVendorDown:
		return map[string]ArgKind{"Vendor": ArgText, "Model": ArgText}, true
	case CodeAgentFallbackDown:
		return map[string]ArgKind{"Vendor": ArgText, "FallbackVendor": ArgText}, true
	case CodeAddressPlaintextRefused:
		return map[string]ArgKind{"Address": ArgText}, true
	case CodeHealthInterfaceDeclaration, CodeHealthInterfaceIcon, CodeHealthInterfaceText, CodeHealthInterfaceCatalog, CodeHealthInterfaceVerb:
		return nil, true
	case CodeNodeMerged, CodeCompacted,
		CodeCompactTimeoutInvalid, CodeCompactInstructionRefused, CodeCompactNoThread, CodeTurnInterrupted, CodeResumeLost:
		return nil, true
	case CodeSessionLimit, CodeHeldNoticesLost, CodeNoticesUndelivered:
		return map[string]ArgKind{countName: ArgCount}, true
	case CodeIssueTaskUndelivered:
		return map[string]ArgKind{issueParam: ArgText, countName: ArgCount}, true
	case CodeNoHome, CodeNoHostRegistered, CodeServiceControlUnavailable,
		CodeModelRequired, CodeExplicitCmdRefused:
		return nil, true
	case CodeInvalidValue:
		return map[string]ArgKind{"Field": ArgText, valueParam: ArgText}, true
	case CodeSharedAgent:
		return map[string]ArgKind{"Agent": ArgText}, true
	case CodeUnknownApprovalMode:
		return map[string]ArgKind{"Mode": ArgText, modesParam: ArgList}, true
	case CodeAgentExists, CodeAgentInvalidName, CodeAgentNotFound:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeUnsupportedHomeType:
		return map[string]ArgKind{"Type": ArgText}, true
	case CodeEntityNotFound, CodeEntityUnknown:
		return map[string]ArgKind{kindParam: ArgText, nameParam: ArgText}, true
	case CodeScheduleNotFound:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeChannelKindUnder:
		return map[string]ArgKind{"Channel": ArgRef, kindParam: ArgText, kindsParam: ArgList}, true
	case CodeChannelKindHome:
		return map[string]ArgKind{"Channel": ArgRef, kindParam: ArgText, kindsParam: ArgList}, true
	case CodeInvalidValueHint:
		return map[string]ArgKind{"Field": ArgText, valueParam: ArgText, "Hint": ArgText}, true
	case CodeSessionCloseDirty:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeHealthConnected, CodeHealthNotLoggedIn, CodeHealthRateLimited, CodeHealthCredentialsRefused:
		return nil, true
	case CodeHealthSignedInAs, CodeHealthEnvMissing, CodeHealthRemedyEnvRestart:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeHealthUnreachable:
		return map[string]ArgKind{wireReason: ArgText}, true
	case CodeHealthRepoAccessUnreadable:
		return map[string]ArgKind{repoParam: ArgText, wireReason: ArgText}, true
	case CodeProjectNotFound, CodeProjectExists, CodeRepoNotFound, CodeProjectNoRepo:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeRepoNotInProject:
		return map[string]ArgKind{repoParam: ArgText, projectParam: ArgText}, true
	case CodeSessionProjectSet:
		return map[string]ArgKind{nameParam: ArgText, projectParam: ArgText}, true
	case CodeRequestNotWaiting:
		return map[string]ArgKind{"Request": ArgText}, true
	case CodeChoiceRefused, CodeSessionNotCheckpointable:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeApprovalPickMalformed, CodeApprovalPickNotOwned, CodeApproveAskUnauthenticated, CodeMCPHeaderUnauthenticated, CodeMCPHeaderNotYours, CodeMCPHeaderUnavailable, CodeMCPHeaderInsecure, CodeAccountTokenExhausted:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeAccountTokenRefused:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText}, true
	case CodeRepoAmbiguous:
		return map[string]ArgKind{projectParam: ArgText, "Repos": ArgText}, true
	case CodeHealthRemedyRun:
		return map[string]ArgKind{commandParam: ArgText}, true
	case CodeAccountFallback:
		return map[string]ArgKind{"From": ArgText, "To": ArgText}, true
	case CodeAccountNoQuota:
		return map[string]ArgKind{"Backend": ArgText, "Account": ArgText}, true
	case CodeMCPSignInRequired:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText}, true
	case CodeMCPSignInExpired:
		return map[string]ArgKind{"Names": ArgText}, true
	case CodeTurnTokenCeiling:
		return map[string]ArgKind{"Spent": ArgText, "Margin": ArgText}, true
	case CodeConnectorSignIn:
		return map[string]ArgKind{familyParam: ArgText, instanceParam: ArgText, kindParam: ArgText, "Link": ArgText}, true
	case CodeConnectorSignInOAuth:
		return map[string]ArgKind{familyParam: ArgText, instanceParam: ArgText, kindParam: ArgText, "Link": ArgText}, true
	case CodeConnectorSignInLinkStays:
		return map[string]ArgKind{familyParam: ArgText, instanceParam: ArgText}, true
	case CodeConnectorReconnect:
		return map[string]ArgKind{familyParam: ArgText, instanceParam: ArgText, kindParam: ArgText}, true
	case CodeSessionPRMerged:
		return map[string]ArgKind{nameParam: ArgText, numberParam: ArgText}, true
	case CodeSessionPRClosed:
		return map[string]ArgKind{nameParam: ArgText, numberParam: ArgText}, true
	case CodeSessionPrepareFailed:
		return map[string]ArgKind{nameParam: ArgText, detailParam: ArgText}, true
	case CodeSessionLaunchFailed:
		return map[string]ArgKind{nameParam: ArgText, detailParam: ArgText}, true
	case CodeSelfToolsRefused:
		return map[string]ArgKind{subjectParam: ArgText, detailParam: ArgText}, true
	case CodeSelfToolsRanAsked:
		return map[string]ArgKind{subjectParam: ArgText}, true
	case CodeSelfToolsRanSteward:
		return map[string]ArgKind{subjectParam: ArgText}, true
	case CodeSelfToolsRanDirect:
		return map[string]ArgKind{subjectParam: ArgText}, true
	case CodeSelfToolsFailedAsked:
		return map[string]ArgKind{subjectParam: ArgText, detailParam: ArgText}, true
	case CodeSelfToolsFailedSteward:
		return map[string]ArgKind{subjectParam: ArgText, detailParam: ArgText}, true
	case CodeSelfToolsFailedDirect:
		return map[string]ArgKind{subjectParam: ArgText, detailParam: ArgText}, true
	case CodeDaemonEnvRequested:
		return map[string]ArgKind{"Key": ArgText, wireReason: ArgText}, true
	case CodeConnectorLinkUnrecorded:
		return nil, true
	case CodeOperatorLedgerUnreadable:
		return map[string]ArgKind{"Family": ArgText}, true
	case CodeConnectorAddRequested:
		return map[string]ArgKind{"Family": ArgText, "Instance": ArgText, "Kind": ArgText, commandParam: ArgText}, true
	case CodeDaemonRestartResumed:
		return nil, true
	case CodeSessionBannerWorktree:
		return map[string]ArgKind{nameParam: ArgText, projectParam: ArgText, repoParam: ArgText, filePathParam: ArgText, branchParam: ArgText, commandParam: ArgText}, true
	case CodeSessionBannerWorktreeModel:
		return map[string]ArgKind{nameParam: ArgText, projectParam: ArgText, repoParam: ArgText, filePathParam: ArgText, branchParam: ArgText, commandParam: ArgText, modelParam: ArgText}, true
	case CodeSessionBannerShared:
		return map[string]ArgKind{nameParam: ArgText, projectParam: ArgText, repoParam: ArgText, commandParam: ArgText}, true
	case CodeSessionBannerSharedModel:
		return map[string]ArgKind{nameParam: ArgText, projectParam: ArgText, repoParam: ArgText, commandParam: ArgText, modelParam: ArgText}, true
	case CodeSessionBannerNotGit:
		return map[string]ArgKind{nameParam: ArgText, projectParam: ArgText, repoParam: ArgText, commandParam: ArgText}, true
	case CodeSessionBannerNotGitModel:
		return map[string]ArgKind{nameParam: ArgText, projectParam: ArgText, repoParam: ArgText, commandParam: ArgText, modelParam: ArgText}, true
	case CodeSessionMCPProfile:
		return map[string]ArgKind{roleParam: ArgText, keptParam: ArgText, droppedParam: ArgText}, true
	case CodeSessionMCPProfileKeptNone:
		return map[string]ArgKind{roleParam: ArgText, droppedParam: ArgText}, true
	case CodeSessionMCPProfileDroppedNone:
		return map[string]ArgKind{roleParam: ArgText, keptParam: ArgText}, true
	case CodeSessionMCPProfileNone:
		return map[string]ArgKind{roleParam: ArgText}, true
	case CodeSessionBaseIgnored:
		return map[string]ArgKind{refParam: ArgText}, true
	case CodeSessionBaseIgnoredShared:
		return map[string]ArgKind{refParam: ArgText}, true
	case CodeSessionWorkdirGone:
		return map[string]ArgKind{nameParam: ArgText, detailParam: ArgText}, true
	case CodeSessionBannerNoRepoWorktree:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText, filePathParam: ArgText, branchParam: ArgText}, true
	case CodeSessionBannerNoRepoWorktreeModel:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText, filePathParam: ArgText, branchParam: ArgText, modelParam: ArgText}, true
	case CodeSessionBannerNoRepoShared:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText}, true
	case CodeSessionBannerNoRepoSharedModel:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText, modelParam: ArgText}, true
	case CodeSessionBannerNoRepoNotGit:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText}, true
	case CodeSessionBannerNoRepoNotGitModel:
		return map[string]ArgKind{nameParam: ArgText, commandParam: ArgText, modelParam: ArgText}, true
	case CodeConnectorNotice:
		return map[string]ArgKind{textParam: ArgText}, true
	case CodeConnectorWithdrawStuck:
		return map[string]ArgKind{familyParam: ArgText, instanceParam: ArgText}, true
	case CodeOperatorPostUndrawn:
		return map[string]ArgKind{familyParam: ArgText}, true
	case CodeMemoryRestored, CodeSkillApproved, CodeSkillRevoked, CodeSkillPending:
		return map[string]ArgKind{"Key": ArgText}, true
	case CodeHostOffline:
		return map[string]ArgKind{hostParam: ArgText}, true
	case CodeHostExists:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeHostKeyMismatch, CodeHostKeyWeak:
		return map[string]ArgKind{hostParam: ArgText}, true
	case CodeHostProvisionFailed:
		return map[string]ArgKind{hostParam: ArgText, wireReason: ArgText}, true
	case CodeHostKeyStoreFailed:
		return map[string]ArgKind{filePathParam: ArgText, wireReason: ArgText}, true
	case CodeHostRegisterFailed:
		return map[string]ArgKind{hostParam: ArgText, wireReason: ArgText}, true
	case CodeQuotaLow:
		return map[string]ArgKind{"Backend": ArgText, "Account": ArgText, "Percent": ArgText}, true
	case CodeSessionChecksRed:
		return map[string]ArgKind{nameParam: ArgText, numberParam: ArgText}, true
	case CodeMCPImportTracked:
		return map[string]ArgKind{"From": ArgText}, true
	case CodeApprovalReminder:
		return map[string]ArgKind{nameParam: ArgText, "Approval": ArgText}, true
	case CodeMemoryCeiling:
		return map[string]ArgKind{nameParam: ArgText}, true
	case CodeMemoryCeilingLimit:
		return map[string]ArgKind{nameParam: ArgText, "Limit": ArgText}, true
	}
	return nil, false
}

// Notice is a message for a human: a code and the arguments its text needs.
type Notice struct {
	Code       Code  `json:"Code"`
	Args       []Arg `json:"Args"`
	KeptBranch bool  `json:"KeptBranch"`
}

// ArgKind is the closed set of argument kinds.
type ArgKind uint8

const (
	// ArgText is a string shown as it is.
	ArgText ArgKind = iota + 1
	// ArgCount is an integer that also selects the plural form of the text.
	ArgCount
	// ArgRef is the identifier of a platform object, such as a channel.
	ArgRef
	// ArgList is an ordered list of texts that the text shows as alternatives, such as the kinds a placement accepts.
	ArgList
)

const countName = "Count"

const (
	branchParam   = "Branch"
	commandParam  = "Command"
	detailParam   = "Detail"
	droppedParam  = "Dropped"
	hostParam     = "Host"
	familyParam   = "Family"
	instanceParam = "Instance"
	issueParam    = "Issue"
	keptParam     = "Kept"
	kindParam     = "Kind"
	kindsParam    = "Kinds"
	modesParam    = "Modes"
	modelParam    = "Model"
	nameParam     = "Name"
	numberParam   = "Number"
	filePathParam = "Path"
	projectParam  = "Project"
	refParam      = "Ref"
	repoParam     = "Repo"
	roleParam     = "Role"
	subjectParam  = "Subject"
	valueParam    = "Value"
)

// Arg is one named argument of a Notice.
type Arg struct {
	name  string
	kind  ArgKind
	value any
}

// Text returns a string argument named name.
func Text(name, value string) Arg {
	return Arg{name: name, kind: ArgText, value: value}
}

// Count returns the count argument, named Count, that selects the plural form.
func Count(n int) Arg {
	return Arg{name: countName, kind: ArgCount, value: n}
}

// Ref returns the identifier argument named name of a platform object.
func Ref(name, id string) Arg {
	return Arg{name: name, kind: ArgRef, value: id}
}

// List returns the list argument named name, whose values the text shows as alternatives: "a, b or c" in English.
func List(name string, values []string) Arg {
	return Arg{name: name, kind: ArgList, value: slices.Clone(values)}
}

// Name returns the name the text refers to the argument by.
func (a Arg) Name() string { return a.name }

// Kind returns the kind the argument was built with.
func (a Arg) Kind() ArgKind { return a.kind }

// Value returns the string of a text or ref argument, the int of a count, the []string of a list, or the json.RawMessage of an argument whose kind is unknown; that value is not comparable with ==.
func (a Arg) Value() any { return a.value }

func (a Arg) checkKind() error {
	if (a.name == countName) != (a.kind == ArgCount) {
		return fmt.Errorf("argument of kind %d: %w", uint8(a.kind), ErrNoticeArgs)
	}
	return nil
}

func (a Arg) param() (any, bool) {
	switch a.kind {
	case ArgText, ArgRef, ArgCount, ArgList:
		return a.value, true
	}
	return nil, false
}

// NoticeError is an error that reaches a human.
type NoticeError interface {
	error
	Notice() Notice
}

// NoticeOf returns the notice an error stands for: the notice of the first NoticeError in its chain, or CodeUnexpected carrying the error text when there is none.
func NoticeOf(err error) Notice {
	if noticed, ok := errors.AsType[NoticeError](err); ok {
		return noticed.Notice()
	}
	return Notice{Code: CodeUnexpected, Args: []Arg{Text("Detail", err.Error())}}
}

// AccessRefused returns the error of an access the host refused, which NoticeOf gives CodeAccessRefused with reason as its Reason (between 1 and 1000 characters, or the notice fails to render) and errors.Is matches as ErrAccessRefused.
func AccessRefused(reason string) error {
	return accessRefusedError{reason: reason}
}

type accessRefusedError struct {
	reason string
}

func (e accessRefusedError) Error() string { return e.reason }

func (e accessRefusedError) Unwrap() error { return ErrAccessRefused }

func (e accessRefusedError) Notice() Notice {
	return Notice{Code: CodeAccessRefused, Args: []Arg{Text(wireReason, e.reason)}}
}

var (
	// ErrUnknownCode reports a notice whose code is outside the list of Codes.
	ErrUnknownCode = errors.New("unknown notice code")
	// ErrNoticeArgs reports a notice whose arguments do not match the parameters its code declares: a malformed Arg, a name given twice, a missing or unexpected name, or a kind other than the one the parameter declares.
	ErrNoticeArgs = errors.New("notice arguments do not match the code")
	// ErrMissingMessage reports a code whose key the shared catalog does not define in English, the language every message falls back to, so no text could be shown to a human in any language.
	ErrMissingMessage = errors.New("no English message for the code")
	// ErrAccessRefused is matched with errors.Is by an error that AccessRefused returns.
	ErrAccessRefused = errors.New("access refused")
)

const (
	textParam              = "Text"
	maxConnectorNoticeText = 1000
)

func connectorNoticeTextFits(value any) bool {
	text, ok := value.(string)
	return ok && text != "" && utf8.RuneCountInString(text) <= maxConnectorNoticeText
}

func accessReasonFits(value any) bool {
	reason, ok := value.(string)
	return ok && reason != "" && utf8.RuneCountInString(reason) <= maxConnectorNoticeText
}

func positiveCountFits(value any) bool {
	count, ok := value.(int)
	return ok && count > 0
}

func (n Notice) params() (map[string]any, error) {
	declared, known := n.Code.params()
	if !known {
		return nil, fmt.Errorf("code %d: %w", uint16(n.Code), ErrUnknownCode)
	}
	optional := n.Code.optionalParams()
	params := make(map[string]any, len(n.Args))
	for _, arg := range n.Args {
		value, valid := arg.param()
		if !valid {
			return nil, fmt.Errorf("argument of kind %d: %w", uint8(arg.kind), ErrNoticeArgs)
		}
		if err := arg.checkKind(); err != nil {
			return nil, err
		}
		if !declaresArg(arg, declared, optional) {
			return nil, fmt.Errorf("argument of kind %d does not match code %q: %w", uint8(arg.kind), n.Code.Key(), ErrNoticeArgs)
		}
		if _, given := params[arg.name]; given {
			return nil, fmt.Errorf("argument %q given twice: %w", arg.name, ErrNoticeArgs)
		}
		if err := n.checkText(arg.name, value); err != nil {
			return nil, err
		}
		params[arg.name] = value
	}
	for name := range declared {
		if _, given := params[name]; !given {
			return nil, fmt.Errorf("code %q takes %v, given %v: %w", n.Code.Key(), n.Code.Params(), slices.Sorted(maps.Keys(params)), ErrNoticeArgs)
		}
	}
	return params, nil
}

func declaresArg(arg Arg, declared, optional map[string]ArgKind) bool {
	want, expected := declared[arg.name]
	if !expected {
		want, expected = optional[arg.name]
	}
	return expected && want == arg.kind
}

func (n Notice) checkText(name string, value any) error {
	if list, isList := value.([]string); isList && len(list) == 0 {
		return fmt.Errorf("code %q: list of no value: %w", n.Code.Key(), ErrNoticeArgs)
	}
	if n.Code == CodeConnectorNotice && !connectorNoticeTextFits(value) {
		return fmt.Errorf("code %q: text of %d characters, between 1 and %d allowed: %w", n.Code.Key(), utf8.RuneCountInString(fmt.Sprint(value)), maxConnectorNoticeText, ErrNoticeArgs)
	}
	if n.Code == CodeAccessRefused && !accessReasonFits(value) {
		return fmt.Errorf("code %q: reason of %d characters, between 1 and %d allowed: %w", n.Code.Key(), utf8.RuneCountInString(fmt.Sprint(value)), maxConnectorNoticeText, ErrNoticeArgs)
	}
	if name == countName && (n.Code == CodeHeldNoticesLost || n.Code == CodeIssueTaskUndelivered || n.Code == CodeNoticesUndelivered) && !positiveCountFits(value) {
		return fmt.Errorf("code %q: count of %v, at least 1 required: %w", n.Code.Key(), value, ErrNoticeArgs)
	}
	return nil
}
