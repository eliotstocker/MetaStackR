package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func newTestRepo(t *testing.T) (*Repository, sqlmock.Sqlmock, func()) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create sqlmock: %v", err)
	}
	db := &DB{DB: mockDB}
	repo := NewRepository(db)
	cleanup := func() {
		mockDB.Close()
	}
	return repo, mock, cleanup
}

func TestDB_Connect_Error(t *testing.T) {
	ctx := context.Background()
	_, err := Connect(ctx, "invalid-connection-string")
	if err == nil {
		t.Errorf("Expected error for invalid connection string")
	}
}

func TestRepository_DB(t *testing.T) {
	repo, _, cleanup := newTestRepo(t)
	defer cleanup()

	if repo.DB() == nil {
		t.Errorf("Expected non-nil DB")
	}
}

func TestRepository_TrackedRepo_CRUD(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	repoID := uuid.New()
	now := time.Now()

	// 1. CreateTrackedRepo
	tracked := &TrackedMetaRepo{
		ID:                  repoID,
		RepoOwner:           "owner",
		RepoName:            "repo",
		RepoFullName:        "owner/repo",
		InstallationID:      "123",
		IsEnabled:           true,
		AllowCodePull:       true,
		RequireRootApproval: false,
		AutoMergeEnabled:    true,
		VCSProvider:         "github",
		RequiredChecks:      []string{"ci/build"},
		DefaultMergeMethod:  "merge",
	}

	mock.ExpectQuery("INSERT INTO tracked_meta_repos").
		WithArgs(
			tracked.ID, tracked.RepoOwner, tracked.RepoName, tracked.RepoFullName,
			tracked.InstallationID, tracked.IsEnabled, tracked.AllowCodePull,
			tracked.RequireRootApproval, tracked.AutoMergeEnabled, tracked.VCSProvider,
			int64(0), "", `["ci/build"]`, "merge", sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(repoID, now))

	err := repo.CreateTrackedRepo(ctx, tracked)
	if err != nil {
		t.Fatalf("CreateTrackedRepo failed: %v", err)
	}

	// 2. GetTrackedRepoByFullName
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(
			repoID, "owner", "repo", "owner/repo", "123",
			true, true, false, true,
			true, "github", 0, "",
			[]byte(`["ci/build"]`), "merge", now,
		))

	got, err := repo.GetTrackedRepoByFullName(ctx, "owner/repo")
	if err != nil || got == nil {
		t.Fatalf("GetTrackedRepoByFullName failed: %v", err)
	}

	// 3. GetTrackedRepoByFullName NotFound
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("nonexistent").
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetTrackedRepoByFullName(ctx, "nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}

	// 4. GetTrackedRepoByID
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(repoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(
			repoID, "owner", "repo", "owner/repo", "123",
			true, true, false, true,
			true, "github", 0, "",
			[]byte(`["ci/build"]`), "merge", now,
		))

	gotByID, err := repo.GetTrackedRepoByID(ctx, repoID)
	if err != nil || gotByID == nil {
		t.Fatalf("GetTrackedRepoByID failed: %v", err)
	}

	// 5. UpdateTrackedRepoInstallationID
	mock.ExpectExec("UPDATE tracked_meta_repos SET installation_id = \\$1 WHERE id = \\$2").
		WithArgs("456", repoID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.UpdateTrackedRepoInstallationID(ctx, repoID, "456"); err != nil {
		t.Errorf("UpdateTrackedRepoInstallationID failed: %v", err)
	}

	// 6. UpdateTrackedRepoVCSToken
	mock.ExpectExec("UPDATE tracked_meta_repos SET vcs_token = \\$1 WHERE repo_full_name = \\$2").
		WithArgs("token123", "owner/repo").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.UpdateTrackedRepoVCSToken(ctx, "owner/repo", "token123"); err != nil {
		t.Errorf("UpdateTrackedRepoVCSToken failed: %v", err)
	}

	// 7. UpdateTrackedRepoSettings
	mock.ExpectExec("UPDATE tracked_meta_repos SET require_root_approval").
		WithArgs(true, true, `["ci/test"]`, "squash", true, "token123", "github", "owner/repo").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.UpdateTrackedRepoSettings(ctx, "owner/repo", true, true, []string{"ci/test"}, "squash", true, "token123", "github"); err != nil {
		t.Errorf("UpdateTrackedRepoSettings failed: %v", err)
	}

	// 8. ListTrackedRepos
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id", "is_enabled", "allow_code_pull", "created_at",
		}).AddRow(repoID, "owner", "repo", "owner/repo", "123", true, true, now))

	list, err := repo.ListTrackedRepos(ctx)
	if err != nil || len(list) != 1 {
		t.Errorf("ListTrackedRepos failed: %v, len=%d", err, len(list))
	}
}

