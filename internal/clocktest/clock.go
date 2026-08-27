package clocktest

import "time"

// Fake is a Clock that only moves when a test tells it to.
//
// ponytail: not goroutine-safe. Add a mutex when a test drives it from more
// than one goroutine — Phase 1's informers and poll loops will need that.
type Fake struct {
	now time.Time
}

func New(start time.Time) *Fake {
	return &Fake{now: start}
}

func (f *Fake) Now() time.Time {
	return f.now
}

// Advance moves the clock forward by d.
func (f *Fake) Advance(d time.Duration) {
	f.now = f.now.Add(d)
}
