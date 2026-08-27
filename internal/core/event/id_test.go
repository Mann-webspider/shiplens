package event_test

import (
	"testing"

	"github.com/Mann-webspider/shiplens/internal/core/event"
)

// NewID is the idempotency key for the whole system: re-ingesting the same
// source fact must yield the same ID so the store drops it as a duplicate.
//
// The expected value is pinned deliberately. Asserting only that two calls in
// one process agree would pass against a memoised or randomly-seeded value;
// the property that matters is stability across processes and releases, so the
// test states the answer. It is derived from the spec in CLAUDE.md §5 —
// sha256("github:workflow_run/14892301"), first 16 bytes as hex — not from the
// implementation. Changing it means changing every stored event's identity.
func TestNewID_SameSourceAndSourceID_ProducesSameID(t *testing.T) {
	const (
		source   = event.SourceGitHub
		sourceID = "workflow_run/14892301"
		want     = event.ID("6ddfb1c6dc36acaa130de8ec074e8851")
	)

	if got := event.NewID(source, sourceID); got != want {
		t.Errorf("NewID(%q, %q) = %q, want %q", source, sourceID, got, want)
	}
	if got := event.NewID(source, sourceID); got != want {
		t.Errorf("second NewID(%q, %q) = %q, want %q", source, sourceID, got, want)
	}
}
