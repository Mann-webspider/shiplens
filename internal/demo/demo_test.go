package demo_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/Mann-webspider/shiplens/internal/core/event"
	"github.com/Mann-webspider/shiplens/internal/demo"
)

// The seed exists so the UI is never developed against an empty database. It
// must be reproducible: a bug you can only see on some runs is worthless as a
// fixture, and a re-seed that duplicates history is worse than none.
func TestEvents_SameInstant_ProducesIdenticalEvents(t *testing.T) {
	now := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)

	first := demo.Events(now)
	second := demo.Events(now)

	if len(first) == 0 {
		t.Fatal("Events() produced nothing — the seed would leave an empty database")
	}
	if !reflect.DeepEqual(first, second) {
		t.Errorf("Events() is not reproducible: %d vs %d events, and contents differ",
			len(first), len(second))
	}

	seen := map[event.ID]string{}
	for _, e := range first {
		if prev, dup := seen[e.ID]; dup {
			t.Errorf("duplicate event ID %s: %q and %q — re-seeding would collide", e.ID, prev, e.SourceID)
		}
		seen[e.ID] = e.SourceID
	}
}

// Events must be positioned relative to the given instant, or a seeded database
// looks stale the moment you open it.
func TestEvents_LaterInstant_ShiftsEventsForward(t *testing.T) {
	base := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)
	shift := 3 * time.Hour

	first := demo.Events(base)
	later := demo.Events(base.Add(shift))

	if len(first) != len(later) {
		t.Fatalf("event count changed with the instant: %d vs %d", len(first), len(later))
	}
	for i := range first {
		want := first[i].OccurredAt.Add(shift)
		if !later[i].OccurredAt.Equal(want) {
			t.Errorf("event %d OccurredAt = %v, want %v", i, later[i].OccurredAt, want)
		}
	}
}
