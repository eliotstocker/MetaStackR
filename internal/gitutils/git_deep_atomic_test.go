package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_GetGitLabToken_Env(t *testing.T) {
	os.Setenv("GITLAB_TOKEN", "gl_env_tok_123")
	tok := GetGitLabToken()
	if tok != "gl_env_tok_123" {
		t.Errorf("GetGitLabToken expected gl_env_tok_123, got %s", tok)
	}
}

func TestGitUtils_CommitAtomic_StagedOnly(t *testing.T) {
	// Create mock git repos for parent and submodule
	parentDir, err := os.MkdirTemp("", "gitmeta-test-parent-*")
	if err != nil {
		t.Fatalf("Failed to create temp parent dir: %v", err)
	}
	defer os.RemoveAll(parentDir)

	subDir := filepath.Join(parentDir, "sub1")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subDir: %v", err)
	}

	execGit := func(dir string, args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		_ = cmd.Run()
	}

	execGit(parentDir, "init")
	execGit(parentDir, "config", "user.name", "Test")
	execGit(parentDir, "config", "user.email", "test@example.com")

	execGit(subDir, "init")
	execGit(subDir, "config", "user.name", "Test")
	execGit(subDir, "config", "user.email", "test@example.com")

	// Create initial commit in submodule
	subFile := filepath.Join(subDir, "file.txt")
	os.WriteFile(subFile, []byte("submodule initial"), 0644)
	execGit(subDir, "add", "file.txt")
	execGit(subDir, "commit", "-m", "initial sub commit")

	// Track submodule in parent
	execGit(parentDir, "-c", "protocol.file.allow=always", "submodule", "add", "./sub1", "sub1")
	execGit(parentDir, "commit", "-m", "add submodule sub1")

	// 1. stagedOnly = true with NO staged changes -> expect error
	err = CommitAtomic(parentDir, "test staged fail", true)
	if err == nil {
		t.Errorf("CommitAtomic stagedOnly=true with no staged changes expected error, got nil")
	}

	// 2. stagedOnly = true WITH staged change in submodule
	os.WriteFile(subFile, []byte("submodule modified staged"), 0644)
	execGit(subDir, "add", "file.txt")

	err = CommitAtomic(parentDir, "test staged success", true)
	if err != nil {
		t.Errorf("CommitAtomic stagedOnly=true with staged changes failed: %v", err)
	}
}
