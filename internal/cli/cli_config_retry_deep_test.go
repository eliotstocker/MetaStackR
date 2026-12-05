package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLI_Config_And_RetryMerge_Complete(t *testing.T) {
	dir, err := os.MkdirTemp("", "gitmeta-cli-cfg-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	execGit := func(d string, args ...string) {
		c := exec.Command("git", args...)
		c.Dir = d
		_ = c.Run()
	}

	execGit(dir, "init")
	execGit(dir, "config", "user.name", "Test")
	execGit(dir, "config", "user.email", "test@example.com")
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Meta"), 0644)
	execGit(dir, "add", ".")
	execGit(dir, "commit", "-m", "init meta")
	execGit(dir, "remote", "add", "origin", "https://github.com/owner/meta.git")

	origDir, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(origDir) }()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": "123",
			"repo_owner": "owner",
			"repo_name": "meta",
			"repo_full_name": "owner/meta",
			"auto_merge_enabled": true,
			"require_root_approval": false,
			"submodule_changes_only": true,
			"default_merge_method": "merge",
			"required_checks": ["ci/build"]
		}`))
	}))
	defer ts.Close()

	// 1. newRetryMergeCmd: jsonOutput = true & false
	jsonOutput = true
	cmdRetry := newRetryMergeCmd()
	_ = cmdRetry.Flags().Set("server", ts.URL)
	_ = cmdRetry.Flags().Set("pr", "10")
	err = cmdRetry.RunE(cmdRetry, []string{})
	if err != nil {
		t.Errorf("newRetryMergeCmd jsonOutput failed: %v", err)
	}

	jsonOutput = false
	cmdRetry = newRetryMergeCmd()
	_ = cmdRetry.Flags().Set("server", ts.URL)
	_ = cmdRetry.Flags().Set("pr", "10")
	err = cmdRetry.RunE(cmdRetry, []string{})
	if err != nil {
		t.Errorf("newRetryMergeCmd text output failed: %v", err)
	}

	// 2. newConfigCmd: listFlag = true with jsonOutput = true & false
	jsonOutput = true
	cmdConfig := newConfigCmd()
	_ = cmdConfig.Flags().Set("server", ts.URL)
	_ = cmdConfig.Flags().Set("list", "true")
	err = cmdConfig.RunE(cmdConfig, []string{})
	if err != nil {
		t.Errorf("newConfigCmd list jsonOutput failed: %v", err)
	}

	jsonOutput = false
	cmdConfig = newConfigCmd()
	_ = cmdConfig.Flags().Set("server", ts.URL)
	_ = cmdConfig.Flags().Set("list", "true")
	err = cmdConfig.RunE(cmdConfig, []string{})
	if err != nil {
		t.Errorf("newConfigCmd list text output failed: %v", err)
	}

	// 3. newConfigCmd: set key value with jsonOutput = true & false
	jsonOutput = true
	cmdConfig = newConfigCmd()
	_ = cmdConfig.Flags().Set("server", ts.URL)
	err = cmdConfig.RunE(cmdConfig, []string{"auto-merge", "true"})
	if err != nil {
		t.Errorf("newConfigCmd set key jsonOutput failed: %v", err)
	}

	jsonOutput = false
	cmdConfig = newConfigCmd()
	_ = cmdConfig.Flags().Set("server", ts.URL)
	err = cmdConfig.RunE(cmdConfig, []string{"merge-method", "squash"})
	if err != nil {
		t.Errorf("newConfigCmd set key text output failed: %v", err)
	}

	// 4. newConfigCmd: unset key
	jsonOutput = true
	cmdConfig = newConfigCmd()
	_ = cmdConfig.Flags().Set("server", ts.URL)
	_ = cmdConfig.Flags().Set("unset", "true")
	err = cmdConfig.RunE(cmdConfig, []string{"required-checks"})
	if err != nil {
		t.Errorf("newConfigCmd unset key failed: %v", err)
	}
}
