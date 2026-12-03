package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/grading"
	"app/models"
)

// gradeScale stores the default grade scale once. It leaves a scale the
// institution has edited alone, so it is safe to run on every deploy.
func gradeScale(ctx context.Context) error {
	exists, err := model.Query[models.GradeBand]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	for _, band := range grading.DefaultBands() {
		if err := model.Create(ctx, &band); err != nil {
			return err
		}
	}

	return nil
}