func TestRepository_UserVCSToken(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	mock.ExpectExec("INSERT INTO user_vcs_tokens").
		WithArgs("gitlab", "user1", "access1", "refresh1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("UPDATE tracked_meta_repos SET vcs_token = \\$1").
		WithArgs("access1", "user1", "user1/%").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.SaveUserVCSToken(ctx, "gitlab", "user1", "access1", "refresh1"); err != nil {
		t.Errorf("SaveUserVCSToken failed: %v", err)
	}

	mock.ExpectQuery("SELECT access_token FROM user_vcs_tokens").
		WithArgs("gitlab", "user1").
		WillReturnRows(sqlmock.NewRows([]string{"access_token"}).AddRow("access1"))

	token, err := repo.GetUserVCSToken(ctx, "gitlab", "user1")
	if err != nil || token != "access1" {
		t.Errorf("GetUserVCSToken failed: %v, token=%s", err, token)
	}
}

func TestRepository_MetaPR_CRUD(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	now := time.Now()

	pr := &MetaPR{
		ID:          metaPRID,
		MetaRepoID:  metaRepoID,
		PRNumber:    42,
		BranchName:  "feature-1",
		BaseBranch:  "main",
		MergeMethod: "merge",
		HeadSHA:     "abc1234",
		Status:      "OPEN",
		LockVersion: 1,
	}

	// 1. CreateMetaPR
	mock.ExpectQuery("INSERT INTO meta_prs").
		WithArgs(pr.ID, pr.MetaRepoID, pr.PRNumber, pr.BranchName, pr.BaseBranch, pr.MergeMethod, pr.HeadSHA, pr.Status, pr.LockVersion, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "head_sha", "status", "lock_version", "created_at", "updated_at"}).
			AddRow(metaPRID, "abc1234", "OPEN", 1, now, now))

	err := repo.CreateMetaPR(ctx, pr)
	if err != nil {
		t.Fatalf("CreateMetaPR failed: %v", err)
	}

	// 2. GetMetaPRByID
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 42, "feature-1", "main", "merge", "abc1234", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	gotPR, err := repo.GetMetaPRByID(ctx, metaPRID)
	if err != nil || gotPR == nil {
		t.Fatalf("GetMetaPRByID failed: %v", err)
	}

	// 3. UpdateMetaPRStatusWithLock (Success)
	mock.ExpectExec("UPDATE meta_prs SET status = \\$1, lock_version = lock_version \\+ 1").
		WithArgs("MERGING", metaPRID, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.UpdateMetaPRStatusWithLock(ctx, metaPRID, "MERGING", 1); err != nil {
		t.Errorf("UpdateMetaPRStatusWithLock failed: %v", err)
	}

	// 4. UpdateMetaPRStatusWithLock (Optimistic Lock Conflict)
	mock.ExpectExec("UPDATE meta_prs SET status = \\$1, lock_version = lock_version \\+ 1").
		WithArgs("MERGING", metaPRID, 1).
		WillReturnResult(sqlmock.NewResult(1, 0))

	err = repo.UpdateMetaPRStatusWithLock(ctx, metaPRID, "MERGING", 1)
	if !errors.Is(err, ErrOptimisticLockConflict) {
		t.Errorf("Expected ErrOptimisticLockConflict, got %v", err)
	}

	// 5. UpdateMetaPRHeadSHA
	mock.ExpectExec("UPDATE meta_prs SET head_sha = \\$1").
		WithArgs("def5678", metaPRID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.UpdateMetaPRHeadSHA(ctx, metaPRID, "def5678"); err != nil {
		t.Errorf("UpdateMetaPRHeadSHA failed: %v", err)
	}
}

func TestRepository_ChildPR_And_Dependencies(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	childID := uuid.New()
	metaPRID := uuid.New()
	parentChildID := uuid.New()
	depChildID := uuid.New()
	now := time.Now()

	child := &ChildPR{
		ID:            childID,
		MetaPRID:      metaPRID,
		SubmodulePath: "sub1",
		RepoFullName:  "owner/sub1",
		PRNumber:      10,
		HeadSHA:       "sha10",
		Status:        "OPEN",
		DepthLevel:    0,
	}

	// 1. UpsertChildPR
	mock.ExpectQuery("INSERT INTO child_prs").
		WithArgs(child.ID, child.MetaPRID, child.SubmodulePath, child.RepoFullName, child.PRNumber, child.HeadSHA, child.Status, child.DepthLevel, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(childID, now))

	if err := repo.UpsertChildPR(ctx, child); err != nil {
		t.Fatalf("UpsertChildPR failed: %v", err)
	}

	// 2. UpdateChildPRStatus
	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2 WHERE id = \\$3").
		WithArgs("MERGED", "sha10_new", childID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.UpdateChildPRStatus(ctx, childID, "MERGED", "sha10_new"); err != nil {
		t.Errorf("UpdateChildPRStatus failed: %v", err)
	}

	// 3. AddChildPRDependency
	mock.ExpectExec("INSERT INTO child_pr_dependencies").
		WithArgs(parentChildID, depChildID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.AddChildPRDependency(ctx, parentChildID, depChildID); err != nil {
		t.Errorf("AddChildPRDependency failed: %v", err)
	}

	// 4. GetChildPRDependenciesForChild
	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(parentChildID).
		WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}).AddRow(depChildID))

	childDeps, err := repo.GetChildPRDependenciesForChild(ctx, parentChildID)
	if err != nil || len(childDeps) != 1 {
		t.Errorf("GetChildPRDependenciesForChild failed: %v", err)
	}

	// 5. GetChildPRDependencies
	mock.ExpectQuery("SELECT (.+) FROM child_pr_dependencies d JOIN child_prs c").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{"parent_child_pr_id", "dependent_child_pr_id"}).
			AddRow(parentChildID, depChildID))

	deps, err := repo.GetChildPRDependencies(ctx, metaPRID)
	if err != nil || len(deps) != 1 {
		t.Errorf("GetChildPRDependencies failed: %v, len=%d", err, len(deps))
	}
}

