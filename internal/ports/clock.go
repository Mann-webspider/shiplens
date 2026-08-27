// Package ports declares the interfaces the core depends on. It contains
// interfaces and nothing else, which an architecture test enforces.
package ports

import "time"

// Clock is the only way anything outside cmd/ may learn the current time.
// Production wires the real clock; tests wire a fake they control.
type Clock interface {
	Now() time.Time
}
