package agent

import (
	"strings"

	"github.com/steveyegge/gastown/internal/claude"
	"github.com/steveyegge/gastown/internal/config"
)

// EnsureSettings ensures configuration files exist for the specified agent.
// For Claude, this creates .claude/settings.json.
// For other agents (e.g., Gemini), it may do nothing.
func EnsureSettings(workDir, role string, rc *config.RuntimeConfig) error {
	if IsClaude(rc) {
		return claude.EnsureSettingsForRole(workDir, role)
	}

	// Gemini and others don't currently require a settings file.
	return nil
}

// IsClaude checks if the runtime config corresponds to a Claude agent.
// Returns true if rc is nil (default) or if the command indicates Claude.
func IsClaude(rc *config.RuntimeConfig) bool {
	if rc == nil {
		return true // Default to Claude
	}

	cmd := rc.Command
	// Check for "claude", "claudecode", or typical wrappers
	return cmd == "claude" ||
		cmd == "claudecode" ||
		strings.HasSuffix(cmd, "/claude") ||
		strings.Contains(cmd, "claude-")
}
