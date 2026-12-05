package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGitHubClient_ReviewsAndBranchSHA(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/owner/repo/pulls/1/reviews":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"state":"COMMENTED"},{"state":"CHANGES_REQUESTED"}]`))
		case "/repos/owner/repo/pulls/2/reviews":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"server error"}`))
		case "/repos/owner/repo/git/ref/heads/missing-branch":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
		case "/repos/owner/repo/pulls/3/merge":
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"message":"Merge conflict"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	gh := NewGitHubClient("test_token")
	gh.baseURL = ts.URL
	ctx := context.Background()

	// 1. HasApprovedReview: no approval -> false, nil
	approved, err := gh.HasApprovedReview(ctx, "owner/repo", 1, 0)
	if err != nil || approved {
		t.Errorf("HasApprovedReview expected false, nil, got approved=%v, err=%v", approved, err)
	}

	// 2. HasApprovedReview: HTTP 500 -> false, err
	approved, err = gh.HasApprovedReview(ctx, "owner/repo", 2, 0)
	if err == nil || approved {
		t.Errorf("HasApprovedReview 500 expected error, got approved=%v, err=%v", approved, err)
	}

	// 3. GetBranchHeadSHA: 404 branch -> "", err
	sha, err := gh.GetBranchHeadSHA(ctx, "owner/repo", "missing-branch", 0)
	if err == nil || sha != "" {
		t.Errorf("GetBranchHeadSHA 404 expected error, got sha=%s, err=%v", sha, err)
	}

	// 4. MergePullRequest: 409 conflict -> err
	_, err = gh.MergePullRequest(ctx, "owner/repo", 3, "merge", 0)
	if err == nil {
		t.Errorf("MergePullRequest conflict expected error, got nil")
	}
}
