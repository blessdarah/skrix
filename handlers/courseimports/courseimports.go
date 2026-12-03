// Package courseimports saves the ready rows of a course spreadsheet. Rows
// with problems are left out, as the check showed.
package courseimports

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/catalogue"
	"app/handlers/courseimportchecks"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[courseimportchecks.Spreadsheet]()
	if err != nil {
		return web.Fail(err)
	}

	courses, problems, err := courseimportchecks.Read(r, form.File)
	if errors.Is(err, catalogue.ErrHeader) {
		return web.Invalid("file", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for i := range courses {
			if err := catalogue.SaveDetails(ctx, &courses[i]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Record(r, audit.Entry{Action: "courses.imported", After: map[string]any{"imported": len(courses), "skipped": len(problems)}})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "imported", len(courses))

	return web.RedirectRoute("staff.academics.courses")
}

// Create is the import page: upload a spreadsheet, review its problems, then
// import the rows that are ready.
func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.Enter)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Academics/CourseImport", inertia.Props{})
}
