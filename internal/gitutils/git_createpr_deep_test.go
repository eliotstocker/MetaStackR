package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_CreatePRs_ErrorBranches(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-createpr-*")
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

	// 1. CreatePRs with no feature branches -> error
	_, err = CreatePRs(dir, CreatePROptions{BaseBranch: "main"})
	if err == nil {
		t.Errorf("CreatePRs with no feature branches expected error, got nil")
	}

	// 2. CreatePRs with unknown VCS provider
	execGit(dir, "checkout", "-b", "feat-a")
	execGit(dir, "remote", "add", "origin", "https://unknownvcs.com/owner/repo.git")

	results, err := CreatePRs(dir, CreatePROptions{BaseBranch: "main"})
	if err != nil {
		t.Errorf("CreatePRs unknown VCS provider expected no top-level error, got %v", err)
	}
	if len(results) == 0 || results[0].Error == "" {
		t.Errorf("CreatePRs unknown VCS provider expected result error, got %v", results)
	}
}
