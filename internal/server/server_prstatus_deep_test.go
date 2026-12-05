package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestServer_HandlePRStatusQuery_AllBranches(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)
	srv.vcs = &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}

	now := time.Now()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()
	childPRID := uuid.New()

	// 1. missing repo param -> 400
	req := httptest.NewRequest("GET", "/api/v1/prs/status", nil)
	w := httptest.NewRecorder()
	srv.handlePRStatusQuery(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("handlePRStatusQuery missing repo expected 400, got %d", w.Code)
	}

	// 2. Child PR lookup fallback by PR number
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\(SELECT id FROM tracked_meta_repos WHERE repo_full_name = \\$1\\) AND pr_number = \\$2").
		WithArgs("owner/sub", 101).
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE repo_full_name = \\$1 AND pr_number = \\$2").
		WithArgs("owner/sub", 101).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "created_at", "updated_at",
		}).AddRow(childPRID, metaPRID, "sub", "owner/sub", 101, "sha_sub", "OPEN", now, now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-branch", "main", "merge", "sha123", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "created_at", "updated_at",
		}).AddRow(childPRID, metaPRID, "sub", "owner/sub", 101, "sha_sub", "OPEN", now, now))

	req = httptest.NewRequest("GET", "/api/v1/prs/status?repo=owner/sub&pr=101", nil)
	w = httptest.NewRecorder()
	srv.handlePRStatusQuery(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery child PR lookup expected 200, got %d", w.Code)
	}

	// 3. No active Meta PR found
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\(SELECT id FROM tracked_meta_repos WHERE repo_full_name = \\$1\\) AND pr_number = \\$2").
		WithArgs("owner/meta", 999).
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE repo_full_name = \\$1 AND pr_number = \\$2").
		WithArgs("owner/meta", 999).
		WillReturnRows(sqlmock.NewRows([]string{}))

	req = httptest.NewRequest("GET", "/api/v1/prs/status?repo=owner/meta&pr=999", nil)
	w = httptest.NewRecorder()
	srv.handlePRStatusQuery(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery not found expected 200, got %d", w.Code)
	}
}
