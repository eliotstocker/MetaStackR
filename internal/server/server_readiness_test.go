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

func TestServer_Readiness_And_Synthesis(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	now := time.Now()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()

	// 1. evaluateMetaPRReadiness with all readiness checks passing & trigger cascade merge
	metaPR := &db.MetaPR{
		ID:               metaPRID,
		MetaRepoID:       metaRepoID,
		PRNumber:         50,
		MetaRepoFullName: "owner/repo",
		BranchName:       "feat-auto",
		BaseBranch:       "main",
		MergeMethod:      "merge",
		HeadSHA:          "sha123",
		Status:           "OPEN",
		ChildPRs: []db.ChildPR{
			{ID: uuid.New(), SubmodulePath: "sub1", RepoFullName: "owner/sub1", PRNumber: 1, HeadSHA: "sha1", Status: "OPEN"},
		},
	}

	trackedRepo := &db.TrackedMetaRepo{
		ID:                   metaRepoID,
		RepoFullName:         "owner/repo",
		RequireRootApproval:  false,
		AutoMergeEnabled:     true,
		SubmoduleChangesOnly: false,
	}

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/sub1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(uuid.New(), "owner", "sub1", "owner/sub1", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1, updated_at = NOW\\(\\) WHERE id = \\$2").
		WithArgs("MERGING", metaPRID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	srv.evaluateMetaPRReadiness(context.Background(), metaPR)

	// 2. autoSynthesizeChildPRs
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	evt := &NormalizedEvent{
		EventType:  EventTypePROpened,
		Repo:       "owner/repo",
		PRNumber:   50,
		BranchName: "feat-auto",
	}
	srv.autoSynthesizeChildPRs(context.Background(), metaPR, evt)

	// 3. VCSForRepo - GitLab vs GitHub fallback
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/gl-repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(uuid.New(), "owner", "gl-repo", "owner/gl-repo", "", true, true, false, true, false, "gitlab", 0, "gl-tok", nil, "merge", now))

	vcsGl := srv.VCSForRepo(context.Background(), "owner/gl-repo")
	if vcsGl == nil {
		t.Errorf("Expected non-nil VCS provider for GitLab repo")
	}

	_ = trackedRepo
}

func TestServer_GitLabOAuthCallback_CodeExchangeError(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	t.Setenv("GITLAB_CLIENT_ID", "client_id")
	t.Setenv("GITLAB_CLIENT_SECRET", "client_secret")

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// Callback with code -> fails token exchange with 400 Bad Request
	req := httptest.NewRequest(http.MethodGet, "/oauth/gitlab/callback?code=bad_code", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest && w.Code != http.StatusInternalServerError {
		t.Errorf("Expected failure status for bad OAuth code, got %d", w.Code)
	}
}
