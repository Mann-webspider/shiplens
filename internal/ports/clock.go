package ports

import "time"

// Clock is the only way anything outside cmd/ may learn the current time.
// Production wires the real clock; tests wire a fake they control.
type Clock interface {
	Now() time.Time
}
