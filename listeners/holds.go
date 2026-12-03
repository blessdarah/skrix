package listeners

import (
	"context"

	"app/events"
	"app/holds"
)

// LiftPaidHolds reviews a person's fee holds once a payment lands.
func LiftPaidHolds(ctx context.Context, e events.PaymentSucceeded) error {
	return holds.Review(ctx, e.UserID)
}
