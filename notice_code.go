package contracts

import (
	"slices"
	"strconv"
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
	// CodeSkillRejected reports that the learned skill Key was refused, so it stays archived until it is restored, approved or written again.
	CodeSkillRejected
	codeEnd
)

// Codes returns every code, in declaration order.
func Codes() []Code {
	codes := make([]Code, 0, codeEnd)
	for code := Code(1); code < codeEnd; code++ {
		if _, known := code.row(); known {
			codes = append(codes, code)
		}
	}
	return codes
}

// Key returns the catalog key of the code.
func (c Code) Key() string {
	if entry, known := c.row(); known {
		return entry.key
	}
	return "code." + strconv.FormatUint(uint64(c), 10)
}

// Params returns the names of the parameters the code takes, sorted by name, or nil when it takes none.
func (c Code) Params() []string {
	entry, _ := c.row()
	return sortedNames(entry.required)
}

// OptionalParams returns the names of the parameters the code takes only when the host knows them, sorted by name, or nil when it takes none.
func (c Code) OptionalParams() []string {
	entry, _ := c.row()
	return sortedNames(entry.optional)
}

func (c Code) row() (row, bool) {
	return codeRow(c)
}

func sortedNames(specs []paramSpec) []string {
	if len(specs) == 0 {
		return nil
	}
	names := make([]string, 0, len(specs))
	for _, spec := range specs {
		names = append(names, spec.name)
	}
	slices.Sort(names)
	return names
}
