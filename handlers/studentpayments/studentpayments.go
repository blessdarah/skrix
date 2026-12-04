// Package studentpayments lets students pay their fees by mobile money.
package studentpayments

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/studentfees"
	"app/ledger"
	"app/models"
	"app/payments"
	"app/support/phone"
)

// Create is the pay page: how much, and which wallet.
func Create(r *web.Request) *web.Response {
	props, err := studentfees.Overview(r)
	if err != nil {
		return web.Fail(err)
	}
	props["phone"] = models.CurrentUser(r).Phone
	props["minimum"] = payments.Minimum

	return inertia.Render("Student/Pay", props)
}

type Form struct {
	Channel models.PaymentChannel `json:"channel"`
	Phone   string                `json:"phone"`
	Amount  int64                 `json:"amount"`
	Purpose string                `json:"purpose"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Channel, rule.Required, rule.In(models.ChannelMTN, models.ChannelOrange)),
		rule.Field(&f.Phone, rule.Required, rule.Max(20)),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Purpose, rule.Max(120)),
	)
}

// Store sends the payment prompt to the phone, then shows the statement
// waiting for it.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	number := phone.Normalize(form.Phone)
	if number == "" {
		return web.Invalid("phone", "Enter a Cameroonian mobile number, such as 6 77 12 34 56.")
	}
	user := models.CurrentUser(r)
	balance, err := ledger.Balance(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.CheckAmount(form.Amount, balance); err != nil {
		return web.Invalid("amount", "Pay from 5,000 XAF up to what is left to pay.")
	}

	payment, err := payments.Pay(r, user.ID, form.Channel, number, form.Amount, form.Purpose)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/student/fees?payment=" + strconv.FormatInt(payment.ID, 10))
}

// Destroy cancels a payment still waiting for the phone.
func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("payment"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	payment, err := model.Query[models.Payment]().WhereEq("id", id).WhereEq("user_id", models.CurrentUser(r).ID).Sole(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := payments.Cancel(r, payment); errors.Is(err, ledger.ErrSettled) {
		return web.Invalid("payment", "This payment is already settled.")
	} else if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/student/fees")
}
