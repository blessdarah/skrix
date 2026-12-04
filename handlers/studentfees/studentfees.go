package studentfees

import (
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/calendar"
	"app/holds"
	"app/ledger"
	"app/models"
	"app/payments"
)

// Index is the signed-in person's own fee statement, with any holds. A
// payment named in the query is checked with the provider, so the page can
// follow it until it settles.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	var payment *models.Payment
	lifted := []models.Hold{}
	if id, err := strconv.ParseInt(r.URL.Query().Get("payment"), 10, 64); err == nil {
		found, err := model.Query[models.Payment]().WhereEq("id", id).WhereEq("user_id", user.ID).First(r)
		switch {
		case err == nil:
			checked, err := payments.Check(r, found)
			if err != nil {
				return web.Fail(err)
			}
			payment = &checked
			if checked.Status == models.PaymentSucceeded {
				lifted, err = model.Query[models.Hold]().WhereEq("user_id", user.ID).WhereEq("lift_reason", "Paid").
					Where("lifted_at", ">=", checked.CreatedAt).Get(r)
				if err != nil {
					return web.Fail(err)
				}
			}
		case !db.IsNotFound(err):
			return web.Fail(err)
		}
	}

	props, err := Overview(r)
	if err != nil {
		return web.Fail(err)
	}
	props["payment"] = payment
	props["lifted"] = lifted

	return inertia.Render("Student/Fees", props)
}

// Overview is the statement and holds for the year of the person's latest
// invoice, or the current year before they have one.
func Overview(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	var year *models.AcademicYear
	latest, err := model.Query[models.Invoice]().With("academic_year").
		WhereEq("user_id", user.ID).WhereEq("status", models.InvoiceOpen).OrderByDesc("issued_on").First(r)
	switch {
	case err == nil:
		year = latest.AcademicYear
	case db.IsNotFound(err):
		if year, err = calendar.Current(r); err != nil {
			return nil, err
		}
	default:
		return nil, err
	}

	statement := ledger.Statement{Rows: []ledger.Row{}, Receipts: []models.Payment{}}
	if year != nil {
		if statement, err = ledger.For(r, user.ID, year.ID); err != nil {
			return nil, err
		}
	}

	active, err := holds.Active(r, user.ID)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"year": year, "statement": statement, "holds": active}, nil
}
