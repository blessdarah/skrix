// Package applicationpayments lets an applicant pay the application fee by
// mobile money, which submits the application.
package applicationpayments

import (
	"errors"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/ledger"
	"app/models"
	"app/support/phone"
)

type Form struct {
	Channel models.PaymentChannel `json:"channel"`
	Phone   string                `json:"phone"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Channel, rule.Required, rule.In(models.ChannelMTN, models.ChannelOrange)),
		rule.Field(&f.Phone, rule.Required, rule.Max(20)),
	)
}

// Store sends the fee prompt to the phone, then shows the application
// waiting for it.
func Store(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	number := phone.Normalize(form.Phone)
	if number == "" {
		return web.Invalid("phone", "Enter a Cameroonian mobile number, such as 6 77 12 34 56.")
	}

	_, err = admissions.PayFee(r, application, form.Channel, number)
	var notReady admissions.NotReady
	if errors.As(err, &notReady) {
		return web.Invalid(notReady.Field, notReady.Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/apply/applications/" + strconv.FormatInt(application.ID, 10) + "?step=submit")
}

// Destroy cancels a fee prompt still waiting for the phone.
func Destroy(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.CancelFee(r, application); errors.Is(err, ledger.ErrSettled) {
		return web.Invalid("payment", "This payment is already settled.")
	} else if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/apply/applications/" + strconv.FormatInt(application.ID, 10) + "?step=submit")
}
