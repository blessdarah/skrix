// Package scholarshipnominations puts students forward for an approved
// scholarship scheme, and shows a batch to the Bursar.
package scholarshipnominations

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/models"
	"app/scholarships"
)

// Create lists the students who match the scheme's rules, to pick from.
func Create(r *web.Request) *web.Response {
	scheme, err := scholarships.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := scholarships.MayNominate(r, scheme); err != nil {
		return web.Fail(err)
	}
	candidates, err := scholarships.Candidates(r, scheme)
	if err != nil {
		return web.Fail(err)
	}
	budget, err := scholarships.BudgetOf(r, scheme)
	if err != nil {
		return web.Fail(err)
	}
	active, err := access.Active(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Money/ScholarshipNominate", inertia.Props{
		"scheme":     scheme,
		"candidates": candidates,
		"budget":     budget,
		"role":       active.Role.Name,
	})
}

type Form struct {
	Students []int64 `json:"students"`
	Note     *string `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Students, rule.Required, rule.Min(1), rule.Max(500)),
		rule.Field(&f.Note, rule.Max(2000)),
	)
}

// Store sends the chosen students to the Bursar in one batch.
func Store(r *web.Request) *web.Response {
	scheme, err := scholarships.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := scholarships.MayNominate(r, scheme); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	nomination, err := scholarships.Nominate(r, scheme, form.Students, form.Note)
	if errors.Is(err, scholarships.ErrNotEligible) {
		return web.Invalid("students", "Some of these students don't match the scheme or are already nominated.")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "nominationSent")

	return web.Redirect(scholarships.Link(scheme) + "/nominations/" + strconv.FormatInt(nomination.ID, 10))
}

// Show is one batch: who was nominated, by whom, and the Bursar's decision.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Finance, models.View)); err != nil {
		return web.Fail(err)
	}
	scheme, err := scholarships.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	nomination, err := Find(r, scheme)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &nomination, "nominated_by", "decided_by"); err != nil {
		return web.Fail(err)
	}
	awards, err := scholarships.Awards(r, scheme.ID, &nomination.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(awards) == 0 {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	budget, err := scholarships.BudgetOf(r, scheme)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Money/ScholarshipNomination", inertia.Props{
		"scheme":     scheme,
		"nomination": nomination,
		"awards":     awards,
		"budget":     budget,
		"canDecide":  nomination.Status == models.NominationPending && scholarships.MayDecide(r) == nil,
	})
}

// Find is the scheme's nomination a request's {nomination} path names.
func Find(r *web.Request, scheme models.ScholarshipScheme) (models.ScholarshipNomination, error) {
	id, err := strconv.ParseInt(r.PathValue("nomination"), 10, 64)
	if err != nil {
		return models.ScholarshipNomination{}, &web.Error{Status: http.StatusNotFound}
	}

	return model.Query[models.ScholarshipNomination]().WhereEq("id", id).WhereEq("scholarship_scheme_id", scheme.ID).Sole(r)
}
