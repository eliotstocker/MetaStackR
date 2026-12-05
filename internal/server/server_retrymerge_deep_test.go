package server

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestServer_HandleRetryMerge_AllBranches(t *testing.T) {
	// 1. Invalid JSON body -> 400
	srvNil := NewServer(nil, nil, "secret", nil)
	req1 := httptest.NewRequest("POST", "/api/v1/prs/retry-merge", bytes.NewReader([]byte(`{bad-json`)))
	w1 := httptest.NewRecorder()
	srvNil.handleRetryMerge(w1, req1)
	if w1.Code != http.StatusBadRequest {
		t.Errorf("handleRetryMerge bad json expected 400, got %d", w1.Code)
	}

	// 2. Database repo nil -> 500
	req2 := httptest.NewRequest("POST", "/api/v1/prs/retry-merge", bytes.NewReader([]byte(`{"meta_repo": "owner/meta", "pr_number": 1}`)))
	w2 := httptest.NewRecorder()
	srvNil.handleRetryMerge(w2, req2)
	if w2.Code != http.StatusInternalServerError {
		t.Errorf("handleRetryMerge nil repo expected 500, got %d", w2.Code)
	}

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)

	reconcileCalled := false
	reconcileFn := func(ctx context.Context, id uuid.UUID) error {
		reconcileCalled = true
		return nil
	}

	srv := NewServer(repo, nil, "secret", reconcileFn)

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()

	// 3. Meta PR status invalid for retry (e.g. MERGED) -> 400
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-a", "main", "merge", "sha", "MERGED", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	req3 := httptest.NewRequest("POST", "/api/v1/prs/retry-merge", bytes.NewReader([]byte(`{"meta_repo": "owner/meta", "pr_number": 10}`)))
	w3 := httptest.NewRecorder()
	srv.handleRetryMerge(w3, req3)
	if w3.Code != http.StatusBadRequest {
		t.Errorf("handleRetryMerge status MERGED expected 400, got %d", w3.Code)
	}

	// 4. UpdateMetaPRStatusWithLock failure -> 409 Conflict
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-a", "main", "merge", "sha", "FAILED", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnError(fmt.Errorf("lock version conflict"))

	req4 := httptest.NewRequest("POST", "/api/v1/prs/retry-merge", bytes.NewReader([]byte(`{"meta_repo": "owner/meta", "pr_number": 10}`)))
	w4 := httptest.NewRecorder()
	srv.handleRetryMerge(w4, req4)
	if w4.Code != http.StatusConflict {
		t.Errorf("handleRetryMerge lock conflict expected 409, got %d", w4.Code)
	}

	// 5. Lambda mode synchronous reconcile execution
	os.Setenv("AWS_LAMBDA_FUNCTION_NAME", "my-lambda")
	defer os.Unsetenv("AWS_LAMBDA_FUNCTION_NAME")

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-a", "main", "merge", "sha", "FAILED_PARTIAL", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	req5 := httptest.NewRequest("POST", "/api/v1/prs/retry-merge", bytes.NewReader([]byte(`{"meta_repo": "owner/meta", "pr_number": 10}`)))
	w5 := httptest.NewRecorder()
	srv.handleRetryMerge(w5, req5)
	if w5.Code != http.StatusOK || !reconcileCalled {
		t.Errorf("handleRetryMerge lambda mode expected 200 and reconcile called, got code %d, called %v", w5.Code, reconcileCalled)
	}
}
