package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
	"metastackr/internal/vcs"
)

func TestParseGitmodulesEntries_DirectAndNested(t *testing.T) {
	content := `[submodule "packages/sub-a"]
	path = packages/sub-a
	url = https://github.com/org/ms-e2e-sub-a.git
[submodule "packages/sub-b"]
	url = git@github.com:org/ms-e2e-sub-b.git
	path = packages/sub-b
`
	entries := ParseGitmodulesEntries(content)
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Path != "packages/sub-a" || entries[0].Repo != "org/ms-e2e-sub-a" {
		t.Fatalf("unexpected first entry: %+v", entries[0])
	}
	if entries[1].Path != "packages/sub-b" || entries[1].Repo != "org/ms-e2e-sub-b" {
		t.Fatalf("unexpected second entry: %+v", entries[1])
	}
}

func TestGitHubClient_UpdateSubmodulePointersOnBranch_FiltersNonDirectSubmodules(t *testing.T) {
	var treePayloads []struct {
		Tree []struct {
			Path string `json:"path"`
			Mode string `json:"mode"`
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"tree"`
	}
	patchCount := 0

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case strings.Contains(p, "/contents/.gitmodules"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("[submodule \"packages/sub-a\"]\n\tpath = packages/sub-a\n\turl = https://github.com/org/sub-a.git\n"))
		case strings.Contains(p, "/git/ref/heads/"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"object":{"sha":"base_commit_sha"}}`))
		case strings.Contains(p, "/git/commits/") && r.Method == http.MethodGet:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"tree":{"sha":"base_tree_sha"}}`))
		case strings.Contains(p, "/git/trees") && r.Method == http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			var payload struct {
				Tree []struct {
					Path string `json:"path"`
					Mode string `json:"mode"`
					Type string `json:"type"`
					SHA  string `json:"sha"`
				} `json:"tree"`
			}
			_ = json.Unmarshal(body, &payload)
			treePayloads = append(treePayloads, payload)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"sha":"new_tree_sha"}`))
		case strings.Contains(p, "/git/commits") && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"sha":"new_commit_sha"}`))
		case strings.Contains(p, "/git/refs/heads/") && r.Method == http.MethodPatch:
			patchCount++
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"object":{"sha":"new_commit_sha"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	client := NewGitHubClient("test_token")
	client.baseURL = ts.URL
	ctx := context.Background()

	// Only non-direct nested submodule passed: should skip updating root completely
	err := client.UpdateSubmodulePointersOnBranch(ctx, "org/root", "feat-1", []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "packages/sub-a/libs/nested", SubmoduleRepo: "org/sub-a-nested", NewCommitSHA: "nested_sha"},
	}, 0)
	if err != nil {
		t.Fatalf("expected nil error for non-direct submodule update, got %v", err)
	}
	if len(treePayloads) != 0 || patchCount != 0 {
		t.Fatalf("expected 0 git tree/ref writes for non-direct submodule, got trees=%d patches=%d", len(treePayloads), patchCount)
	}

	// Mixed direct + non-direct updates: only packages/sub-a should be included in git tree
	err = client.UpdateSubmodulePointersOnBranch(ctx, "org/root", "feat-1", []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "org/sub-a-nested", SubmoduleRepo: "org/sub-a-nested", NewCommitSHA: "nested_sha"},
		{SubmodulePath: "ms-e2e-sub-a", SubmoduleRepo: "org/sub-a", NewCommitSHA: "sub_a_sha"},
	}, 0)
	if err != nil {
		t.Fatalf("expected nil error on mixed updates, got %v", err)
	}
	if len(treePayloads) != 1 || len(treePayloads[0].Tree) != 1 {
		t.Fatalf("expected 1 tree item for direct submodule, got %+v", treePayloads)
	}
	if treePayloads[0].Tree[0].Path != "packages/sub-a" {
		t.Fatalf("expected resolved path packages/sub-a, got %s", treePayloads[0].Tree[0].Path)
	}
}

func TestGitLabClient_UpdateSubmodulePointersOnBranch_FiltersNonDirectSubmodules(t *testing.T) {
	var updatedPaths []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.Contains(p, "/repository/files/.gitmodules/raw") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("[submodule \"packages/sub-a\"]\n\tpath = packages/sub-a\n\turl = https://gitlab.com/org/sub-a.git\n"))
			return
		}
		if strings.Contains(p, "/repository/submodules/") && r.Method == http.MethodPut {
			updatedPaths = append(updatedPaths, p)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"ok"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewGitLabClient("test_token", "webhook_secret")
	client.baseURL = ts.URL

	err := client.UpdateSubmodulePointersOnBranch(context.Background(), "org/root", "feat-1", []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "packages/sub-a/libs/nested", SubmoduleRepo: "org/sub-a-nested", NewCommitSHA: "nested_sha"},
		{SubmodulePath: "sub-a", SubmoduleRepo: "org/sub-a", NewCommitSHA: "sub_a_sha"},
	}, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(updatedPaths) != 1 || !strings.HasSuffix(updatedPaths[0], "/submodules/packages/sub-a") {
		t.Fatalf("expected only packages/sub-a submodule update, got %v", updatedPaths)
	}

	// Verify idempotent HTTP 400 "is already at" does not fail UpdateSubmodulePointersOnBranch
	alreadyAtServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/repository/files/.gitmodules/raw") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("[submodule \"packages/sub-b\"]\n\tpath = packages/sub-b\n\turl = https://gitlab.com/org/sub-b.git\n"))
			return
		}
		if strings.Contains(r.URL.Path, "/repository/submodules/") && r.Method == http.MethodPut {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"The submodule packages/sub-b is already at sub_b_sha"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer alreadyAtServer.Close()

	clientAlreadyAt := NewGitLabClient("test_token", "webhook_secret")
	clientAlreadyAt.baseURL = alreadyAtServer.URL
	if err := clientAlreadyAt.UpdateSubmodulePointersOnBranch(context.Background(), "org/root", "feat-1", []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "packages/sub-b", SubmoduleRepo: "org/sub-b", NewCommitSHA: "sub_b_sha"},
	}, 0); err != nil {
		t.Fatalf("expected nil on already-aligned GitLab 400 response, got %v", err)
	}

	// Verify non-404 error fetching .gitmodules/raw returns an error and does not fall back to PUT
	putCalls := 0
	gmErrServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/repository/files/.gitmodules/raw") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"upstream failure"}`))
			return
		}
		if strings.Contains(r.URL.Path, "/repository/submodules/") && r.Method == http.MethodPut {
			putCalls++
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer gmErrServer.Close()

	clientGmErr := NewGitLabClient("test_token", "webhook_secret")
	clientGmErr.baseURL = gmErrServer.URL
	if err := clientGmErr.UpdateSubmodulePointersOnBranch(context.Background(), "org/root", "feat-1", []vcs.SubmodulePointerUpdate{
		{SubmodulePath: "packages/sub-a/libs/nested", SubmoduleRepo: "org/sub-a-nested", NewCommitSHA: "nested_sha"},
	}, 0); err == nil {
		t.Fatalf("expected error when .gitmodules/raw returns HTTP 500, got nil")
	}
	if putCalls != 0 {
		t.Fatalf("expected 0 PUT submodule calls when .gitmodules/raw fails, got %d", putCalls)
	}
}

