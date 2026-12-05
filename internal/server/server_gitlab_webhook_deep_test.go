package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestServer_GitLabWebhook_TrackedUUIDToken(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "global_secret", nil)
	srv.vcs = &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}

	now := time.Now()
	repoID := uuid.New()

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(repoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(repoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "gitlab", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(repoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "gitlab", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(repoID, 5).
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WithArgs(repoID, "main").
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectExec("INSERT INTO meta_prs").WillReturnResult(sqlmock.NewResult(1, 1))

	glPayload := `{
		"object_kind": "merge_request",
		"project": {"path_with_namespace": "owner/meta"},
		"object_attributes": {
			"iid": 5,
			"source_branch": "main",
			"action": "open"
		}
	}`

	req := httptest.NewRequest("POST", "/webhooks/gitlab", bytes.NewReader([]byte(glPayload)))
	req.Header.Set("X-Gitlab-Token", repoID.String())
	req.Header.Set("X-Gitlab-Event", "Merge Request Hook")
	w := httptest.NewRecorder()

	srv.handleGitLabWebhook(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handleGitLabWebhook with tracked repo UUID secret token expected 200, got %d (body: %s)", w.Code, w.Body.String())
	}
}
