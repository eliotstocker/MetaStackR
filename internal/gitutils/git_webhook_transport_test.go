package gitutils

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mockWebhookTransport struct{}

func (m *mockWebhookTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	url := req.URL.String()

	// 1. GitHub POST create webhook -> returns 422 "Hook already exists"
	if req.Method == "POST" && strings.Contains(url, "api.github.com") && !strings.Contains(url, "already_exists_handled") {
		jsonResp := `{"message": "Validation Failed", "errors": [{"message": "Hook already exists on this repository"}]}`
		return &http.Response{
			StatusCode: http.StatusUnprocessableEntity,
			Body:       io.NopCloser(bytes.NewReader([]byte(jsonResp))),
			Header:     make(http.Header),
		}, nil
	}

	// 2. GitHub GET list webhooks -> returns list with target URL
	if req.Method == "GET" && strings.Contains(url, "api.github.com") {
		jsonResp := `[{"id": 12345, "config": {"url": "http://localhost/target"}}]`
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader([]byte(jsonResp))),
			Header:     make(http.Header),
		}, nil
	}

	// 3. GitHub PATCH update webhook -> returns 200 OK
	if req.Method == "PATCH" && strings.Contains(url, "api.github.com") {
		jsonResp := `{"id": 12345, "config": {"url": "http://localhost/target"}}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader([]byte(jsonResp))),
			Header:     make(http.Header),
		}, nil
	}

	// GitHub POST pulls -> return html_url
	if req.Method == "POST" && strings.Contains(url, "/pulls") {
		jsonResp := `{"html_url": "https://github.com/owner/repo/pull/1", "number": 1}`
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(bytes.NewReader([]byte(jsonResp))),
			Header:     make(http.Header),
		}, nil
	}

	// GitLab POST merge_requests -> return web_url
	if req.Method == "POST" && strings.Contains(url, "/merge_requests") {
		jsonResp := `{"web_url": "https://gitlab.com/owner/repo/-/merge_requests/1", "iid": 1}`
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(bytes.NewReader([]byte(jsonResp))),
			Header:     make(http.Header),
		}, nil
	}

	// Default 200 OK
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewReader([]byte(`{}`))),
		Header:     make(http.Header),
	}, nil
}

func TestGitUtils_RegisterGitHubWebhook_TransportMock(t *testing.T) {
	oldTransport := http.DefaultTransport
	http.DefaultTransport = &mockWebhookTransport{}
	defer func() { http.DefaultTransport = oldTransport }()

	parentDir := t.TempDir()
	subDir := t.TempDir()

	_, _ = ExecGit(subDir, "init", "-b", "main")
	_, _ = ExecGit(subDir, "config", "user.name", "Test")
	_, _ = ExecGit(subDir, "config", "user.email", "test@test.com")
	_ = os.WriteFile(filepath.Join(subDir, "subfile.txt"), []byte("sub data"), 0644)
	_, _ = ExecGit(subDir, "add", ".")
	_, _ = ExecGit(subDir, "commit", "-m", "sub init")

	_, _ = ExecGit(parentDir, "init", "-b", "main")
	_, _ = ExecGit(parentDir, "config", "user.name", "Test")
	_, _ = ExecGit(parentDir, "config", "user.email", "test@test.com")
	_, _ = ExecGit(parentDir, "config", "remote.origin.url", "git@github.com:owner/meta.git")
	_ = os.WriteFile(filepath.Join(parentDir, "file.txt"), []byte("data"), 0644)
	_, _ = ExecGit(parentDir, "add", ".")
	_, _ = ExecGit(parentDir, "commit", "-m", "parent init")
	_, _ = ExecGit(parentDir, "-c", "protocol.file.allow=always", "submodule", "add", subDir, "sub1")
	_, _ = ExecGit(parentDir, "commit", "-m", "add sub1")

	subInParent := filepath.Join(parentDir, "sub1")
	_, _ = ExecGit(subInParent, "config", "remote.origin.url", "git@github.com:owner/sub1.git")

	err := RegisterGitHubWebhook(parentDir, "http://localhost/target", "secret123", "gh_token_test")
	if err != nil {
		t.Errorf("RegisterGitHubWebhook transport mock failed: %v", err)
	}
}

func TestGitUtils_RegisterGitLabWebhook_TransportMock(t *testing.T) {
	oldTransport := http.DefaultTransport
	http.DefaultTransport = &mockWebhookTransport{}
	defer func() { http.DefaultTransport = oldTransport }()

	parentDir := t.TempDir()
	subDir := t.TempDir()

	_, _ = ExecGit(subDir, "init", "-b", "main")
	_, _ = ExecGit(subDir, "config", "user.name", "Test")
	_, _ = ExecGit(subDir, "config", "user.email", "test@test.com")
	_ = os.WriteFile(filepath.Join(subDir, "subfile.txt"), []byte("sub data"), 0644)
	_, _ = ExecGit(subDir, "add", ".")
	_, _ = ExecGit(subDir, "commit", "-m", "sub init")

	_, _ = ExecGit(parentDir, "init", "-b", "main")
	_, _ = ExecGit(parentDir, "config", "user.name", "Test")
	_, _ = ExecGit(parentDir, "config", "user.email", "test@test.com")
	_, _ = ExecGit(parentDir, "config", "remote.origin.url", "git@gitlab.com:owner/meta.git")
	_ = os.WriteFile(filepath.Join(parentDir, "file.txt"), []byte("data"), 0644)
	_, _ = ExecGit(parentDir, "add", ".")
	_, _ = ExecGit(parentDir, "commit", "-m", "parent init")
	_, _ = ExecGit(parentDir, "-c", "protocol.file.allow=always", "submodule", "add", subDir, "sub1")
	_, _ = ExecGit(parentDir, "commit", "-m", "add sub1")

	subInParent := filepath.Join(parentDir, "sub1")
	_, _ = ExecGit(subInParent, "config", "remote.origin.url", "git@gitlab.com:owner/sub1.git")

	err := RegisterGitLabWebhook(parentDir, "http://localhost/target", "gl_secret123", "gl_token_test")
	if err != nil {
		t.Errorf("RegisterGitLabWebhook transport mock failed: %v", err)
	}
}

func TestGitUtils_CreatePRs_RESTFallbacks(t *testing.T) {
	oldTransport := http.DefaultTransport
	http.DefaultTransport = &mockWebhookTransport{}
	defer func() { http.DefaultTransport = oldTransport }()

	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "user.name", "Test")
	_, _ = ExecGit(tempDir, "config", "user.email", "test@test.com")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")
	_ = os.WriteFile(filepath.Join(tempDir, "file.txt"), []byte("data"), 0644)
	_, _ = ExecGit(tempDir, "add", ".")
	_, _ = ExecGit(tempDir, "commit", "-m", "init")
	_, _ = ExecGit(tempDir, "checkout", "-b", "feat-rest")
	_ = os.WriteFile(filepath.Join(tempDir, "file2.txt"), []byte("data2"), 0644)
	_, _ = ExecGit(tempDir, "add", ".")
	_, _ = ExecGit(tempDir, "commit", "-m", "feat commit")

	os.Setenv("GH_TOKEN", "gh_rest_token")
	resGH, err := CreatePRs(tempDir, CreatePROptions{
		Title:      "Title",
		Body:       "Body",
		BaseBranch: "main",
		Draft:      true,
	})
	if err != nil || len(resGH) == 0 {
		t.Errorf("CreatePRs GitHub REST fallback failed: %v", err)
	}

	// GitLab REST fallback
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@gitlab.com:owner/repo.git")
	os.Setenv("GITLAB_TOKEN", "gl_rest_token")
	resGL, err := CreatePRs(tempDir, CreatePROptions{
		Title:      "Title",
		Body:       "Body",
		BaseBranch: "main",
	})
	if err != nil || len(resGL) == 0 {
		t.Errorf("CreatePRs GitLab REST fallback failed: %v", err)
	}

	// RegisterVCSWebhook for both GitLab and GitHub with default target URL
	_ = RegisterVCSWebhook(tempDir, "", "sec", "tok")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")
	_ = RegisterVCSWebhook(tempDir, "", "sec", "tok")

	// CheckCLITools
	CheckCLITools("gitlab")
	CheckCLITools("github")

	// GetGitLabToken
	os.Setenv("GITLAB_TOKEN", "my_gl_token")
	if tok := GetGitLabToken(); tok != "my_gl_token" {
		t.Errorf("GetGitLabToken expected my_gl_token, got %s", tok)
	}
}
