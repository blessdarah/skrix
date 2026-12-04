// Package admissiondecisions records admissions officers' decisions on
// applications in the review queue.
package admissiondecisions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

type Form struct {
	Intake       int64           `json:"intake"`
	Applications []int64         `json:"applications"`
	Decision     models.Decision `json:"decision"`
	ProgrammeID  *int64          `json:"programme_id"`
	Note         string          `json:"note"`
}

func (Form) Authorize(r *web.Request) error { return admissions.MayManage(r) }

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Intake, rule.Required, model.Exists[models.AdmissionIntake]("id")),
		rule.Field(&f.Applications, rule.Required, rule.Max(100)),
		rule.Field(&f.Decision, rule.Required, rule.In(models.DecisionShortlisted, models.DecisionWaitlisted, models.DecisionNotAdmitted)),
		rule.Field(&f.Note, rule.Max(300)),
	)
}

// Store decides one or more applications at once.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	err = admissions.Decide(r, admissions.Verdict{
		IntakeID: form.Intake, Applications: form.Applications, Decision: form.Decision,
		ProgrammeID: form.ProgrammeID, Note: form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "decided."+string(form.Decision))

	return web.Back()
}

// Destroy takes the decision off an application, putting it back in the
// queue.
func Destroy(r *web.Request) *web.Response {
	application, err := admissions.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.MayManage(r); err != nil {
		return web.Fail(err)
	}
	if err := admissions.Reconsider(r, application); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "reconsidered")

	return web.Back()
}
