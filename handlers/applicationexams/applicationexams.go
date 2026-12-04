// Package applicationexams saves step 3 of the application form: the
// results on the applicant's school-leaving slips.
package applicationexams

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/models"
)

// Update saves the results, keeping only what the exam system uses.
func Update(r *web.Request) *web.Response {
	exam, err := r.Validate[models.ExamResults]()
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
	if field, message := admissions.CheckExam(exam, date.Today(r)); field != "" {
		return web.Invalid(field, message)
	}

	clean := models.ExamResults{Kind: exam.Kind, Advanced: tidy(exam.Advanced), Ordinary: tidy(exam.Ordinary)}
	if exam.Kind == models.ExamGCE {
		clean.Advanced.Series, clean.Advanced.Average, clean.Advanced.Mention = "", "", ""
		clean.Ordinary.Series, clean.Ordinary.Candidate = "", ""
	} else {
		clean.Advanced.Subjects, clean.Ordinary.Subjects = nil, nil
		clean.Advanced.Average = strings.Replace(clean.Advanced.Average, ",", ".", 1)
		clean.Ordinary.Candidate = ""
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &application, db.Values{"exam": db.NewJSON(clean)}); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "application.exam_saved", Subject: &audit.Subject{Type: admissions.ApplicationSubject, ID: application.ID},
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func tidy(s models.Sitting) models.Sitting {
	s.Centre = strings.TrimSpace(s.Centre)
	for i := range s.Subjects {
		s.Subjects[i].Subject = strings.TrimSpace(s.Subjects[i].Subject)
	}

	return s
}
