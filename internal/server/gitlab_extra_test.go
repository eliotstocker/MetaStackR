package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestGitLabClient_EnsureRootPRDescriptionBody_And_SetRepository(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if r.Method == "GET" && strings.Contains(r.URL.Path, "/merge_requests/") {
			_, _ = w.Write([]byte(`{"description": "Initial MR description"}`))
			return
		}
		if r.Method == "PUT" && strings.Contains(r.URL.Path, "/merge_requests/") {
			_, _ = w.Write([]byte(`{"status": "updated"}`))
			return
		}

		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client := NewGitLabClient(ts.URL, "glpat-token123")
	client.SetRepository(nil) // SetRepository call

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         42,
		BranchName:       "feat-gl",
		MetaRepoFullName: "owner/repo",
		Status:           "OPEN",
	}

	err := client.EnsureRootPRDescriptionBody(context.Background(), "owner/repo", 42, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRDescriptionBody for GitLab failed: %v", err)
	}

	// GitHubClient SetRepository test
	ghClient := NewGitHubClient("gh_tok")
	ghClient.SetRepository(nil)
}
