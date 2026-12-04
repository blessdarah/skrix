package admissions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

// Withdrawable is every status an applicant may withdraw from: submitted,
// and not yet decided.
var Withdrawable = []models.ApplicationStatus{
	models.ApplicationSubmitted, models.ApplicationInVetting, models.ApplicationNeedsInfo,
	models.ApplicationShortlisted, models.ApplicationWaitlisted,
}

// Amendable allows a submitted application's contact details and documents
// to change until the intake stops taking applications. Personal details,
// choices and exam results locked when it was submitted.
func Amendable(ctx context.Context, application models.Application) error {
	switch application.Status {
	case models.ApplicationSubmitted, models.ApplicationInVetting, models.ApplicationNeedsInfo:
	default:
		return auth.Deny("This application can't change any more.")
	}
	if application.Intake == nil || !application.Intake.TakingApplications(date.Today(ctx)) {
		return auth.Deny("Applications for this intake are closed, so contact details and documents can't change.")
	}

	return nil
}

// Withdraw takes a submitted application out of the review. The fee isn't
// refunded; while the intake is open the applicant may apply again.
func Withdraw(r *web.Request, application models.Application, reason string) (models.Application, error) {
	err := db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Application]().WhereEq("id", application.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if !slices.Contains(Withdrawable, current.Status) {
			return auth.Deny("This application can't be withdrawn.")
		}

		before := current
		values := db.Values{"status": models.ApplicationWithdrawn, "withdrawn_at": date.Now(ctx), "withdraw_reason": nil}
		if reason = strings.TrimSpace(reason); reason != "" {
			values["withdraw_reason"] = reason
		}
		if err := model.Update(ctx, &current, values); err != nil {
			return err
		}
		application = current

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action:  "application.withdrawn",
			Subject: &audit.Subject{Type: ApplicationSubject, ID: current.ID},
			Before:  before, After: current,
		})
	})

	return application, err
}
