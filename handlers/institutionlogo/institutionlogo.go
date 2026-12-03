package institutionlogo

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

// The logo is public branding, shown on the sign-in page and documents, so
// it goes on the public disk rather than the private one.
type Logo struct {
	Logo *web.Upload `json:"logo"`
}

func (Logo) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Logo) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Logo, rule.Required, rule.Image, rule.Max(1024)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Logo]()
	if err != nil {
		return web.Fail(err)
	}

	institution, err := models.CurrentInstitution(r)
	if err != nil {
		return web.Fail(err)
	}
	if institution.ID == 0 {
		return web.Invalid("logo", "Save the institution's name first, then add its logo.")
	}

	path, err := form.Logo.Store(r, storage.Use("public"), "branding")
	if err != nil {
		return web.Fail(err)
	}

	previous := institution.LogoPath
	if err := model.Update(r, &institution, db.Values{"logo_path": path}); err != nil {
		return web.Fail(err)
	}
	if previous != nil {
		if err := storage.Use("public").Delete(r, *previous); err != nil {
			return web.Fail(err)
		}
	}

	err = audit.Record(r, audit.Entry{
		Action:  "institution.logo_changed",
		Subject: &audit.Subject{Type: "institution", ID: institution.ID},
		Before:  map[string]any{"logo_path": previous},
		After:   map[string]any{"logo_path": path},
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
