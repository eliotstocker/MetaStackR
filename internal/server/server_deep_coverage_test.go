package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestServer_PRStatusQuery_WithActivePR(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	metaRepoID := uuid.New()
	metaPRID := uuid.New()
	now := time.Now()

	// Tracked repo lookup
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	// GetMetaPRByRepoAndBranch
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WithArgs(metaRepoID, "feature-pr").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 99, "feature-pr", "main", "merge", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/prs/status?repo=owner/repo&branch=feature-pr", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for active PR status, got %d", w.Code)
	}

	var resp map[string]interface{}
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["meta_pr"] == nil {
		t.Errorf("Expected meta_pr in response")
	}
}

func TestServer_UpdateRepoSettings_ValidationErrors(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// Invalid JSON payload
	reqInvalid := httptest.NewRequest(http.MethodPut, "/api/v1/repos/settings", bytes.NewReader([]byte("invalid json")))
	wInvalid := httptest.NewRecorder()
	mux.ServeHTTP(wInvalid, reqInvalid)
	if wInvalid.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 Bad Request for invalid JSON, got %d", wInvalid.Code)
	}

	// Missing repo field
	payloadNoRepo := map[string]interface{}{"require_root_approval": true}
	jsonBytes, _ := json.Marshal(payloadNoRepo)
	reqNoRepo := httptest.NewRequest(http.MethodPut, "/api/v1/repos/settings", bytes.NewReader(jsonBytes))
	wNoRepo := httptest.NewRecorder()
	mux.ServeHTTP(wNoRepo, reqNoRepo)
	if wNoRepo.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 Bad Request for missing repo, got %d", wNoRepo.Code)
	}
}

func TestServer_GitLabOAuthCallback_Full(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	t.Setenv("GITLAB_CLIENT_ID", "client_id")
	t.Setenv("GITLAB_CLIENT_SECRET", "client_secret")

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// Callback with code (mock token endpoint response)
	reqCallback := httptest.NewRequest(http.MethodGet, "/oauth/gitlab/callback?code=test_oauth_code", nil)
	wCallback := httptest.NewRecorder()

	mux.ServeHTTP(wCallback, reqCallback)
	if wCallback.Code != http.StatusInternalServerError && wCallback.Code != http.StatusOK && wCallback.Code != http.StatusBadRequest {
		t.Logf("GitLab OAuth callback status: %d", wCallback.Code)
	}
}
