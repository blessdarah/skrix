package admissions

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

// ApplicationSubject is how audit events name an application.
const ApplicationSubject = "application"

// Application form steps, in the order the applicant fills them.
const (
	StepPersonal  Step = "personal"
	StepChoices   Step = "choices"
	StepExam      Step = "exam"
	StepUploads   Step = "documents"
	StepSubmitted Step = "submit"
)

// Reference lists the form offers. They are kept here so the server checks
// exactly what the page shows.
var (
	Sexes         = []string{"female", "male"}
	Regions       = []string{"adamawa", "centre", "east", "far_north", "littoral", "north", "north_west", "south", "south_west", "west"}
	IDTypes       = []string{"national_id", "passport", "receipt"}
	Relationships = []string{"mother", "father", "guardian", "sibling", "spouse", "other"}
	BacSeries     = []string{"A", "C", "D", "E", "F", "G", "TI"}
	Mentions      = []string{"passable", "assez_bien", "bien", "tres_bien"}
	ALevelGrades  = []string{"A", "B", "C", "D", "E", "O", "F"}
	OLevelGrades  = []string{"A", "B", "C", "D", "E", "U"}
)

// Cameroonian is the nationality that pays national fees and names a region
// of origin.
const Cameroonian = "Cameroonian"

var (
	lastFour = regexp.MustCompile(`^[0-9]{4}$`)
	average  = regexp.MustCompile(`^[0-9]{1,2}([.,][0-9]{1,2})?$`)
)

// FindOwn loads the route's application with what the form shows, and hides
// other people's applications as if they didn't exist.
func FindOwn(r *web.Request) (models.Application, error) {
	id, err := strconv.ParseInt(r.PathValue("application"), 10, 64)
	if err != nil {
		return models.Application{}, auth.DenyAsNotFound()
	}
	application, err := model.Query[models.Application]().
		With("intake.academic_year", "intake.programmes.programme.department.faculty",
			"choices.programme.department.faculty", "documents.stored_file", "fee_payment").
		WhereEq("id", id).WhereEq("user_id", models.CurrentUser(r).ID).First(r)
	if db.IsNotFound(err) {
		return models.Application{}, auth.DenyAsNotFound()
	}

	return application, err
}

// Editable refuses changes once the application is submitted or the intake
// stops taking applications.
func Editable(ctx context.Context, application models.Application) error {
	if application.Status != models.ApplicationDraft {
		return auth.Deny("This application has been submitted and can't change.")
	}
	if application.Intake == nil || !application.Intake.TakingApplications(date.Today(ctx)) {
		return auth.Deny("Applications for this intake are closed.")
	}
	if application.FeePaymentID != nil {
		payment, err := model.Find[models.Payment](ctx, *application.FeePaymentID)
		if err != nil {
			return err
		}
		if payment.Status == models.PaymentPending {
			return auth.Deny("Approve or cancel the payment on your phone first.")
		}
	}

	return nil
}

// Start opens a draft application to an intake taking applications, or
// returns the applicant's existing one.
func Start(r *web.Request, intake models.AdmissionIntake) (models.Application, error) {
	user := models.CurrentUser(r)
	if !intake.TakingApplications(date.Today(r)) {
		return models.Application{}, auth.Deny("This intake isn't taking applications.")
	}
	existing, err := model.Query[models.Application]().
		WhereEq("admission_intake_id", intake.ID).WhereEq("user_id", user.ID).
		WhereNe("status", models.ApplicationWithdrawn).First(r)
	if err == nil {
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.Application{}, err
	}

	application := models.Application{AdmissionIntakeID: intake.ID, UserID: user.ID}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &application); err != nil {
			return err
		}
		number := fmt.Sprintf("APP-%d-%05d", date.Today(ctx).Year, application.ID)
		if err := model.Update(ctx, &application, db.Values{"number": number}); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "application.started", Subject: &audit.Subject{Type: ApplicationSubject, ID: application.ID},
			After: application,
		})
	})

	return application, err
}

// Missing lists what stops the application from being submitted, step by
// step. It expects the intake, choices and documents to be loaded.
func Missing(application models.Application) []Problem {
	var problems []Problem
	add := func(step Step, field, message string) {
		problems = append(problems, Problem{Step: step, Field: field, Message: message})
	}

	if application.DateOfBirth == nil || application.Sex == nil || application.Nationality == nil ||
		application.IDType == nil || application.Address == nil || application.EmergencyName == nil {
		add(StepPersonal, "personal", "Fill in your personal details.")
	}
	if len(application.Choices) == 0 {
		add(StepChoices, "choices", "Choose at least one programme.")
	}
	if application.Exam == nil {
		add(StepExam, "exam", "Enter your exam results.")
	}
	uploaded := map[string]bool{}
	for _, d := range application.Documents {
		uploaded[d.Key] = true
	}
	if application.Intake != nil {
		for _, d := range application.Intake.Documents.V {
			if d.Required && !uploaded[d.Key] {
				add(StepUploads, d.Key, d.Label+" is missing.")
			}
		}
	}

	return problems
}

