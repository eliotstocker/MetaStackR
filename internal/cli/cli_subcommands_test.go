package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func captureStdoutSub(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

func TestCLI_InstallHooks(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	// Error when no .git/hooks directory exists
	err := InstallHooks(tempDir)
	if err == nil {
		t.Errorf("Expected error when not in git repository")
	}

	// Create .git/hooks
	hooksDir := filepath.Join(tempDir, ".git", "hooks")
	_ = os.MkdirAll(hooksDir, 0755)

	err = InstallHooks(tempDir)
	if err != nil {
		t.Fatalf("InstallHooks failed: %v", err)
	}

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"install-hooks"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_InitCmd(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"init", "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_PushSyncRebaseCmds(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines"), 0644)
	execGitInDir(tempDir, "add", ".")
	execGitInDir(tempDir, "commit", "-m", "init")

	// Push command --json
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"push", "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})

	// Sync command --json
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"sync", "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})

	// Rebase command --json
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"rebase", "main", "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_CreatePRCmd(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines"), 0644)
	execGitInDir(tempDir, "add", ".")
	execGitInDir(tempDir, "commit", "-m", "init")
	execGitInDir(tempDir, "checkout", "-b", "feature-branch")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"create-pr", "-t", "Title", "-b", "Body", "--base", "main", "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_RetryMergeCmd(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "retry_initiated"}`))
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines"), 0644)
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"retry-merge", "--server", ts.URL, "--pr", "12", "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_Config_GetSetUnset(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": "123",
			"repo_owner": "owner",
			"repo_name": "repo",
			"repo_full_name": "owner/repo",
			"is_enabled": true,
			"allow_code_pull": true,
			"require_root_approval": false,
			"auto_merge_enabled": true,
			"submodule_changes_only": true,
			"vcs_provider": "github",
			"required_checks": ["ci/build"],
			"default_merge_method": "merge"
		}`))
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines"), 0644)
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// Get key
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"config", "auto-merge", "--server", ts.URL, "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})

	// Set key
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"config", "auto-merge", "true", "--server", ts.URL, "--json"})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})

	// Get key (text mode)
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"config", "auto-merge", "--server", ts.URL})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})

	// Get other keys
	for _, key := range []string{"require-root-approval", "submodule-changes-only", "merge-method", "required-checks", "vcs-token", "vcs-provider"} {
		cmd = NewRootCmd()
		cmd.SetArgs([]string{"config", key, "--server", ts.URL})
		_ = captureStdoutSub(func() {
			_ = cmd.Execute()
		})
	}

	// List keys (text mode)
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"config", "--list", "--server", ts.URL})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})

	// Set key (text mode)
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"config", "merge-method", "squash", "--server", ts.URL})
	_ = captureStdoutSub(func() {
		_ = cmd.Execute()
	})

	// Unset keys
	for _, key := range []string{"require-root-approval", "submodule-changes-only", "merge-method", "required-checks", "vcs-provider"} {
		cmd = NewRootCmd()
		cmd.SetArgs([]string{"config", "--unset", key, "--server", ts.URL})
		_ = captureStdoutSub(func() {
			_ = cmd.Execute()
		})
	}
}

