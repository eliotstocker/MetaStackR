package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGitLabClient_Methods(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		path := r.URL.Path
		if strings.Contains(path, "/oauth/token") {
			_, _ = w.Write([]byte(`{"access_token":"new_access","refresh_token":"new_refresh"}`))
			return
		}
		if strings.Contains(path, "/repository/branches/") {
			_, _ = w.Write([]byte(`{"commit":{"id":"branch_sha_456"}}`))
			return
		}
		if strings.Contains(path, "/merge_requests/10/approvals") {
			_, _ = w.Write([]byte(`{"approved":true}`))
			return
		}
		if strings.Contains(path, "/merge_requests/10/merge") {
			_, _ = w.Write([]byte(`{"merge_commit_sha":"merged_gl_sha"}`))
			return
		}
		if strings.Contains(path, "/merge_requests/10") {
			_, _ = w.Write([]byte(`{"sha":"gl_sha_123"}`))
			return
		}
		if strings.Contains(path, "/merge_requests") {
			_, _ = w.Write([]byte(`[{"iid":10, "state":"opened", "sha":"gl_sha_123"}]`))
			return
		}
		if strings.Contains(path, "/statuses") {
			_, _ = w.Write([]byte(`[{"name":"ci/build", "status":"success"}]`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	ctx := context.Background()
	client := NewGitLabClient(ts.URL, "glpat-token123")

	// GetPRHeadSHA
	sha, err := client.GetPRHeadSHA(ctx, "owner/repo", 10, 0)
	if err != nil || sha != "gl_sha_123" {
		t.Errorf("GetPRHeadSHA failed: %v, got %s", err, sha)
	}

	// GetBranchHeadSHA
	bSha, err := client.GetBranchHeadSHA(ctx, "owner/repo", "feat-x", 0)
	if err != nil || bSha != "branch_sha_456" {
		t.Errorf("GetBranchHeadSHA failed: %v, got %s", err, bSha)
	}

	// GetOpenPRForBranch
	mrIID, mrSHA, merged, err := client.GetOpenPRForBranch(ctx, "owner/repo", "feat-x", 0)
	if err != nil || mrIID != 10 || mrSHA != "gl_sha_123" || merged {
		t.Errorf("GetOpenPRForBranch failed: %v, iid=%d, sha=%s", err, mrIID, mrSHA)
	}

	// HasApprovedReview
	approved, err := client.HasApprovedReview(ctx, "owner/repo", 10, 0)
	if err != nil || !approved {
		t.Errorf("HasApprovedReview failed: %v", err)
	}

	// AreRequiredChecksPassing
	passing, missing, err := client.AreRequiredChecksPassing(ctx, "owner/repo", "gl_sha_123", []string{"ci/build"}, 0)
	if err != nil || !passing || len(missing) > 0 {
		t.Errorf("AreRequiredChecksPassing failed: %v, missing=%v", err, missing)
	}

	// MergePullRequest
	mergedSHA, err := client.MergePullRequest(ctx, "owner/repo", 10, "merge", 0)
	if err != nil || mergedSHA != "merged_gl_sha" {
		t.Errorf("MergePullRequest failed: %v, got %s", err, mergedSHA)
	}
}

func TestRefreshGitLabToken_Error(t *testing.T) {
	ctx := context.Background()
	_, _, err := RefreshGitLabToken(ctx, "", "", "")
	if err == nil {
		t.Errorf("Expected error for empty OAuth credentials")
	}
}