func TestRepository_MetaPR_Queries(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	now := time.Now()

	// 1. GetMetaPRByRepoAndNumber
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(metaRepoID, 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-x", "main", "merge", "sha123", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	pr, err := repo.GetMetaPRByRepoAndNumber(ctx, "owner/repo", 10)
	if err != nil || pr == nil || pr.PRNumber != 10 {
		t.Errorf("GetMetaPRByRepoAndNumber failed: %v", err)
	}

	// 2. GetMetaPRByRepoAndBranch
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WithArgs(metaRepoID, "feat-x").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-x", "main", "merge", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	prBranch, err := repo.GetMetaPRByRepoAndBranch(ctx, "owner/repo", "feat-x")
	if err != nil || prBranch == nil {
		t.Errorf("GetMetaPRByRepoAndBranch failed: %v", err)
	}

	// 3. GetMetaPRByAnyBranch
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE branch_name = \\$1").
		WithArgs("feat-x").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-x", "main", "merge", "sha123", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	prAnyBranch, err := repo.GetMetaPRByAnyBranch(ctx, "feat-x")
	if err != nil || prAnyBranch == nil {
		t.Errorf("GetMetaPRByAnyBranch failed: %v", err)
	}

	// 4. GetMetaPRByHeadSHA
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE head_sha = \\$1").
		WithArgs("sha123").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-x", "main", "merge", "sha123", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	prSHA, err := repo.GetMetaPRByHeadSHA(ctx, "sha123")
	if err != nil || prSHA == nil {
		t.Errorf("GetMetaPRByHeadSHA failed: %v", err)
	}

	// 5. GetOpenMetaPRsByRepoID
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND status = 'OPEN'").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-x", "main", "merge", "sha123", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	openPRs, err := repo.GetOpenMetaPRsByRepoID(ctx, metaRepoID)
	if err != nil || len(openPRs) != 1 {
		t.Errorf("GetOpenMetaPRsByRepoID failed: %v", err)
	}

	// 6. GetPendingReconcileMetaPRs
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE status IN \\('SYNCING', 'MERGING'\\)").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-x", "main", "merge", "sha123", "MERGING", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	pendingPRs, err := repo.GetPendingReconcileMetaPRs(ctx)
	if err != nil || len(pendingPRs) != 1 {
		t.Errorf("GetPendingReconcileMetaPRs failed: %v", err)
	}

	// 7. GetChildPRByRepoAndNumber
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE \\(repo_full_name = \\$1 OR submodule_path = \\$1\\) AND pr_number = \\$2").
		WithArgs("sub1", 5).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).AddRow(uuid.New(), metaPRID, "sub1", "owner/sub1", 5, "sha5", "OPEN", 0, now))

	childPR, err := repo.GetChildPRByRepoAndNumber(ctx, "sub1", 5)
	if err != nil || childPR == nil {
		t.Errorf("GetChildPRByRepoAndNumber failed: %v", err)
	}
}

