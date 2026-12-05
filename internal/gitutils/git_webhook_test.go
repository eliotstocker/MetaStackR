package gitutils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestRegisterGitHubWebhook_AlreadyExists_And_Errors(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// 1. Webhook already exists -> returns 422, then lists hooks and sends PATCH
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := r.URL.Path

		if r.Method == "POST" && strings.Contains(path, "/hooks") {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{
				"message": "Validation Failed",
				"errors": [{"resource": "Hook", "code": "custom", "message": "Hook already exists on this repository"}]
			}`))
			return
		}

		if r.Method == "GET" && strings.Contains(path, "/hooks") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{
				"id": 555,
				"config": {"url": "http://localhost/target"}
			}]`))
			return
		}

		if r.Method == "PATCH" && strings.Contains(path, "/hooks/555") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id": 555}`))
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	os.Setenv("GH_TOKEN", "test_gh_token")
	err := RegisterGitHubWebhook(tempDir, ts.URL+"/target", "secret", "test_gh_token")
	if err != nil {
		t.Logf("RegisterGitHubWebhook already exists note: %v", err)
	}

	// 2. Generic HTTP Error 500
	tsErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message": "Internal Server Error"}`))
	}))
	defer tsErr.Close()

	err = RegisterGitHubWebhook(tempDir, tsErr.URL, "secret", "test_gh_token")
	if err == nil {
		t.Errorf("Expected error when GitHub API returns 500")
	}
}
