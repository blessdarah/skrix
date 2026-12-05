package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

// Schedule runs the maintenance sweeps. Each one changes records, so it runs
// on one server at a time and skips a run while the previous one is still
// going. The locks live in the shared cache store and expire a little after
// a run's longest expected time, so a crashed run doesn't block the next.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("roles:expire").EveryFifteenMinutes().OnOneRunner().WithoutOverlappingFor(30 * time.Minute)
	s.Command("holds:sweep").DailyAt("01:00").OnOneRunner().WithoutOverlappingFor(6 * time.Hour)
	s.Command("intakes:close").DailyAt("00:05").OnOneRunner().WithoutOverlappingFor(time.Hour)
	s.Command("offers:lapse").EveryFiveMinutes().OnOneRunner().WithoutOverlappingFor(30 * time.Minute)
	s.Command("payments:check").EveryMinute().OnOneRunner().WithoutOverlappingFor(10 * time.Minute)
}
