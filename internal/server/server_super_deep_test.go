package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestServer_SuperDeep_Endpoints(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	now := time.Now()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// 1. handlePRStatusQuery - 400 Bad Request (missing repo param)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/prs/status", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for missing repo param in status query, got %d", w.Code)
	}

	// 2. handlePRStatusQuery - 200 OK
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WithArgs(metaRepoID, "feat-xyz").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "meta_repo_full_name", "branch_name",
			"base_branch", "head_sha", "status", "merge_method", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "owner/repo", "feat-xyz", "main", "sha1", "OPEN", "merge", now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number",
			"branch_name", "head_sha", "status", "created_at", "updated_at",
		}))

	req = httptest.NewRequest(http.MethodGet, "/api/v1/prs/status?repo=owner/repo&branch=feat-xyz", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 for valid status query, got %d", w.Code)
	}

	// 3. handleRetryMerge - Bad Request (Invalid JSON)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/prs/retry-merge", bytes.NewReader([]byte(`invalid`)))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for bad json in retry-merge, got %d", w.Code)
	}

	// 4. handleRetryMerge - 404 Meta PR Not Found
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(metaRepoID, 999).
		WillReturnRows(sqlmock.NewRows([]string{}))

	req = httptest.NewRequest(http.MethodPost, "/api/v1/prs/retry-merge", bytes.NewReader([]byte(`{"repo": "owner/repo", "pr_number": 999}`)))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("Expected 404 for non-existent Meta PR in retry-merge, got %d", w.Code)
	}

	// 5. handleTrackRepo - Bad Request (missing mandatory fields)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/repos/track", bytes.NewReader([]byte(`{"repo_full_name": ""}`)))
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for missing repo_full_name in track repo, got %d", w.Code)
	}
}
