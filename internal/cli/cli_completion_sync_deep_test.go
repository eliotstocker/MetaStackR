package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLI_Completion_Sync_Rebase_Deep(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-cli-compl-*")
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
	execGit(dir, "config", "user.name", "Test")
	execGit(dir, "config", "user.email", "test@example.com")
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Meta"), 0644)
	execGit(dir, "add", ".")
	execGit(dir, "commit", "-m", "init meta")

	origDir, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(origDir) }()

	// 1. Completion command tests
	rootCmd := NewRootCmd()
	cmdCompl := newCompletionCmd(rootCmd)

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		err := cmdCompl.RunE(cmdCompl, []string{shell})
		if err != nil {
			t.Errorf("completion for %s failed: %v", shell, err)
		}
	}

	// 2. newSyncCmd tests
	jsonOutput = true
	cmdSync := newSyncCmd()
	_ = cmdSync.RunE(cmdSync, []string{})

	jsonOutput = false
	cmdSync = newSyncCmd()
	_ = cmdSync.RunE(cmdSync, []string{})

	// 3. newRebaseCmd tests
	jsonOutput = true
	cmdRebase := newRebaseCmd()
	_ = cmdRebase.RunE(cmdRebase, []string{"main"})

	jsonOutput = false
	cmdRebase = newRebaseCmd()
	_ = cmdRebase.RunE(cmdRebase, []string{"main"})
}
