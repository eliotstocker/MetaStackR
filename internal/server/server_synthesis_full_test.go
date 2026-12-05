package server

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

type mockOpenPRVCS struct {
	mockPolicyVCS
	prNum    int
	headSHA  string
	isMerged bool
}

func (m *mockOpenPRVCS) GetOpenPRForBranch(ctx context.Context, repoFullName, branchName string, installationID int64) (int, string, bool, error) {
	return m.prNum, m.headSHA, m.isMerged, nil
}

func TestServer_AutoSynthesizeChildPRs_FullDiscovery(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)

	srv := NewServer(repo, nil, "secret", nil)
	srv.vcs = &mockOpenPRVCS{
		mockPolicyVCS: mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false},
		prNum:         42,
		headSHA:       "sha_sub_42",
		isMerged:      false,
	}

	now := time.Now()
	metaPRID := uuid.New()
	metaRepoID := uuid.New()

	metaPR := &db.MetaPR{
		ID:         metaPRID,
		MetaRepoID: metaRepoID,
		PRNumber:   10,
		BranchName: "feat-branch",
		HeadSHA:    "sha123",
		Status:     "OPEN",
	}

	evt := &NormalizedEvent{
		EventType:      EventTypePROpened,
		Repo:           "owner/meta",
		PRNumber:       10,
		BranchName:     "feat-branch",
		InstallationID: 123,
	}

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(metaRepoID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).
			AddRow(metaRepoID, "owner", "meta", "owner/meta", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now).
			AddRow(uuid.New(), "owner", "sub1", "owner/sub1", "123", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectExec("INSERT INTO child_prs").
		WillReturnResult(sqlmock.NewResult(1, 1))

	srv.autoSynthesizeChildPRs(context.Background(), metaPR, evt)
}
