package events

// PaymentSucceeded is dispatched once a payment reaches the ledger, so holds
// it pays off can lift straight away.
type PaymentSucceeded struct {
	UserID    int64
	PaymentID int64
}

// AtDispatch runs every listener inside the payment's transaction, so a
// student never sees a receipt while still on hold.
func (PaymentSucceeded) AtDispatch() bool {
	return true
}
