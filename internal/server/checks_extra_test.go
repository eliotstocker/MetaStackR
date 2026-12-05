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

func TestGitHubClient_DescriptionBodyWithMarkers(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if r.Method == "GET" {
			existingBody := `Some initial text
<!-- metastackr-matrix-start -->
old matrix
<!-- metastackr-matrix-end -->
Some trailing text`
			_, _ = w.Write([]byte(`{"body": "` + strings.ReplaceAll(existingBody, "\n", "\\n") + `"}`))
			return
		}

		if r.Method == "PATCH" {
			_, _ = w.Write([]byte(`{"status": "updated"}`))
			return
		}

		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         77,
		BranchName:       "feat-markers",
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
	}

	err := client.EnsureRootPRDescriptionBody(ctx, "owner/meta", 77, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRDescriptionBody with markers failed: %v", err)
	}
}

func TestGitHubClient_EnsureRootPRComment_NewAndDuplicate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if r.Method == "GET" {
			// Returns comments without matching body to trigger POST
			_, _ = w.Write([]byte(`[{"id": 1, "body": "unrelated comment"}]`))
			return
		}

		if r.Method == "POST" {
			_, _ = w.Write([]byte(`{"id": 2, "body": "posted comment"}`))
			return
		}

		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         88,
		BranchName:       "feat-root",
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
	}

	err := client.EnsureRootPRComment(ctx, "owner/meta", 88, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRComment post new comment failed: %v", err)
	}
}

func TestGitHubClient_PATFallback(t *testing.T) {
	calls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message": "rate limit exceeded"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "ok"}`))
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	t.Setenv("GH_TOKEN", "pat_token_fallback")

	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/test", nil)
	resp, err := client.doRequestWithPATFallback(ctx, req, "initial_tok", nil)
	if err != nil {
		t.Fatalf("doRequestWithPATFallback failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected 200 OK after PAT fallback, got %d", resp.StatusCode)
	}
}