type nestedTreeMockVCS struct {
	mockPolicyVCS
	gitmodulesByRepo map[string][]GitmoduleEntry
	openPRsByRepo    map[string]int
	pointerUpdates   map[string][]vcs.SubmodulePointerUpdate
}

func (m *nestedTreeMockVCS) GetGitmodulesEntries(ctx context.Context, repoFullName string, branchName string, instID int64) ([]GitmoduleEntry, error) {
	return m.gitmodulesByRepo[repoFullName], nil
}

func (m *nestedTreeMockVCS) GetOpenPRForBranch(ctx context.Context, repoFullName string, branchName string, instID int64) (int, string, bool, error) {
	prNum := m.openPRsByRepo[repoFullName]
	if prNum == 0 {
		return 0, "", false, nil
	}
	return prNum, "sha_open", false, nil
}

func (m *nestedTreeMockVCS) UpdateSubmodulePointersOnBranch(ctx context.Context, repoFullName string, branchName string, updates []vcs.SubmodulePointerUpdate, instID int64) error {
	if m.pointerUpdates == nil {
		m.pointerUpdates = make(map[string][]vcs.SubmodulePointerUpdate)
	}
	m.pointerUpdates[repoFullName] = append(m.pointerUpdates[repoFullName], updates...)
	return nil
}

