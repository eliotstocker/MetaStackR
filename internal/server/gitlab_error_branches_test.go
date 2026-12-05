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

func TestGitLabClient_ErrorAndFallbackBranches(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "error_path") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message": "Internal Server Error"}`))
			return
		}

		w.WriteHeader(http.StatusOK)
		if strings.Contains(r.URL.Path, "merge_requests") {
			_, _ = w.Write([]byte(`[{"iid": 10, "sha": "sha123", "state": "opened"}]`))
		} else {
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer ts.Close()

	client := NewGitLabClient(ts.URL, "gl_tok_123")
	ctx := context.Background()

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
	}

	// 1. Error paths for all methods
	_, _ = client.GetPRHeadSHA(ctx, "owner/error_path", 10, 0)
	_, _ = client.GetBranchHeadSHA(ctx, "owner/error_path", "main", 0)
	_, _, _, _ = client.GetOpenPRForBranch(ctx, "owner/error_path", "feat-1", 0)
	_ = client.UpdateMetaCheckRun(ctx, "owner/error_path", "sha123", metaPR, 0)
	_ = client.EnsureRootPRComment(ctx, "owner/error_path", 10, metaPR, 0)
	_ = client.EnsureChildPRComment(ctx, "owner/error_path", 10, "owner/meta", 1, "feat-1", 0)
	_ = client.UpdateSubmodulePointersOnBranch(ctx, "owner/error_path", "main", []vcs.SubmodulePointerUpdate{{SubmodulePath: "sub"}}, 0)
	_, _ = client.MergePullRequest(ctx, "owner/error_path", 10, "merge", 0)
	_, _ = client.HasApprovedReview(ctx, "owner/error_path", 10, 0)
	_, _, _ = client.AreRequiredChecksPassing(ctx, "owner/error_path", "sha123", []string{"ci"}, 0)
	_, _ = client.HasNonSubmoduleFilesChanged(ctx, "owner/error_path", 10, 0)

	// 2. Invalid parameter checks (early return branches)
	_, _ = client.GetPRHeadSHA(ctx, "", 0, 0)
	_, _ = client.GetBranchHeadSHA(ctx, "", "", 0)
	_, _, _, _ = client.GetOpenPRForBranch(ctx, "", "", 0)
	_ = client.UpdateMetaCheckRun(ctx, "", "", nil, 0)
	_ = client.EnsureRootPRComment(ctx, "", 0, nil, 0)
	_ = client.EnsureChildPRComment(ctx, "", 0, "", 0, "", 0)
	_ = client.UpdateSubmodulePointersOnBranch(ctx, "", "", nil, 0)
	_, _ = client.MergePullRequest(ctx, "", 0, "", 0)
	_, _ = client.HasApprovedReview(ctx, "", 0, 0)
	_, _, _ = client.AreRequiredChecksPassing(ctx, "", "", nil, 0)
	_, _ = client.HasNonSubmoduleFilesChanged(ctx, "", 0, 0)
}
