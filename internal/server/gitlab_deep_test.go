package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGitLabClient_DeepCoverage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		path := r.URL.Path

		// GET /repository/commits/sha123/statuses
		if strings.Contains(path, "/statuses") {
			_, _ = w.Write([]byte(`[{"name": "ci/test", "status": "success"}]`))
			return
		}

		// GET /approvals
		if strings.Contains(path, "/approvals") {
			_, _ = w.Write([]byte(`{"approved": true, "approved_by": [{"user": {"username": "reviewer1"}}]}`))
			return
		}

		// GET /pipelines
		if strings.Contains(path, "/pipelines") {
			_, _ = w.Write([]byte(`[{"id": 1, "status": "success"}]`))
			return
		}

		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client := NewGitLabClient(ts.URL, "glpat-test-token")
	ctx := context.Background()

	// 1. RefreshGitLabToken - test error response on invalid token
	_, _, err := RefreshGitLabToken(ctx, "client_id", "client_secret", "invalid_ref_tok")
	if err == nil {
		t.Errorf("Expected error for invalid refresh token against gitlab.com")
	}

	// 2. HasApprovedReview
	appr, err := client.HasApprovedReview(ctx, "owner/repo", 10, 0)
	if err != nil || !appr {
		t.Errorf("HasApprovedReview expected true, got %v", appr)
	}

	// 3. AreRequiredChecksPassing
	passing, missing, err := client.AreRequiredChecksPassing(ctx, "owner/repo", "sha123", []string{"ci/test"}, 0)
	if err != nil || !passing || len(missing) != 0 {
		t.Errorf("AreRequiredChecksPassing expected true, got %v, missing=%v", passing, missing)
	}
}
