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

func TestGitLabClient_FullMethods(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		path := r.URL.Path
		if strings.Contains(path, "/notes") {
			_, _ = w.Write([]byte(`[{"id": 100, "body": "<!-- metastackr-root-pr-comment --> text"}]`))
			return
		}
		if strings.Contains(path, "/statuses/") {
			_, _ = w.Write([]byte(`{"status": "success"}`))
			return
		}
		if strings.Contains(path, "/changes") {
			_, _ = w.Write([]byte(`{"changes": [{"new_path": "src/main.go"}]}`))
			return
		}
		if strings.Contains(path, "/files/.gitmodules/raw") {
			_, _ = w.Write([]byte(`[submodule "sub1"]\npath = sub1\nurl = git@gitlab.com:owner/sub1.git`))
			return
		}
		if strings.Contains(path, "/repository/submodules/") {
			_, _ = w.Write([]byte(`{"id": "sub_commit_sha"}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client := NewGitLabClient(ts.URL, "glpat-token123")
	ctx := context.Background()

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         42,
		BranchName:       "feat-gl",
		MetaRepoFullName: "owner/repo",
		Status:           "OPEN",
		ChildPRs: []db.ChildPR{
			{SubmodulePath: "sub1", RepoFullName: "owner/sub1", PRNumber: 10, Status: "OPEN"},
		},
	}

	// 1. UpdateMetaCheckRun
	err := client.UpdateMetaCheckRun(ctx, "owner/repo", "sha123", metaPR, 0)
	if err != nil {
		t.Errorf("UpdateMetaCheckRun failed: %v", err)
	}

	// 2. EnsureRootPRComment
	err = client.EnsureRootPRComment(ctx, "owner/repo", 42, metaPR, 0)
	if err != nil {
		t.Errorf("EnsureRootPRComment failed: %v", err)
	}

	// 3. EnsureChildPRComment
	err = client.EnsureChildPRComment(ctx, "owner/sub1", 10, "owner/repo", 42, "feat-gl", 0)
	if err != nil {
		t.Errorf("EnsureChildPRComment failed: %v", err)
	}

	// 4. HasNonSubmoduleFilesChanged
	hasNonSub, err := client.HasNonSubmoduleFilesChanged(ctx, "owner/repo", 42, 0)
	if err != nil || !hasNonSub {
		t.Errorf("HasNonSubmoduleFilesChanged expected true, got %v", hasNonSub)
	}

	// 5. UpdateSubmodulePointersOnBranch
	updates := []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "sub1", SubmoduleRepo: "owner/sub1", NewCommitSHA: "sha_new"},
	}
	err = client.UpdateSubmodulePointersOnBranch(ctx, "owner/repo", "feat-gl", updates, 0)
	if err != nil {
		t.Errorf("UpdateSubmodulePointersOnBranch failed: %v", err)
	}
}
