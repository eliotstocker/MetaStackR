package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func computeHMAC(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func calcSig(secret string, payload []byte) string {
	return computeHMAC(secret, string(payload))
}

func TestServer_Webhooks_DeepFallbackAndErrors(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	vcsMock := &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}
	srv := NewServer(repo, nil, "global_secret", nil)
	srv.vcs = vcsMock

	now := time.Now()
	trackedRepoID := uuid.New()

	payload := `{"action":"opened","number":1,"pull_request":{"head":{"ref":"main","sha":"sha"}},"repository":{"full_name":"owner/repo"},"installation":{"id":123}}`
	repoSig := computeHMAC(trackedRepoID.String(), payload)

	// 1. handleGitHubWebhook fallback secret match on repoPayload.Repository.FullName
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(trackedRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(trackedRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WillReturnError(db.ErrNotFound)

	mock.ExpectQuery("INSERT INTO meta_prs").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WillReturnError(db.ErrNotFound)

	req := httptest.NewRequest("POST", "/webhooks/github", strings.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "pull_request")
	req.Header.Set("X-Hub-Signature-256", repoSig)
	w := httptest.NewRecorder()
	srv.handleGitHubWebhook(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handleGitHubWebhook repo fallback expected 200, got %d", w.Code)
	}

	// 2. handleGitLabWebhook with tracked repo ID header
	sqlDB2, mock2, _ := sqlmock.New()
	defer sqlDB2.Close()
	repo2 := db.NewRepository(&db.DB{DB: sqlDB2})
	srv2 := NewServer(repo2, nil, "global_secret", nil)
	srv2.vcs = vcsMock

	mock2.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(trackedRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(trackedRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "gitlab", 0, "", nil, "merge", now))

	mock2.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(trackedRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "gitlab", 0, "", nil, "merge", now))

	mock2.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WillReturnError(db.ErrNotFound)

	mock2.ExpectQuery("INSERT INTO meta_prs").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))

	mock2.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WillReturnError(db.ErrNotFound)

	glPayload := `{"object_kind":"merge_request","project":{"path_with_namespace":"owner/repo"},"object_attributes":{"iid":1,"source_branch":"main","last_commit":{"id":"sha"},"state":"opened"}}`
	req = httptest.NewRequest("POST", "/webhooks/gitlab", strings.NewReader(glPayload))
	req.Header.Set("X-Gitlab-Event", "Merge Request Hook")
	req.Header.Set("X-Gitlab-Token", trackedRepoID.String())
	w = httptest.NewRecorder()
	srv2.handleGitLabWebhook(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handleGitLabWebhook repo token expected 200, got %d", w.Code)
	}

	// 3. handleGitLabWebhook invalid secret token -> 401
	req = httptest.NewRequest("POST", "/webhooks/gitlab", strings.NewReader(glPayload))
	req.Header.Set("X-Gitlab-Event", "Merge Request Hook")
	req.Header.Set("X-Gitlab-Token", "invalid_token_header")
	w = httptest.NewRecorder()
	srv.handleGitLabWebhook(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("handleGitLabWebhook invalid token expected 401, got %d", w.Code)
	}
}
