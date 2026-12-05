package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLI_Subcommands_ErrorBranches(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-cli-errs-*")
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

	// 1. newCheckoutCmd error (missing branch arg)
	jsonOutput = true
	cmdCheckout := newCheckoutCmd()
	_ = cmdCheckout.RunE(cmdCheckout, []string{"nonexistent-branch-12345"})

	jsonOutput = false
	cmdCheckout = newCheckoutCmd()
	_ = cmdCheckout.RunE(cmdCheckout, []string{"nonexistent-branch-12345"})

	// 2. newCommitCmd error
	jsonOutput = true
	cmdCommit := newCommitCmd()
	_ = cmdCommit.RunE(cmdCommit, []string{})

	jsonOutput = false
	cmdCommit = newCommitCmd()
	_ = cmdCommit.RunE(cmdCommit, []string{})

	// 3. newPushCmd error (no remote origin configured)
	jsonOutput = true
	cmdPush := newPushCmd()
	_ = cmdPush.RunE(cmdPush, []string{})

	jsonOutput = false
	cmdPush = newPushCmd()
	_ = cmdPush.RunE(cmdPush, []string{})

	// 4. newCreatePRCmd error (invalid merge-method)
	jsonOutput = true
	cmdPR := newCreatePRCmd()
	_ = cmdPR.Flags().Set("merge-method", "invalid-method-xyz")
	_ = cmdPR.RunE(cmdPR, []string{})

	jsonOutput = false
	cmdPR = newCreatePRCmd()
	_ = cmdPR.Flags().Set("merge-method", "invalid-method-xyz")
	_ = cmdPR.RunE(cmdPR, []string{})
}
