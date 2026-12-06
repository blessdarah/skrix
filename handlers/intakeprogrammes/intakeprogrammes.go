// Package intakeprogrammes sets which programmes take students in a draft
// intake, and how many.
package intakeprogrammes

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/handlers/intakes"
	"app/models"
)

type Entry struct {
	ProgrammeID int64        `json:"programme_id"`
	Places      int32        `json:"places"`
	Route       models.Route `json:"route"`
	ExamOn      *date.Date   `json:"exam_on"`
}

type Form struct {
	Programmes []Entry `json:"programmes"`
}

func (Form) Authorize(r *web.Request) error { return admissions.MaySetUp(r) }

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Programmes, rule.Max(200)))
}

// Update replaces the intake's programmes with the ones sent.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	intake, err := intakes.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if intake.Status != models.IntakeDraft {
		return web.Fail(auth.Deny("Programmes and places are fixed once the intake opens."))
	}

	ids := make([]any, 0, len(form.Programmes))
	seen := map[int64]bool{}
	for i, entry := range form.Programmes {
		field := fmt.Sprintf("programmes.%d", i)
		switch {
		case seen[entry.ProgrammeID]:
			return web.Invalid(field, "A programme is listed twice.")
		case entry.Places < 1 || entry.Places > 5000:
			return web.Invalid(field+".places", "Places must be between 1 and 5,000.")
		case !validRoute(entry.Route):
			return web.Invalid(field+".route", "Choose how this programme picks its students.")
		}
		seen[entry.ProgrammeID] = true
		ids = append(ids, entry.ProgrammeID)
	}
	if len(ids) > 0 {
		found, err := model.Query[models.Programme]().With("department.faculty").WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(found) != len(ids) {
			return web.Invalid("programmes", "A programme chosen is no longer in the catalogue.")
		}
		byID := make(map[int64]models.Programme, len(found))
		for _, p := range found {
			byID[p.ID] = p
		}
		var deans map[int64]string
		for i, entry := range form.Programmes {
			programme := byID[entry.ProgrammeID]
			if !admissions.AboveCap(programme, entry.Places) {
				continue
			}
			if deans == nil {
				if deans, err = admissions.Deans(r); err != nil {
					return web.Fail(err)
				}
			}
			return web.Invalid(fmt.Sprintf("programmes.%d.places", i), admissions.OverCap(programme, entry.Places, deans))
		}
	}

	before := intake.Programmes
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "delete from admission_intake_programmes where admission_intake_id = ?", intake.ID); err != nil {
			return err
		}
		after := make([]models.IntakeProgramme, 0, len(form.Programmes))
		for _, entry := range form.Programmes {
			examOn := entry.ExamOn
			if entry.Route != models.RouteConcours {
				examOn = nil
			}
			row := models.IntakeProgramme{
				AdmissionIntakeID: intake.ID, ProgrammeID: entry.ProgrammeID,
				Places: entry.Places, Route: entry.Route, ExamOn: examOn,
			}
			if err := model.Create(ctx, &row); err != nil {
				return err
			}
			after = append(after, row)
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "admission_intake.programmes_set", Subject: &audit.Subject{Type: admissions.Subject, ID: intake.ID},
			Before: before, After: after,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func validRoute(route models.Route) bool {
	for _, r := range models.Routes {
		if r == route {
			return true
		}
	}

	return false
}
