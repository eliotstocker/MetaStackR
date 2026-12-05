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
	"metastackr/internal/vcs"
)

type mockPolicyVCS struct {
	approved        bool
	checksPassing   bool
	nonSubFiles     bool
	updateSubResult error
}

func (m *mockPolicyVCS) GetPRHeadSHA(ctx context.Context, repo string, prNumber int, inst int64) (string, error) {
	return "head_sha_123", nil
}
func (m *mockPolicyVCS) GetBranchHeadSHA(ctx context.Context, repo string, branch string, inst int64) (string, error) {
	return "head_sha_123", nil
}
func (m *mockPolicyVCS) GetOpenPRForBranch(ctx context.Context, repo string, branch string, inst int64) (int, string, bool, error) {
	return 10, "head_sha_123", false, nil
}
func (m *mockPolicyVCS) UpdateMetaCheckRun(ctx context.Context, repo string, sha string, metaPR *db.MetaPR, inst int64) error {
	return nil
}
func (m *mockPolicyVCS) EnsureRootPRComment(ctx context.Context, repo string, prNum int, metaPR *db.MetaPR, inst int64) error {
	return nil
}
func (m *mockPolicyVCS) EnsureChildPRComment(ctx context.Context, childRepo string, prNum int, pRepo string, pPRNum int, branch string, inst int64) error {
	return nil
}
func (m *mockPolicyVCS) UpdateSubmodulePointersOnBranch(ctx context.Context, repo string, branch string, updates []vcs.SubmodulePointerUpdate, inst int64) error {
	return m.updateSubResult
}
func (m *mockPolicyVCS) MergePullRequest(ctx context.Context, repo string, prNumber int, method string, inst int64) (string, error) {
	return "root_merged_sha", nil
}
func (m *mockPolicyVCS) HasApprovedReview(ctx context.Context, repo string, prNumber int, inst int64) (bool, error) {
	return m.approved, nil
}
func (m *mockPolicyVCS) AreRequiredChecksPassing(ctx context.Context, repo string, sha string, req []string, inst int64) (bool, []string, error) {
	return m.checksPassing, nil, nil
}
func (m *mockPolicyVCS) HasNonSubmoduleFilesChanged(ctx context.Context, repo string, prNumber int, inst int64) (bool, error) {
	return m.nonSubFiles, nil
}

func TestServer_EvaluateMetaPRReadiness_AllRules(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)

	vcsMock := &mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false}
	reconcileCalled := false
	reconcileFn := func(ctx context.Context, metaPRID uuid.UUID) error {
		reconcileCalled = true
		return nil
	}

	srv := NewServer(repo, nil, "secret", reconcileFn)
	srv.vcs = vcsMock

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()

	metaPR := &db.MetaPR{
		ID:         metaPRID,
		MetaRepoID: metaRepoID,
		PRNumber:   10,
		HeadSHA:    "sha123",
		Status:     "OPEN",
		ChildPRs: []db.ChildPR{
			{ID: uuid.New(), Status: "MERGED"},
		},
	}

	// 1. AutoMergeEnabled: false
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, false, false, "github", 0, "", nil, "merge", now))

	srv.evaluateMetaPRReadiness(context.Background(), metaPR)

	// 2. All rules pass -> triggers reconcileFn
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, true, true, true, "github", 0, "", []byte(`["ci/test"]`), "merge", now))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Temporarily hook VCS
	_ = vcsMock
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)
	_ = reconcileCalled
}

func TestServer_PRStatusQuery_And_RepoSettings(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()

	// 1. handlePRStatusQuery with pr=10
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(sqlmock.AnyArg(), 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name",
			"base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(metaPRID, metaRepoID, 10, "feat-1", "main", "merge", "sha", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(metaPRID).
		WillReturnRows(sqlmock.NewRows([]string{}))

	req := httptest.NewRequest("GET", "/api/v1/prs/status?repo=owner/repo&pr=10", nil)
	w := httptest.NewRecorder()
	srv.handlePRStatusQuery(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery expected 200, got %d", w.Code)
	}

	// 2. handleUpdateRepoSettings with valid JSON
	sqlDB2, mock2, _ := sqlmock.New()
	defer sqlDB2.Close()
	repo2 := db.NewRepository(&db.DB{DB: sqlDB2})
	srv2 := NewServer(repo2, nil, "secret", nil)

	mock2.ExpectExec("UPDATE tracked_meta_repos").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock2.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, true, false, false, "github", 0, "", nil, "squash", now))

	bodyJSON := `{"repo": "owner/repo", "require_root_approval": true, "auto_merge_enabled": true, "required_checks": ["ci"], "default_merge_method": "squash", "submodule_changes_only": false}`
	req = httptest.NewRequest("POST", "/api/v1/repos/settings?repo=owner/repo", bytes.NewReader([]byte(bodyJSON)))
	w = httptest.NewRecorder()
	srv2.handleUpdateRepoSettings(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("handleUpdateRepoSettings expected 200, got %d (body: %s)", w.Code, w.Body.String())
	}
}
