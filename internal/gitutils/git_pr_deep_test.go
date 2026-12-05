package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_GetGitLabToken_And_CreatePRs_ForceWeb(t *testing.T) {
	// 1. GetGitLabToken: test GITLAB_PRIVATE_TOKEN env var
	os.Setenv("GITLAB_PRIVATE_TOKEN", "glpat-env-test")
	t.Cleanup(func() { os.Unsetenv("GITLAB_PRIVATE_TOKEN") })

	tok := GetGitLabToken()
	if tok != "glpat-env-test" {
		t.Errorf("GetGitLabToken expected glpat-env-test, got %s", tok)
	}

	// 2. CreatePRs with ForceWeb = true
	dir, err := os.MkdirTemp("", "gitmeta-createprs-*")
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
	execGit(dir, "remote", "add", "origin", "https://github.com/owner/meta.git")
	execGit(dir, "checkout", "-b", "feature-a")

	// Create submodule
	subDir := filepath.Join(dir, "sub1")
	_ = os.MkdirAll(subDir, 0755)
	execGit(subDir, "init")
	execGit(subDir, "config", "user.name", "Test")
	execGit(subDir, "config", "user.email", "test@example.com")
	_ = os.WriteFile(filepath.Join(subDir, "README.md"), []byte("# Sub"), 0644)
	execGit(subDir, "add", ".")
	execGit(subDir, "commit", "-m", "init sub")
	execGit(subDir, "remote", "add", "origin", "https://gitlab.com/owner/sub1.git")
	execGit(subDir, "checkout", "-b", "feature-a")

	// Add submodule to parent .gitmodules
	gitmodules := `[submodule "sub1"]
	path = sub1
	url = https://gitlab.com/owner/sub1.git`
	_ = os.WriteFile(filepath.Join(dir, ".gitmodules"), []byte(gitmodules), 0644)

	opts := CreatePROptions{
		Title:       "Test PR Title",
		Body:        "Test PR Body",
		BaseBranch:  "main",
		ForceWeb:    true,
		Interactive: false,
	}

	results, err := CreatePRs(dir, opts)
	if err != nil {
		t.Fatalf("CreatePRs ForceWeb failed: %v", err)
	}

	if len(results) < 1 {
		t.Errorf("CreatePRs ForceWeb expected at least 1 PR result, got %d", len(results))
	}
}

func TestGitUtils_CheckCLITools(t *testing.T) {
	installed, tool, instructions := CheckCLITools("github")
	if tool != "gh" {
		t.Errorf("CheckCLITools github expected tool 'gh', got %s", tool)
	}
	_ = installed
	_ = instructions

	installed, tool, instructions = CheckCLITools("gitlab")
	if tool != "glab" {
		t.Errorf("CheckCLITools gitlab expected tool 'glab', got %s", tool)
	}
}
