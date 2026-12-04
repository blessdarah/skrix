package commands

import (
	"context"

	"go.laravel.com/console"

	"app/payments"
)

// CheckPayments settles mobile money payments the payer left before they
// were confirmed, and expires prompts nobody approved.
type CheckPayments struct{}

func (*CheckPayments) Name() string { return "payments:check" }
func (*CheckPayments) Description() string {
	return "Settle or expire pending mobile money payments"
}

func (*CheckPayments) Run(ctx context.Context, c *console.Console) error {
	settled, err := payments.Sweep(ctx)
	if err != nil {
		return err
	}
	c.Infof("Settled %d pending payments.", settled)

	return nil
}
