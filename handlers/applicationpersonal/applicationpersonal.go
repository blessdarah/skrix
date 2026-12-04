// Package applicationpersonal saves step 1 of the application form.
package applicationpersonal

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/support/phone"
)

type Form struct {
	DateOfBirth           *date.Date `json:"date_of_birth"`
	Sex                   string     `json:"sex"`
	Nationality           string     `json:"nationality"`
	RegionOfOrigin        string     `json:"region_of_origin"`
	TownOfOrigin          string     `json:"town_of_origin"`
	IDType                string     `json:"id_type"`
	IDLast4               string     `json:"id_last4"`
	Address               string     `json:"address"`
	EmergencyName         string     `json:"emergency_name"`
	EmergencyRelationship string     `json:"emergency_relationship"`
	EmergencyPhone        string     `json:"emergency_phone"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DateOfBirth, rule.Required),
		rule.Field(&f.Sex, rule.Required, rule.In(admissions.Sexes...)),
		rule.Field(&f.Nationality, rule.Required, rule.Max(60)),
		rule.Field(&f.TownOfOrigin, rule.Max(80)),
		rule.Field(&f.IDType, rule.Required, rule.In(admissions.IDTypes...)),
		rule.Field(&f.IDLast4, rule.Required, rule.Regex(`^[0-9]{4}$`)),
		rule.Field(&f.Address, rule.Required, rule.Max(160)),
		rule.Field(&f.EmergencyName, rule.Required, rule.Max(120)),
		rule.Field(&f.EmergencyRelationship, rule.Required, rule.In(admissions.Relationships...)),
		rule.Field(&f.EmergencyPhone, rule.Required, rule.Max(20)),
	)
}

// Update saves the applicant's personal details.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.Editable(r, application); err != nil {
		return web.Fail(err)
	}

	today := date.Today(r)
	if !form.DateOfBirth.Before(today.AddDays(-14*365)) || form.DateOfBirth.Before(today.AddDays(-80*365)) {
		return web.Invalid("date_of_birth", "Check your date of birth.")
	}
	var region, town *string
	if form.Nationality == admissions.Cameroonian {
		if !slices.Contains(admissions.Regions, form.RegionOfOrigin) {
			return web.Invalid("region_of_origin", "Choose your region of origin.")
		}
		region = &form.RegionOfOrigin
	}
	if t := strings.TrimSpace(form.TownOfOrigin); t != "" {
		town = &t
	}
	emergency := phone.Normalize(form.EmergencyPhone)
	if emergency == "" {
		return web.Invalid("emergency_phone", "Enter a phone number we can call, such as 6 70 98 76 54.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &application, db.Values{
			"date_of_birth": form.DateOfBirth, "sex": form.Sex, "nationality": strings.TrimSpace(form.Nationality),
			"region_of_origin": region, "town_of_origin": town, "id_type": form.IDType, "id_last4": form.IDLast4,
			"address": strings.TrimSpace(form.Address), "emergency_name": strings.TrimSpace(form.EmergencyName),
			"emergency_relationship": form.EmergencyRelationship, "emergency_phone": emergency,
		}); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "application.personal_saved", Subject: &audit.Subject{Type: admissions.ApplicationSubject, ID: application.ID},
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
