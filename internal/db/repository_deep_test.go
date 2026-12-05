package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestRepository_DeepRows_And_ErrorBranches(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &DB{DB: sqlDB}
	repo := NewRepository(d)
	ctx := context.Background()

	now := time.Now()
	metaPRID := uuid.New()
	childID1 := uuid.New()
	childID2 := uuid.New()

	// 1. GetChildPRsByMetaPRID with non-empty rows and dependencies
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number",
			"head_sha", "status", "depth_level", "created_at",
		}).
			AddRow(childID1, metaPRID, "sub1", "owner/sub1", 1, "sha1", "OPEN", 0, now).
			AddRow(childID2, metaPRID, "sub2", "owner/sub2", 2, "sha2", "OPEN", 1, now))

	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(childID1).
		WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}))

	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(childID2).
		WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}).AddRow(childID1))

	childPRs, err := repo.GetChildPRsByMetaPRID(ctx, metaPRID)
	if err != nil || len(childPRs) != 2 {
		t.Errorf("GetChildPRsByMetaPRID expected 2 items, got %d (err: %v)", len(childPRs), err)
	}

	// 2. Query error branches for DB queries
	dbErr := errors.New("db disconnect")

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/err").
		WillReturnError(dbErr)

	_, err = repo.GetTrackedRepoByFullName(ctx, "owner/err")
	if err == nil {
		t.Errorf("Expected error for GetTrackedRepoByFullName failure")
	}

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(metaPRID, 999).
		WillReturnError(dbErr)

	_, err = repo.GetMetaPRByRepoAndNumber(ctx, "owner/err", 999)
	if err == nil {
		t.Errorf("Expected error for GetMetaPRByRepoAndNumber failure")
	}

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE head_sha = \\$1").
		WithArgs("invalid_sha").
		WillReturnError(dbErr)

	_, err = repo.GetMetaPRByHeadSHA(ctx, "invalid_sha")
	if err == nil {
		t.Errorf("Expected error for GetMetaPRByHeadSHA failure")
	}

	// 3. ListTrackedRepos with non-empty rows
	sqlDB2, mock2, _ := sqlmock.New()
	defer sqlDB2.Close()
	repo2 := NewRepository(&DB{DB: sqlDB2})

	mock2.ExpectQuery("SELECT (.+) FROM tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "created_at",
		}).AddRow(uuid.New(), "owner", "repo1", "owner/repo1", "123", true, true, now))

	list, err := repo2.ListTrackedRepos(ctx)
	if err != nil || len(list) != 1 {
		t.Errorf("ListTrackedRepos expected 1 item, got %d (err: %v)", len(list), err)
	}

	// 4. GetMetaPRByAnyBranch
	sqlDB3, mock3, _ := sqlmock.New()
	defer sqlDB3.Close()
	repo3 := NewRepository(&DB{DB: sqlDB3})

	mock3.ExpectQuery("SELECT (.+) FROM meta_prs WHERE branch_name = \\$1").
		WithArgs("feat-any").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, uuid.New(), 10, "feat-any", "main", "merge", "sha1", "OPEN", 1, now, now))

	mock3.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	metaAny, err := repo3.GetMetaPRByAnyBranch(ctx, "feat-any")
	if err != nil || metaAny == nil {
		t.Errorf("GetMetaPRByAnyBranch failed: %v", err)
	}

	// 5. GetMetaPRByID
	mock3.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, uuid.New(), 10, "feat-any", "main", "merge", "sha1", "OPEN", 1, now, now))

	mock3.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	metaByID, err := repo3.GetMetaPRByID(ctx, metaPRID)
	if err != nil || metaByID == nil {
		t.Errorf("GetMetaPRByID failed: %v", err)
	}

	// 6. SaveUserVCSToken and GetUserVCSToken
	sqlDB4, mock4, _ := sqlmock.New()
	defer sqlDB4.Close()
	repo4 := NewRepository(&DB{DB: sqlDB4})

	mock4.ExpectExec("INSERT INTO user_vcs_tokens").
		WithArgs("github", "user1", "token123", "refresh123").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock4.ExpectExec("UPDATE tracked_meta_repos SET vcs_token = \\$1").
		WithArgs("token123", "user1", "user1/%").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo4.SaveUserVCSToken(ctx, "github", "user1", "token123", "refresh123")
	if err != nil {
		t.Errorf("SaveUserVCSToken failed: %v", err)
	}

	mock4.ExpectQuery("SELECT access_token FROM user_vcs_tokens WHERE vcs_provider = \\$1 AND username = \\$2").
		WithArgs("github", "user1").
		WillReturnRows(sqlmock.NewRows([]string{"access_token"}).AddRow("token123"))

	tok, err := repo4.GetUserVCSToken(ctx, "github", "user1")
	if err != nil || tok != "token123" {
		t.Errorf("GetUserVCSToken failed: got %s, err: %v", tok, err)
	}

	// 7. UpdateTrackedRepoSettings
	mock4.ExpectExec("UPDATE tracked_meta_repos").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo4.UpdateTrackedRepoSettings(ctx, "owner/repo", true, true, []string{"ci/build"}, "squash", false, "tok", "github")
	if err != nil {
		t.Errorf("UpdateTrackedRepoSettings failed: %v", err)
	}
}
