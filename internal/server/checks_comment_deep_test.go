package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestGitHubClient_EnsureRootPRComment_DeepBranches(t *testing.T) {
	os.Setenv("GH_TOKEN", "pat_token_fallback_123")
	defer os.Unsetenv("GH_TOKEN")

	// 1. Existing comment needs patch and has duplicates to delete
	ts1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/repos/owner/meta/issues/10/comments" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[
				{"id": 1001, "body": "<!-- metastackr-root-pr-comment --> old content"},
				{"id": 1002, "body": "<!-- metastackr-root-pr-comment --> duplicate comment"}
			]`))
		} else if r.Method == http.MethodPatch && r.URL.Path == "/repos/owner/meta/issues/comments/1001" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id": 1001}`))
		} else if r.Method == http.MethodDelete && r.URL.Path == "/repos/owner/meta/issues/comments/1002" {
			w.WriteHeader(http.StatusNoContent)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts1.Close()

	c1 := NewGitHubClient("initial_token")
	c1.baseURL = ts1.URL

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		BranchName:       "main",
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
	}

	err := c1.EnsureRootPRComment(context.Background(), "owner/meta", 10, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRComment with patch and duplicates failed: %v", err)
	}

	// 2. HTTP 403 Forbidden triggering PAT token fallback
	attempt := 0
	ts2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/repos/owner/meta/issues/10/comments" {
			attempt++
			if attempt == 1 {
				w.WriteHeader(http.StatusForbidden)
			} else {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`[]`))
			}
		} else if r.Method == http.MethodPost && r.URL.Path == "/repos/owner/meta/issues/10/comments" {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": 2001}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts2.Close()

	c2 := NewGitHubClient("forbidden_token")
	c2.baseURL = ts2.URL

	err = c2.EnsureRootPRComment(context.Background(), "owner/meta", 10, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRComment 403 fallback failed: %v", err)
	}
}
