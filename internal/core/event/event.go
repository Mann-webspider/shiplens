// Package event defines the canonical fact every integration normalises to.
// Nothing downstream of an adapter may know which vendor a fact came from.
package event

import (
	"time"

	"github.com/Mann-webspider/shiplens/internal/core/project"
)

// Type is the closed set of things that can happen. Constants are added when an
// adapter emits them, so an unused constant never sits here unexercised.
type Type string

// TypeDeploySucceeded is emitted when a deploy finished successfully.
const TypeDeploySucceeded Type = "deploy.succeeded"

// Status is the outcome of an event.
type Status string

// Outcomes an event can report.
const (
	// StatusUnknown is deliberately not the empty string: an unset status and a
	// status we genuinely could not determine must look the same to callers.
	StatusUnknown Status = "unknown"
	StatusSuccess Status = "success"
)

// Event is the canonical fact. Every adapter normalises to this at its boundary,
// and nothing downstream may know which vendor a fact came from.
type Event struct {
	ID          ID
	Source      Source
	SourceID    string
	Type        Type
	ProjectID   project.ID
	Environment string

	// OccurredAt is source-reported and unreliable across systems; IngestedAt is
	// ours. Both are kept because neither alone can order a real timeline.
	OccurredAt time.Time
	IngestedAt time.Time

	Actor      string
	CommitSHA  string
	Version    string
	Status     Status
	DurationMS int64

	Attributes map[string]string
	RawRef     string
}
