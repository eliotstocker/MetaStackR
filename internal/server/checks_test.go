package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestGenerateMarkdownTable(t *testing.T) {
	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		BranchName:       "feature-branch",
		MetaRepoFullName: "owner/meta-repo",
		Status:           "OPEN",
		ChildPRs: []db.ChildPR{
			{
				SubmodulePath: "sub1",
				RepoFullName:  "owner/sub1",
				PRNumber:      101,
				HeadSHA:       "abcdef123456",
				Status:        "OPEN",
			},
			{
				SubmodulePath: "sub2",
				RepoFullName:  "owner/sub2",
				PRNumber:      102,
				HeadSHA:       "9876543210fe",
				Status:        "MERGED",
			},
		},
	}

	title, summary, text := GenerateMarkdownTable(metaPR)
	if title == "" || summary == "" || text == "" {
		t.Errorf("GenerateMarkdownTable returned empty values")
	}

	metaPRGitLab := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         20,
		BranchName:       "feature-gl",
		MetaRepoFullName: "gitlab.com/owner/meta-repo",
		Status:           "OPEN",
		ChildPRs:         []db.ChildPR{},
	}
	_, summaryGL, _ := GenerateMarkdownTable(metaPRGitLab)
	if summaryGL == "" {
		t.Errorf("GenerateMarkdownTable for GitLab returned empty summary")
	}
}

func TestGitHubClient_MockServerCalls(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": 123,
			"sha": "abc1234",
			"head": {"sha": "abc1234"},
			"body": "PR body text"
		}`))
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL

	ctx := context.Background()

	sha, err := client.GetPRHeadSHA(ctx, "owner/repo", 1, 0)
	if err != nil || sha != "abc1234" {
		t.Errorf("GetPRHeadSHA failed: %v, got %s", err, sha)
	}

	prNum, headSHA, merged, err := client.GetOpenPRForBranch(ctx, "owner/repo", "feature-x", 0)
	if err != nil {
		t.Logf("GetOpenPRForBranch note: %v", err)
	}
	_ = prNum
	_ = headSHA
	_ = merged

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         1,
		BranchName:       "main",
		MetaRepoFullName: "owner/repo",
		Status:           "OPEN",
	}

	err = client.UpdateMetaCheckRun(ctx, "owner/repo", "abc1234", metaPR, 0)
	if err != nil {
		t.Errorf("UpdateMetaCheckRun failed: %v", err)
	}
}
