package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func captureStdoutBoost(fn func()) string {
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

func TestCLI_InitCmd_Full(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if r.URL.Path == "/api/v1/repos/track" {
			_, _ = w.Write([]byte(`{
				"repo_id": "repo-uuid-123",
				"github_app_installed": true,
				"app_installed_on_account": true
			}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// 1. init with --json and allow-code-pull
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"init", "--server", ts.URL, "--allow-code-pull", "--skip-webhooks", "--json"})
	_ = captureStdoutBoost(func() {
		_ = cmd.Execute()
	})

	// 2. init in text mode
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"init", "--server", ts.URL, "--skip-webhooks"})
	_ = captureStdoutBoost(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_SetupWebhookCmd_Full(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"setup-webhook", "--url", "http://localhost/hook", "--secret", "mysecret"})
	_ = captureStdoutBoost(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_ConfigCmd_AllModes(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if r.Method == "GET" {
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
				"vcs_token": "token123",
				"vcs_provider": "github",
				"required_checks": ["ci/build"],
				"default_merge_method": "merge"
			}`))
			return
		}

		if r.Method == "POST" || r.Method == "PUT" {
			_, _ = w.Write([]byte(`{"success": true}`))
			return
		}

		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// 1. List config (JSON)
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"config", "--list", "--server", ts.URL, "--json"})
	_ = captureStdoutBoost(func() {
		_ = cmd.Execute()
	})

	// 2. Set key-value via args
	keys := []string{"auto-merge", "require-root-approval", "submodule-changes-only", "merge-method", "required-checks", "vcs-token", "vcs-provider"}
	vals := []string{"true", "false", "true", "squash", "ci/build,ci/test", "my-tok", "github"}

	for i := range keys {
		cmd = NewRootCmd()
		cmd.SetArgs([]string{"config", keys[i], vals[i], "--server", ts.URL, "--json"})
		_ = captureStdoutBoost(func() {
			_ = cmd.Execute()
		})
	}

	// 3. Set via flags
	cmd = NewRootCmd()
	cmd.SetArgs([]string{
		"config",
		"--require-root-approval=true",
		"--auto-merge=true",
		"--submodule-changes-only=true",
		"--merge-method=rebase",
		"--required-checks=ci/lint",
		"--server", ts.URL,
		"--json",
	})
	_ = captureStdoutBoost(func() {
		_ = cmd.Execute()
	})
}
