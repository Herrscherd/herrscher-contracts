package contracts

import (
	"fmt"
	"unicode/utf8"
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
	textParam     = "Text"
)

const maxConnectorNoticeText = 1000

type bound uint8

const (
	unbounded bound = iota
	connectorText
	accessReason
	positiveCount
)

type paramSpec struct {
	name  string
	kind  ArgKind
	bound bound
}

type row struct {
	key      string
	required []paramSpec
	optional []paramSpec
}

func (r row) spec(name string) (paramSpec, bool) {
	for _, spec := range r.required {
		if spec.name == name {
			return spec, true
		}
	}
	for _, spec := range r.optional {
		if spec.name == name {
			return spec, true
		}
	}
	return paramSpec{}, false
}

func argText(name string) paramSpec { return paramSpec{name: name, kind: ArgText} }

func argRef(name string) paramSpec { return paramSpec{name: name, kind: ArgRef} }

func argCount(name string) paramSpec { return paramSpec{name: name, kind: ArgCount} }

func argList(name string) paramSpec { return paramSpec{name: name, kind: ArgList} }

func argConnectorText(name string) paramSpec {
	return paramSpec{name: name, kind: ArgText, bound: connectorText}
}

func argAccessReason(name string) paramSpec {
	return paramSpec{name: name, kind: ArgText, bound: accessReason}
}

func argPositiveCount(name string) paramSpec {
	return paramSpec{name: name, kind: ArgCount, bound: positiveCount}
}

func (s paramSpec) check(code Code, value any) error {
	switch s.bound {
	case unbounded:
	case connectorText:
		if !textFits(value) {
			return fmt.Errorf("code %q: text of %d characters, between 1 and %d allowed: %w", code.Key(), utf8.RuneCountInString(fmt.Sprint(value)), maxConnectorNoticeText, ErrNoticeArgs)
		}
	case accessReason:
		if !textFits(value) {
			return fmt.Errorf("code %q: reason of %d characters, between 1 and %d allowed: %w", code.Key(), utf8.RuneCountInString(fmt.Sprint(value)), maxConnectorNoticeText, ErrNoticeArgs)
		}
	case positiveCount:
		if count, isInt := value.(int); !isInt || count <= 0 {
			return fmt.Errorf("code %q: count of %v, at least 1 required: %w", code.Key(), value, ErrNoticeArgs)
		}
	}
	return nil
}

func textFits(value any) bool {
	text, ok := value.(string)
	return ok && text != "" && utf8.RuneCountInString(text) <= maxConnectorNoticeText
}

