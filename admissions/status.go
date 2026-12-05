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
	"app/uploads"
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
	var earlier []int64
	err := db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Application]().WhereEq("id", application.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if !slices.Contains(Withdrawable, current.Status) {
			return auth.Deny("This application can't be withdrawn.")
		}
		if waiting, err := model.Query[models.Offer]().WhereEq("application_id", current.ID).WhereEq("status", models.OfferPending).Exists(ctx); err != nil {
			return err
		} else if waiting {
			return auth.Deny("A place is waiting for you: decline the offer instead.")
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
		if earlier, err = releaseEarlierCopies(ctx, current.ID); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action:  "application.withdrawn",
			Subject: &audit.Subject{Type: ApplicationSubject, ID: current.ID},
			Before:  before, After: current,
		})
	})
	if err == nil {
		for _, id := range earlier {
			uploads.Forget(r, id)
		}
	}

	return application, err
}

// releaseEarlierCopies unhooks the copies kept when documents were replaced
// after submitting, returning their files for deletion once the transaction
// commits. Those copies exist only so staff can compare during vetting, so
// they go once the application reaches an outcome: withdrawn here, and admitted
// or rejected once decisions are made.
func releaseEarlierCopies(ctx context.Context, applicationID int64) ([]int64, error) {
	documents, err := model.Query[models.ApplicationDocument]().WhereEq("application_id", applicationID).
		WhereNotNull("previous_stored_file_id").Get(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(documents))
	for _, d := range documents {
		ids = append(ids, *d.PreviousStoredFileID)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	_, err = model.Query[models.ApplicationDocument]().WhereEq("application_id", applicationID).
		WhereNotNull("previous_stored_file_id").Update(ctx, db.Values{"previous_stored_file_id": nil})

	return ids, err
}
