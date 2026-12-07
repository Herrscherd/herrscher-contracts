package contracts

import (
	"fmt"
	"sort"
	"strings"
)

// The environment variable NAMES that carry a gateway route from the host down to a vendor CLI.
const (
	// EnvAnthropicBaseURL redirects the claude CLI at the gateway.
	EnvAnthropicBaseURL = "ANTHROPIC_BASE_URL"
	// EnvAnthropicAPIKey rather than ANTHROPIC_AUTH_TOKEN: it is the first slot in the credential resolution order, so it reliably takes precedence over a subscription OAuth session.
	EnvAnthropicAPIKey = "ANTHROPIC_API_KEY"
	// EnvOpenAIBaseURL is the codex counterpart of EnvAnthropicBaseURL.
	EnvOpenAIBaseURL = "OPENAI_BASE_URL"
	// EnvNeubloxToken is the gateway credential for codex.
	EnvNeubloxToken = "NEUBLOX_TOKEN"
	// EnvMCPConfig is the path of one session's MCP config file, handed to the claude CLI as --mcp-config.
	EnvMCPConfig = "HERRSCHER_MCP_CONFIG"
)

// MergeEnv overlays extra onto base, in the "K=V" format of os.Environ().
func MergeEnv(base []string, extra map[string]string) []string {
	if len(extra) == 0 {
		return base
	}
	out := make([]string, 0, len(base)+len(extra))
	for _, entry := range base {
		if k, _, found := strings.Cut(entry, "="); found {
			if _, override := extra[k]; override {
				continue
			}
		}
		out = append(out, entry)
	}
	keys := make([]string, 0, len(extra))
	for k := range extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, k+"="+extra[k])
	}
	return out
}

// ParseEnvSetting decodes the value of the "env" setting: K=V pairs separated by newlines.
func ParseEnvSetting(setting string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(setting, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || key == "" {
			continue
		}
		out[key] = value
	}
	return out
}

// EncodeEnvSetting is the inverse of ParseEnvSetting.
func EncodeEnvSetting(env map[string]string) string {
	if len(env) == 0 {
		return ""
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&builder, "%s=%s\n", k, env[k])
	}
	return builder.String()
}

// The environment variable NAMES that carry a session's approval policy from the host down to a backend that gates in-process.
const (
	// EnvApprovalsMode carries the session's approval mode: "ask" or "strict".
	EnvApprovalsMode = "HERRSCHER_APPROVALS_MODE"
	// EnvApprovalsSession is the session name a backend passes back when it asks, without which there is nothing to ask about.
	EnvApprovalsSession = "HERRSCHER_SESSION"
	// EnvApprovalsBin is the herrscher binary a backend asks with.
	EnvApprovalsBin = "HERRSCHER_APPROVALS_BIN"
)

const approvalsModeBypass = "bypass"

// ApprovalsEnv encodes a session's gate for a backend child process.
func ApprovalsEnv(session, mode, bin string) map[string]string {
	if session == "" || bin == "" || mode == "" || mode == approvalsModeBypass {
		return nil
	}
	return map[string]string{
		EnvApprovalsMode:    mode,
		EnvApprovalsSession: session,
		EnvApprovalsBin:     bin,
	}
}

// ApprovalsFromEnv decodes what ApprovalsEnv wrote.
func ApprovalsFromEnv(look func(string) string) ApprovalsGate {
	if look == nil {
		return ApprovalsGate{}
	}
	mode := strings.TrimSpace(look(EnvApprovalsMode))
	session := strings.TrimSpace(look(EnvApprovalsSession))
	bin := strings.TrimSpace(look(EnvApprovalsBin))
	return ApprovalsGate{
		Session: session,
		Mode:    mode,
		Bin:     bin,
		Gated:   mode != "" && mode != approvalsModeBypass && session != "" && bin != "",
	}
}

// ApprovalsGate is the approvals route a spawn decoded from its environment.
type ApprovalsGate struct {
	Session string
	Mode    string
	Bin     string
	Gated   bool
}
