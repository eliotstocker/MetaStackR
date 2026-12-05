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

func TestServer_ProcessNormalizedEvent_PROpened(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()
	now := time.Now()

	// 1. GetTrackedRepoByFullName
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/meta").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	// GetMetaPRByRepoAndNumber
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(metaRepoID, 1).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 1, "feat-x", "main", "merge", "sha1", "OPEN", 1, now, now))

	// GetChildPRsByMetaPRID
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	// GetChildPRsByMetaPRID after synthesis
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	// ListTrackedRepos for child PR discovery
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id", "is_enabled", "allow_code_pull", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, now))

	evt := &NormalizedEvent{
		EventType:      EventTypePROpened,
		Repo:           "owner/meta",
		PRNumber:       1,
		BranchName:     "feat-x",
		MergedSHA:      "sha1",
		InstallationID: 123,
	}

	err := srv.processNormalizedEvent(ctx, evt)
	if err != nil {
		t.Errorf("processNormalizedEvent failed: %v", err)
	}
}

func TestServer_ProcessNormalizedEvent_ChildPR(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()
	childID := uuid.New()
	now := time.Now()

	// 1. GetTrackedRepoByFullName (Not meta repo)
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/child").
		WillReturnError(db.ErrNotFound)

	// 2. GetChildPRByRepoAndNumber
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE \\(repo_full_name = \\$1 OR submodule_path = \\$1\\) AND pr_number = \\$2").
		WithArgs("owner/child", 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).AddRow(childID, metaPRID, "sub1", "owner/child", 10, "sha-child", "OPEN", 0, now))

	// UpdateChildPRStatus
	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2 WHERE id = \\$3").
		WithArgs("MERGED", "sha-child-merged", childID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// GetMetaPRByID
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 1, "feat-x", "main", "merge", "sha1", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	// GetTrackedRepoByID
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	evt := &NormalizedEvent{
		EventType:      EventTypePRMerged,
		Repo:           "owner/child",
		PRNumber:       10,
		Merged:         true,
		MergedSHA:      "sha-child-merged",
		InstallationID: 123,
	}

	err := srv.processNormalizedEvent(ctx, evt)
	if err != nil {
		t.Errorf("processNormalizedEvent for child PR failed: %v", err)
	}
}

func TestServer_VCSForRepo(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	// 1. GitHub repo
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/github-repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(uuid.New(), "owner", "repo", "owner/github-repo", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	vcsGH := srv.VCSForRepo(ctx, "owner/github-repo")
	if vcsGH == nil {
		t.Errorf("Expected non-nil VCS for GitHub repo")
	}

	// 2. GitLab repo
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/gitlab-repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(uuid.New(), "owner", "repo", "owner/gitlab-repo", "123", true, true, false, true, true, "gitlab", 0, "glpat-secret", nil, "merge", now))

	vcsGL := srv.VCSForRepo(ctx, "owner/gitlab-repo")
	if vcsGL == nil {
		t.Errorf("Expected non-nil VCS for GitLab repo")
	}
}

func TestServer_AutoSynthesizeChildPRs(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	now := time.Now()

	metaPR := &db.MetaPR{
		ID:         metaPRID,
		MetaRepoID: metaRepoID,
		PRNumber:   5,
		BranchName: "feature-synth",
	}

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	// Upsert child PR for changed files
	mock.ExpectQuery("INSERT INTO child_prs").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(uuid.New(), now))

	// ListTrackedRepos
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id", "is_enabled", "allow_code_pull", "created_at",
		}))

	evt := &NormalizedEvent{
		Repo:     "owner/meta",
		PRNumber: 5,
		ChangedFiles: []SubmoduleChange{
			{SubmodulePath: "sub1", ChildRepo: "owner/sub1", NewSHA: "sha1"},
		},
	}

	srv.autoSynthesizeChildPRs(ctx, metaPR, evt)
}

func TestServer_EvaluateMetaPRReadiness(t *testing.T) {
	reconciled := false
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock failed: %v", err)
	}
	defer mockDB.Close()

	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	srv := NewServer(repo, nil, "secret", func(ctx context.Context, id uuid.UUID) error {
		reconciled = true
		return nil
	})

	ctx := context.Background()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	now := time.Now()

	metaPR := &db.MetaPR{
		ID:          metaPRID,
		MetaRepoID:  metaRepoID,
		PRNumber:    50,
		Status:      "OPEN",
		LockVersion: 1,
		ChildPRs: []db.ChildPR{
			{SubmodulePath: "sub1", RepoFullName: "owner/sub1", Status: "MERGED"},
		},
	}

	// 1. GetTrackedRepoByID
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	// Status update to MERGING
	mock.ExpectExec("UPDATE meta_prs SET status = \\$1, lock_version = lock_version \\+ 1").
		WithArgs("MERGING", metaPRID, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	srv.evaluateMetaPRReadiness(ctx, metaPR)

	if !reconciled {
		t.Errorf("Expected reconcileFn to be triggered when readiness criteria met")
	}
}

func TestServer_OAuthLogin_Callback_Endpoints(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	t.Setenv("GITLAB_CLIENT_ID", "test_client_id")
	t.Setenv("GITLAB_REDIRECT_URI", "http://localhost:8080/oauth/gitlab/callback")

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// GET /oauth/gitlab/login
	reqLogin := httptest.NewRequest(http.MethodGet, "/oauth/gitlab/login", nil)
	wLogin := httptest.NewRecorder()
	mux.ServeHTTP(wLogin, reqLogin)

	if wLogin.Code != http.StatusFound {
		t.Errorf("Expected 302 Found for OAuth login redirect, got %d", wLogin.Code)
	}

	// GET /oauth/gitlab/callback without code
	reqCallbackNoCode := httptest.NewRequest(http.MethodGet, "/oauth/gitlab/callback", nil)
	wCallbackNoCode := httptest.NewRecorder()
	mux.ServeHTTP(wCallbackNoCode, reqCallbackNoCode)

	if wCallbackNoCode.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 Bad Request for missing OAuth code, got %d", wCallbackNoCode.Code)
	}
}
