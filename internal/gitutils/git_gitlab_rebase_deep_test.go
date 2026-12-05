package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_GetGitLabToken_Env_And_RebaseSubmodules(t *testing.T) {
	// 1. GetGitLabToken env var branch
	origToken := os.Getenv("GITLAB_TOKEN")
	os.Setenv("GITLAB_TOKEN", "glpat_test_token_123")
	tok := GetGitLabToken()
	if origToken != "" {
		os.Setenv("GITLAB_TOKEN", origToken)
	} else {
		os.Unsetenv("GITLAB_TOKEN")
	}

	if tok != "glpat_test_token_123" {
		t.Errorf("GetGitLabToken env var expected 'glpat_test_token_123', got '%s'", tok)
	}

	// 2. RebaseUpstream with submodules
	dir, err := os.MkdirTemp("", "gitmeta-rebase-*")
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

	// Create submodule
	subDir := filepath.Join(dir, "sub1")
	_ = os.MkdirAll(subDir, 0755)
	execGit(subDir, "init", "-b", "main")
	execGit(subDir, "config", "user.name", "Test")
	execGit(subDir, "config", "user.email", "test@example.com")
	_ = os.WriteFile(filepath.Join(subDir, "README.md"), []byte("# Sub"), 0644)
	execGit(subDir, "add", ".")
	execGit(subDir, "commit", "-m", "init sub")

	// Add submodule config
	gitmodules := `[submodule "sub1"]
	path = sub1
	url = ./sub1`
	_ = os.WriteFile(filepath.Join(dir, ".gitmodules"), []byte(gitmodules), 0644)
	execGit(dir, "add", ".gitmodules")
	execGit(dir, "commit", "-m", "add gitmodules")

	// Add origin remotes so origin/main ref exists
	execGit(dir, "remote", "add", "origin", dir)
	execGit(dir, "fetch", "origin")
	execGit(subDir, "remote", "add", "origin", subDir)
	execGit(subDir, "fetch", "origin")

	err = RebaseUpstream(dir, "main")
	if err != nil {
		t.Errorf("RebaseUpstream main expected success, got %v", err)
	}
}
