// Package studentbankslips lets students send the bank slip of a payment made
// at the counter, for the bursary to confirm.
package studentbankslips

import (
	"errors"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/studentfees"
	"app/ledger"
	"app/models"
	"app/payments"
)

// Banks are the banks that take fee payments for the university.
var Banks = []string{"Afriland First Bank", "BICEC", "Ecobank", "SCB Cameroun", "Société Générale Cameroun", "UBA Cameroon"}

func Create(r *web.Request) *web.Response {
	props, err := studentfees.Overview(r)
	if err != nil {
		return web.Fail(err)
	}
	props["banks"] = Banks
	props["minimum"] = payments.Minimum

	return inertia.Render("Student/BankSlip", props)
}

type Form struct {
	Slip       *web.Upload `json:"slip"`
	Bank       string      `json:"bank"`
	SlipNumber string      `json:"slip_number"`
	PaidOn     date.Date   `json:"paid_on"`
	Amount     int64       `json:"amount"`
	Purpose    string      `json:"purpose"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Slip, rule.Required, rule.Mimes("pdf", "jpg", "png", "webp"), rule.Max(5120)),
		rule.Field(&f.Bank, rule.Required, rule.In(Banks...)),
		rule.Field(&f.SlipNumber, rule.Required, rule.Max(40)),
		rule.Field(&f.PaidOn, rule.Required, rule.BeforeOrEqual(date.Today(r))),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Purpose, rule.Max(120)),
	), nil
}

// Store keeps the slip and records its payment as waiting for the bursary.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	balance, err := ledger.Balance(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.CheckAmount(form.Amount, balance); err != nil {
		return web.Invalid("amount", "Enter from 5,000 XAF up to what is left to pay.")
	}

	slip, err := payments.Upload(r, user.ID, payments.Slip{
		File: form.Slip, Bank: form.Bank, SlipNumber: form.SlipNumber,
		PaidOn: form.PaidOn, Amount: form.Amount, Purpose: form.Purpose,
	})
	if errors.Is(err, payments.ErrDuplicate) {
		return web.Invalid("slip_number", "This slip was already sent. Each slip can be used once.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/student/fees/slips/" + strconv.FormatInt(slip.ID, 10))
}

func Show(r *web.Request) *web.Response {
	slip, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Student/BankSlipSent", inertia.Props{"slip": slip})
}

// Destroy withdraws a slip still waiting, so the student can send a better
// one.
func Destroy(r *web.Request) *web.Response {
	slip, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.Withdraw(r, slip); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/student/fees/slips/create")
}

func find(r *web.Request) (models.BankSlip, error) {
	id, err := strconv.ParseInt(r.PathValue("slip"), 10, 64)
	if err != nil {
		return models.BankSlip{}, &web.Error{Status: 404}
	}

	return model.Query[models.BankSlip]().With("payment", "stored_file", "reviewed_by").
		WhereEq("id", id).WhereEq("user_id", models.CurrentUser(r).ID).Sole(r)
}
