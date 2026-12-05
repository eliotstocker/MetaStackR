package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestGitHubClient_ErrorAndFallbackBranches(t *testing.T) {
	os.Setenv("GH_TOKEN", "pat_fallback_token_123")

	attemptCount := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		auth := r.Header.Get("Authorization")

		// First request with installation token returns 403 Forbidden to trigger PAT fallback
		if strings.Contains(auth, "inst_token") {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message": "rate limit exceeded"}`))
			return
		}

		// Second request with PAT fallback returns 404 to test error paths
		if strings.Contains(r.URL.Path, "error_path") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message": "Not Found"}`))
			return
		}

		// 200 OK success response for PAT fallback
		w.WriteHeader(http.StatusOK)
		if strings.Contains(r.URL.Path, "pulls") {
			_, _ = w.Write([]byte(`[{"number": 10, "head": {"sha": "sha123"}, "merged": false, "body": "some body"}]`))
		} else if strings.Contains(r.URL.Path, "reviews") {
			_, _ = w.Write([]byte(`[{"state": "APPROVED"}]`))
		} else if strings.Contains(r.URL.Path, "check-runs") {
			_, _ = w.Write([]byte(`{"check_runs": []}`))
		} else {
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer ts.Close()

	client := NewGitHubClient("inst_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
	}

	// 1. GetOpenPRForBranch 403 -> PAT fallback
	_, _, _, _ = client.GetOpenPRForBranch(ctx, "owner/meta", "feat-1", 0)

	// 2. EnsureRootPRDescriptionBody 403 -> PAT fallback
	_ = client.EnsureRootPRDescriptionBody(ctx, "owner/meta", 10, metaPR, 0)

	// 3. CleanupRootPRComments 403 -> PAT fallback
	_ = client.CleanupRootPRComments(ctx, "owner/meta", 10, 0)

	// 4. EnsureRootPRComment 403 -> PAT fallback
	_ = client.EnsureRootPRComment(ctx, "owner/meta", 10, metaPR, 0)

	// 5. GetPRHeadSHA error path
	_, _ = client.GetPRHeadSHA(ctx, "owner/error_path", 10, 0)

	// 6. GetBranchHeadSHA error path
	_, _ = client.GetBranchHeadSHA(ctx, "owner/error_path", "main", 0)

	// 7. MergePullRequest error path
	_, _ = client.MergePullRequest(ctx, "owner/error_path", 10, "merge", 0)

	// 8. HasApprovedReview error path
	_, _ = client.HasApprovedReview(ctx, "owner/error_path", 10, 0)

	// 9. AreRequiredChecksPassing error path
	_, _, _ = client.AreRequiredChecksPassing(ctx, "owner/error_path", "sha123", []string{"ci/test"}, 0)

	// 10. HasNonSubmoduleFilesChanged error path
	_, _ = client.HasNonSubmoduleFilesChanged(ctx, "owner/error_path", 10, 0)

	// 11. UpdateMetaCheckRun error path
	_ = client.UpdateMetaCheckRun(ctx, "owner/error_path", "sha123", metaPR, 0)

	// 12. Invalid parameters checks (early nil returns)
	_, _, _, _ = client.GetOpenPRForBranch(ctx, "", "", 0)
	_, _ = client.GetPRHeadSHA(ctx, "", 0, 0)
	_, _ = client.GetBranchHeadSHA(ctx, "", "", 0)
	_, _ = client.MergePullRequest(ctx, "", 0, "", 0)
	_ = client.EnsureRootPRDescriptionBody(ctx, "", 0, nil, 0)
	_ = client.EnsureRootPRComment(ctx, "", 0, nil, 0)
	_ = client.EnsureChildPRComment(ctx, "", 0, "", 0, "", 0)
	_, _ = client.HasApprovedReview(ctx, "", 0, 0)
	_, _, _ = client.AreRequiredChecksPassing(ctx, "", "", nil, 0)
	_, _ = client.HasNonSubmoduleFilesChanged(ctx, "", 0, 0)
}
