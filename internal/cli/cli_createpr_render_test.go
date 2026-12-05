package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLI_CreatePRCmd_TerminalRendering(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-cli-prrender-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	execGit := func(d string, args ...string) {
		c := exec.Command("git", args...)
		c.Dir = d
		_ = c.Run()
	}

	execGit(dir, "init", "-b", "main")
	execGit(dir, "config", "user.name", "Test")
	execGit(dir, "config", "user.email", "test@example.com")
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Meta"), 0644)
	execGit(dir, "add", ".")
	execGit(dir, "commit", "-m", "init meta")
	execGit(dir, "checkout", "-b", "feat-a")
	execGit(dir, "remote", "add", "origin", "https://github.com/owner/meta.git")

	origDir, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(origDir) }()

	jsonOutput = false
	cmdPR := newCreatePRCmd()
	_ = cmdPR.Flags().Set("web", "true")
	err = cmdPR.RunE(cmdPR, []string{})
	if err != nil {
		t.Logf("newCreatePRCmd terminal rendering run note: %v", err)
	}
}
