package server

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func computeHMACHeader(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestServer_GitHubWebhook_RepoLevelSignatureFallback(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "different_global_secret", nil)
	srv.vcs = &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}

	now := time.Now()
	repoID := uuid.New()

	payload := []byte(`{"action":"opened","pull_request":{"number":1,"head":{"ref":"main","sha":"sha123"}},"repository":{"full_name":"owner/repo"}}`)
	sig := computeHMACHeader(repoID.String(), payload)

	// 1. GetTrackedRepoByFullName
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(repoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(repoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(repoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectExec("INSERT INTO meta_prs").WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest("POST", "/webhooks/github", bytes.NewReader(payload))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", "pull_request")
	w := httptest.NewRecorder()

	srv.handleGitHubWebhook(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handleGitHubWebhook repo-level signature expected 200, got %d (body: %s)", w.Code, w.Body.String())
	}
}
