package cli

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCLI_UpdateRepoSettings_AllBranches(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/repos/settings" {
			if r.Header.Get("Content-Type") == "application/json" {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"success": true}`))
				return
			}
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`bad request`))
	}))
	defer ts.Close()

	// 1. jsonOutput = true, success
	jsonOutput = true
	err := updateRepoSettings(ts.URL, "owner/repo", true, true, "merge", []string{"ci"}, true, "tok", "github")
	if err != nil {
		t.Errorf("updateRepoSettings jsonOutput success failed: %v", err)
	}

	// 2. jsonOutput = true, HTTP 400 error
	err = updateRepoSettings(ts.URL+"/bad", "owner/repo", true, true, "merge", nil, true, "", "")
	if err != nil {
		t.Errorf("updateRepoSettings jsonOutput error expected nil error (printed json), got: %v", err)
	}

	// 3. jsonOutput = true, connection failure
	err = updateRepoSettings("http://localhost:1", "owner/repo", true, true, "merge", nil, true, "", "")
	if err != nil {
		t.Errorf("updateRepoSettings jsonOutput conn fail expected nil error, got: %v", err)
	}

	// 4. jsonOutput = false, HTTP 400 error
	jsonOutput = false
	err = updateRepoSettings(ts.URL+"/bad", "owner/repo", true, true, "merge", nil, true, "", "")
	if err == nil {
		t.Errorf("updateRepoSettings jsonOutput=false HTTP error expected error, got nil")
	}

	// 5. jsonOutput = false, connection failure
	err = updateRepoSettings("http://localhost:1", "owner/repo", true, true, "merge", nil, true, "", "")
	if err == nil {
		t.Errorf("updateRepoSettings jsonOutput=false conn fail expected error, got nil")
	}
}

func TestCLI_VersionCmd(t *testing.T) {
	cmd := newVersionCmd()
	jsonOutput = true
	cmd.Run(cmd, []string{})

	jsonOutput = false
	cmd.Run(cmd, []string{})
}
