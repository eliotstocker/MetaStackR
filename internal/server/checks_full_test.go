package server

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"metastackr/internal/db"
)

func generateTestRSAPEM(t *testing.T) string {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate test RSA key: %v", err)
	}
	der := x509.MarshalPKCS1PrivateKey(key)
	block := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: der,
	}
	return string(pem.EncodeToMemory(block))
}

func TestGitHubClient_AppAuth(t *testing.T) {
	pemKey := generateTestRSAPEM(t)
	client, err := NewGitHubClientWithApp("app-123", pemKey, "default_token")
	if err != nil || client == nil || client.privateKey == nil {
		t.Fatalf("NewGitHubClientWithApp failed: %v", err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if strings.Contains(r.URL.Path, "access_tokens") {
			_, _ = w.Write([]byte(`{"token": "inst_token_abc", "expires_at": "2030-01-01T00:00:00Z"}`))
			return
		}
		if strings.Contains(r.URL.Path, "installation") {
			_, _ = w.Write([]byte(`{"id": 999}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	client.baseURL = ts.URL
	ctx := context.Background()

	// HasAppAccessToRepo
	hasAccess, instID := client.HasAppAccessToRepo(ctx, "owner/repo")
	if !hasAccess || instID != 999 {
		t.Errorf("HasAppAccessToRepo failed: hasAccess=%v, instID=%d", hasAccess, instID)
	}

	// HasAppInstalledOnAccount
	hasInst := client.HasAppInstalledOnAccount(ctx, "owner")
	if !hasInst {
		t.Errorf("HasAppInstalledOnAccount failed")
	}

	// GetInstallationToken
	tok, err := client.GetInstallationToken(ctx, 999)
	if err != nil || tok != "inst_token_abc" {
		t.Errorf("GetInstallationToken failed: %v, tok=%s", err, tok)
	}
}

func TestGitHubClient_PRCommentsAndMatrix(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		path := r.URL.Path

		if strings.Contains(path, "/reviews") {
			_, _ = w.Write([]byte(`[{"state": "APPROVED"}]`))
			return
		}
		if strings.Contains(path, "/files") {
			_, _ = w.Write([]byte(`[{"filename": "README.md"}, {"filename": "sub1/file.txt"}]`))
			return
		}
		if strings.Contains(path, "/comments") {
			_, _ = w.Write([]byte(`[{"id": 1, "body": "comment text"}]`))
			return
		}
		if strings.Contains(path, "/check-runs") {
			_, _ = w.Write([]byte(`{"check_runs": [{"name": "ci/build", "status": "completed", "conclusion": "success"}]}`))
			return
		}
		if strings.Contains(path, "/merge") {
			_, _ = w.Write([]byte(`{"sha": "merged_sha_123", "merged": true}`))
			return
		}
		if strings.Contains(path, "/pulls/") {
			_, _ = w.Write([]byte(`{"body": "Initial PR body text", "head": {"sha": "sha123"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"sha": "merged_sha_123"}`))
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	metaPR := &db.MetaPR{
		ID:               uuid.New(),
		PRNumber:         10,
		BranchName:       "feat-x",
		MetaRepoFullName: "owner/meta",
		Status:           "OPEN",
		ChildPRs: []db.ChildPR{
			{SubmodulePath: "sub1", RepoFullName: "owner/sub1", PRNumber: 101, Status: "OPEN"},
		},
	}

	// EnsureChildPRComment
	_ = client.EnsureChildPRComment(ctx, "owner/sub1", 101, "owner/meta", 10, "feat-x", 0)

	// EnsureRootPRDescriptionBody
	_ = client.EnsureRootPRDescriptionBody(ctx, "owner/meta", 10, metaPR, 0)

	// CleanupRootPRComments
	_ = client.CleanupRootPRComments(ctx, "owner/meta", 10, 0)

	// EnsureRootPRComment
	_ = client.EnsureRootPRComment(ctx, "owner/meta", 10, metaPR, 0)

	// HasApprovedReview
	approved, err := client.HasApprovedReview(ctx, "owner/sub1", 101, 0)
	if err != nil || !approved {
		t.Errorf("HasApprovedReview failed: %v, approved=%v", err, approved)
	}

	// AreRequiredChecksPassing
	passing, missing, err := client.AreRequiredChecksPassing(ctx, "owner/sub1", "sha123", []string{"ci/build"}, 0)
	if err != nil || !passing {
		t.Errorf("AreRequiredChecksPassing failed: %v, missing=%v", err, missing)
	}

	// HasNonSubmoduleFilesChanged
	hasNonSub, err := client.HasNonSubmoduleFilesChanged(ctx, "owner/meta", 10, 0)
	if err != nil || !hasNonSub {
		t.Errorf("HasNonSubmoduleFilesChanged expected true, got %v", hasNonSub)
	}

	// MergePullRequest
	mSHA, err := client.MergePullRequest(ctx, "owner/meta", 10, "squash", 0)
	if err != nil || mSHA == "" {
		t.Errorf("MergePullRequest failed: %v", err)
	}
}

func TestGitmodulesParsing(t *testing.T) {
	content := `
[submodule "sub1"]
	path = sub1
	url = git@github.com:owner/sub1.git

[submodule "vendor/sub2"]
	path = vendor/sub2
	url = git@github.com:owner/sub2.git
`

	pathMap := ParseGitmodules(content)
	if pathMap["owner/sub1"] != "sub1" && pathMap["sub1"] != "sub1" {
		t.Errorf("ParseGitmodules failed to resolve sub1: %v", pathMap)
	}

	if !IsSubmodulePath("sub1/file.go", pathMap) {
		t.Errorf("IsSubmodulePath expected true for sub1/file.go")
	}
	if IsSubmodulePath("src/main.go", pathMap) {
		t.Errorf("IsSubmodulePath expected false for src/main.go")
	}
}
