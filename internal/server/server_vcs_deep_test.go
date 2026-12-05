package server

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestServer_VCSForRepo_AllBranches(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)

	now := time.Now()
	repoID := uuid.New()

	// 1. Tracked repo with glpat- token prefix
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("gitlab-org/repo1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(repoID, "gitlab-org", "repo1", "gitlab-org/repo1", "", true, true, false, true, false, "gitlab", 0, "glpat-static-token", nil, "merge", now))

	vcs1 := srv.VCSForRepo(context.Background(), "gitlab-org/repo1")
	if vcs1 == nil {
		t.Errorf("VCSForRepo glpat expected non-nil client")
	}

	// 2. Tracked repo with non-glpat token (triggers OAuth lookup)
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("gitlab-org/repo2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(repoID, "gitlab-org", "repo2", "gitlab-org/repo2", "", true, true, false, true, false, "gitlab", 0, "other-token", nil, "merge", now))

	// GetUserGitLabToken lookup miss
	mock.ExpectQuery("SELECT (.+) FROM user_gitlab_tokens").
		WithArgs("gitlab-org").
		WillReturnRows(sqlmock.NewRows([]string{}))

	vcs2 := srv.VCSForRepo(context.Background(), "gitlab-org/repo2")
	if vcs2 == nil {
		t.Errorf("VCSForRepo non-glpat expected non-nil client")
	}

	// 3. Non-tracked repo with "gitlab" in name (triggers fallback to GITLAB_TOKEN env var)
	os.Setenv("GITLAB_TOKEN", "env_gitlab_token")
	defer os.Unsetenv("GITLAB_TOKEN")

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("my-gitlab-group/untracked").
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectQuery("SELECT (.+) FROM user_gitlab_tokens").
		WithArgs("my-gitlab-group").
		WillReturnRows(sqlmock.NewRows([]string{}))

	vcs3 := srv.VCSForRepo(context.Background(), "my-gitlab-group/untracked")
	if vcs3 == nil {
		t.Errorf("VCSForRepo untracked gitlab expected non-nil client")
	}
}
