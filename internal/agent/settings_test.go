package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/steveyegge/gastown/internal/config"
)

func TestEnsureSettings(t *testing.T) {
	// Setup temporary directory
	tempDir, err := os.MkdirTemp("", "agent_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	tests := []struct {
		name        string
		agentConfig *config.RuntimeConfig
		role        string
		shouldExist bool
	}{
		{
			name:        "Claude agent",
			agentConfig: &config.RuntimeConfig{Command: "claude"},
			role:        "polecat",
			shouldExist: true,
		},
		{
			name:        "Gemini agent",
			agentConfig: &config.RuntimeConfig{Command: "gemini"},
			role:        "polecat",
			shouldExist: false,
		},
		{
			name:        "Custom Claude agent",
			agentConfig: &config.RuntimeConfig{Command: "claude-glm"},
			role:        "polecat",
			shouldExist: true,
		},
		{
			name:        "Nil config (default to Claude)",
			agentConfig: nil,
			role:        "polecat",
			shouldExist: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workDir := filepath.Join(tempDir, tt.name)
			if err := os.MkdirAll(workDir, 0755); err != nil {
				t.Fatal(err)
			}

			if err := EnsureSettings(workDir, tt.role, tt.agentConfig); err != nil {
				t.Errorf("EnsureSettings() error = %v", err)
			}

			settingsPath := filepath.Join(workDir, ".claude", "settings.json")
			_, err := os.Stat(settingsPath)
			exists := err == nil

			if exists != tt.shouldExist {
				t.Errorf("settings.json exists = %v, want %v", exists, tt.shouldExist)
			}
		})
	}
}

func TestIsClaude(t *testing.T) {
	tests := []struct {
		name        string
		agentConfig *config.RuntimeConfig
		want        bool
	}{
		{
			name:        "Claude",
			agentConfig: &config.RuntimeConfig{Command: "claude"},
			want:        true,
		},
		{
			name:        "Claude Code",
			agentConfig: &config.RuntimeConfig{Command: "claudecode"},
			want:        true,
		},
		{
			name:        "Claude Wrapper",
			agentConfig: &config.RuntimeConfig{Command: "my-claude-wrapper"},
			want:        true,
		},
		{
			name:        "Claude Path",
			agentConfig: &config.RuntimeConfig{Command: "/usr/bin/claude"},
			want:        true,
		},
		{
			name:        "Gemini",
			agentConfig: &config.RuntimeConfig{Command: "gemini"},
			want:        false,
		},
		{
			name:        "Nil config",
			agentConfig: nil,
			want:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsClaude(tt.agentConfig); got != tt.want {
				t.Errorf("IsClaude() = %v, want %v", got, tt.want)
			}
		})
	}
}
