package event_test

import (
	"testing"

	"github.com/Mann-webspider/shiplens/internal/core/event"
)

// This is a guard, not a driver. TestNewID_SameSourceAndSourceID_ProducesSameID
// already pins the hash input, so this passes the moment it is written. It is
// kept because two sources can legitimately reuse an identifier — a Kubernetes
// uid and a GitHub run id could collide as bare strings — and dropping Source
// from the hash would silently merge unrelated facts into one event.
func TestNewID_DifferentSource_ProducesDifferentID(t *testing.T) {
	const sourceID = "workflow_run/14892301"

	github := event.NewID(event.SourceGitHub, sourceID)
	kubernetes := event.NewID(event.SourceKubernetes, sourceID)

	if github == kubernetes {
		t.Errorf("NewID(%q, %q) and NewID(%q, %q) both = %q, want different IDs",
			event.SourceGitHub, sourceID, event.SourceKubernetes, sourceID, github)
	}
}
