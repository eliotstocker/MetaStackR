package gitutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitUtils_NestedSubmodules_ThreeLevels(t *testing.T) {
	baseDir := t.TempDir()

	runGit := func(dir string, args ...string) string {
		t.Helper()
		fullArgs := append([]string{"-c", "protocol.file.allow=always"}, args...)
		cmd := exec.Command("git", fullArgs...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, string(out))
		}
		return string(out)
	}

	initBareAndWork := func(name string) (string, string) {
		bare := filepath.Join(baseDir, name+".git")
		work := filepath.Join(baseDir, name+"-work")
		if err := os.MkdirAll(bare, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(work, 0755); err != nil {
			t.Fatal(err)
		}
		runGit(bare, "init", "--bare", "-b", "main")
		runGit(work, "init", "-b", "main")
		runGit(work, "config", "user.name", "Test")
		runGit(work, "config", "user.email", "test@example.com")
		runGit(work, "remote", "add", "origin", bare)
		return bare, work
	}

	// 1. Level-3 nested repo
	nestedBare, nestedWork := initBareAndWork("sub-a-nested")
	if err := os.WriteFile(filepath.Join(nestedWork, "nested.txt"), []byte("v1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(nestedWork, "add", ".")
	runGit(nestedWork, "commit", "-m", "init nested")
	runGit(nestedWork, "push", "-u", "origin", "main")

	// 2. Level-2 sub-a containing libs/nested
	subABare, subAWork := initBareAndWork("sub-a")
	if err := os.WriteFile(filepath.Join(subAWork, "a.txt"), []byte("a1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(subAWork, "add", ".")
	runGit(subAWork, "commit", "-m", "init sub-a")
	runGit(subAWork, "submodule", "add", "-b", "main", nestedBare, "libs/nested")
	runGit(subAWork, "add", ".")
	runGit(subAWork, "commit", "-m", "add nested submodule")
	runGit(subAWork, "push", "-u", "origin", "main")

	// 3. Level-2 sub-b
	subBBare, subBWork := initBareAndWork("sub-b")
	if err := os.WriteFile(filepath.Join(subBWork, "b.txt"), []byte("b1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(subBWork, "add", ".")
	runGit(subBWork, "commit", "-m", "init sub-b")
	runGit(subBWork, "push", "-u", "origin", "main")

	// 4. Root meta-repo
	_, rootWork := initBareAndWork("root")
	if err := os.WriteFile(filepath.Join(rootWork, "README.md"), []byte("# Root\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(rootWork, "add", ".")
	runGit(rootWork, "commit", "-m", "init root")
	runGit(rootWork, "submodule", "add", "-b", "main", subABare, "packages/sub-a")
	runGit(rootWork, "submodule", "add", "-b", "main", subBBare, "packages/sub-b")
	runGit(rootWork, "submodule", "update", "--init", "--recursive")

	for _, subRel := range []string{"packages/sub-a", "packages/sub-b", "packages/sub-a/libs/nested"} {
		subDir := filepath.Join(rootWork, subRel)
		runGit(subDir, "config", "user.name", "Test")
		runGit(subDir, "config", "user.email", "test@example.com")
		runGit(subDir, "checkout", "main")
	}
	runGit(rootWork, "add", ".")
	runGit(rootWork, "commit", "-m", "wire submodules")
	runGit(rootWork, "push", "-u", "origin", "main")

	// Assert GetLocalStatus discovers all 3 submodules
	status, err := GetLocalStatus(rootWork)
	if err != nil {
		t.Fatalf("GetLocalStatus failed: %v", err)
	}
	if len(status.Submodules) != 3 {
		t.Fatalf("expected 3 submodules recursively, got %d: %+v", len(status.Submodules), status.Submodules)
	}

	// Assert CheckoutBranch switches root and all 3 submodules
	if err := CheckoutBranch(rootWork, "feat/nested", true); err != nil {
		t.Fatalf("CheckoutBranch failed: %v", err)
	}
	statusAfterCheckout, err := GetLocalStatus(rootWork)
	if err != nil {
		t.Fatalf("GetLocalStatus after checkout failed: %v", err)
	}
	for _, sub := range statusAfterCheckout.Submodules {
		if sub.Branch != "feat/nested" {
			t.Errorf("submodule %s expected branch feat/nested, got %s", sub.Path, sub.Branch)
		}
		if sub.UnpushedCommits != 0 {
			t.Errorf("submodule %s expected 0 unpushed commits right after checkout, got %d", sub.Path, sub.UnpushedCommits)
		}
	}

	// Edit ONLY level-3 nested file
	nestedFile := filepath.Join(rootWork, "packages", "sub-a", "libs", "nested", "nested.txt")
	if err := os.WriteFile(nestedFile, []byte("v2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := CommitAtomic(rootWork, "feat: nested change", false); err != nil {
		t.Fatalf("CommitAtomic failed: %v", err)
	}

	statusAfterCommit, err := GetLocalStatus(rootWork)
	if err != nil {
		t.Fatalf("GetLocalStatus after commit failed: %v", err)
	}
	if statusAfterCommit.HasUncommitted {
		t.Fatalf("expected root to be clean after CommitAtomic")
	}
	if statusAfterCommit.UnpushedCommits != 1 {
		t.Errorf("expected root to have 1 unpushed commit, got %d", statusAfterCommit.UnpushedCommits)
	}
	unpushedByPath := map[string]int{}
	for _, sub := range statusAfterCommit.Submodules {
		if sub.HasUncommitted {
			t.Errorf("submodule %s should be clean after CommitAtomic", sub.Path)
		}
		unpushedByPath[sub.Path] = sub.UnpushedCommits
	}
	if unpushedByPath["packages/sub-a/libs/nested"] != 1 {
		t.Errorf("expected packages/sub-a/libs/nested to have 1 unpushed commit, got %d", unpushedByPath["packages/sub-a/libs/nested"])
	}
	if unpushedByPath["packages/sub-a"] != 1 {
		t.Errorf("expected packages/sub-a to have 1 unpushed commit, got %d", unpushedByPath["packages/sub-a"])
	}
	if unpushedByPath["packages/sub-b"] != 0 {
		t.Errorf("expected untouched packages/sub-b to have 0 unpushed commits, got %d", unpushedByPath["packages/sub-b"])
	}

	// PushBottomUp should push nested, sub-a, and root, leaving sub-b untouched
	if err := PushBottomUp(rootWork); err != nil {
		t.Fatalf("PushBottomUp failed: %v", err)
	}

	if _, err := ExecGit(nestedBare, "rev-parse", "--verify", "refs/heads/feat/nested"); err != nil {
		t.Errorf("expected feat/nested pushed to nested bare repo: %v", err)
	}
	if _, err := ExecGit(subABare, "rev-parse", "--verify", "refs/heads/feat/nested"); err != nil {
		t.Errorf("expected feat/nested pushed to sub-a bare repo: %v", err)
	}
	if _, err := ExecGit(subBBare, "rev-parse", "--verify", "refs/heads/feat/nested"); err == nil {
		t.Errorf("did not expect unmodified sub-b to push feat/nested")
	}

	// Point origins to github.com URLs and verify CreatePRs targets bottom-up and skips sub-b
	_, _ = ExecGit(rootWork, "remote", "set-url", "origin", "https://github.com/owner/root.git")
	_, _ = ExecGit(filepath.Join(rootWork, "packages", "sub-a"), "remote", "set-url", "origin", "https://github.com/owner/sub-a.git")
	_, _ = ExecGit(filepath.Join(rootWork, "packages", "sub-a", "libs", "nested"), "remote", "set-url", "origin", "https://github.com/owner/sub-a-nested.git")
	_, _ = ExecGit(filepath.Join(rootWork, "packages", "sub-b"), "remote", "set-url", "origin", "https://github.com/owner/sub-b.git")

	results, err := CreatePRs(rootWork, CreatePROptions{
		BaseBranch:  "main",
		Title:       "Nested PR",
		ForceWeb:    true,
		Interactive: false,
	})
	if err != nil {
		t.Fatalf("CreatePRs failed: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 PR targets (nested, sub-a, root), got %d: %+v", len(results), results)
	}
	wantPaths := []string{"packages/sub-a/libs/nested", "packages/sub-a", "."}
	for i, want := range wantPaths {
		if results[i].RepoPath != want {
			t.Errorf("target[%d] expected RepoPath %q, got %q", i, want, results[i].RepoPath)
		}
	}
}
