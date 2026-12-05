package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_CheckoutBranch_SubmoduleBranchFallback(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-checkout-*")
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

	// Pre-create branch feat-existing in submodule only
	execGit(subDir, "branch", "feat-existing")

	// Add submodule config
	gitmodules := `[submodule "sub1"]
	path = sub1
	url = ./sub1`
	_ = os.WriteFile(filepath.Join(dir, ".gitmodules"), []byte(gitmodules), 0644)
	execGit(dir, "add", ".gitmodules")
	execGit(dir, "commit", "-m", "add gitmodules")

	// CheckoutBranch with create = true when branch exists in submodule
	err = CheckoutBranch(dir, "feat-existing", true)
	if err != nil {
		t.Errorf("CheckoutBranch submodule fallback expected success, got %v", err)
	}
}
