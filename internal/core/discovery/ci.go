// Package discovery turns facts read off the machine into structures ShipLens
// can act on. It is pure: callers do the reading, this package does the
// deciding, so every rule here is testable without a filesystem.
package discovery

import "strings"

// CISystem is a CI provider ShipLens knows how to read.
type CISystem string

// CI providers ShipLens can detect from a repository's files.
const (
	GitHubActions CISystem = "github-actions"
	Jenkins       CISystem = "jenkins"
	GitLabCI      CISystem = "gitlab-ci"
)

// markers maps a CI system to the paths that prove it is in use. Order here is
// the order results come back in, so callers get a stable answer regardless of
// the order the filesystem happened to be walked in.
var markers = []struct {
	system CISystem
	match  func(path string) bool
}{
	{GitHubActions, func(p string) bool { return strings.HasPrefix(p, ".github/workflows/") }},
	{Jenkins, func(p string) bool { return p == "Jenkinsfile" }},
	{GitLabCI, func(p string) bool { return p == ".gitlab-ci.yml" }},
}

// DetectCI reports which CI systems a repository uses, given its file paths
// relative to the repository root. A repository may legitimately use more than
// one, so every match is returned rather than the first.
func DetectCI(paths []string) []CISystem {
	var found []CISystem
	for _, marker := range markers {
		for _, p := range paths {
			if marker.match(p) {
				found = append(found, marker.system)
				break
			}
		}
	}
	return found
}