func TestRepository_AuditLog_InstallationToken_Reconcile(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	metaPRID := uuid.New()

	// 1. CreateMergeAuditLog
	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WithArgs(metaPRID, "TEST_EVENT", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.CreateMergeAuditLog(ctx, metaPRID, "TEST_EVENT", map[string]string{"foo": "bar"}); err != nil {
		t.Errorf("CreateMergeAuditLog failed: %v", err)
	}

	// 2. Installation Token Cache
	mock.ExpectQuery("SELECT token FROM app_installation_tokens").
		WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"token"}).AddRow("secret-tok"))

	tok, err := repo.GetCachedInstallationToken(ctx, 99)
	if err != nil || tok != "secret-tok" {
		t.Errorf("GetCachedInstallationToken failed: %v, tok=%s", err, tok)
	}

	mock.ExpectExec("INSERT INTO app_installation_tokens").
		WithArgs(int64(99), "new-tok", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.SaveInstallationToken(ctx, 99, "new-tok", time.Now().Add(time.Hour)); err != nil {
		t.Errorf("SaveInstallationToken failed: %v", err)
	}

	// 3. parseJSONBStringArray helper
	res := parseJSONBStringArray([]byte(`["a","b"]`))
	if len(res) != 2 || res[0] != "a" {
		t.Errorf("parseJSONBStringArray failed: %v", res)
	}

	emptyRes := parseJSONBStringArray(nil)
	if len(emptyRes) != 0 {
		t.Errorf("Expected empty slice for nil input")
	}
}

func TestRepository_Error_Branches(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	metaRepoID := uuid.New()

	// GetMetaPRByHeadSHA with empty string
	_, err := repo.GetMetaPRByHeadSHA(ctx, "")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Expected ErrNotFound for empty headSHA, got %v", err)
	}

	// GetCachedInstallationToken NotFound
	mock.ExpectQuery("SELECT token FROM app_installation_tokens").
		WithArgs(int64(999)).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetCachedInstallationToken(ctx, 999)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}

	// GetTrackedRepoByID NotFound
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetTrackedRepoByID(ctx, metaRepoID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}

	// GetChildPRByRepoAndNumber NotFound
	mock.ExpectQuery("SELECT (.+) FROM child_prs").
		WithArgs("nonexistent", 99).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetChildPRByRepoAndNumber(ctx, "nonexistent", 99)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}
}

