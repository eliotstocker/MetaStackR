package gitutils

import (
	"testing"
)

func TestGitUtils_CheckCLITools_GitLabAndGitHub(t *testing.T) {
	installedGl, nameGl, instrGl := CheckCLITools("gitlab")
	if nameGl != "glab" {
		t.Errorf("CheckCLITools gitlab expected toolName 'glab', got '%s'", nameGl)
	}
	_ = installedGl
	_ = instrGl

	installedGh, nameGh, instrGh := CheckCLITools("github")
	if nameGh != "gh" {
		t.Errorf("CheckCLITools github expected toolName 'gh', got '%s'", nameGh)
	}
	_ = installedGh
	_ = instrGh
}
