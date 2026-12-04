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
	return Services{Payments: gateway(env)}
}

// gateway picks the mobile money provider. The fake approves every prompt,
// so it runs only where PAYMENTS_GATEWAY asks for it, which local and
// testing do by default, and never in production. Anywhere else payments
// fail closed until a real provider is configured.
func gateway(env *config.Env) mobilemoney.Gateway {
	appEnv := config.Environment(env.String("APP_ENV", string(config.Production)))
	fallback := ""
	if appEnv == config.Local || appEnv == config.Testing {
		fallback = "fake"
	}
	if env.String("PAYMENTS_GATEWAY", fallback) == "fake" && appEnv != config.Production {
		return mobilemoney.Fake{Delay: time.Duration(env.Int("PAYMENTS_FAKE_DELAY_SECONDS", 8)) * time.Second}
	}

	return mobilemoney.Unavailable{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
