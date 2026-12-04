package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("roles:expire").EveryFifteenMinutes()
	s.Command("holds:sweep").DailyAt("01:00")
	s.Command("intakes:close").DailyAt("00:05")
	s.Command("payments:check").EveryMinute()
}
