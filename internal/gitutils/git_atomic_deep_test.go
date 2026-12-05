package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_CommitAtomic_UncommittedSubmodule(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-commitatomic-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	execGit := func(d string, args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = d
		_ = cmd.Run()
	}

	execGit(dir, "init")
	execGit(dir, "config", "user.name", "Test")
	execGit(dir, "config", "user.email", "test@example.com")
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Meta"), 0644)
	execGit(dir, "add", ".")
	execGit(dir, "commit", "-m", "init meta")

	// Create submodule
	subDir := filepath.Join(dir, "sub1")
	_ = os.MkdirAll(subDir, 0755)
	execGit(subDir, "init")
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

	// 1. CommitAtomic stagedOnly = true with no staged changes -> error
	err = CommitAtomic(dir, "staged commit", true)
	if err == nil {
		t.Errorf("CommitAtomic stagedOnly without staged changes expected error, got nil")
	}

	// 2. CommitAtomic stagedOnly = false with uncommitted submodule changes
	_ = os.WriteFile(filepath.Join(subDir, "subfile.txt"), []byte("sub content"), 0644)
	err = CommitAtomic(dir, "commit submodule change", false)
	if err != nil {
		t.Errorf("CommitAtomic with uncommitted submodule change failed: %v", err)
	}

	// 3. RegisterVCSWebhook gitlab redirection
	execGit(dir, "remote", "add", "origin", "https://gitlab.com/owner/meta.git")
	_ = RegisterVCSWebhook(dir, "https://api.metastac.kr/webhooks/github", "secret", "")
}
