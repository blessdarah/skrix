// Package mobilemoney talks to mobile money providers. Only a fake exists
// until the MTN MoMo and Orange Money APIs are integrated; a real provider
// implements Gateway.
package mobilemoney

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"

	"app/models"
)

// Gateway is a mobile money provider: it sends the payer a prompt to approve
// on their phone, and reports what became of it.
type Gateway interface {
	Request(ctx context.Context, prompt Prompt) (reference string, err error)
	Status(ctx context.Context, payment models.Payment) (Outcome, error)
}

// Prompt asks a phone to approve a payment.
type Prompt struct {
	PaymentID int64
	Channel   models.PaymentChannel
	Phone     string
	Amount    int64
}

// Outcome is a provider's answer about a payment, with its reason when it
// failed.
type Outcome struct {
	Status models.PaymentStatus
	Reason string
}

// Fake stands in for MTN MoMo and Orange Money until their APIs are wired:
// every prompt is approved once Delay has passed.
type Fake struct {
	Delay time.Duration
}

func (Fake) Request(_ context.Context, prompt Prompt) (string, error) {
	return fmt.Sprintf("FAKE-%s-%06d", prompt.Channel, prompt.PaymentID), nil
}

func (f Fake) Status(ctx context.Context, payment models.Payment) (Outcome, error) {
	if date.Now(ctx).Sub(payment.CreatedAt) < f.Delay {
		return Outcome{Status: models.PaymentPending}, nil
	}

	return Outcome{Status: models.PaymentSucceeded}, nil
}

// ErrUnavailable is returned while no real provider is configured.
var ErrUnavailable = errors.New("mobilemoney: no provider is configured")

// Unavailable refuses every prompt, so a server without a configured
// provider never records a payment as taken.
type Unavailable struct{}

func (Unavailable) Request(context.Context, Prompt) (string, error) {
	return "", ErrUnavailable
}

func (Unavailable) Status(context.Context, models.Payment) (Outcome, error) {
	return Outcome{}, ErrUnavailable
}