// CheckChoices refuses programmes outside the intake, repeats, more than
// the intake allows, and concours programmes mixed with on-file ones: a
// concours is a separate application with its own exam.
func CheckChoices(intake models.AdmissionIntake, programmeIDs []int64) (string, string) {
	if len(programmeIDs) == 0 {
		return "choices", "Choose at least one programme."
	}
	if len(programmeIDs) > int(intake.MaxChoices) {
		return "choices", fmt.Sprintf("Choose at most %d programmes.", intake.MaxChoices)
	}
	offered := map[int64]models.IntakeProgramme{}
	for _, p := range intake.Programmes {
		offered[p.ProgrammeID] = p
	}
	seen := map[int64]bool{}
	concours := 0
	for i, id := range programmeIDs {
		field := fmt.Sprintf("choices.%d", i)
		p, ok := offered[id]
		if !ok {
			return field, "This programme doesn't take students in this intake."
		}
		if seen[id] {
			return field, "This programme is already one of your choices."
		}
		seen[id] = true
		if p.Route == models.RouteConcours {
			concours++
		}
	}
	if concours > 0 && concours < len(programmeIDs) {
		return "choices", "A programme chosen by entrance exam can't be combined with programmes chosen on file. Apply for it separately."
	}

	return "", ""
}

// CheckExam returns the first field that is missing or wrong on the result
// slips, or "" when they are complete.
func CheckExam(exam models.ExamResults, today date.Date) (string, string) {
	year := func(field, session string) (string, string) {
		y, err := strconv.Atoi(session)
		if err != nil || y < today.Year-15 || y > today.Year {
			return field, "Choose the year you sat this exam."
		}
		return "", ""
	}
	text := func(field, value, message string) (string, string) {
		if value = strings.TrimSpace(value); value == "" || len(value) > 60 {
			return field, message
		}
		return "", ""
	}
	subjects := func(field string, list []models.Grade, grades []string, most int) (string, string) {
		if len(list) == 0 {
			return field, "Add at least one subject."
		}
		if len(list) > most {
			return field, fmt.Sprintf("Add at most %d subjects.", most)
		}
		seen := map[string]bool{}
		for i, g := range list {
			name := strings.TrimSpace(g.Subject)
			if name == "" || len(name) > 60 || !slices.Contains(grades, g.Grade) {
				return fmt.Sprintf("%s.%d", field, i), "Choose the subject and its grade."
			}
			if seen[strings.ToLower(name)] {
				return fmt.Sprintf("%s.%d", field, i), "This subject is listed twice."
			}
			seen[strings.ToLower(name)] = true
		}
		return "", ""
	}
	first := func(checks ...func() (string, string)) (string, string) {
		for _, check := range checks {
			if field, message := check(); field != "" {
				return field, message
			}
		}
		return "", ""
	}
	a, o := exam.Advanced, exam.Ordinary

	switch exam.Kind {
	case models.ExamGCE:
		return first(
			func() (string, string) { return year("advanced.session", a.Session) },
			func() (string, string) { return text("advanced.centre", a.Centre, "Enter the centre where you sat.") },
			func() (string, string) {
				if !lastFour.MatchString(a.Candidate) {
					return "advanced.candidate", "Enter the last 4 digits of your candidate number."
				}
				return "", ""
			},
			func() (string, string) { return subjects("advanced.subjects", a.Subjects, ALevelGrades, 8) },
			func() (string, string) { return year("ordinary.session", o.Session) },
			func() (string, string) { return text("ordinary.centre", o.Centre, "Enter the centre where you sat.") },
			func() (string, string) { return subjects("ordinary.subjects", o.Subjects, OLevelGrades, 14) },
		)
	case models.ExamBac:
		return first(
			func() (string, string) { return year("advanced.session", a.Session) },
			func() (string, string) { return text("advanced.centre", a.Centre, "Enter the centre where you sat.") },
			func() (string, string) {
				if !slices.Contains(BacSeries, a.Series) {
					return "advanced.series", "Choose your series."
				}
				return "", ""
			},
			func() (string, string) {
				if !lastFour.MatchString(a.Candidate) {
					return "advanced.candidate", "Enter the last 4 digits of your candidate number."
				}
				return "", ""
			},
			func() (string, string) {
				value, err := strconv.ParseFloat(strings.Replace(a.Average, ",", ".", 1), 64)
				if !average.MatchString(a.Average) || err != nil || value < 10 || value > 20 {
					return "advanced.average", "Enter your average out of 20, from 10 to 20."
				}
				return "", ""
			},
			func() (string, string) {
				if !slices.Contains(Mentions, a.Mention) {
					return "advanced.mention", "Choose your mention."
				}
				return "", ""
			},
			func() (string, string) { return year("ordinary.session", o.Session) },
			func() (string, string) { return text("ordinary.centre", o.Centre, "Enter the centre where you sat.") },
			func() (string, string) {
				if !slices.Contains(BacSeries, o.Series) {
					return "ordinary.series", "Choose your Probatoire series."
				}
				return "", ""
			},
		)
	}

	return "kind", "Choose GCE or Baccalauréat."
}

// Submit sends a complete draft to admissions when its intake charges no
// fee; otherwise paying the fee submits it (PayFee).
func Submit(r *web.Request, application models.Application) (models.Application, error) {
	err := db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Application]().With("intake", "choices", "documents").
			WhereEq("id", application.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := Editable(ctx, current); err != nil {
			return err
		}
		if missing := Missing(current); len(missing) > 0 {
			return NotReady{missing[0]}
		}
		if current.Intake.FormFee > 0 {
			return auth.Deny("Pay the application fee to submit.")
		}

		before := current
		if err := model.Update(ctx, &current, db.Values{
			"status": models.ApplicationSubmitted, "submitted_at": date.Now(ctx),
		}); err != nil {
			return err
		}
		application = current

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "application.submitted", Subject: &audit.Subject{Type: ApplicationSubject, ID: current.ID},
			Before: before, After: current,
		})
	})

	return application, err
}
