// Package demo generates a synthetic organisation so the UI and the correlation
// rules are never developed against an empty database.
package demo

import (
	"fmt"
	"time"

	"github.com/Mann-webspider/shiplens/internal/core/event"
	"github.com/Mann-webspider/shiplens/internal/core/project"
)

// story is one synthetic fact, positioned relative to "now" so a freshly seeded
// database always looks current.
type story struct {
	project     project.ID
	environment string
	ago         time.Duration
	source      event.Source
	typ         event.Type
	status      event.Status
	actor       string
	commitSHA   string
	version     string
	durationMS  int64
}

// stories reproduces the overview screen in CLAUDE.md §1: one project failing
// right after a deploy, one healthy, and enough history to order.
var stories = []story{
	{"frontend", "prod", 50 * time.Hour, event.SourceGitHub, event.TypeDeploySucceeded, event.StatusSuccess, "avery", "3f1a2b4c5d6e7f8091a2b3c4d5e6f70819a2b3c4", "ghcr.io/example/frontend:v3.1.0", 141_000},
	{"billing-worker", "staging", 26 * time.Hour, event.SourceGitHub, event.TypeDeploySucceeded, event.StatusSuccess, "jordan", "5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f", "ghcr.io/example/billing-worker:v0.9.4", 63_000},
	{"payments-api", "prod", 3 * time.Hour, event.SourceGitHub, event.TypeDeploySucceeded, event.StatusSuccess, "you", "7d8e9f0a1b2c3d4e5f60718293a4b5c6d7e8f901", "ghcr.io/example/payments-api:v1.4.1", 88_000},
	{"auth-service", "prod", 95 * time.Minute, event.SourceGitHub, event.TypeDeploySucceeded, event.StatusSuccess, "sam", "9f0a1b2c3d4e5f60718293a4b5c6d7e8f901a2b3", "ghcr.io/example/auth-service:v2.0.7", 74_000},
	{"payments-api", "prod", 8 * time.Minute, event.SourceGitHub, event.TypeDeploySucceeded, event.StatusSuccess, "you", "a81c92f3c4d5e6f70819a2b3c4d5e6f708192a3b", "ghcr.io/example/payments-api:v1.4.2", 92_000},
}

// Events returns the synthetic history as of now. It is a pure function of its
// argument: the same instant always yields byte-identical events, so re-seeding
// is idempotent and a failure seen once can be reproduced.
func Events(now time.Time) []event.Event {
	out := make([]event.Event, 0, len(stories))
	for i, s := range stories {
		occurred := now.Add(-s.ago)
		sourceID := fmt.Sprintf("demo/%s/%s/%d", s.project, s.typ, i)
		out = append(out, event.Event{
			ID:          event.NewID(s.source, sourceID),
			Source:      s.source,
			SourceID:    sourceID,
			Type:        s.typ,
			ProjectID:   s.project,
			Environment: s.environment,
			OccurredAt:  occurred,
			IngestedAt:  occurred.Add(4 * time.Second),
			Actor:       s.actor,
			CommitSHA:   s.commitSHA,
			Version:     s.version,
			Status:      s.status,
			DurationMS:  s.durationMS,
			Attributes:  map[string]string{"demo": "true"},
			RawRef:      "",
		})
	}
	return out
}
