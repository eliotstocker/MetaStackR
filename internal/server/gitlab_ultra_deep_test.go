package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"metastackr/internal/db"
	"metastackr/internal/vcs"
)

func TestGitLabClient_UltraDeepCoverage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// GET merge_requests/101/notes
		if r.Method == "GET" && strings.Contains(path, "/notes") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[
				{"id": 10, "body": "<!-- metastackr-child-pr-comment --> old note"},
				{"id": 11, "body": "<!-- metastackr-child-pr-comment --> dup note"}
			]`))
			return
		}

		// DELETE merge_requests/101/notes/11
		if r.Method == "DELETE" && strings.Contains(path, "/notes/") {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// PUT merge_requests/101/notes/10
		if r.Method == "PUT" && strings.Contains(path, "/notes/") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id": 10}`))
			return
		}

		// POST merge_requests/101/notes
		if r.Method == "POST" && strings.Contains(path, "/notes") {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": 12}`))
			return
		}

		// PUT merge_requests/10/merge
		if r.Method == "PUT" && strings.Contains(path, "/merge") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"merge_commit_sha": "gl_merged_sha_999", "state": "merged"}`))
			return
		}

		// POST repository/commits
		if r.Method == "POST" && strings.Contains(path, "/repository/commits") {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "gl_commit_sha_888"}`))
			return
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := NewGitLabClient(ts.URL, "gl_token_test")
	ctx := context.Background()

	// 1. EnsureChildPRComment with duplicate note cleanup and in-place update
	err := client.EnsureChildPRComment(ctx, "owner/sub", 101, "owner/meta", 10, "feat-a", 0)
	if err != nil {
		t.Errorf("EnsureChildPRComment failed: %v", err)
	}

	// 2. MergePullRequest with squash method
	sha, err := client.MergePullRequest(ctx, "owner/meta", 10, "squash", 0)
	if err != nil || sha != "gl_merged_sha_999" {
		t.Errorf("MergePullRequest failed: got %s, err: %v", sha, err)
	}

	// 3. UpdateSubmodulePointersOnBranch
	updates := []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "sub1", SubmoduleRepo: "owner/sub1", NewCommitSHA: "sha_new_sub1"},
	}
	err = client.UpdateSubmodulePointersOnBranch(ctx, "owner/meta", "main", updates, 0)
	if err != nil {
		t.Errorf("UpdateSubmodulePointersOnBranch failed: %v", err)
	}

	// 4. UpdateMetaCheckRun
	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
	}
	err = client.UpdateMetaCheckRun(ctx, "owner/meta", "sha123", metaPR, 0)
	if err != nil {
		t.Errorf("UpdateMetaCheckRun failed: %v", err)
	}
}
