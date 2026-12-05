package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func captureStdoutError(fn func()) string {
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

func TestCLI_Subcommands_Errors(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	// 1. status in empty dir (not a git repo) -> error
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"status", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	cmd = NewRootCmd()
	cmd.SetArgs([]string{"status"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 2. push in empty dir -> error
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"push", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	cmd = NewRootCmd()
	cmd.SetArgs([]string{"push"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 3. sync in empty dir -> error
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"sync", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	cmd = NewRootCmd()
	cmd.SetArgs([]string{"sync"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 4. rebase in empty dir -> error
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"rebase", "main", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	cmd = NewRootCmd()
	cmd.SetArgs([]string{"rebase", "main"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 5. retry-merge in empty dir -> error
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"retry-merge", "--pr", "10", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_RetryMerge_BackendErrors(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// Server returning 500 Internal Server Error
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": "server error"}`))
	}))
	defer ts.Close()

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"retry-merge", "--pr", "10", "--server", ts.URL, "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	cmd = NewRootCmd()
	cmd.SetArgs([]string{"retry-merge", "--pr", "10", "--server", ts.URL})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})
}