func TestRepository_UserTokens_And_Dependencies(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	repoID := uuid.New()
	pChildID := uuid.New()
	dChildID := uuid.New()

	// UpdateTrackedRepoInstallationID
	mock.ExpectExec("UPDATE tracked_meta_repos SET installation_id = \\$1 WHERE id = \\$2").
		WithArgs("12345", repoID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.UpdateTrackedRepoInstallationID(ctx, repoID, "12345")
	if err != nil {
		t.Errorf("UpdateTrackedRepoInstallationID failed: %v", err)
	}

	// UpdateTrackedRepoVCSToken
	mock.ExpectExec("UPDATE tracked_meta_repos SET vcs_token = \\$1 WHERE repo_full_name = \\$2").
		WithArgs("tok-abc", "owner/repo").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.UpdateTrackedRepoVCSToken(ctx, "owner/repo", "tok-abc")
	if err != nil {
		t.Errorf("UpdateTrackedRepoVCSToken failed: %v", err)
	}

	// SaveUserVCSToken & GetUserVCSToken
	mock.ExpectExec("INSERT INTO user_vcs_tokens").
		WithArgs("gitlab", "user1", "access_tok", "refresh_tok").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("UPDATE tracked_meta_repos SET vcs_token = \\$1 WHERE").
		WithArgs("access_tok", "user1", "user1/%").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.SaveUserVCSToken(ctx, "gitlab", "user1", "access_tok", "refresh_tok")
	if err != nil {
		t.Errorf("SaveUserVCSToken failed: %v", err)
	}

	mock.ExpectQuery("SELECT access_token FROM user_vcs_tokens").
		WithArgs("gitlab", "user1").
		WillReturnRows(sqlmock.NewRows([]string{"access_token"}).AddRow("access_tok"))

	uTok, err := repo.GetUserVCSToken(ctx, "gitlab", "user1")
	if err != nil || uTok != "access_tok" {
		t.Errorf("GetUserVCSToken failed: %v, tok=%s", err, uTok)
	}

	// UpdateMetaPRHeadSHA
	mock.ExpectExec("UPDATE meta_prs SET head_sha = \\$1, updated_at = NOW\\(\\) WHERE id = \\$2").
		WithArgs("new-sha", repoID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.UpdateMetaPRHeadSHA(ctx, repoID, "new-sha")
	if err != nil {
		t.Errorf("UpdateMetaPRHeadSHA failed: %v", err)
	}

	// AddChildPRDependency
	mock.ExpectExec("INSERT INTO child_pr_dependencies").
		WithArgs(pChildID, dChildID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.AddChildPRDependency(ctx, pChildID, dChildID)
	if err != nil {
		t.Errorf("AddChildPRDependency failed: %v", err)
	}
}

func TestRepository_BranchAndSettingsQueries(t *testing.T) {
	repo, mock, cleanup := newTestRepo(t)
	defer cleanup()

	ctx := context.Background()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()
	now := time.Now()

	// GetMetaPRByRepoAndBranch
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND branch_name = \\$2").
		WithArgs(metaRepoID, "feature-z").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 99, "feature-z", "main", "merge", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	prByBranch, err := repo.GetMetaPRByRepoAndBranch(ctx, "owner/repo", "feature-z")
	if err != nil || prByBranch == nil {
		t.Errorf("GetMetaPRByRepoAndBranch failed: %v", err)
	}

	// GetMetaPRByHeadSHA
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE head_sha = \\$1").
		WithArgs("sha-xyz").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 99, "feature-z", "main", "merge", "sha-xyz", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	prBySHA, err := repo.GetMetaPRByHeadSHA(ctx, "sha-xyz")
	if err != nil || prBySHA == nil {
		t.Errorf("GetMetaPRByHeadSHA failed: %v", err)
	}

	// UpdateTrackedRepoSettings
	mock.ExpectExec("UPDATE tracked_meta_repos SET require_root_approval").
		WithArgs(true, true, `["ci/test"]`, "squash", true, "tok-new", "github", "owner/repo").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.UpdateTrackedRepoSettings(ctx, "owner/repo", true, true, []string{"ci/test"}, "squash", true, "tok-new", "github")
	if err != nil {
		t.Errorf("UpdateTrackedRepoSettings failed: %v", err)
	}
}


