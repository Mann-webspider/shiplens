package event

import (
	"crypto/sha256"
	"encoding/hex"
)

// ID uniquely identifies an Event. It is derived from the source fact, never
// generated, so re-ingesting the same fact is a no-op.
type ID string

// Source is the system a fact came from.
type Source string

// Systems ShipLens ingests facts from. Added as adapters are written.
const (
	SourceGitHub     Source = "github"
	SourceKubernetes Source = "kubernetes"
)

// NewID derives an Event ID from the source and that source's own identifier.
// The same pair always yields the same ID, across processes and releases.
func NewID(source Source, sourceID string) ID {
	sum := sha256.Sum256([]byte(string(source) + ":" + sourceID))
	return ID(hex.EncodeToString(sum[:16]))
}
