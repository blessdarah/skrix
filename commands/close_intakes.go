package commands

import (
	"context"

	"go.laravel.com/console"

	"app/admissions"
)

// CloseIntakes closes intakes once their closing day has passed.
type CloseIntakes struct{}

func (*CloseIntakes) Name() string        { return "intakes:close" }
func (*CloseIntakes) Description() string { return "Close admission intakes past their closing day" }

func (*CloseIntakes) Run(ctx context.Context, c *console.Console) error {
	closed, err := admissions.Sweep(ctx)
	if err != nil {
		return err
	}
	c.Infof("Closed %d intakes.", closed)

	return nil
}
