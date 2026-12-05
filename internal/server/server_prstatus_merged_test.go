package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

type mockMergedChildVCS struct {
	mockPolicyVCS
}

func (m *mockMergedChildVCS) GetOpenPRForBranch(ctx context.Context, repoFullName, branchName string, installationID int64) (int, string, bool, error) {
	return 101, "child_sha_123", true, nil
}

func TestServer_HandlePRStatusQuery_MergedChildPRs(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)
	srv.vcs = &mockMergedChildVCS{
		mockPolicyVCS: mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false},
	}

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	childID := uuid.New()

	// 1. GetMetaPRByRepoAndNumber query
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-branch", "main", "merge", "sha123", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level",
		}).AddRow(childID, metaPRID, "sub1", "owner/sub1", 101, "sha_sub1", "OPEN", 0))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	// UpdateChildPRStatus
	mock.ExpectExec("UPDATE child_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// evaluateMetaPRReadiness calls
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level",
		}).AddRow(childID, metaPRID, "sub1", "owner/sub1", 101, "sha_sub1", "MERGED", 0))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest("GET", "/api/v1/prs/status?repo=owner/meta&pr=10", nil)
	w := httptest.NewRecorder()

	srv.handlePRStatusQuery(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery expected 200, got %d (body: %s)", w.Code, w.Body.String())
	}
}
