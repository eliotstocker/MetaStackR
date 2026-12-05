package server

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestServer_AutoSynthesizeChildPRs_And_RetryMerge(t *testing.T) {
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

	metaPR := &db.MetaPR{
		ID:         metaPRID,
		MetaRepoID: metaRepoID,
		PRNumber:   10,
		BranchName: "feat-a",
		HeadSHA:    "sha123",
		Status:     "OPEN",
	}

	evt := &NormalizedEvent{
		EventType:      EventTypePROpened,
		Repo:           "owner/meta",
		PRNumber:       10,
		BranchName:     "feat-a",
		InstallationID: 123,
		ChangedFiles: []SubmoduleChange{
			{SubmodulePath: "sub1", ChildRepo: "owner/sub1", NewSHA: "sha_sub1"},
		},
	}

	// 1. autoSynthesizeChildPRs with changed files and tracked repos lookup
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectExec("INSERT INTO child_prs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(uuid.New(), "owner", "sub1", "owner/sub1", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectExec("INSERT INTO child_prs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	srv.autoSynthesizeChildPRs(context.Background(), metaPR, evt)

	// 2. handleRetryMerge with missing pr query param -> 400
	req := httptest.NewRequest("POST", "/api/v1/prs/retry-merge", nil)
	w := httptest.NewRecorder()
	srv.handleRetryMerge(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("handleRetryMerge missing pr expected 400, got %d", w.Code)
	}

	// 3. handleRetryMerge with valid pr number in JSON body
	sqlDB2, mock2, _ := sqlmock.New()
	defer sqlDB2.Close()
	repo2 := db.NewRepository(&db.DB{DB: sqlDB2})
	srv2 := NewServer(repo2, nil, "secret", nil)

	mock2.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock2.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-a", "main", "merge", "sha", "OPEN", 1, now, now))

	mock2.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock2.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	retryJSON := `{"meta_repo": "owner/meta", "pr_number": 10}`
	req = httptest.NewRequest("POST", "/api/v1/prs/retry-merge", bytes.NewReader([]byte(retryJSON)))
	w = httptest.NewRecorder()
	srv2.handleRetryMerge(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handleRetryMerge expected 200, got %d (body: %s)", w.Code, w.Body.String())
	}
}
