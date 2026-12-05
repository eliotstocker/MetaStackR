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

func TestServer_TrackRepo_And_UpdateSettings_Deep(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)

	ghTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/owner/repo" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":123,"full_name":"owner/repo"}`))
		} else if r.URL.Path == "/repos/owner/repo/installation" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":456}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ghTS.Close()

	ghClient := NewGitHubClient("gh_test_token")
	ghClient.baseURL = ghTS.URL

	srv := NewServer(repo, ghClient, "secret", nil)
	srv.vcs = &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}

	now := time.Now()
	trackedRepoID := uuid.New()

	// 1. handleTrackRepo with GitHub App installation detection
	mock.ExpectQuery("INSERT INTO tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(trackedRepoID, now))

	mock.ExpectQuery("INSERT INTO tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(trackedRepoID, now))

	trackBody := `{"full_name":"owner/repo","allow_code_pull":true,"vcs_provider":"github"}`
	req := httptest.NewRequest("POST", "/api/v1/repos/track", bytes.NewReader([]byte(trackBody)))
	w := httptest.NewRecorder()
	srv.handleTrackRepo(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("handleTrackRepo expected 201, got %d (body: %s)", w.Code, w.Body.String())
	}

	// 2. handleUpdateRepoSettings with AutoMergeEnabled triggering open Meta PRs re-evaluation
	sqlDB2, mock2, _ := sqlmock.New()
	defer sqlDB2.Close()
	repo2 := db.NewRepository(&db.DB{DB: sqlDB2})
	srv2 := NewServer(repo2, ghClient, "secret", nil)
	srv2.vcs = &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}

	mock2.ExpectExec("UPDATE tracked_meta_repos").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock2.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(trackedRepoID, "owner", "repo", "owner/repo", "456", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	metaPRID := uuid.New()
	mock2.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND status = \\$2").
		WithArgs(trackedRepoID, "OPEN").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, trackedRepoID, 10, "feat-a", "main", "merge", "sha123", "OPEN", 1, now, now))

	mock2.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	settingsBody := `{"repo":"owner/repo","auto_merge_enabled":true,"default_merge_method":"merge"}`
	req = httptest.NewRequest("PUT", "/api/v1/repos/settings", bytes.NewReader([]byte(settingsBody)))
	w = httptest.NewRecorder()
	srv2.handleUpdateRepoSettings(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("handleUpdateRepoSettings expected 200, got %d (body: %s)", w.Code, w.Body.String())
	}
}
