package server

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestServer_ProcessNormalizedEvent_ChildPREvent(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)
	srv.vcs = &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}

	now := time.Now()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()
	childPRID := uuid.New()

	// 1. Not a meta repo -> GetTrackedRepoByFullName returns error
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/sub").
		WillReturnRows(sqlmock.NewRows([]string{}))

	// 2. GetChildPRByRepoAndNumber -> returns nil
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE repo_full_name = \\$1 AND pr_number = \\$2").
		WithArgs("owner/sub", 101).
		WillReturnRows(sqlmock.NewRows([]string{}))

	// 3. Fallback: GetMetaPRByAnyBranch -> returns parent MetaPR
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE branch_name = \\$1").
		WithArgs("feat-branch").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-branch", "main", "merge", "sha123", "OPEN", 1, now, now))

	// 4. UpsertChildPR
	mock.ExpectExec("INSERT INTO child_prs").WillReturnResult(sqlmock.NewResult(1, 1))

	// 5. UpdateChildPRStatus
	mock.ExpectExec("UPDATE child_prs SET status = \\$1").WillReturnResult(sqlmock.NewResult(1, 1))

	// 6. GetMetaPRByID
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-branch", "main", "merge", "sha123", "OPEN", 1, now, now))

	// 7. GetChildPRsByMetaPRID
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "created_at", "updated_at",
		}).AddRow(childPRID, metaPRID, "sub", "owner/sub", 101, "sub_sha_99", "MERGED", now, now))

	// 8. GetTrackedRepoByID
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	// 9. evaluateMetaPRReadiness query for tracked repo
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	// 10. UpdateMetaPRStatusWithLock to MERGING
	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").WillReturnResult(sqlmock.NewResult(1, 1))

	evt := &NormalizedEvent{
		EventType:      EventTypePRMerged,
		Repo:           "owner/sub",
		PRNumber:       101,
		BranchName:     "feat-branch",
		MergedSHA:      "sub_sha_99",
		Merged:         true,
		InstallationID: 123,
	}

	err = srv.processNormalizedEvent(context.Background(), evt)
	if err != nil {
		t.Errorf("processNormalizedEvent for child PR failed: %v", err)
	}
}
