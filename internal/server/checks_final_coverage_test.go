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

func TestGitHubClient_FinalCoverage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		path := r.URL.Path

		// GET /repos/owner/meta/pulls/10/reviews
		if r.Method == "GET" && strings.Contains(path, "/reviews") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"state": "APPROVED", "user": {"login": "alice"}}]`))
			return
		}

		// PUT /repos/owner/meta/pulls/10/merge
		if r.Method == "PUT" && strings.Contains(path, "/merge") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"sha": "merged_sha_999", "merged": true}`))
			return
		}

		// GET /repos/owner/meta/issues/10/comments
		if r.Method == "GET" && strings.Contains(path, "/issues/10/comments") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[
				{"id": 1001, "body": "some comment"},
				{"id": 1002, "body": "<!-- metastackr-root-pr-comment -->\nmatrix table"}
			]`))
			return
		}

		// DELETE /repos/owner/meta/issues/comments/1002
		if r.Method == "DELETE" && strings.Contains(path, "/issues/comments/") {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// GET /repos/owner/meta/pulls?head=...
		if r.Method == "GET" && strings.Contains(path, "/pulls") && strings.Contains(r.URL.RawQuery, "head=") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"number": 10, "merged": false, "head": {"sha": "sha_head_123"}}]`))
			return
		}

		// GET /repos/owner/meta/git/ref/heads/main
		if r.Method == "GET" && strings.Contains(path, "/git/ref/heads/main") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"object": {"sha": "sha_head_123"}}`))
			return
		}

		// GET /repos/owner/meta/pulls/10
		if r.Method == "GET" && strings.Contains(path, "/pulls/10") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"number": 10, "body": "<!-- metastackr-matrix-start -->\nold matrix\n<!-- metastackr-matrix-end -->", "head": {"sha": "sha_head_123"}}`))
			return
		}

		// PATCH /repos/owner/meta/pulls/10
		if r.Method == "PATCH" && strings.Contains(path, "/pulls/10") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"number": 10}`))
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
		BranchName:       "feat-final",
		Status:           "OPEN",
		ChildPRs: []db.ChildPR{
			{SubmodulePath: "sub1", RepoFullName: "owner/sub1", PRNumber: 101, Status: "OPEN"},
		},
	}

	// 1. EnsureRootPRDescriptionBody (update existing matrix block)
	err := client.EnsureRootPRDescriptionBody(ctx, "owner/meta", 10, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRDescriptionBody failed: %v", err)
	}

	// 2. CleanupRootPRComments
	err = client.CleanupRootPRComments(ctx, "owner/meta", 10, 0)
	if err != nil {
		t.Errorf("CleanupRootPRComments failed: %v", err)
	}

	// 3. EnsureRootPRComment
	err = client.EnsureRootPRComment(ctx, "owner/meta", 10, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRComment failed: %v", err)
	}

	// 4. MergePullRequest
	sha, err := client.MergePullRequest(ctx, "owner/meta", 10, "squash", 0)
	if err != nil || sha != "merged_sha_999" {
		t.Errorf("MergePullRequest failed: %v, got %s", err, sha)
	}

	// 5. HasApprovedReview
	approved, err := client.HasApprovedReview(ctx, "owner/meta", 10, 0)
	if err != nil || !approved {
		t.Errorf("HasApprovedReview expected true, got %v", approved)
	}

	// 6. GetOpenPRForBranch
	prNum, sha, _, err := client.GetOpenPRForBranch(ctx, "owner/meta", "feat-final", 0)
	if err != nil || prNum != 10 || sha != "sha_head_123" {
		t.Errorf("GetOpenPRForBranch expected PR 10, got %d, sha=%s, err=%v", prNum, sha, err)
	}

	// 7. EnsureRootPRDescriptionBody when body has no matrix markers (appends block)
	metaPRNoMarkers := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         11,
		MetaRepoFullName: "owner/meta",
		BranchName:       "feat-nomarker",
		Status:           "OPEN",
	}
	err = client.EnsureRootPRDescriptionBody(ctx, "owner/meta", 10, metaPRNoMarkers, 0)
	if err != nil {
		t.Errorf("EnsureRootPRDescriptionBody without markers failed: %v", err)
	}

	// 8. GetBranchHeadSHA
	sha, err = client.GetBranchHeadSHA(ctx, "owner/meta", "main", 0)
	if err != nil || sha != "sha_head_123" {
		t.Errorf("GetBranchHeadSHA failed: got %s, err: %v", sha, err)
	}
}
