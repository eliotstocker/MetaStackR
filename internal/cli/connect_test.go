package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func captureConnectStdout(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

func TestConnectCmd(t *testing.T) {
	origOpen := openBrowserFn
	defer func() { openBrowserFn = origOpen }()

	var opened []string
	openBrowserFn = func(target string) error {
		opened = append(opened, target)
		return nil
	}

	// 1. connect github --json should return URL without opening browser
	jsonOutput = false
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"connect", "github", "--json"})
	out := captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect github --json failed: %v", err)
		}
	})
	if len(opened) != 0 {
		t.Fatalf("expected browser not to open with --json, got %v", opened)
	}
	var resp CLIResponse
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("invalid json output: %v (%s)", err, out)
	}
	dataMap, _ := resp.Data.(map[string]interface{})
	if !resp.Success || dataMap["provider"] != "github" || dataMap["url"] != githubAppInstallURL {
		t.Fatalf("unexpected json payload: %+v", resp)
	}

	// 2. connect gitlab --no-open should print OAuth URL without opening browser
	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "gitlab", "--no-open"})
	out = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect gitlab --no-open failed: %v", err)
		}
	})
	if len(opened) != 0 {
		t.Fatalf("expected browser not to open with --no-open, got %v", opened)
	}
	if !strings.Contains(out, gitlabOAuthConnectURL) {
		t.Fatalf("expected gitlab OAuth URL in output, got: %s", out)
	}

	// 3. connect github (default) opens browser
	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "github"})
	_ = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect github failed: %v", err)
		}
	})
	if len(opened) != 1 || opened[0] != githubAppInstallURL {
		t.Fatalf("expected browser open for %s, got %v", githubAppInstallURL, opened)
	}

	// 4. auto-detect gitlab from git remote when no arg given
	opened = nil
	tmpDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tmpDir)
	defer func() { _ = os.Chdir(origCwd) }()
	execGitInDir(tmpDir, "init", "-b", "main")
	execGitInDir(tmpDir, "config", "remote.origin.url", "git@gitlab.com:owner/repo.git")

	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect"})
	_ = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect auto-detect failed: %v", err)
		}
	})
	if len(opened) != 1 || opened[0] != gitlabOAuthConnectURL {
		t.Fatalf("expected auto-detected gitlab URL open, got %v", opened)
	}

	// 5. unsupported platform returns error
	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "bitbucket", "--json"})
	_ = captureConnectStdout(func() {
		if err := cmd.Execute(); err == nil {
			t.Fatalf("expected error for unsupported platform bitbucket")
		}
	})

	// 6. custom GitHub App slug & full URL flags
	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "github", "--app", "custom-slug", "--json"})
	out = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect github --app failed: %v", err)
		}
	})
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	dataMap, _ = resp.Data.(map[string]interface{})
	if dataMap["url"] != "https://github.com/apps/custom-slug" {
		t.Fatalf("expected custom slug URL, got %v", dataMap["url"])
	}

	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "github", "--app", "https://github.example.com/apps/meta", "--json"})
	out = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect github --app URL failed: %v", err)
		}
	})
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	dataMap, _ = resp.Data.(map[string]interface{})
	if dataMap["url"] != "https://github.example.com/apps/meta" {
		t.Fatalf("expected full GitHub App URL, got %v", dataMap["url"])
	}

	// 7. custom GitLab client-id, server, and gitlab-url flags
	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "gitlab", "--client-id", "my-client", "--server", "https://meta.example.com/", "--gitlab-url", "https://gitlab.internal/", "--json"})
	out = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect gitlab custom flags failed: %v", err)
		}
	})
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	dataMap, _ = resp.Data.(map[string]interface{})
	wantGL := "https://gitlab.internal/oauth/authorize?client_id=my-client&redirect_uri=https://meta.example.com/oauth/gitlab/callback&response_type=code&scope=api+read_repository+write_repository"
	if dataMap["url"] != wantGL {
		t.Fatalf("expected %s, got %v", wantGL, dataMap["url"])
	}

	// 8. env var defaults when flags omitted
	t.Setenv("METASTACKR_GITHUB_APP", "env-app")
	t.Setenv("GITLAB_CLIENT_ID", "env-client")
	t.Setenv("METASTACKR_SERVER_URL", "https://env-meta.example.com")
	t.Setenv("GITLAB_URL", "https://gl.env.internal")

	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "github", "--json"})
	out = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect github env defaults failed: %v", err)
		}
	})
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	dataMap, _ = resp.Data.(map[string]interface{})
	if dataMap["url"] != "https://github.com/apps/env-app" {
		t.Fatalf("expected env GitHub App URL, got %v", dataMap["url"])
	}

	jsonOutput = false
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"connect", "gitlab", "--json"})
	out = captureConnectStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("connect gitlab env defaults failed: %v", err)
		}
	})
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	dataMap, _ = resp.Data.(map[string]interface{})
	wantEnvGL := "https://gl.env.internal/oauth/authorize?client_id=env-client&redirect_uri=https://env-meta.example.com/oauth/gitlab/callback&response_type=code&scope=api+read_repository+write_repository"
	if dataMap["url"] != wantEnvGL {
		t.Fatalf("expected env GitLab URL %s, got %v", wantEnvGL, dataMap["url"])
	}
}
