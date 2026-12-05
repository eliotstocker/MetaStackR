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

func TestGitHubClient_UltraDeepCoverage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// POST /repos/owner/meta/check-runs
		if r.Method == "POST" && strings.Contains(path, "/check-runs") {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": 999}`))
			return
		}

		// GET /repos/owner/meta/issues/888/comments
		if r.Method == "GET" && strings.Contains(path, "/issues/888/comments") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[
				{"id": 2001, "body": "<!-- metastackr-root-pr-comment -->\nold table"},
				{"id": 2002, "body": "<!-- metastackr-root-pr-comment -->\ndup table"}
			]`))
			return
		}

		// PATCH /repos/owner/meta/issues/comments/2001
		if r.Method == "PATCH" && strings.Contains(path, "/issues/comments/2001") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id": 2001}`))
			return
		}

		// DELETE /repos/owner/meta/issues/comments/2002
		if r.Method == "DELETE" && strings.Contains(path, "/issues/comments/2002") {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// GET /repos/owner/sub/pulls/101/comments
		if r.Method == "GET" && strings.Contains(path, "/issues/101/comments") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[]`))
			return
		}

		// POST /repos/owner/sub/issues/101/comments
		if r.Method == "POST" && strings.Contains(path, "/issues/101/comments") {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": 555}`))
			return
		}

		// GET /repos/owner/meta/pulls/10/reviews
		if r.Method == "GET" && strings.Contains(path, "/reviews") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"state": "APPROVED"}]`))
			return
		}

		// GET /repos/owner/meta/commits/sha123/check-runs
		if r.Method == "GET" && strings.Contains(path, "/check-runs") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"check_runs": [{"name": "ci/test", "status": "completed", "conclusion": "success"}]}`))
			return
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	// 1. UpdateMetaCheckRun with MERGED status
	metaMerged := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		MetaRepoFullName: "owner/meta",
		Status:           "MERGED",
	}
	err := client.UpdateMetaCheckRun(ctx, "owner/meta", "sha123", metaMerged, 0)
	if err != nil {
		t.Errorf("UpdateMetaCheckRun MERGED failed: %v", err)
	}

	// 2. UpdateMetaCheckRun with FAILED status
	metaFailed := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		MetaRepoFullName: "owner/meta",
		Status:           "FAILED",
	}
	err = client.UpdateMetaCheckRun(ctx, "owner/meta", "sha123", metaFailed, 0)
	if err != nil {
		t.Errorf("UpdateMetaCheckRun FAILED failed: %v", err)
	}

	// 3. EnsureChildPRComment
	err = client.EnsureChildPRComment(ctx, "owner/sub", 101, "owner/meta", 10, "feat-a", 0)
	if err != nil {
		t.Errorf("EnsureChildPRComment failed: %v", err)
	}

	// 4. HasApprovedReview
	approved, err := client.HasApprovedReview(ctx, "owner/meta", 10, 0)
	if err != nil || !approved {
		t.Errorf("HasApprovedReview expected true, got %v (err: %v)", approved, err)
	}

	// 5. AreRequiredChecksPassing
	passing, missing, err := client.AreRequiredChecksPassing(ctx, "owner/meta", "sha123", []string{"ci/test"}, 0)
	if err != nil || !passing || len(missing) > 0 {
		t.Errorf("AreRequiredChecksPassing expected passing, got %v, missing=%v (err: %v)", passing, missing, err)
	}

	// 6. EnsureRootPRComment with duplicate comment cleanup and patch update
	metaPR888 := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         888,
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
	}
	err = client.EnsureRootPRComment(ctx, "owner/meta", 888, metaPR888, 0)
	if err != nil {
		t.Errorf("EnsureRootPRComment failed: %v", err)
	}
}
