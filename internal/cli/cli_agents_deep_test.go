package cli

import (
	"os"
	"os/exec"
	"testing"
)

func TestCLI_AgentsCmd_BothModes(t *testing.T) {
	// 1. jsonOutput = false
	jsonOutput = false
	cmd := newAgentsCmd()
	err := cmd.RunE(cmd, []string{})
	if err != nil {
		t.Errorf("newAgentsCmd text output failed: %v", err)
	}

	// 2. jsonOutput = true
	jsonOutput = true
	cmd = newAgentsCmd()
	err = cmd.RunE(cmd, []string{})
	if err != nil {
		t.Errorf("newAgentsCmd json output failed: %v", err)
	}
}

func TestCLI_SetupWebhookCmd(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-cli-webhook-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	execGit := func(d string, args ...string) {
		c := exec.Command("git", args...)
		c.Dir = d
		_ = c.Run()
	}

	execGit(dir, "init")
	execGit(dir, "remote", "add", "origin", "https://github.com/owner/repo.git")

	origDir, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(origDir) }()

	// jsonOutput = false
	jsonOutput = false
	cmd := newSetupWebhookCmd()
	_ = cmd.Flags().Set("url", "https://example.com/webhook")
	_ = cmd.Flags().Set("secret", "sec123")
	_ = cmd.RunE(cmd, []string{})

	// jsonOutput = true
	jsonOutput = true
	cmd = newSetupWebhookCmd()
	_ = cmd.Flags().Set("url", "https://example.com/webhook")
	_ = cmd.Flags().Set("secret", "sec123")
	_ = cmd.RunE(cmd, []string{})
}
