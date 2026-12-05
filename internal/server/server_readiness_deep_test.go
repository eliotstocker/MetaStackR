package server

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

type mockErrVCS struct {
	mockPolicyVCS
	approvedErr  error
	checksErr    error
	nonSubErr    error
	approvedVal  bool
	checksVal    bool
	nonSubFiles  bool
}

func (m *mockErrVCS) HasApprovedReview(ctx context.Context, repoFullName string, prNumber int, installationID int64) (bool, error) {
	if m.approvedErr != nil {
		return false, m.approvedErr
	}
	return m.approvedVal, nil
}

func (m *mockErrVCS) AreRequiredChecksPassing(ctx context.Context, repoFullName, headSHA string, requiredChecks []string, installationID int64) (bool, []string, error) {
	if m.checksErr != nil {
		return false, []string{"ci"}, m.checksErr
	}
	if !m.checksVal {
		return false, []string{"ci"}, nil
	}
	return true, nil, nil
}

func (m *mockErrVCS) HasNonSubmoduleFilesChanged(ctx context.Context, repoFullName string, prNumber int, installationID int64) (bool, error) {
	if m.nonSubErr != nil {
		return false, m.nonSubErr
	}
	return m.nonSubFiles, nil
}

func TestServer_EvaluateMetaPRReadiness_AllBranchPaths(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)

	now := time.Now()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()

	metaPR := &db.MetaPR{
		ID:         metaPRID,
		MetaRepoID: metaRepoID,
		PRNumber:   10,
		BranchName: "feat-a",
		HeadSHA:    "sha123",
		Status:     "OPEN",
		ChildPRs: []db.ChildPR{
			{Status: "MERGED"},
		},
	}

	setupTracked := func(reqApp, reqChecks, subOnly bool) {
		mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
			WithArgs(metaRepoID).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
				"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
				"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
				"required_checks", "default_merge_method", "created_at",
			}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, reqApp, true, subOnly, "github", 0, "", nil, "merge", now))
	}

	// 1. Root approval required & unapproved
	srv.vcs = &mockErrVCS{approvedVal: false}
	setupTracked(true, false, false)
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)

	// 2. Root approval required & error
	srv.vcs = &mockErrVCS{approvedErr: fmt.Errorf("api error")}
	setupTracked(true, false, false)
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)

	// 3. Required checks missing/failing
	srv.vcs = &mockErrVCS{checksVal: false}
	setupTracked(false, true, false)
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)

	// 4. Required checks error
	srv.vcs = &mockErrVCS{checksErr: fmt.Errorf("checks error")}
	setupTracked(false, true, false)
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)

	// 5. Non-submodule files changed
	srv.vcs = &mockErrVCS{nonSubFiles: true}
	setupTracked(false, false, true)
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)

	// 6. Non-submodule files error
	srv.vcs = &mockErrVCS{nonSubErr: fmt.Errorf("files error")}
	setupTracked(false, false, true)
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)
}
