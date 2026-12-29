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

var codeTable = [codeEnd]row{
	CodeSessionNotFound:                  {key: "session.not_found", required: []paramSpec{argText(nameParam)}},
	CodeSessionExists:                    {key: "session.exists", required: []paramSpec{argText(nameParam)}},
	CodeUnknownAgent:                     {key: "agent.unknown", required: []paramSpec{argText(nameParam)}},
	CodeSessionCreated:                   {key: "session.created", required: []paramSpec{argText(nameParam)}},
	CodeSessionClosed:                    {key: "session.closed", required: []paramSpec{argText(nameParam)}},
	CodeUnexpected:                       {key: "internal.unexpected", required: []paramSpec{argText(detailParam)}},
	CodeSettingInvalid:                   {key: "setting.invalid", required: []paramSpec{argText("Setting"), argText(valueParam)}},
	CodeSettingMissing:                   {key: "setting.missing", required: []paramSpec{argText("Settings")}},
	CodeNodeMerged:                       {key: "node.merged"},
	CodeCompactUnavailable:               {key: "compact.unavailable", required: []paramSpec{argText(wireReason)}},
	CodeCompacted:                        {key: "compaction.done"},
	CodeAddressPlaintextRefused:          {key: "address.plaintext_refused", required: []paramSpec{argText("Address")}},
	CodeCompactTimeoutInvalid:            {key: "compact.timeout_invalid"},
	CodeCompactInstructionRefused:        {key: "compact.instruction_refused"},
	CodeCompactNoThread:                  {key: "compact.no_thread"},
	CodeSessionLimit:                     {key: "session.limit", required: []paramSpec{argCount(countName)}},
	CodeNoHome:                           {key: "home.missing"},
	CodeNoHostRegistered:                 {key: "host.none_registered"},
	CodeServiceControlUnavailable:        {key: "service.control_unavailable"},
	CodeModelRequired:                    {key: "model.required"},
	CodeExplicitCmdRefused:               {key: "cmd.explicit_refused"},
	CodeInvalidValue:                     {key: "value.invalid", required: []paramSpec{argText("Field"), argText(valueParam)}},
	CodeSharedAgent:                      {key: "agent.shared_refused", required: []paramSpec{argText("Agent")}},
	CodeUnknownApprovalMode:              {key: "approval.mode_unknown", required: []paramSpec{argText("Mode"), argList(modesParam)}},
	CodeAgentExists:                      {key: "agent.exists", required: []paramSpec{argText(nameParam)}},
	CodeAgentInvalidName:                 {key: "agent.invalid_name", required: []paramSpec{argText(nameParam)}},
	CodeAgentNotFound:                    {key: "agent.not_found", required: []paramSpec{argText(nameParam)}},
	CodeUnsupportedHomeType:              {key: "home.type_unsupported", required: []paramSpec{argText("Type")}},
	CodeEntityNotFound:                   {key: "entity.not_found", required: []paramSpec{argText(kindParam), argText(nameParam)}},
	CodeEntityUnknown:                    {key: "entity.unknown", required: []paramSpec{argText(kindParam), argText(nameParam)}},
	CodeScheduleNotFound:                 {key: "schedule.not_found", required: []paramSpec{argText(nameParam)}},
	CodeChannelKindUnder:                 {key: "channel.kind_under", required: []paramSpec{argRef("Channel"), argText(kindParam), argList(kindsParam)}},
	CodeChannelKindHome:                  {key: "channel.kind_home", required: []paramSpec{argRef("Channel"), argText(kindParam), argList(kindsParam)}},
	CodeInvalidValueHint:                 {key: "value.invalid_hint", required: []paramSpec{argText("Field"), argText(valueParam), argText("Hint")}},
	CodeSessionCloseDirty:                {key: "session.close_dirty", required: []paramSpec{argText(nameParam)}},
	CodeHealthConnected:                  {key: "health.connected"},
	CodeHealthSignedInAs:                 {key: "health.signed_in_as", required: []paramSpec{argText(nameParam)}},
	CodeHealthNotLoggedIn:                {key: "health.not_logged_in"},
	CodeHealthRateLimited:                {key: "health.rate_limited"},
	CodeHealthCredentialsRefused:         {key: "health.credentials_refused"},
	CodeHealthUnreachable:                {key: "health.unreachable", required: []paramSpec{argText(wireReason)}},
	CodeHealthEnvMissing:                 {key: "health.env_missing", required: []paramSpec{argText(nameParam)}},
	CodeHealthRemedyRun:                  {key: "health.remedy_run", required: []paramSpec{argText(commandParam)}},
	CodeHealthRemedyEnvRestart:           {key: "health.remedy_env_restart", required: []paramSpec{argText(nameParam)}},
	CodeAccountFallback:                  {key: "account.fallback", required: []paramSpec{argText("From"), argText("To")}},
	CodeAccountNoQuota:                   {key: "account.no_quota", required: []paramSpec{argText("Backend"), argText("Account")}},
	CodeTurnInterrupted:                  {key: "turn.interrupted"},
	CodeResumeLost:                       {key: "session.resume_lost"},
	CodeHealthRepoAccessUnreadable:       {key: "health.repo_access_unreadable", required: []paramSpec{argText(repoParam), argText(wireReason)}},
	CodeProjectNotFound:                  {key: "project.not_found", required: []paramSpec{argText(nameParam)}},
	CodeProjectExists:                    {key: "project.exists", required: []paramSpec{argText(nameParam)}},
	CodeRepoNotInProject:                 {key: "repo.not_in_project", required: []paramSpec{argText(repoParam), argText(projectParam)}},
	CodeRepoAmbiguous:                    {key: "repo.ambiguous", required: []paramSpec{argText(projectParam), argText("Repos")}},
	CodeRepoNotFound:                     {key: "repo.not_found", required: []paramSpec{argText(nameParam)}},
	CodeMCPSignInRequired:                {key: "turn.mcp_signin_required", required: []paramSpec{argText(nameParam), argText(commandParam)}},
	CodeMCPSignInExpired:                 {key: "turn.mcp_signin_expired", required: []paramSpec{argText("Names")}},
	CodeTurnTokenCeiling:                 {key: "turn.token_ceiling", required: []paramSpec{argText("Spent"), argText("Margin")}},
	CodeConnectorSignIn:                  {key: "connector.sign_in", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam), argText("Link")}},
	CodeConnectorSignInOAuth:             {key: "connector.sign_in_oauth", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam), argText("Link")}},
	CodeConnectorSignInLinkStays:         {key: "connector.sign_in_link_stays", required: []paramSpec{argText(familyParam), argText(instanceParam)}},
	CodeConnectorReconnect:               {key: "connector.reconnect", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam)}},
	CodeSessionPRMerged:                  {key: "session.pr_merged", required: []paramSpec{argText(nameParam), argText(numberParam)}, optional: []paramSpec{argText("Title")}},
	CodeSessionPRClosed:                  {key: "session.pr_closed", required: []paramSpec{argText(nameParam), argText(numberParam)}},
	CodeSessionPrepareFailed:             {key: "session.prepare_failed", required: []paramSpec{argText(nameParam), argText(detailParam)}},
	CodeSessionLaunchFailed:              {key: "session.launch_failed", required: []paramSpec{argText(nameParam), argText(detailParam)}},
	CodeSelfToolsRefused:                 {key: "selftools.refused", required: []paramSpec{argText(subjectParam), argText(detailParam)}},
	CodeSelfToolsRanAsked:                {key: "selftools.ran_asked", required: []paramSpec{argText(subjectParam)}},
	CodeSelfToolsRanSteward:              {key: "selftools.ran_steward", required: []paramSpec{argText(subjectParam)}},
	CodeSelfToolsRanDirect:               {key: "selftools.ran_direct", required: []paramSpec{argText(subjectParam)}},
	CodeSelfToolsFailedAsked:             {key: "selftools.failed_asked", required: []paramSpec{argText(subjectParam), argText(detailParam)}},
	CodeSelfToolsFailedSteward:           {key: "selftools.failed_steward", required: []paramSpec{argText(subjectParam), argText(detailParam)}},
	CodeSelfToolsFailedDirect:            {key: "selftools.failed_direct", required: []paramSpec{argText(subjectParam), argText(detailParam)}},
	CodeDaemonEnvRequested:               {key: "daemon.env_requested", required: []paramSpec{argText("Key"), argText(wireReason)}},
	CodeConnectorLinkUnrecorded:          {key: "connector.link_unrecorded"},
	CodeOperatorLedgerUnreadable:         {key: "operator.ledger_unreadable", required: []paramSpec{argText(familyParam)}},
	CodeConnectorAddRequested:            {key: "connector.add_requested", required: []paramSpec{argText(familyParam), argText(instanceParam), argText(kindParam), argText(commandParam)}},
	CodeDaemonRestartResumed:             {key: "daemon.restart_resumed"},
	CodeSessionBannerWorktree:            {key: "session.banner.worktree", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(filePathParam), argText(branchParam), argText(commandParam)}},
	CodeSessionBannerWorktreeModel:       {key: "session.banner.worktree_model", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(filePathParam), argText(branchParam), argText(commandParam), argText(modelParam)}},
	CodeSessionBannerShared:              {key: "session.banner.shared", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam)}},
	CodeSessionBannerSharedModel:         {key: "session.banner.shared_model", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam), argText(modelParam)}},
	CodeSessionBannerNotGit:              {key: "session.banner.not_git", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam)}},
	CodeSessionBannerNotGitModel:         {key: "session.banner.not_git_model", required: []paramSpec{argText(nameParam), argText(projectParam), argText(repoParam), argText(commandParam), argText(modelParam)}},
	CodeSessionMCPProfile:                {key: "session.mcp_profile", required: []paramSpec{argText(roleParam), argText(keptParam), argText(droppedParam)}},
	CodeSessionMCPProfileKeptNone:        {key: "session.mcp_profile.kept_none", required: []paramSpec{argText(roleParam), argText(droppedParam)}},
	CodeSessionMCPProfileDroppedNone:     {key: "session.mcp_profile.dropped_none", required: []paramSpec{argText(roleParam), argText(keptParam)}},
	CodeSessionMCPProfileNone:            {key: "session.mcp_profile.none", required: []paramSpec{argText(roleParam)}},
	CodeSessionBaseIgnored:               {key: "session.base_ignored", required: []paramSpec{argText(refParam)}},
	CodeSessionBaseIgnoredShared:         {key: "session.base_ignored_shared", required: []paramSpec{argText(refParam)}},
	CodeSessionWorkdirGone:               {key: "session.workdir_gone", required: []paramSpec{argText(nameParam), argText(detailParam)}},
	CodeSessionBannerNoRepoWorktree:      {key: "session.banner.no_repo_worktree", required: []paramSpec{argText(nameParam), argText(commandParam), argText(filePathParam), argText(branchParam)}},
	CodeSessionBannerNoRepoWorktreeModel: {key: "session.banner.no_repo_worktree_model", required: []paramSpec{argText(nameParam), argText(commandParam), argText(filePathParam), argText(branchParam), argText(modelParam)}},
	CodeSessionBannerNoRepoShared:        {key: "session.banner.no_repo_shared", required: []paramSpec{argText(nameParam), argText(commandParam)}},
	CodeSessionBannerNoRepoSharedModel:   {key: "session.banner.no_repo_shared_model", required: []paramSpec{argText(nameParam), argText(commandParam), argText(modelParam)}},
	CodeSessionBannerNoRepoNotGit:        {key: "session.banner.no_repo_not_git", required: []paramSpec{argText(nameParam), argText(commandParam)}},
	CodeSessionBannerNoRepoNotGitModel:   {key: "session.banner.no_repo_not_git_model", required: []paramSpec{argText(nameParam), argText(commandParam), argText(modelParam)}},
	CodeConnectorNotice:                  {key: "connector.notice", required: []paramSpec{argConnectorText(textParam)}},
	CodeConnectorWithdrawStuck:           {key: "connector.withdraw_stuck", required: []paramSpec{argText(familyParam), argText(instanceParam)}},
	CodeOperatorPostUndrawn:              {key: "operator.post_undrawn", required: []paramSpec{argText(familyParam)}},
	CodeMemoryRestored:                   {key: "memory.restored", required: []paramSpec{argText("Key")}},
	CodeSkillApproved:                    {key: "skill.approved", required: []paramSpec{argText("Key")}},
	CodeSkillRevoked:                     {key: "skill.revoked", required: []paramSpec{argText("Key")}},
	CodeProjectNoRepo:                    {key: "project.no_repo", required: []paramSpec{argText(nameParam)}},
	CodeSessionProjectSet:                {key: "session.project_set", required: []paramSpec{argText(nameParam), argText(projectParam)}},
	CodeAccessRefused:                    {key: "session.access_refused", required: []paramSpec{argAccessReason(wireReason)}},
	CodeAgentVendorDown:                  {key: "agent.vendor_down", required: []paramSpec{argText("Vendor"), argText("Model")}},
	CodeAgentFallbackDown:                {key: "agent.fallback_down", required: []paramSpec{argText("Vendor"), argText("FallbackVendor")}},
	CodeHealthInterfaceDeclaration:       {key: "health.interface_declaration"},
	CodeHealthInterfaceIcon:              {key: "health.interface_icon"},
	CodeHealthInterfaceText:              {key: "health.interface_text"},
	CodeHealthInterfaceCatalog:           {key: "health.interface_catalog"},
	CodeHealthInterfaceVerb:              {key: "health.interface_verb"},
	CodeRequestNotWaiting:                {key: "approval.request_not_waiting", required: []paramSpec{argText("Request")}},
	CodeChoiceRefused:                    {key: "session.choice_refused", required: []paramSpec{argText(nameParam)}},
	CodeSessionNotCheckpointable:         {key: "session.not_checkpointable", required: []paramSpec{argText(nameParam)}},
	CodeApprovalPickMalformed:            {key: "approval.pick_malformed", required: []paramSpec{argText(nameParam)}},
	CodeApprovalPickNotOwned:             {key: "approval.pick_not_owned", required: []paramSpec{argText(nameParam)}},
	CodeApproveAskUnauthenticated:        {key: "approve.ask_unauthenticated", required: []paramSpec{argText(nameParam)}},
	CodeMCPHeaderUnauthenticated:         {key: "mcp.header_unauthenticated", required: []paramSpec{argText(nameParam)}},
	CodeMCPHeaderNotYours:                {key: "mcp.header_not_yours", required: []paramSpec{argText(nameParam)}},
	CodeMCPHeaderUnavailable:             {key: "mcp.header_unavailable", required: []paramSpec{argText(nameParam)}},
	CodeMCPHeaderInsecure:                {key: "mcp.header_insecure", required: []paramSpec{argText(nameParam)}},
	CodeAccountTokenRefused:              {key: "account.token_refused", required: []paramSpec{argText(nameParam), argText(commandParam)}},
	CodeAccountTokenExhausted:            {key: "account.token_exhausted", required: []paramSpec{argText(nameParam)}},
	CodeHostOffline:                      {key: "host.offline", required: []paramSpec{argText(hostParam)}},
	CodeHostExists:                       {key: "host.exists", required: []paramSpec{argText(nameParam)}},
	CodeHostKeyMismatch:                  {key: "host.key_mismatch", required: []paramSpec{argText(hostParam)}},
	CodeHostProvisionFailed:              {key: "host.provision_failed", required: []paramSpec{argText(hostParam), argText(wireReason)}},
	CodeHostKeyStoreFailed:               {key: "host.key_store_failed", required: []paramSpec{argText(filePathParam), argText(wireReason)}},
	CodeHostRegisterFailed:               {key: "host.register_failed", required: []paramSpec{argText(hostParam), argText(wireReason)}},
	CodeHostKeyWeak:                      {key: "host.key_weak", required: []paramSpec{argText(hostParam)}},
	CodeQuotaLow:                         {key: "quota.low", required: []paramSpec{argText("Backend"), argText("Account"), argText("Percent")}},
	CodeSkillPending:                     {key: "skill.pending", required: []paramSpec{argText("Key")}},
	CodeSessionChecksRed:                 {key: "session.checks_red", required: []paramSpec{argText(nameParam), argText(numberParam)}, optional: []paramSpec{argText("Check"), argText("Failed"), argText("Total")}},
	CodeMCPImportTracked:                 {key: "mcp.import_tracked", required: []paramSpec{argText("From")}},
	CodeApprovalReminder:                 {key: "approval.reminder", required: []paramSpec{argText(nameParam), argText("Approval")}},
	CodeMemoryCeiling:                    {key: "memory.ceiling", required: []paramSpec{argText(nameParam)}, optional: []paramSpec{argText(commandParam), argText(hostParam)}},
	CodeMemoryCeilingLimit:               {key: "memory.ceiling_limit", required: []paramSpec{argText(nameParam), argText("Limit")}, optional: []paramSpec{argText(commandParam), argText(hostParam)}},
	CodeHeldNoticesLost:                  {key: "notices.held_lost", required: []paramSpec{argPositiveCount(countName)}},
	CodeIssueTaskUndelivered:             {key: "issue.task_undelivered", required: []paramSpec{argText(issueParam), argPositiveCount(countName)}},
	CodeNoticesUndelivered:               {key: "notices.undelivered", required: []paramSpec{argPositiveCount(countName)}},
}
