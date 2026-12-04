// Package applicationdocuments takes the files for step 4 of the
// application form, one per document the intake asks for.
package applicationdocuments

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/models"
	"app/uploads"
)

type Form struct {
	Key  string      `json:"key"`
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(60)),
		rule.Field(&f.File, rule.Required, rule.Mimes("pdf", "jpg", "jpeg", "png"), rule.Max(2048)),
	)
}

// Store uploads the file for one document, replacing any earlier one. After
// submitting, files can still be replaced until the intake closes, and the
// file it replaced is kept for admissions staff to compare; older copies,
// and any copy replaced in a draft, are deleted.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	submitted := application.Status != models.ApplicationDraft
	if submitted {
		err = admissions.Amendable(r, application)
	} else {
		err = admissions.Editable(r, application)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !slices.ContainsFunc(application.Intake.Documents.V, func(d models.IntakeDocument) bool { return d.Key == form.Key }) {
		return web.Invalid("key", "This intake doesn't ask for that document.")
	}

	file, err := uploads.Store(r, form.File, "applications/"+strconv.FormatInt(application.ID, 10))
	if err != nil {
		return web.Fail(err)
	}
	var unused []int64
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Application]().With("intake", "documents").WhereEq("id", application.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		document := models.ApplicationDocument{ApplicationID: application.ID, Key: form.Key, StoredFileID: file.ID}
		if i := slices.IndexFunc(current.Documents, func(d models.ApplicationDocument) bool { return d.Key == form.Key }); i >= 0 {
			old := current.Documents[i]
			if submitted {
				document.PreviousStoredFileID = &old.StoredFileID
				if old.PreviousStoredFileID != nil {
					unused = append(unused, *old.PreviousStoredFileID)
				}
			} else {
				unused = append(unused, old.StoredFileID)
			}
		}
		if _, err := model.Query[models.ApplicationDocument]().WhereEq("application_id", application.ID).
			WhereEq("key", form.Key).Delete(ctx); err != nil {
			return err
		}
		if err := model.Create(ctx, &document); err != nil {
			return err
		}
		if err := admissions.Settle(ctx, current); err != nil {
			return err
		}

		action := "application.document_uploaded"
		if submitted {
			action = "application.document_replaced"
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: action, Subject: &audit.Subject{Type: admissions.ApplicationSubject, ID: application.ID},
			After: map[string]any{"key": form.Key, "stored_file_id": file.ID},
		})
	})
	if err != nil {
		uploads.Forget(r, file.ID)
		return web.Fail(err)
	}
	for _, id := range unused {
		uploads.Forget(r, id)
	}

	return web.Back()
}

// Destroy takes a document's file off the application.
func Destroy(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.Editable(r, application); err != nil {
		return web.Fail(err)
	}
	id, _ := strconv.ParseInt(r.PathValue("document"), 10, 64)
	index := slices.IndexFunc(application.Documents, func(d models.ApplicationDocument) bool { return d.ID == id })
	if index < 0 {
		return web.Fail(auth.DenyAsNotFound())
	}
	document := application.Documents[index]

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &document); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "application.document_removed", Subject: &audit.Subject{Type: admissions.ApplicationSubject, ID: application.ID},
			Before: map[string]any{"key": document.Key, "stored_file_id": document.StoredFileID},
		})
	})
	if err != nil {
		return web.Fail(err)
	}
	uploads.Forget(r, document.StoredFileID)

	return web.Back()
}
