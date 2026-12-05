package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
	"metastackr/internal/vcs"
)

type mockVCS struct {
	vcs.VCSProvider
	mergedPRs     map[int]string
	failMerge     bool
	updatePointer bool
}

func (m *mockVCS) MergePullRequest(ctx context.Context, repo string, prNumber int, mergeMethod string, installationID int64) (string, error) {
	if m.failMerge {
		return "", errors.New("merge error from VCS")
	}
	return "merged-sha-123", nil
}

func (m *mockVCS) UpdateSubmodulePointersOnBranch(ctx context.Context, repo string, branch string, updates []vcs.SubmodulePointerUpdate, installationID int64) error {
	m.updatePointer = true
	return nil
}

func TestMockMerger(t *testing.T) {
	ctx := context.Background()
	merger := &MockMerger{
		FailOnPRs: map[int]string{
			10: "merge conflict",
		},
	}

	sha, err := merger.MergePR(ctx, "owner/repo", 1, "merge")
	if err != nil || sha != "sha-owner/repo-1" {
		t.Errorf("Expected sha-owner/repo-1, got %s, err: %v", sha, err)
	}

	_, err = merger.MergePR(ctx, "owner/repo", 10, "merge")
	if err == nil {
		t.Errorf("Expected error for PR 10")
	}
}

func TestRealVCSMerger(t *testing.T) {
	ctx := context.Background()
	mvcs := &mockVCS{}
	rmerger := NewRealVCSMerger(mvcs)

	sha, err := rmerger.MergePR(ctx, "owner/repo", 1, "merge")
	if err != nil || sha != "merged-sha-123" {
		t.Errorf("Expected merged-sha-123, got %s, err: %v", sha, err)
	}

	nilMerger := NewRealVCSMerger(nil)
	_, err = nilMerger.MergePR(ctx, "owner/repo", 1, "merge")
	if err == nil {
		t.Errorf("Expected error when VCS is nil")
	}
}

func TestEngine_VCSResolver(t *testing.T) {
	ctx := context.Background()
	mockDB, _, _ := sqlmock.New()
	defer mockDB.Close()

	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	defaultVCS := &mockVCS{}

	engine := NewEngine(repo, defaultVCS, nil)

	if engine.VCSForRepo(ctx, "owner/repo") != defaultVCS {
		t.Errorf("Expected default VCS")
	}

	customVCS := &mockVCS{}
	engine.SetVCSResolver(func(ctx context.Context, repoFullName string) vcs.VCSProvider {
		if repoFullName == "custom/repo" {
			return customVCS
		}
		return nil
	})

	if engine.VCSForRepo(ctx, "custom/repo") != customVCS {
		t.Errorf("Expected custom VCS for custom/repo")
	}
	if engine.VCSForRepo(ctx, "other/repo") != defaultVCS {
		t.Errorf("Expected default VCS for other/repo")
	}
}

func TestEngine_ExecuteCascadeMerge_Success(t *testing.T) {
	ctx := context.Background()
	mockDB, mock, _ := sqlmock.New()
	defer mockDB.Close()

	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	mvcs := &mockVCS{}
	engine := NewEngine(repo, mvcs, nil)

	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	child1ID := uuid.New()
	child2ID := uuid.New()

	// 1. GetMetaPRByID
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 100, "feat-1", "main", "merge", "sha-root", "OPEN", 1, time.Now(), time.Now()))

	// Child PRs
	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).
			AddRow(child1ID, metaPRID, "sub1", "owner/sub1", 10, "sha-sub1", "OPEN", 0, time.Now()).
			AddRow(child2ID, metaPRID, "sub2", "owner/sub2", 20, "sha-sub2", "OPEN", 1, time.Now()))

	// Dependencies for child1 and child2 during GetChildPRsByMetaPRID
	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(child1ID).
		WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}))
	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(child2ID).
		WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}))

	// 2. Update status to MERGING
	mock.ExpectExec("UPDATE meta_prs SET status = \\$1, lock_version = lock_version \\+ 1").
		WithArgs("MERGING", metaPRID, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Audit Log
	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Child PR dependencies
	mock.ExpectQuery("SELECT (.+) FROM child_pr_dependencies d JOIN child_prs c").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{"parent_child_pr_id", "dependent_child_pr_id"}))

	// Default merge method query
	mock.ExpectQuery("SELECT default_merge_method FROM tracked_meta_repos").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{"default_merge_method"}).AddRow("merge"))

	// Child PR status updates to MERGING & MERGED
	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2").WillReturnResult(sqlmock.NewResult(1, 1))

	// Audit Log pointers bumped
	mock.ExpectExec("INSERT INTO merge_audit_logs").WillReturnResult(sqlmock.NewResult(1, 1))

	// Tracked repo lookup
	mock.ExpectQuery("SELECT repo_full_name, allow_code_pull FROM tracked_meta_repos").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{"repo_full_name", "allow_code_pull"}).AddRow("owner/meta", true))

	// Installation ID lookup
	mock.ExpectQuery("SELECT installation_id FROM tracked_meta_repos").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{"installation_id"}).AddRow(int64(123)))

	// Update status to MERGED
	mock.ExpectExec("UPDATE meta_prs SET status = \\$1, lock_version = lock_version \\+ 1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Audit Log completed
	mock.ExpectExec("INSERT INTO merge_audit_logs").WillReturnResult(sqlmock.NewResult(1, 1))

	err := engine.ExecuteCascadeMerge(ctx, metaPRID)
	if err != nil {
		t.Fatalf("ExecuteCascadeMerge failed: %v", err)
	}
}

