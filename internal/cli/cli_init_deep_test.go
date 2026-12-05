package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestCLI_InitCmd_FullFlow(t *testing.T) {
	// Create mock git meta repo
	dir, err := os.MkdirTemp("", "gitmeta-cli-init-*")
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
	execGit(dir, "remote", "add", "origin", "https://github.com/owner/meta.git")

	origDir, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(origDir) }()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"success": true,
			"repo_id": "12345678-1234-1234-1234-123456789012",
			"github_app_installed": false,
			"app_installed_on_account": false
		}`))
	}))
	defer ts.Close()

	// 1. newInitCmd with default output
	jsonOutput = false
	cmd := newInitCmd()
	_ = cmd.Flags().Set("server", ts.URL)
	_ = cmd.Flags().Set("skip-webhooks", "true")

	err = cmd.RunE(cmd, []string{})
	if err != nil {
		t.Errorf("newInitCmd default output failed: %v", err)
	}

	// 2. newInitCmd with jsonOutput = true
	jsonOutput = true
	cmd = newInitCmd()
	_ = cmd.Flags().Set("server", ts.URL)
	_ = cmd.Flags().Set("skip-webhooks", "true")

	err = cmd.RunE(cmd, []string{})
	if err != nil {
		t.Errorf("newInitCmd jsonOutput failed: %v", err)
	}
}
