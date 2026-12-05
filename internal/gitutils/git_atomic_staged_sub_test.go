package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_CommitAtomic_StagedOnlySubmodule(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-commitatomic-*")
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

	// Stage a file in parent meta repo
	_ = os.WriteFile(filepath.Join(dir, "META_FEATURE.md"), []byte("staged meta change"), 0644)
	execGit(dir, "add", "META_FEATURE.md")

	err = CommitAtomic(dir, "commit staged feature", true)
	if err != nil {
		t.Errorf("CommitAtomic stagedOnly expected success, got %v", err)
	}
}
