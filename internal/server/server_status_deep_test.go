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

func TestServer_PRStatusQuery_ChildPRRefresh(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	vcsMock := &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}
	srv := NewServer(repo, nil, "secret", nil)
	srv.vcs = vcsMock

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	childID := uuid.New()

	// 1. handlePRStatusQuery when s.repo == nil
	srvNoDB := NewServer(nil, nil, "secret", nil)
	req := httptest.NewRequest("GET", "/api/v1/prs/status?repo=owner/meta", nil)
	w := httptest.NewRecorder()
	srvNoDB.handlePRStatusQuery(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery nil db expected 200, got %d", w.Code)
	}

	// 2. handlePRStatusQuery via child PR lookup and OPEN child PR status refresh to MERGED
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/sub").
		WillReturnError(db.ErrNotFound)

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE repo_full_name = \\$1 AND pr_number = \\$2").
		WithArgs("owner/sub", 101).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).AddRow(childID, metaPRID, "sub", "owner/sub", 101, "sha_sub", "OPEN", 0, now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-a", "main", "merge", "sha_meta", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).AddRow(childID, metaPRID, "sub", "owner/sub", 101, "sha_sub", "OPEN", 0, now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/sub").
		WillReturnError(db.ErrNotFound)

	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2 WHERE id = \\$3").
		WithArgs("MERGED", "sha_sub", childID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnError(db.ErrNotFound)

	req = httptest.NewRequest("GET", "/api/v1/prs/status?repo=owner/sub&pr=101", nil)
	w = httptest.NewRecorder()
	srv.handlePRStatusQuery(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery expected 200, got %d", w.Code)
	}
}
