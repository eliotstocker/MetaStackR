package server

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func newTestServer(t *testing.T) (*Server, *db.Repository, sqlmock.Sqlmock, func()) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	srv := NewServer(repo, &GitHubClient{token: "test_token", baseURL: "http://localhost"}, "test_webhook_secret", func(ctx context.Context, id uuid.UUID) error {
		return nil
	})
	cleanup := func() {
		mockDB.Close()
	}
	return srv, repo, mock, cleanup
}

func TestServer_Healthz(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK || w.Body.String() != "OK" {
		t.Errorf("Expected 200 OK from /healthz, got %d %s", w.Code, w.Body.String())
	}
}

func TestServer_CORS(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/prs/status?repo=owner/repo", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for OPTIONS preflight, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("Expected Access-Control-Allow-Origin: *")
	}
}

func TestServer_PRStatusQuery_MissingRepo(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/prs/status", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 Bad Request for missing repo param, got %d", w.Code)
	}
}

func TestServer_PRStatusQuery_NotFound(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnError(db.ErrNotFound)

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE branch_name = \\$1").
		WithArgs("feature-x").
		WillReturnError(db.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/prs/status?repo=owner/repo&branch=feature-x", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", w.Code)
	}

	var resp map[string]interface{}
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "No active Meta PR found" {
		t.Errorf("Expected 'No active Meta PR found', got %v", resp["message"])
	}
}

func TestServer_TrackRepo(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	metaRepoID := uuid.New()

	mock.ExpectQuery("INSERT INTO tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(metaRepoID, time.Now()))

	payload := map[string]interface{}{
		"full_name":       "owner/repo",
		"allow_code_pull": true,
		"vcs_provider":    "github",
	}
	bodyBytes, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/repos/track", bytes.NewReader(bodyBytes))
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Errorf("Expected 201 Created or 200 OK, got %d %s", w.Code, w.Body.String())
	}
}

func TestServer_RepoSettings_GetAndUpdate(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	metaRepoID := uuid.New()
	now := time.Now()

	// GET repo settings
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(
			metaRepoID, "owner", "repo", "owner/repo", "123",
			true, true, false, true,
			true, "github", 0, "",
			[]byte(`["ci/build"]`), "merge", now,
		))

	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/repos/settings?repo=owner/repo", nil)
	wGet := httptest.NewRecorder()

	mux.ServeHTTP(wGet, reqGet)
	if wGet.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for GET settings, got %d", wGet.Code)
	}

	// UPDATE repo settings
	mock.ExpectExec("UPDATE tracked_meta_repos SET require_root_approval").
		WithArgs(true, true, `["ci/test"]`, "squash", true, "token123", "github", "owner/repo").
		WillReturnResult(sqlmock.NewResult(1, 1))

	updateBody := map[string]interface{}{
		"repo":                   "owner/repo",
		"require_root_approval":  true,
		"auto_merge_enabled":     true,
		"submodule_changes_only": true,
		"required_checks":        []string{"ci/test"},
		"default_merge_method":   "squash",
		"vcs_token":              "token123",
		"vcs_provider":           "github",
	}
	updateBytes, _ := json.Marshal(updateBody)

	reqPut := httptest.NewRequest(http.MethodPut, "/api/v1/repos/settings", bytes.NewReader(updateBytes))
	wPut := httptest.NewRecorder()

	mux.ServeHTTP(wPut, reqPut)
	if wPut.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for PUT settings, got %d %s", wPut.Code, wPut.Body.String())
	}
}

func TestServer_GitHubWebhook_ValidSignature(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	payload := []byte(`{
		"action": "opened",
		"number": 1,
		"pull_request": {
			"number": 1,
			"head": {"ref": "main"}
		},
		"repository": {
			"full_name": "owner/repo"
		}
	}`)

	mac := hmac.New(sha256.New, []byte("test_webhook_secret"))
	mac.Write(payload)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	req := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(payload))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", "pull_request")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for valid webhook, got %d %s", w.Code, w.Body.String())
	}
}

func TestServer_GitLabWebhook(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	payload := []byte(`{
		"object_kind": "merge_request",
		"object_attributes": {
			"id": 10,
			"iid": 10,
			"state": "opened",
			"source_branch": "feat-x"
		},
		"project": {
			"path_with_namespace": "owner/repo"
		}
	}`)

	req := httptest.NewRequest(http.MethodPost, "/webhooks/gitlab", bytes.NewReader(payload))
	req.Header.Set("X-Gitlab-Token", "test_webhook_secret")
	req.Header.Set("X-Gitlab-Event", "Merge Request Hook")

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for gitlab webhook, got %d %s", w.Code, w.Body.String())
	}
}

func TestServer_OAuthEndpoints(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	reqLogin := httptest.NewRequest(http.MethodGet, "/oauth/gitlab/login", nil)
	wLogin := httptest.NewRecorder()
	mux.ServeHTTP(wLogin, reqLogin)

	if wLogin.Code != http.StatusFound && wLogin.Code != http.StatusOK {
		t.Logf("OAuth login response code: %d", wLogin.Code)
	}

	reqCallback := httptest.NewRequest(http.MethodGet, "/oauth/gitlab/callback?code=testcode", nil)
	wCallback := httptest.NewRecorder()
	mux.ServeHTTP(wCallback, reqCallback)
}

func TestServer_RetryMerge(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	metaPRID := uuid.New()
	metaRepoID := uuid.New()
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

	// GetMetaPRByRepoAndNumber
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(metaRepoID, 50).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 50, "feat-z", "main", "merge", "sha50", "FAILED_PARTIAL", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	// Status update to MERGING
	mock.ExpectExec("UPDATE meta_prs SET status = \\$1, lock_version = lock_version \\+ 1").
		WithArgs("MERGING", metaPRID, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	reqBody := map[string]interface{}{
		"meta_repo": "owner/repo",
		"pr_number": 50,
	}
	jsonBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/prs/retry-merge", bytes.NewReader(jsonBytes))
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for retry-merge, got %d %s", w.Code, w.Body.String())
	}
}

func TestGitHubClient_UnitTests(t *testing.T) {
	client := NewGitHubClient("token123")
	if client == nil {
		t.Fatalf("Expected non-nil GitHub client")
	}

	appClient, err := NewGitHubClientWithApp("123", "pem", "token")
	if err != nil && appClient != nil {
		t.Errorf("Unexpected result for GitHubAppClient initialization")
	}
}

func TestGitLabClient_UnitTests(t *testing.T) {
	client := NewGitLabClient("", "glpat-token123")
	if client == nil {
		t.Fatalf("Expected non-nil GitLab client")
	}
}
