package listeners

import (
	"context"

	"app/admissions"
	"app/events"
	"app/holds"
)

// LiftPaidHolds reviews a person's fee holds once a payment lands.
func LiftPaidHolds(ctx context.Context, e events.PaymentSucceeded) error {
	return holds.Review(ctx, e.UserID)
}

// SubmitPaidApplication submits the application a fee payment was for.
func SubmitPaidApplication(ctx context.Context, e events.PaymentSucceeded) error {
	return admissions.SubmitPaid(ctx, e.PaymentID)
}

// AcceptPaidOffer accepts the offer an acceptance fee was paid for.
func AcceptPaidOffer(ctx context.Context, e events.PaymentSucceeded) error {
	return admissions.AcceptPaid(ctx, e.PaymentID)
}
