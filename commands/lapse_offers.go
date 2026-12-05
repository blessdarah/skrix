package commands

import (
	"context"

	"go.laravel.com/console"

	"app/admissions"
)

// LapseOffers ends offers left unpaid past their deadline.
type LapseOffers struct{}

func (*LapseOffers) Name() string { return "offers:lapse" }
func (*LapseOffers) Description() string {
	return "Lapse admission offers left unpaid past their deadline"
}

func (*LapseOffers) Run(ctx context.Context, c *console.Console) error {
	lapsed, err := admissions.LapseOffers(ctx)
	if err != nil {
		return err
	}
	c.Infof("Lapsed %d offers.", lapsed)

	return nil
}
