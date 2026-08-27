package discovery_test

import (
	"reflect"
	"testing"

	"github.com/Mann-webspider/shiplens/internal/core/discovery"
)

// Which CI system a repo uses is knowable from its files alone, so the user is
// never asked for it (CLAUDE.md §3.3). The walk is the adapter's job; deciding
// what the paths mean is pure and lives here.
func TestDetectCI_GithubWorkflowsDir_ReturnsGitHubActions(t *testing.T) {
	paths := []string{
		"README.md",
		".github/workflows/ci.yml",
		"cmd/api/main.go",
	}

	got := discovery.DetectCI(paths)

	want := []discovery.CISystem{discovery.GitHubActions}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DetectCI(%v) = %v, want %v", paths, got, want)
	}
}

// A repo part-way through migrating between CI systems has both, and reporting
// only one would attach half its runs to nothing. The order is fixed rather
// than discovery-dependent so callers and tests can rely on it.
func TestDetectCI_JenkinsfileAndWorkflows_ReturnsBoth(t *testing.T) {
	paths := []string{
		"Jenkinsfile",
		".github/workflows/release.yml",
		"Makefile",
	}

	got := discovery.DetectCI(paths)

	want := []discovery.CISystem{discovery.GitHubActions, discovery.Jenkins}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DetectCI(%v) = %v, want %v", paths, got, want)
	}
}
