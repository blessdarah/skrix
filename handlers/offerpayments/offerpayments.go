// Package offerpayments accepts an offer by paying the acceptance fee by
// mobile money.
package offerpayments

import (
	"errors"
	"strconv"

	"go.laravel.com/auth"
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

// Store sends the acceptance fee prompt to the phone, then shows the offer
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
	if err := admissions.PayOffer(r, application, form.Channel, number); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path(application))
}

// Destroy cancels an acceptance fee prompt still waiting for the phone.
func Destroy(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	offer, err := admissions.OfferOf(r, application.ID)
	if err != nil {
		return web.Fail(err)
	}
	if offer == nil {
		return web.Fail(auth.DenyAsNotFound())
	}
	if err := admissions.CancelOfferPayment(r, *offer); errors.Is(err, ledger.ErrSettled) {
		return web.Invalid("payment", "This payment is already settled.")
	} else if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path(application))
}

func path(application models.Application) string {
	return "/apply/applications/" + strconv.FormatInt(application.ID, 10) + "/offer"
}
