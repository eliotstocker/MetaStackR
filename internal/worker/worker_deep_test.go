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

type mockFailingVCS struct{}

func (m *mockFailingVCS) GetPRHeadSHA(ctx context.Context, repo string, prNumber int, inst int64) (string, error) {
	return "", nil
}
func (m *mockFailingVCS) GetBranchHeadSHA(ctx context.Context, repo string, branch string, inst int64) (string, error) {
	return "", nil
}
func (m *mockFailingVCS) GetOpenPRForBranch(ctx context.Context, repo string, branch string, inst int64) (int, string, bool, error) {
	return 0, "", false, nil
}
func (m *mockFailingVCS) UpdateMetaCheckRun(ctx context.Context, repo string, sha string, metaPR *db.MetaPR, inst int64) error {
	return nil
}
func (m *mockFailingVCS) EnsureRootPRComment(ctx context.Context, repo string, prNum int, metaPR *db.MetaPR, inst int64) error {
	return nil
}
func (m *mockFailingVCS) EnsureChildPRComment(ctx context.Context, childRepo string, prNum int, pRepo string, pPRNum int, branch string, inst int64) error {
	return nil
}
func (m *mockFailingVCS) UpdateSubmodulePointersOnBranch(ctx context.Context, repo string, branch string, updates []vcs.SubmodulePointerUpdate, inst int64) error {
	return errors.New("pointer alignment failed error")
}
func (m *mockFailingVCS) MergePullRequest(ctx context.Context, repo string, prNumber int, method string, inst int64) (string, error) {
	return "", errors.New("root merge failed error")
}
func (m *mockFailingVCS) HasApprovedReview(ctx context.Context, repo string, prNumber int, inst int64) (bool, error) {
	return true, nil
}
func (m *mockFailingVCS) AreRequiredChecksPassing(ctx context.Context, repo string, sha string, req []string, inst int64) (bool, []string, error) {
	return true, nil, nil
}
func (m *mockFailingVCS) HasNonSubmoduleFilesChanged(ctx context.Context, repo string, prNumber int, inst int64) (bool, error) {
	return false, nil
}

func TestEngine_ExecuteCascadeMerge_PointerAlignmentFailure(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	mockMerger := &MockMerger{}
	engine := NewEngine(repo, nil, mockMerger)
	engine.SetVCSResolver(func(ctx context.Context, repoFullName string) vcs.VCSProvider {
		return &mockFailingVCS{}
	})

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()

	// GetMetaPRByID query
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 100, "feat-1", "main", "merge", "meta_sha", "MERGING", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number",
			"head_sha", "status", "depth_level", "created_at",
		}).AddRow(uuid.New(), metaPRID, "sub1", "owner/sub1", 1, "sub1_sha", "OPEN", 0, now))

	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectQuery("SELECT default_merge_method FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{"default_merge_method"}).AddRow("merge"))

	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("UPDATE child_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectQuery("SELECT repo_full_name, allow_code_pull FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{"repo_full_name", "allow_code_pull"}).AddRow("owner/meta", true))

	mock.ExpectQuery("SELECT installation_id FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{"installation_id"}).AddRow("123"))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("INSERT INTO merge_audit_logs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = engine.ExecuteCascadeMerge(context.Background(), metaPRID)
	if err == nil {
		t.Errorf("Expected pointer alignment failure error")
	}
}
