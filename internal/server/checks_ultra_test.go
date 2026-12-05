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

func TestGitHubClient_UltraCoverage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		path := r.URL.Path

		// POST /repos/owner/meta/check-runs
		if r.Method == "POST" && strings.Contains(path, "/check-runs") {
			_, _ = w.Write([]byte(`{"id": 999, "status": "completed", "conclusion": "success"}`))
			return
		}

		// GET /repos/owner/sub1/issues/101/comments
		if r.Method == "GET" && strings.Contains(path, "/issues/101/comments") {
			_, _ = w.Write([]byte(`[{"id": 888, "body": "<!-- metastackr-child-pr-comment --> old child comment"}]`))
			return
		}

		// PATCH /repos/owner/sub1/issues/comments/888
		if r.Method == "PATCH" && strings.Contains(path, "/issues/comments/888") {
			_, _ = w.Write([]byte(`{"id": 888}`))
			return
		}

		// GET /repos/owner/meta/pulls/10
		if r.Method == "GET" && strings.Contains(path, "/pulls/10") {
			_, _ = w.Write([]byte(`{"number": 10, "head": {"sha": "sha_head_123"}}`))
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
		PRNumber:         10,
		MetaRepoFullName: "owner/meta",
		BranchName:       "feat-ultra",
		Status:           "MERGED",
		ChildPRs: []db.ChildPR{
			{SubmodulePath: "sub1", RepoFullName: "owner/sub1", PRNumber: 101, Status: "MERGED"},
		},
	}

	// 1. UpdateMetaCheckRun
	err := client.UpdateMetaCheckRun(ctx, "owner/meta", "sha_head_123", metaPR, 0)
	if err != nil {
		t.Errorf("UpdateMetaCheckRun failed: %v", err)
	}

	// 2. EnsureChildPRComment (Update existing)
	err = client.EnsureChildPRComment(ctx, "owner/sub1", 101, "owner/meta", 10, "feat-ultra", 0)
	if err != nil {
		t.Errorf("EnsureChildPRComment failed: %v", err)
	}

	// 3. GetPRHeadSHA
	sha, err := client.GetPRHeadSHA(ctx, "owner/meta", 10, 0)
	if err != nil || sha != "sha_head_123" {
		t.Errorf("GetPRHeadSHA failed: %v, got %s", err, sha)
	}
}
