package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"metastackr/internal/vcs"
)

func TestGitHubClient_PointersAndBranches(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		path := r.URL.Path
		if strings.Contains(path, "/branches/") {
			_, _ = w.Write([]byte(`{"name": "main", "commit": {"sha": "branch_sha_999"}}`))
			return
		}
		if strings.Contains(path, "/git/ref/heads/") {
			_, _ = w.Write([]byte(`{"object": {"sha": "ref_sha_888"}}`))
			return
		}
		if strings.Contains(path, "/git/trees") {
			_, _ = w.Write([]byte(`{"sha": "tree_sha_777"}`))
			return
		}
		if strings.Contains(path, "/git/commits") {
			_, _ = w.Write([]byte(`{"sha": "commit_sha_666"}`))
			return
		}
		if strings.Contains(path, "/git/refs") {
			_, _ = w.Write([]byte(`{"object": {"sha": "updated_ref_sha"}}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	// GetBranchHeadSHA
	sha, err := client.GetBranchHeadSHA(ctx, "owner/repo", "main", 0)
	if err != nil || sha != "ref_sha_888" {
		t.Errorf("GetBranchHeadSHA failed: %v, got %s", err, sha)
	}

	// UpdateSubmodulePointersOnBranch
	updates := []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "sub1", SubmoduleRepo: "owner/sub1", NewCommitSHA: "sub_sha_111"},
	}
	err = client.UpdateSubmodulePointersOnBranch(ctx, "owner/repo", "main", updates, 0)
	if err != nil {
		t.Errorf("UpdateSubmodulePointersOnBranch failed: %v", err)
	}
}
