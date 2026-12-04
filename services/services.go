package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/mobilemoney"
)

type Services struct {
	// Payments is the mobile money gateway. Only the fake exists until the
	// MTN MoMo and Orange Money APIs are integrated.
	Payments mobilemoney.Gateway
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Payments: mobilemoney.Fake{Delay: time.Duration(env.Int("PAYMENTS_FAKE_DELAY_SECONDS", 8)) * time.Second},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
