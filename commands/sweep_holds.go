package commands

import (
	"context"

	"go.laravel.com/console"

	"app/holds"
)

// SweepHolds places fee holds whose grace period ended overnight and lifts
// any that are paid.
type SweepHolds struct{}

func (*SweepHolds) Name() string { return "holds:sweep" }
func (*SweepHolds) Description() string {
	return "Place and lift fee holds by each fee structure's rules"
}

func (*SweepHolds) Run(ctx context.Context, c *console.Console) error {
	reviewed, err := holds.Sweep(ctx)
	if err != nil {
		return err
	}
	c.Infof("Reviewed fee holds for %d people.", reviewed)

	return nil
}
