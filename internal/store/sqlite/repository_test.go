//go:build integration

package sqlite_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/Mann-webspider/shiplens/internal/core/event"
	"github.com/Mann-webspider/shiplens/internal/core/project"
	"github.com/Mann-webspider/shiplens/internal/store/sqlite"
)

func sampleEvent() event.Event {
	occurred := time.Date(2026, 8, 27, 9, 14, 3, 0, time.UTC)
	return event.Event{
		ID:          event.NewID(event.SourceGitHub, "workflow_run/14892301"),
		Source:      event.SourceGitHub,
		SourceID:    "workflow_run/14892301",
		Type:        event.TypeDeploySucceeded,
		ProjectID:   project.ID("payments-api"),
		Environment: "prod",
		OccurredAt:  occurred,
		IngestedAt:  occurred.Add(4 * time.Second),
		Actor:       "maintenance-engineer",
		CommitSHA:   "a81c92f3c4d5e6f70819a2b3c4d5e6f708192a3b",
		Version:     "ghcr.io/example/payments-api:v1.4.2",
		Status:      event.StatusSuccess,
		DurationMS:  92_000,
		Attributes:  map[string]string{"workflow": "deploy.yml", "run_attempt": "1"},
		RawRef:      "raw/2026-08/github/workflow_run-14892301.json",
	}
}

// Every field must survive storage. A silently dropped column is a fact the
// timeline will never show and nobody will notice until an investigation needs it.
func TestRepository_SaveEventThenRead_RoundTripsAllFields(t *testing.T) {
	db := openTestDB(t)
	if err := sqlite.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := sqlite.NewRepository(db)
	ctx := context.Background()
	want := sampleEvent()

	if err := repo.SaveEvent(ctx, want); err != nil {
		t.Fatalf("save: %v", err)
	}
	stored, err := repo.Events(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(stored) != 1 {
		t.Fatalf("Events() returned %d events, want 1", len(stored))
	}
	got := stored[0]

	if !got.OccurredAt.Equal(want.OccurredAt) {
		t.Errorf("OccurredAt = %v, want %v", got.OccurredAt, want.OccurredAt)
	}
	if !got.IngestedAt.Equal(want.IngestedAt) {
		t.Errorf("IngestedAt = %v, want %v", got.IngestedAt, want.IngestedAt)
	}

	// Times compared above; zero them so the rest can be compared wholesale.
	got.OccurredAt, want.OccurredAt = time.Time{}, time.Time{}
	got.IngestedAt, want.IngestedAt = time.Time{}, time.Time{}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip changed the event\ngot:  %+v\nwant: %+v", got, want)
	}
}

// The event ID is a deterministic hash of the source fact, so re-ingesting the
// same fact must be a no-op. Backfill after the laptop wakes re-reads windows it
// has already seen; without this, every wake duplicates history.
func TestRepository_SaveEventTwice_StoresOne(t *testing.T) {
	db := openTestDB(t)
	if err := sqlite.Up(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := sqlite.NewRepository(db)
	ctx := context.Background()
	e := sampleEvent()

	for i := 1; i <= 2; i++ {
		if err := repo.SaveEvent(ctx, e); err != nil {
			t.Fatalf("save #%d: %v", i, err)
		}
	}

	stored, err := repo.Events(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(stored) != 1 {
		t.Errorf("after saving the same event twice, Events() returned %d, want 1", len(stored))
	}
}