func codeRow(code Code) (row, bool) {
	switch code {
	case CodeSessionNotFound:
		return row{key: "session.not_found", required: []paramSpec{argText(nameParam)}}, true
	case CodeSessionExists:
		return row{key: "session.exists", required: []paramSpec{argText(nameParam)}}, true
	case CodeUnknownAgent:
		return row{key: "agent.unknown", required: []paramSpec{argText(nameParam)}}, true
	case CodeSessionCreated:
		return row{key: "session.created", required: []paramSpec{argText(nameParam)}}, true
	case CodeSessionClosed:
		return row{key: "session.closed", required: []paramSpec{argText(nameParam)}}, true
	case CodeUnexpected:
		return row{key: "internal.unexpected", required: []paramSpec{argText(detailParam)}}, true
	case CodeSettingInvalid:
		return row{key: "setting.invalid", required: []paramSpec{argText("Setting"), argText(valueParam)}}, true
	case CodeSettingMissing:
		return row{key: "setting.missing", required: []paramSpec{argText("Settings")}}, true
	case CodeNodeMerged:
		return row{key: "node.merged"}, true
	case CodeCompactUnavailable:
		return row{key: "compact.unavailable", required: []paramSpec{argText(wireReason)}}, true
	case CodeCompacted:
		return row{key: "compaction.done"}, true
	case CodeAddressPlaintextRefused:
		return row{key: "address.plaintext_refused", required: []paramSpec{argText("Address")}}, true
	case CodeCompactTimeoutInvalid:
		return row{key: "compact.timeout_invalid"}, true
	case CodeCompactInstructionRefused:
		return row{key: "compact.instruction_refused"}, true
	case CodeCompactNoThread:
		return row{key: "compact.no_thread"}, true
	case CodeSessionLimit:
		return row{key: "session.limit", required: []paramSpec{argCount(countName)}}, true
	case CodeNoHome:
		return row{key: "home.missing"}, true
	case CodeNoHostRegistered:
		return row{key: "host.none_registered"}, true
	case CodeServiceControlUnavailable:
		return row{key: "service.control_unavailable"}, true
	case CodeModelRequired:
		return row{key: "model.required"}, true
	case CodeExplicitCmdRefused:
		return row{key: "cmd.explicit_refused"}, true
	case CodeInvalidValue:
		return row{key: "value.invalid", required: []paramSpec{argText("Field"), argText(valueParam)}}, true
	case CodeSharedAgent:
		return row{key: "agent.shared_refused", required: []paramSpec{argText("Agent")}}, true
	case CodeUnknownApprovalMode:
		return row{key: "approval.mode_unknown", required: []paramSpec{argText("Mode"), argList(modesParam)}}, true
	case CodeAgentExists:
		return row{key: "agent.exists", required: []paramSpec{argText(nameParam)}}, true
	case CodeAgentInvalidName:
		return row{key: "agent.invalid_name", required: []paramSpec{argText(nameParam)}}, true
	case CodeAgentNotFound:
		return row{key: "agent.not_found", required: []paramSpec{argText(nameParam)}}, true
	case CodeUnsupportedHomeType:
		return row{key: "home.type_unsupported", required: []paramSpec{argText("Type")}}, true
	case CodeEntityNotFound:
		return row{key: "entity.not_found", required: []paramSpec{argText(kindParam), argText(nameParam)}}, true
	case CodeEntityUnknown:
		return row{key: "entity.unknown", required: []paramSpec{argText(kindParam), argText(nameParam)}}, true
	case CodeScheduleNotFound:
		return row{key: "schedule.not_found", required: []paramSpec{argText(nameParam)}}, true
	case CodeChannelKindUnder:
		return row{key: "channel.kind_under", required: []paramSpec{argRef("Channel"), argText(kindParam), argList(kindsParam)}}, true
	case CodeChannelKindHome:
		return row{key: "channel.kind_home", required: []paramSpec{argRef("Channel"), argText(kindParam), argList(kindsParam)}}, true
	case CodeInvalidValueHint:
		return row{key: "value.invalid_hint", required: []paramSpec{argText("Field"), argText(valueParam), argText("Hint")}}, true
	case CodeSessionCloseDirty:
		return row{key: "session.close_dirty", required: []paramSpec{argText(nameParam)}}, true
	case CodeHealthConnected:
		return row{key: "health.connected"}, true
	case CodeHealthSignedInAs:
		return row{key: "health.signed_in_as", required: []paramSpec{argText(nameParam)}}, true
	case CodeHealthNotLoggedIn:
		return row{key: "health.not_logged_in"}, true
	case CodeHealthRateLimited:
		return row{key: "health.rate_limited"}, true
	case CodeHealthCredentialsRefused:
		return row{key: "health.credentials_refused"}, true
	case CodeHealthUnreachable:
		return row{key: "health.unreachable", required: []paramSpec{argText(wireReason)}}, true
	case CodeHealthEnvMissing:
		return row{key: "health.env_missing", required: []paramSpec{argText(nameParam)}}, true
	case CodeHealthRemedyRun:
		return row{key: "health.remedy_run", required: []paramSpec{argText(commandParam)}}, true
	case CodeHealthRemedyEnvRestart:
		return row{key: "health.remedy_env_restart", required: []paramSpec{argText(nameParam)}}, true
	case CodeAccountFallback:
		return row{key: "account.fallback", required: []paramSpec{argText("From"), argText("To")}}, true
	case CodeAccountNoQuota:
		return row{key: "account.no_quota", required: []paramSpec{argText("Backend"), argText("Account")}}, true
	case CodeTurnInterrupted:
		return row{key: "turn.interrupted"}, true
	case CodeResumeLost:
		return row{key: "session.resume_lost"}, true
	case CodeHealthRepoAccessUnreadable:
		return row{key: "health.repo_access_unreadable", required: []paramSpec{argText(repoParam), argText(wireReason)}}, true
	case CodeProjectNotFound:
		return row{key: "project.not_found", required: []paramSpec{argText(nameParam)}}, true
	case CodeProjectExists:
		return row{key: "project.exists", required: []paramSpec{argText(nameParam)}}, true
	case CodeRepoNotInProject:
		return row{key: "repo.not_in_project", required: []paramSpec{argText(repoParam), argText(projectParam)}}, true
	case CodeRepoAmbiguous:
		return row{key: "repo.ambiguous", required: []paramSpec{argText(projectParam), argText("Repos")}}, true
	case CodeRepoNotFound:
		return row{key: "repo.not_found", required: []paramSpec{argText(nameParam)}}, true
	case CodeMCPSignInRequired:
		return row{key: "turn.mcp_signin_required", required: []paramSpec{argText(nameParam), argText(commandParam)}}, true
	case CodeMCPSignInExpired:
		return row{key: "turn.mcp_signin_expired", required: []paramSpec{argText("Names")}}, true
	case CodeTurnTokenCeiling:
		return row{key: "turn.token_ceiling", required: []paramSpec{argText("Spent"), argText("Margin")}}, true
	case CodeConnectorSignIn:
		return row{key: "connector.sign_in", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam), argText("Link")}}, true
	case CodeConnectorSignInOAuth:
		return row{key: "connector.sign_in_oauth", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam), argText("Link")}}, true
	case CodeConnectorSignInLinkStays:
		return row{key: "connector.sign_in_link_stays", required: []paramSpec{argText(familyParam), argText(instanceParam)}}, true
	case CodeConnectorReconnect:
		return row{key: "connector.reconnect", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam)}}, true
	case CodeSessionPRMerged:
		return row{key: "session.pr_merged", required: []paramSpec{argText(nameParam), argText(numberParam)}, optional: []paramSpec{argText("Title")}}, true
	case CodeSessionPRClosed:
		return row{key: "session.pr_closed", required: []paramSpec{argText(nameParam), argText(numberParam)}}, true
	case CodeSessionPrepareFailed:
		return row{key: "session.prepare_failed", required: []paramSpec{argText(nameParam), argText(detailParam)}}, true
	case CodeSessionLaunchFailed:
		return row{key: "session.launch_failed", required: []paramSpec{argText(nameParam), argText(detailParam)}}, true
	case CodeSelfToolsRefused:
		return row{key: "selftools.refused", required: []paramSpec{argText(subjectParam), argText(detailParam)}}, true
	case CodeSelfToolsRanAsked:
		return row{key: "selftools.ran_asked", required: []paramSpec{argText(subjectParam)}}, true
	case CodeSelfToolsRanSteward:
		return row{key: "selftools.ran_steward", required: []paramSpec{argText(subjectParam)}}, true
	case CodeSelfToolsRanDirect:
		return row{key: "selftools.ran_direct", required: []paramSpec{argText(subjectParam)}}, true
	case CodeSelfToolsFailedAsked:
		return row{key: "selftools.failed_asked", required: []paramSpec{argText(subjectParam), argText(detailParam)}}, true
	case CodeSelfToolsFailedSteward:
		return row{key: "selftools.failed_steward", required: []paramSpec{argText(subjectParam), argText(detailParam)}}, true
	case CodeSelfToolsFailedDirect:
		return row{key: "selftools.failed_direct", required: []paramSpec{argText(subjectParam), argText(detailParam)}}, true
	case CodeDaemonEnvRequested:
		return row{key: "daemon.env_requested", required: []paramSpec{argText("Key"), argText(wireReason)}}, true
	case CodeConnectorLinkUnrecorded:
		return row{key: "connector.link_unrecorded"}, true
	case CodeOperatorLedgerUnreadable:
		return row{key: "operator.ledger_unreadable", required: []paramSpec{argText(familyParam)}}, true
	case CodeConnectorAddRequested:
		return row{key: "connector.add_requested", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam), argText(commandParam)}}, true
	case CodeDaemonRestartResumed:
		return row{key: "daemon.restart_resumed"}, true
	case CodeSessionBannerWorktree:
		return row{key: "session.banner.worktree", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(filePathParam), argText(branchParam), argText(commandParam)}}, true
	case CodeSessionBannerWorktreeModel:
		return row{key: "session.banner.worktree_model", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(filePathParam), argText(branchParam), argText(commandParam), argText(modelParam)}}, true
	case CodeSessionBannerShared:
		return row{key: "session.banner.shared", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam)}}, true
	case CodeSessionBannerSharedModel:
		return row{key: "session.banner.shared_model", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam), argText(modelParam)}}, true
	case CodeSessionBannerNotGit:
		return row{key: "session.banner.not_git", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam)}}, true
	case CodeSessionBannerNotGitModel:
		return row{key: "session.banner.not_git_model", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam), argText(modelParam)}}, true
	case CodeSessionMCPProfile:
		return row{key: "session.mcp_profile", required: []paramSpec{argText(roleParam), argText(keptParam), argText(droppedParam)}}, true
	case CodeSessionMCPProfileKeptNone:
		return row{key: "session.mcp_profile.kept_none", required: []paramSpec{argText(roleParam), argText(droppedParam)}}, true
	case CodeSessionMCPProfileDroppedNone:
		return row{key: "session.mcp_profile.dropped_none", required: []paramSpec{argText(roleParam), argText(keptParam)}}, true
	case CodeSessionMCPProfileNone:
		return row{key: "session.mcp_profile.none", required: []paramSpec{argText(roleParam)}}, true
	case CodeSessionBaseIgnored:
		return row{key: "session.base_ignored", required: []paramSpec{argText(refParam)}}, true
	case CodeSessionBaseIgnoredShared:
		return row{key: "session.base_ignored_shared", required: []paramSpec{argText(refParam)}}, true
	case CodeSessionWorkdirGone:
		return row{key: "session.workdir_gone", required: []paramSpec{argText(nameParam), argText(detailParam)}}, true
	case CodeSessionBannerNoRepoWorktree:
		return row{key: "session.banner.no_repo_worktree", required: []paramSpec{argText(nameParam), argText(commandParam), argText(filePathParam), argText(branchParam)}}, true
	case CodeSessionBannerNoRepoWorktreeModel:
		return row{key: "session.banner.no_repo_worktree_model", required: []paramSpec{argText(nameParam), argText(commandParam), argText(filePathParam), argText(branchParam), argText(modelParam)}}, true
	case CodeSessionBannerNoRepoShared:
		return row{key: "session.banner.no_repo_shared", required: []paramSpec{argText(nameParam), argText(commandParam)}}, true
	case CodeSessionBannerNoRepoSharedModel:
		return row{key: "session.banner.no_repo_shared_model", required: []paramSpec{argText(nameParam), argText(commandParam), argText(modelParam)}}, true
	case CodeSessionBannerNoRepoNotGit:
		return row{key: "session.banner.no_repo_not_git", required: []paramSpec{argText(nameParam), argText(commandParam)}}, true
	case CodeSessionBannerNoRepoNotGitModel:
		return row{key: "session.banner.no_repo_not_git_model", required: []paramSpec{argText(nameParam), argText(commandParam), argText(modelParam)}}, true
	case CodeConnectorNotice:
		return row{key: "connector.notice", required: []paramSpec{argConnectorText(textParam)}}, true
	case CodeConnectorWithdrawStuck:
		return row{key: "connector.withdraw_stuck", required: []paramSpec{argText(familyParam), argText(instanceParam)}}, true
	case CodeOperatorPostUndrawn:
		return row{key: "operator.post_undrawn", required: []paramSpec{argText(familyParam)}}, true
	case CodeMemoryRestored:
		return row{key: "memory.restored", required: []paramSpec{argText("Key")}}, true
	case CodeSkillApproved:
		return row{key: "skill.approved", required: []paramSpec{argText("Key")}}, true
	case CodeSkillRevoked:
		return row{key: "skill.revoked", required: []paramSpec{argText("Key")}}, true
	case CodeSkillRejected:
		return row{key: "skill.rejected", required: []paramSpec{argText("Key")}}, true
	case CodeProjectNoRepo:
		return row{key: "project.no_repo", required: []paramSpec{argText(nameParam)}}, true
	case CodeSessionProjectSet:
		return row{key: "session.project_set", required: []paramSpec{argText(nameParam), argText(projectParam)}}, true
	case CodeAccessRefused:
		return row{key: "session.access_refused", required: []paramSpec{argAccessReason(wireReason)}}, true
	case CodeAgentVendorDown:
		return row{key: "agent.vendor_down", required: []paramSpec{argText("Vendor"), argText("Model")}}, true
	case CodeAgentFallbackDown:
		return row{key: "agent.fallback_down", required: []paramSpec{argText("Vendor"), argText("FallbackVendor")}}, true
	case CodeHealthInterfaceDeclaration:
		return row{key: "health.interface_declaration"}, true
	case CodeHealthInterfaceIcon:
		return row{key: "health.interface_icon"}, true
	case CodeHealthInterfaceText:
		return row{key: "health.interface_text"}, true
	case CodeHealthInterfaceCatalog:
		return row{key: "health.interface_catalog"}, true
	case CodeHealthInterfaceVerb:
		return row{key: "health.interface_verb"}, true
	case CodeRequestNotWaiting:
		return row{key: "approval.request_not_waiting", required: []paramSpec{argText("Request")}}, true
	case CodeChoiceRefused:
		return row{key: "session.choice_refused", required: []paramSpec{argText(nameParam)}}, true
	case CodeSessionNotCheckpointable:
		return row{key: "session.not_checkpointable", required: []paramSpec{argText(nameParam)}}, true
	case CodeApprovalPickMalformed:
		return row{key: "approval.pick_malformed", required: []paramSpec{argText(nameParam)}}, true
	case CodeApprovalPickNotOwned:
		return row{key: "approval.pick_not_owned", required: []paramSpec{argText(nameParam)}}, true
	case CodeApproveAskUnauthenticated:
		return row{key: "approve.ask_unauthenticated", required: []paramSpec{argText(nameParam)}}, true
	case CodeMCPHeaderUnauthenticated:
		return row{key: "mcp.header_unauthenticated", required: []paramSpec{argText(nameParam)}}, true
	case CodeMCPHeaderNotYours:
		return row{key: "mcp.header_not_yours", required: []paramSpec{argText(nameParam)}}, true
	case CodeMCPHeaderUnavailable:
		return row{key: "mcp.header_unavailable", required: []paramSpec{argText(nameParam)}}, true
	case CodeMCPHeaderInsecure:
		return row{key: "mcp.header_insecure", required: []paramSpec{argText(nameParam)}}, true
	case CodeAccountTokenRefused:
		return row{key: "account.token_refused", required: []paramSpec{argText(nameParam), argText(commandParam)}}, true
	case CodeAccountTokenExhausted:
		return row{key: "account.token_exhausted", required: []paramSpec{argText(nameParam)}}, true
	case CodeHostOffline:
		return row{key: "host.offline", required: []paramSpec{argText(hostParam)}}, true
	case CodeHostExists:
		return row{key: "host.exists", required: []paramSpec{argText(nameParam)}}, true
	case CodeHostKeyMismatch:
		return row{key: "host.key_mismatch", required: []paramSpec{argText(hostParam)}}, true
	case CodeHostProvisionFailed:
		return row{key: "host.provision_failed", required: []paramSpec{argText(hostParam), argText(wireReason)}}, true
	case CodeHostKeyStoreFailed:
		return row{key: "host.key_store_failed", required: []paramSpec{argText(filePathParam), argText(wireReason)}}, true
	case CodeHostRegisterFailed:
		return row{key: "host.register_failed", required: []paramSpec{argText(hostParam), argText(wireReason)}}, true
	case CodeHostKeyWeak:
		return row{key: "host.key_weak", required: []paramSpec{argText(hostParam)}}, true
	case CodeQuotaLow:
		return row{key: "quota.low", required: []paramSpec{argText("Backend"), argText("Account"), argText("Percent")}}, true
	case CodeSkillPending:
		return row{key: "skill.pending", required: []paramSpec{argText("Key")}}, true
	case CodeSessionChecksRed:
		return row{key: "session.checks_red", required: []paramSpec{argText(nameParam), argText(numberParam)}, optional: []paramSpec{argText("Check"), argText("Failed"), argText("Total")}}, true
	case CodeMCPImportTracked:
		return row{key: "mcp.import_tracked", required: []paramSpec{argText("From")}}, true
	case CodeApprovalReminder:
		return row{key: "approval.reminder", required: []paramSpec{argText(nameParam), argText("Approval")}}, true
	case CodeMemoryCeiling:
		return row{key: "memory.ceiling", required: []paramSpec{argText(nameParam)}, optional: []paramSpec{argText(commandParam), argText(hostParam)}}, true
	case CodeMemoryCeilingLimit:
		return row{key: "memory.ceiling_limit", required: []paramSpec{argText(nameParam), argText("Limit")}, optional: []paramSpec{argText(commandParam), argText(hostParam)}}, true
	case CodeHeldNoticesLost:
		return row{key: "notices.held_lost", required: []paramSpec{argPositiveCount(countName)}}, true
	case CodeIssueTaskUndelivered:
		return row{key: "issue.task_undelivered", required: []paramSpec{argText(issueParam), argPositiveCount(countName)}}, true
	case CodeNoticesUndelivered:
		return row{key: "notices.undelivered", required: []paramSpec{argPositiveCount(countName)}}, true
	case codeEnd:
	}
	return row{}, false
}
