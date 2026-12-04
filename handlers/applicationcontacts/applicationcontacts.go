// Package applicationcontacts lets an applicant keep their address and
// emergency contact current after submitting, until the intake closes.
package applicationcontacts

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/support/phone"
)

type Form struct {
	Address               string `json:"address"`
	EmergencyName         string `json:"emergency_name"`
	EmergencyRelationship string `json:"emergency_relationship"`
	EmergencyPhone        string `json:"emergency_phone"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Address, rule.Required, rule.Max(160)),
		rule.Field(&f.EmergencyName, rule.Required, rule.Max(120)),
		rule.Field(&f.EmergencyRelationship, rule.Required, rule.In(admissions.Relationships...)),
		rule.Field(&f.EmergencyPhone, rule.Required, rule.Max(20)),
	)
}

// Update saves the contact details of a submitted application.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.Amendable(r, application); err != nil {
		return web.Fail(err)
	}
	emergency := phone.Normalize(form.EmergencyPhone)
	if emergency == "" {
		return web.Invalid("emergency_phone", "Enter a phone number we can call, such as 6 70 98 76 54.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &application, db.Values{
			"address": strings.TrimSpace(form.Address), "emergency_name": strings.TrimSpace(form.EmergencyName),
			"emergency_relationship": form.EmergencyRelationship, "emergency_phone": emergency,
		}); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "application.contact_updated", Subject: &audit.Subject{Type: admissions.ApplicationSubject, ID: application.ID},
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "contactSaved")

	return web.Back()
}
