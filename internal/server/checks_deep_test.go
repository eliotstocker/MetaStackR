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

func TestGitHubClient_DeepCoverage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := r.URL.Path

		// DELETE /repos/owner/repo/issues/comments/102
		if r.Method == "DELETE" && strings.Contains(path, "/issues/comments/") {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// PATCH /repos/owner/repo/issues/comments/101
		if r.Method == "PATCH" && strings.Contains(path, "/issues/comments/") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id": 101}`))
			return
		}

		// GET /repos/owner/repo/issues/10/comments
		if r.Method == "GET" && strings.Contains(path, "/comments") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[
				{"id": 101, "body": "<!-- metastackr-root-pr-comment --> old comment 1"},
				{"id": 102, "body": "<!-- metastackr-root-pr-comment --> old comment 2"}
			]`))
			return
		}

		// PUT /repos/owner/repo/pulls/42/merge
		if r.Method == "PUT" && strings.Contains(path, "/merge") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"sha": "merged_sha_888", "merged": true}`))
			return
		}

		// GET /repos/owner/repo/pulls/42/reviews
		if r.Method == "GET" && strings.Contains(path, "/reviews") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"state": "APPROVED"}]`))
			return
		}

		// GET /repos/owner/repo/pulls/42/files
		if r.Method == "GET" && strings.Contains(path, "/files") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"filename": "src/app.go"}]`))
			return
		}

		// GET /repos/owner/repo/commits/sha999/check-runs or /status
		if r.Method == "GET" && (strings.Contains(path, "/check-runs") || strings.Contains(path, "/status") || strings.Contains(path, "/commits/")) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"check_runs": [{"name": "ci/test", "conclusion": "success"}],
				"statuses": [{"context": "ci/test", "state": "success"}]
			}`))
			return
		}

		// GET /repos/owner/repo/pulls?head=...
		if r.Method == "GET" && strings.Contains(path, "/pulls") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"number": 42, "head": {"sha": "sha999"}, "draft": false}]`))
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		MetaRepoFullName: "owner/meta",
		BranchName:       "feat-deep",
		Status:           "OPEN",
	}

	// 1. CleanupRootPRComments
	err := client.CleanupRootPRComments(ctx, "owner/meta", 10, 0)
	if err != nil {
		t.Errorf("CleanupRootPRComments failed: %v", err)
	}

	// 2. EnsureRootPRComment (Updating existing comment)
	err = client.EnsureRootPRComment(ctx, "owner/meta", 10, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRComment update failed: %v", err)
	}

	// 3. GetOpenPRForBranch
	num, sha, draft, err := client.GetOpenPRForBranch(ctx, "owner/meta", "feat-deep", 0)
	if err != nil || num != 42 || sha != "sha999" || draft {
		t.Errorf("GetOpenPRForBranch failed: %v, num=%d, sha=%s", err, num, sha)
	}

	// 4. MergePullRequest
	mSHA, err := client.MergePullRequest(ctx, "owner/meta", 42, "squash", 0)
	if err != nil || mSHA != "merged_sha_888" {
		t.Errorf("MergePullRequest failed: %v, mSHA=%s", err, mSHA)
	}

	// 5. HasApprovedReview
	appr, err := client.HasApprovedReview(ctx, "owner/meta", 42, 0)
	if err != nil || !appr {
		t.Errorf("HasApprovedReview expected true, got %v", appr)
	}

	// 6. AreRequiredChecksPassing
	passing, missing, err := client.AreRequiredChecksPassing(ctx, "owner/meta", "sha999", []string{"ci/test"}, 0)
	if err != nil || !passing || len(missing) != 0 {
		t.Errorf("AreRequiredChecksPassing failed: %v, passing=%v, missing=%v", err, passing, missing)
	}

	// 7. HasNonSubmoduleFilesChanged
	hasNonSub, err := client.HasNonSubmoduleFilesChanged(ctx, "owner/meta", 42, 0)
	if err != nil || !hasNonSub {
		t.Errorf("HasNonSubmoduleFilesChanged expected true, got %v", hasNonSub)
	}
}
