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

func TestServer_UltraCoverage_TrackRepo_Settings_PRStatus(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()

	// 3. handleTrackRepo successful registration with user VCS token lookup
	mock.ExpectQuery("SELECT access_token FROM user_vcs_tokens").
		WithArgs("github", "owner").
		WillReturnRows(sqlmock.NewRows([]string{"access_token"}).AddRow("tok123"))

	mock.ExpectQuery("INSERT INTO tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(metaRepoID, now))

	req := httptest.NewRequest("POST", "/api/v1/repos/track", bytes.NewReader([]byte(`{"full_name": "owner/repo", "vcs_provider": "github"}`)))
	w := httptest.NewRecorder()
	srv.handleTrackRepo(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("handleTrackRepo valid expected 201, got %d (body: %s)", w.Code, w.Body.String())
	}

	// 4. handleGetRepoSettings missing repo query param
	req = httptest.NewRequest("GET", "/api/v1/repos/settings", nil)
	w = httptest.NewRecorder()
	srv.handleGetRepoSettings(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("handleGetRepoSettings missing repo expected 400, got %d", w.Code)
	}

	// 5. handleGetRepoSettings found settings
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	req = httptest.NewRequest("GET", "/api/v1/repos/settings?repo=owner/repo", nil)
	w = httptest.NewRecorder()
	srv.handleGetRepoSettings(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handleGetRepoSettings expected 200, got %d", w.Code)
	}

	// 6. handlePRStatusQuery child PR fallback lookup
	childPRID := uuid.New()
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WillReturnError(db.ErrNotFound)

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE repo_full_name = \\$1 AND pr_number = \\$2").
		WithArgs("owner/sub", 101).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number",
			"head_sha", "status", "depth_level", "created_at",
		}).AddRow(childPRID, metaPRID, "sub", "owner/sub", 101, "sha", "OPEN", 0, now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-child", "main", "merge", "sha", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	req = httptest.NewRequest("GET", "/api/v1/prs/status?repo=owner/sub&pr=101", nil)
	w = httptest.NewRecorder()
	srv.handlePRStatusQuery(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery child PR expected 200, got %d", w.Code)
	}
}
