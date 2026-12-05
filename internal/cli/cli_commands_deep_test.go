package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func execGitInDirSub(d string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Dir = d
	out, err := c.CombinedOutput()
	return string(out), err
}

func TestCLI_Commands_JsonAndTextModes(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-cli-cmds-*")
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
	_ = os.WriteFile(filepath.Join(dir, "file.txt"), []byte("content"), 0644)
	execGit(dir, "add", ".")
	execGit(dir, "commit", "-m", "initial commit")
	execGit(dir, "remote", "add", "origin", "https://github.com/owner/meta.git")

	origDir, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(origDir) }()

	// 1. newCheckoutCmd: jsonOutput = true & false
	jsonOutput = true
	cmdCheckout := newCheckoutCmd()
	_ = cmdCheckout.Flags().Set("create", "true")
	_ = cmdCheckout.RunE(cmdCheckout, []string{"feat-new"})

	jsonOutput = false
	cmdCheckout = newCheckoutCmd()
	_ = cmdCheckout.RunE(cmdCheckout, []string{"feat-new"})

	// 2. newCommitCmd: jsonOutput = true & false
	_ = os.WriteFile(filepath.Join(dir, "file.txt"), []byte("updated content"), 0644)
	jsonOutput = true
	cmdCommit := newCommitCmd()
	_ = cmdCommit.Flags().Set("message", "update file")
	_ = cmdCommit.RunE(cmdCommit, []string{})

	jsonOutput = false
	_ = os.WriteFile(filepath.Join(dir, "file.txt"), []byte("more updates"), 0644)
	cmdCommit = newCommitCmd()
	_ = cmdCommit.Flags().Set("message", "more updates")
	_ = cmdCommit.RunE(cmdCommit, []string{})

	// 3. newPushCmd: jsonOutput = true & false
	jsonOutput = true
	cmdPush := newPushCmd()
	_ = cmdPush.RunE(cmdPush, []string{})

	jsonOutput = false
	cmdPush = newPushCmd()
	_ = cmdPush.RunE(cmdPush, []string{})

	// 4. newCreatePRCmd: invalid merge method error
	jsonOutput = true
	cmdPR := newCreatePRCmd()
	_ = cmdPR.Flags().Set("merge-method", "invalid_method")
	err = cmdPR.RunE(cmdPR, []string{})
	if err == nil {
		t.Errorf("newCreatePRCmd invalid merge method expected error, got nil")
	}

	// 5. newCreatePRCmd: ForceWeb = true with jsonOutput = true & false
	jsonOutput = true
	cmdPR = newCreatePRCmd()
	_ = cmdPR.Flags().Set("web", "true")
	_ = cmdPR.Flags().Set("merge-method", "squash")
	_ = cmdPR.RunE(cmdPR, []string{})

	jsonOutput = false
	cmdPR = newCreatePRCmd()
	_ = cmdPR.Flags().Set("web", "true")
	_ = cmdPR.RunE(cmdPR, []string{})
}
