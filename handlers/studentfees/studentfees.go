package studentfees

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/calendar"
	"app/holds"
	"app/ledger"
	"app/models"
)

// Index is the signed-in person's own fee statement, with any holds, for the year of their
// latest invoice, or the current year before they have one.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var year *models.AcademicYear
	latest, err := model.Query[models.Invoice]().With("academic_year").
		WhereEq("user_id", user.ID).WhereEq("status", models.InvoiceOpen).OrderByDesc("issued_on").First(r)
	switch {
	case err == nil:
		year = latest.AcademicYear
	case db.IsNotFound(err):
		if year, err = calendar.Current(r); err != nil {
			return web.Fail(err)
		}
	default:
		return web.Fail(err)
	}

	statement := ledger.Statement{Rows: []ledger.Row{}, Receipts: []models.Payment{}}
	if year != nil {
		if statement, err = ledger.For(r, user.ID, year.ID); err != nil {
			return web.Fail(err)
		}
	}

	active, err := holds.Active(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Student/Fees", inertia.Props{
		"year":      year,
		"statement": statement,
		"holds":     active,
	})
}
