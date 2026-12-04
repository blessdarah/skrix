package admissions

import (
	"context"
	"maps"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

// Reviewable is every status in which admissions staff check documents.
var Reviewable = []models.ApplicationStatus{
	models.ApplicationSubmitted, models.ApplicationInVetting, models.ApplicationNeedsInfo,
}

// Find loads the route's application with everything its record shows, for
// admissions staff, and hides applications beyond the active role's reach
// as if they didn't exist.
func Find(r *web.Request) (models.Application, error) {
	id, err := strconv.ParseInt(r.PathValue("application"), 10, 64)
	if err != nil {
		return models.Application{}, auth.DenyAsNotFound()
	}
	visible, err := VisibleApplications(r)
	if err != nil {
		return models.Application{}, err
	}
	application, err := model.Query[models.Application]().Scope(visible).
		With("user", "intake.academic_year", "choices.programme.department.faculty", "fee_payment",
			"documents.stored_file", "documents.previous_stored_file", "documents.reviewed_by").
		WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return models.Application{}, auth.DenyAsNotFound()
	}

	return application, err
}

// VerifyDocument marks a document as checked. Once every document the intake
// asks for is verified the application moves on to vetting.
func VerifyDocument(r *web.Request, application models.Application, documentID int64) error {
	return review(r, application, documentID, "application.document_verified", func(ctx context.Context, document *models.ApplicationDocument) error {
		if document.Status == models.DocumentVerified {
			return auth.Deny("This document is already verified.")
		}

		return model.Update(ctx, document, db.Values{
			"status": models.DocumentVerified, "note": nil, "due_on": nil,
			"reviewed_by_id": models.CurrentUser(r).ID, "reviewed_at": date.Now(ctx),
		})
	})
}

// RequestCopy asks the applicant for a clearer copy of a document by a date
// before applications close, and holds the application until it comes.
func RequestCopy(r *web.Request, application models.Application, documentID int64, note string, dueOn date.Date) error {
	if !dueOn.After(date.Today(r)) {
		return &web.InputError{Fields: validation.Errors{{Field: "due_on", Messages: []string{"Give the applicant at least a day."}}}}
	}
	if closes := application.Intake.ClosesOn; closes != nil && dueOn.After(*closes) {
		return &web.InputError{Fields: validation.Errors{{Field: "due_on", Messages: []string{"Ask for it by the day applications close, " + closes.String() + "."}}}}
	}

	return review(r, application, documentID, "application.document_requested", func(ctx context.Context, document *models.ApplicationDocument) error {
		return model.Update(ctx, document, db.Values{
			"status": models.DocumentRejected, "note": note, "due_on": dueOn,
			"reviewed_by_id": models.CurrentUser(r).ID, "reviewed_at": date.Now(ctx),
		})
	})
}

func review(r *web.Request, application models.Application, documentID int64, action string, change func(context.Context, *models.ApplicationDocument) error) error {
	return db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Application]().With("intake").WhereEq("id", application.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if !slices.Contains(Reviewable, current.Status) {
			return auth.Deny("This application isn't waiting for its documents to be checked.")
		}
		if list, err := frozen(ctx, current.AdmissionIntakeID, []models.Application{current}, nil); err != nil {
			return err
		} else if list != nil {
			return auth.Deny(frozenReason(*list))
		}
		document, err := model.Query[models.ApplicationDocument]().WhereEq("id", documentID).WhereEq("application_id", current.ID).First(ctx)
		if db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		} else if err != nil {
			return err
		}
		before := document
		if err := change(ctx, &document); err != nil {
			return err
		}
		if err := Settle(ctx, current); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: action, Subject: &audit.Subject{Type: ApplicationSubject, ID: current.ID},
			Before: before, After: document,
		})
	})
}

// Settle moves an application under review to match its documents: waiting
// on the applicant while a copy is requested, in vetting once every document
// is verified, and submitted otherwise. The application must be locked and
// loaded with its intake.
func Settle(ctx context.Context, application models.Application) error {
	if !slices.Contains(Reviewable, application.Status) {
		return nil
	}
	documents, err := model.Query[models.ApplicationDocument]().WhereEq("application_id", application.ID).Get(ctx)
	if err != nil {
		return err
	}

	status := models.ApplicationInVetting
	for _, asked := range application.Intake.Documents.V {
		i := slices.IndexFunc(documents, func(d models.ApplicationDocument) bool { return d.Key == asked.Key })
		if i < 0 {
			if asked.Required {
				status = models.ApplicationSubmitted
			}
			continue
		}
		if documents[i].Status != models.DocumentVerified {
			status = models.ApplicationSubmitted
		}
	}
	if slices.ContainsFunc(documents, func(d models.ApplicationDocument) bool { return d.Status == models.DocumentRejected }) {
		status = models.ApplicationNeedsInfo
	}
	values := db.Values{"status": status}
	if status != models.ApplicationInVetting && application.Decision != nil && *application.Decision != models.DecisionNotAdmitted {
		// A shortlist or waitlist rests on verified documents, so an
		// application that loses them goes back to the queue.
		maps.Copy(values, undecided())
	} else if status == application.Status {
		return nil
	}

	return model.Update(ctx, &application, values)
}