func TestServer_IntermediateSubmoduleDiscoverAndMergeProcessEvent(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	repo := db.NewRepository(&db.DB{DB: sqlDB})
	vcsMock := &nestedTreeMockVCS{
		mockPolicyVCS: mockPolicyVCS{approved: true, checksPassing: true, nonSubFiles: false},
		gitmodulesByRepo: map[string][]GitmoduleEntry{
			"org/root":       {{Path: "packages/sub-a", Repo: "org/sub-a"}},
			"org/sub-a":      {{Path: "libs/nested", Repo: "org/sub-a-nested"}},
			"org/sub-nested": nil,
		},
		openPRsByRepo: map[string]int{
			"org/sub-a":        12,
			"org/sub-a-nested": 11,
		},
	}

	srv := NewServer(repo, nil, "secret", nil)
	srv.vcs = vcsMock

	descendants, usedGM := srv.discoverSubmoduleTree(context.Background(), "org/root", "feat-nested", 0)
	if !usedGM || len(descendants) != 2 {
		t.Fatalf("expected 2 discovered descendants with usedGM=true, got usedGM=%v len=%d (%+v)", usedGM, len(descendants), descendants)
	}
	if descendants[0].Path != "packages/sub-a" || descendants[1].Path != "packages/sub-a/libs/nested" {
		t.Fatalf("unexpected discovered paths: %+v", descendants)
	}

	// Verify ProcessEvent for intermediate repo org/sub-a merges updates BOTH its own MetaPR and ancestor org/root child PR
	now := time.Now()
	subATrackedID := uuid.New()
	subAMetaPRID := uuid.New()
	rootTrackedID := uuid.New()
	rootMetaPRID := uuid.New()
	childRowID := uuid.New()

	subARows := sqlmock.NewRows([]string{
		"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
		"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
		"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
		"required_checks", "default_merge_method", "created_at",
	}).AddRow(subATrackedID, "org", "sub-a", "org/sub-a", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now)
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("org/sub-a").
		WillReturnRows(subARows)

	subARowsForMetaPR := sqlmock.NewRows([]string{
		"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
		"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
		"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
		"required_checks", "default_merge_method", "created_at",
	}).AddRow(subATrackedID, "org", "sub-a", "org/sub-a", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now)
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("org/sub-a").
		WillReturnRows(subARowsForMetaPR)

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE meta_repo_id = \\$1 AND pr_number = \\$2").
		WithArgs(subATrackedID, 12).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(subAMetaPRID, subATrackedID, 12, "feat-nested", "main", "merge", "sha_sub_a", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(subAMetaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	mock.ExpectExec("UPDATE meta_prs SET head_sha = \\$1").
		WithArgs("sha_sub_a_merged", subAMetaPRID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("UPDATE meta_prs SET status = \\$1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("org/sub-a").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(subATrackedID, "org", "sub-a", "org/sub-a", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("org/sub-a").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(subATrackedID, "org", "sub-a", "org/sub-a", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now))

	// Section 2 finds child_prs row linking org/sub-a#12 under root MetaPR
	mock.ExpectQuery("SELECT (.+) FROM child_prs").
		WithArgs("org/sub-a", 12).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).AddRow(childRowID, rootMetaPRID, "packages/sub-a", "org/sub-a", 12, "sha_sub_a", "OPEN", 0, now))

	// Branch query checks if there are other ancestor meta PRs; returning empty since root is already in children
	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE branch_name = \\$1").
		WithArgs("feat-nested").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}))

	mock.ExpectExec("UPDATE child_prs SET status = \\$1, head_sha = \\$2 WHERE id = \\$3").
		WithArgs("MERGED", "sha_sub_a_merged", childRowID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectQuery("SELECT (.+) FROM meta_prs WHERE id = \\$1").
		WithArgs(rootMetaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_repo_id", "pr_number", "branch_name", "base_branch", "merge_method", "head_sha", "status", "lock_version", "created_at", "updated_at",
		}).AddRow(rootMetaPRID, rootTrackedID, 13, "feat-nested", "main", "merge", "sha_root", "OPEN", 1, now, now))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(rootMetaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}))

	mock.ExpectQuery("SELECT (.+) FROM child_prs WHERE meta_pr_id = \\$1").
		WithArgs(rootMetaPRID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "meta_pr_id", "submodule_path", "repo_full_name", "pr_number", "head_sha", "status", "depth_level", "created_at",
		}).AddRow(childRowID, rootMetaPRID, "packages/sub-a", "org/sub-a", 12, "sha_sub_a_merged", "MERGED", 0, now))

	mock.ExpectQuery("SELECT dependent_child_pr_id FROM child_pr_dependencies WHERE parent_child_pr_id = \\$1").
		WithArgs(childRowID).
		WillReturnRows(sqlmock.NewRows([]string{"dependent_child_pr_id"}))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(rootTrackedID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(rootTrackedID, "org", "root", "org/root", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("org/root").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(rootTrackedID, "org", "root", "org/root", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("org/sub-a").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(subATrackedID, "org", "sub-a", "org/sub-a", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now))

	mock.ExpectExec("UPDATE meta_prs SET head_sha = \\$1").
		WithArgs("head_sha_123", rootMetaPRID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE id = \\$1").
		WithArgs(rootTrackedID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(rootTrackedID, "org", "root", "org/root", "42", true, true, false, false, true, "github", 0, "", nil, "merge", now))

	err = srv.processNormalizedEvent(context.Background(), &NormalizedEvent{
		EventType:      EventTypePRMerged,
		Repo:           "org/sub-a",
		PRNumber:       12,
		BranchName:     "feat-nested",
		Merged:         true,
		MergedSHA:      "sha_sub_a_merged",
		InstallationID: 42,
	})
	if err != nil {
		t.Fatalf("ProcessEvent failed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v (pointerUpdates=%+v)", err, vcsMock.pointerUpdates)
	}
	if len(vcsMock.pointerUpdates["org/root"]) != 1 {
		t.Fatalf("expected ancestor org/root pointer update when org/sub-a merged, got %+v", vcsMock.pointerUpdates)
	}
}
