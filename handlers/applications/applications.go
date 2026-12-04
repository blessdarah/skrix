// Package applications is the applicant's own application form.
package applications

import (
	"slices"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
	"app/payments"
)

func path(application models.Application) string {
	return "/apply/applications/" + strconv.FormatInt(application.ID, 10)
}

// Index takes the applicant to their latest application, or offers the
// intakes taking applications today.
func Index(r *web.Request) *web.Response {
	latest, err := model.Query[models.Application]().WhereEq("user_id", models.CurrentUser(r).ID).
		OrderByDesc("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(latest) > 0 {
		return web.Redirect(path(latest[0]))
	}

	open, err := model.Query[models.AdmissionIntake]().
		With("academic_year", "programmes.programme.department.faculty").
		WhereEq("status", models.IntakeOpen).OrderBy("closes_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	today := date.Today(r)
	taking := []models.AdmissionIntake{}
	for _, intake := range open {
		if intake.TakingApplications(today) {
			taking = append(taking, intake)
		}
	}

	return inertia.Render("Apply/Start", inertia.Props{"intakes": taking, "today": today})
}

type NewApplication struct {
	AdmissionIntakeID int64 `json:"admission_intake_id"`
}

func (f *NewApplication) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AdmissionIntakeID, rule.Required, model.Exists[models.AdmissionIntake]("id")),
	)
}

// Store starts a draft application, or reopens the one already started.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewApplication]()
	if err != nil {
		return web.Fail(err)
	}
	intake, err := model.Find[models.AdmissionIntake](r, form.AdmissionIntakeID)
	if err != nil {
		return web.Fail(err)
	}
	application, err := admissions.Start(r, intake)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path(application))
}

// Show is the form: an overview of the steps, and each step in turn.
func Show(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if settled, err := admissions.CheckFee(r, application); err != nil {
		return web.Fail(err)
	} else if settled {
		if application, err = admissions.FindOwn(r); err != nil {
			return web.Fail(err)
		}
	}

	letter, err := admissions.SentLetter(r, application)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Apply/Application", inertia.Props{
		"letter":        letter,
		"application":   application,
		"applicant":     models.CurrentUser(r),
		"problems":      admissions.Missing(application),
		"editable":      admissions.Editable(r, application) == nil,
		"amendable":     admissions.Amendable(r, application) == nil,
		"withdrawable":  slices.Contains(admissions.Withdrawable, application.Status),
		"reapply":       application.Status == models.ApplicationWithdrawn && application.Intake.TakingApplications(date.Today(r)),
		"today":         date.Today(r),
		"promptMinutes": int(payments.Expiry.Minutes()),
		"lists": map[string][]string{
			"sexes": admissions.Sexes, "regions": admissions.Regions, "idTypes": admissions.IDTypes,
			"relationships": admissions.Relationships, "bacSeries": admissions.BacSeries,
			"mentions": admissions.Mentions, "aLevelGrades": admissions.ALevelGrades,
			"oLevelGrades": admissions.OLevelGrades,
		},
	})
}
