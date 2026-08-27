package clocktest_test

import (
	"testing"
	"time"

	"github.com/Mann-webspider/shiplens/internal/clocktest"
	"github.com/Mann-webspider/shiplens/internal/ports"
)

// The fake must satisfy the port it stands in for, or injecting it is a lie.
var _ ports.Clock = (*clocktest.Fake)(nil)

func TestFakeClock_Advance_MovesNow(t *testing.T) {
	start := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)
	clk := clocktest.New(start)

	clk.Advance(90 * time.Second)

	got, want := clk.Now(), start.Add(90*time.Second)
	if !got.Equal(want) {
		t.Errorf("after Advance(90s), Now() = %v, want %v", got, want)
	}
}
