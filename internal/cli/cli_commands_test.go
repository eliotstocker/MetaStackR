package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func captureStdout(fn func()) string {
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

func TestCLI_VersionCommand(t *testing.T) {
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"version"})
	out := captureStdout(func() {
		_ = cmd.Execute()
	})
	_ = out
}

func TestCLI_AgentsCommand(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"agents"})
	out := captureStdout(func() {
		_ = cmd.Execute()
	})

	if !strings.Contains(out, "Guidelines") && !strings.Contains(out, "MetaStackr") {
		t.Errorf("agents command missing guidelines output")
	}
}

func TestCLI_CompletionCommand(t *testing.T) {
	shells := []string{"bash", "zsh", "fish", "powershell"}
	for _, shell := range shells {
		cmd := NewRootCmd()
		cmd.SetArgs([]string{"completion", shell})
		_ = captureStdout(func() {
			_ = cmd.Execute()
		})
	}
}

func TestCLI_BannerAndHelp(t *testing.T) {
	banner := GetBanner()
	if banner == "" {
		t.Errorf("GetBanner returned empty string")
	}

	PrintBanner()

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"--help"})
	_ = captureStdout(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_Status_JSON(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines for MetaStackR"), 0644)
	dummyFile := filepath.Join(tempDir, "test.txt")
	_ = os.WriteFile(dummyFile, []byte("test"), 0644)
	execGitInDir(tempDir, "add", ".")
	execGitInDir(tempDir, "commit", "-m", "initial commit")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"status", "--json"})

	out := captureStdout(func() {
		_ = cmd.Execute()
	})

	if !strings.Contains(out, "local_status") {
		t.Errorf("Unexpected status --json output: %s", out)
	}
}

func TestCLI_CheckoutCommand(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines for MetaStackR"), 0644)
	_ = os.WriteFile(filepath.Join(tempDir, "test.txt"), []byte("test"), 0644)
	execGitInDir(tempDir, "add", ".")
	execGitInDir(tempDir, "commit", "-m", "initial commit")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"checkout", "-b", "feature-y", "--json"})

	_ = captureStdout(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_CommitCommand(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines for MetaStackR"), 0644)
	execGitInDir(tempDir, "config", "user.name", "Test")
	execGitInDir(tempDir, "config", "user.email", "test@test.com")
	_ = os.WriteFile(filepath.Join(tempDir, "test.txt"), []byte("test"), 0644)

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"commit", "-m", "test commit", "--json"})

	_ = captureStdout(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_ConfigCommand(t *testing.T) {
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
			"required_checks": [],
			"default_merge_method": "merge"
		}`))
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile(filepath.Join(tempDir, "AGENTS.md"), []byte("# Guidelines for MetaStackR"), 0644)
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"config", "--server", ts.URL, "--json"})

	_ = captureStdout(func() {
		_ = cmd.Execute()
	})
}

func execGitInDir(dir string, args ...string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	_ = cmd.Run()
}