func TestEngine_ExecuteCascadeMerge_ErrorBranches(t *testing.T) {
	ctx := context.Background()

	// 1. Nil repo error
	nilEngine := NewEngine(nil, nil, nil)
	if err := nilEngine.ExecuteCascadeMerge(ctx, uuid.New()); err == nil {
		t.Errorf("Expected error for nil repository")
	}

	// 2. Fetch MetaPR DB Error
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock failed: %v", err)
	}
	defer mockDB.Close()
	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	engine := NewEngine(repo, nil, nil)

	metaPRID := uuid.New()
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnError(errors.New("not found"))

	if err := engine.ExecuteCascadeMerge(ctx, metaPRID); err == nil {
		t.Errorf("Expected error when MetaPR not found")
	}
}

func TestEngine_ReconcileAllPending(t *testing.T) {
	ctx := context.Background()
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock failed: %v", err)
	}
	defer mockDB.Close()

	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	engine := NewEngine(repo, nil, nil)

	metaPRID := uuid.New()

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE status IN \\('SYNCING', 'MERGING'\\)").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, uuid.New(), 1, "branch", "main", "merge", "sha", "MERGING", 1, time.Now(), time.Now()))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnError(errors.New("db error"))

	err = engine.ReconcileAllPending(ctx)
	if err != nil {
		t.Errorf("ReconcileAllPending should complete even if individual merge fails: %v", err)
	}
}

func TestEngine_ExecuteCascadeMerge_CycleAndFailure(t *testing.T) {
	ctx := context.Background()
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock failed: %v", err)
	}
	defer mockDB.Close()

	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	engine := NewEngine(repo, nil, nil)

	metaPRID := uuid.New()
	metaRepoID := uuid.New()
	child1ID := uuid.New()
	child2ID := uuid.New()

	// 1. Cycle detection error
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 100, "feat-1", "main", "merge", "sha-root", "OPEN", 1, time.Now(), time.Now()))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).
			AddRow(child1ID, metaPRID, "sub1", "owner/sub1", 10, "sha-sub1", "OPEN", 0, time.Now()).
			AddRow(child2ID, metaPRID, "sub2", "owner/sub2", 20, "sha-sub2", "OPEN", 1, time.Now()))

	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(child1ID).WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}))
	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(child2ID).WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Circular dependency: child1 depends on child2 AND child2 depends on child1
	mock.ExpectQuery("SELECT (.+) FROM child_pr_dependencies d JOIN child_prs c").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{"parent_child_pr_id", "dependent_child_pr_id"}).
			AddRow(child1ID, child2ID).
			AddRow(child2ID, child1ID))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = engine.ExecuteCascadeMerge(ctx, metaPRID)
	if err == nil {
		t.Errorf("Expected cycle error for circular dependencies")
	}
}

func TestWorker_RealVCSMerger_And_ReconciliationLoop(t *testing.T) {
	merger := NewRealVCSMerger(nil)
	ctx := context.Background()

	_, err := merger.MergePR(ctx, "owner/repo", 1, "merge")
	if err == nil {
		t.Errorf("Expected error when VCS provider is nil")
	}

	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock failed: %v", err)
	}
	defer mockDB.Close()

	database := &db.DB{DB: mockDB}
	repo := db.NewRepository(database)
	engine := NewEngine(repo, nil, &MockMerger{})

	engine.SetVCSResolver(func(ctx context.Context, repoFullName string) vcs.VCSProvider {
		return nil
	})

	if vcsP := engine.VCSForRepo(ctx, "owner/repo"); vcsP != nil {
		t.Errorf("Expected nil VCS for repo")
	}

	// Test StartReconciliationLoop with immediately canceled context
	ctxCancel, cancel := context.WithCancel(context.Background())
	cancel()
	engine.StartReconciliationLoop(ctxCancel, 10*time.Millisecond)

	// ReconcileAllPending with empty list
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE status IN").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}))

	err = engine.ReconcileAllPending(ctx)
	if err != nil {
		t.Errorf("ReconcileAllPending failed: %v", err)
	}
}
