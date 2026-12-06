// Package admissions runs admissions campaigns: an intake is set up as a
// draft, opened to applicants, and closed when its dates end.
package admissions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

// Subject is how audit events name an intake.
const Subject = "admission_intake"

// MayManage allows admissions work on applications, decisions, offers and
// requests: the Registrar and university-wide lifecycle editors everywhere,
// and a faculty's admissions officer within that faculty. Each record is
// still looked up within the active role's reach.
func MayManage(r *web.Request) error {
	if MaySetUp(r) == nil {
		return nil
	}

	return auth.Authorize(r, func(*models.User) error {
		active, err := access.Active(r)
		if err != nil {
			return err
		}

		return auth.Allow(active != nil && active.ScopeType == models.ScopeFaculty && active.Role != nil && active.Role.Grants(models.Lifecycle, models.Enter))
	})
}

// MaySetUp allows those who set up and open intakes, which take students
// into every faculty at once: the Registrar and other university-wide
// lifecycle editors, never a faculty's admissions officer.
func MaySetUp(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Lifecycle, models.Enter))
}

// MayView adds Deans and others who approve lifecycle records, who follow
// the intakes their faculty takes part in. Applicant files hold personal
// data, so nobody else sees admissions.
func MayView(r *web.Request) error {
	if MayManage(r) == nil {
		return nil
	}

	return auth.Authorize(r, access.Can(r, models.Lifecycle, models.Approve))
}

// DefaultDocuments are what a new intake asks applicants for.
var DefaultDocuments = []models.IntakeDocument{
	{Key: "birth_certificate", Label: "Birth certificate", LabelFr: "Acte de naissance", Required: true},
	{Key: "advanced_results", Label: "GCE A Level slip or BAC relevé", LabelFr: "Relevé du GCE A Level ou du BAC", Required: true},
	{Key: "ordinary_results", Label: "GCE O Level or Probatoire", LabelFr: "GCE O Level ou Probatoire", Required: true},
	{Key: "identity", Label: "National ID card or passport", LabelFr: "Carte nationale d'identité ou passeport", Required: true},
	{Key: "photo", Label: "Passport photo", LabelFr: "Photo d'identité", Required: true},
	{Key: "medical", Label: "Medical certificate", LabelFr: "Certificat médical", Required: true},
}

var nonAlnum = regexp.MustCompile(`[^A-Z0-9]+`)

// Code names an intake from its year and name: "Main intake" in 2026/27 is
// INT-2627-MAIN.
func Code(year models.AcademicYear, name string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, year.Name)
	if len(digits) >= 6 {
		digits = digits[2:4] + digits[len(digits)-2:]
	}
	words := []string{}
	for _, word := range strings.Fields(nonAlnum.ReplaceAllString(strings.ToUpper(name), " ")) {
		if word != "INTAKE" {
			words = append(words, word)
		}
	}
	suffix := strings.Join(words, "-")
	if suffix == "" {
		suffix = "MAIN"
	}
	if len(suffix) > 12 {
		suffix = strings.Trim(suffix[:12], "-")
	}

	return "INT-" + digits + "-" + suffix
}

// UniqueCode is Code with a number added when another intake has it.
func UniqueCode(ctx context.Context, year models.AcademicYear, name string) (string, error) {
	base := Code(year, name)
	code := base
	for n := 2; ; n++ {
		taken, err := model.Query[models.AdmissionIntake]().WhereEq("code", code).Exists(ctx)
		if err != nil || !taken {
			return code, err
		}
		code = fmt.Sprintf("%s-%d", base, n)
	}
}

// Window is the year's university-wide admission window, which a new
// intake's dates start from.
func Window(ctx context.Context, yearID int64) (*models.CalendarWindow, error) {
	window, err := model.Query[models.CalendarWindow]().WhereEq("academic_year_id", yearID).
		WhereEq("kind", models.WindowAdmission).WhereEq("scope_type", models.ScopeUniversity).OrderBy("opens_at").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &window, err
}

// Step is one part of setting an intake up.
type Step string

const (
	StepDates      Step = "dates"
	StepProgrammes Step = "programmes"
	StepFee        Step = "fee"
	StepDocuments  Step = "documents"
)

// Problem is something to fix before an intake can open, or, as a warning,
// something worth a look that doesn't stop it.
type Problem struct {
	Step    Step   `json:"step"`
	Field   string `json:"field"`
	Message string `json:"message"`
	Warning bool   `json:"warning"`
}

// Check lists what stops an intake from opening on the day given. It expects
// the intake's programmes to be loaded.
func Check(intake models.AdmissionIntake, today date.Date) []Problem {
	var problems []Problem
	add := func(step Step, field, message string) {
		problems = append(problems, Problem{Step: step, Field: field, Message: message})
	}

	switch {
	case intake.OpensOn == nil || intake.ClosesOn == nil:
		add(StepDates, "opens_on", "Set when applications open and close.")
	case !intake.OpensOn.Before(*intake.ClosesOn):
		add(StepDates, "closes_on", "Applications must close after they open.")
	case intake.ClosesOn.Before(today):
		add(StepDates, "closes_on", "Applications can't close on a day that has already passed.")
	}
	order := []struct {
		field string
		day   *date.Date
		label string
	}{
		{"closes_on", intake.ClosesOn, "applications close"},
		{"list_due_on", intake.ListDueOn, "the admission list is due"},
		{"letters_by", intake.LettersBy, "letters go out"},
		{"accept_by", intake.AcceptBy, "offers must be accepted"},
	}
	var previous *date.Date
	previousLabel := ""
	for _, step := range order {
		if step.day == nil {
			continue
		}
		if previous != nil && step.day.Before(*previous) {
			add(StepDates, step.field, fmt.Sprintf("The day %s can't be before the day %s.", step.label, previousLabel))
		}
		previous, previousLabel = step.day, step.label
	}

	if len(intake.Programmes) == 0 {
		add(StepProgrammes, "programmes", "Choose at least one programme that takes students.")
	}
	for _, p := range intake.Programmes {
		if p.Route == models.RouteConcours && p.ExamOn == nil {
			name := ""
			if p.Programme != nil {
				name = p.Programme.Code + ": "
			}
			add(StepProgrammes, "programmes", name+"set the day of the entrance exam.")
		}
		if p.Programme != nil && AboveCap(*p.Programme, p.Places) {
			add(StepProgrammes, "programmes", fmt.Sprintf("%s: %d places is above the approved cap of %d.", p.Programme.Code, p.Places, *p.Programme.ApprovedCap))
		}
	}

	documents := intake.Documents.V
	if len(documents) == 0 {
		add(StepDocuments, "documents", "Ask for at least one document.")
	}
	for _, d := range documents {
		if strings.TrimSpace(d.LabelFr) == "" {
			problems = append(problems, Problem{Step: StepDocuments, Field: "documents", Warning: true,
				Message: fmt.Sprintf("%q has no French label; French-speaking applicants will see the English one.", d.Label)})
		}
	}

	return problems
}

// NotReady is the first problem that stopped an intake from opening.
type NotReady struct{ Problem }

func (e NotReady) Error() string { return "admissions: " + e.Message }

// Blocking keeps the problems that stop an intake from opening.
func Blocking(problems []Problem) []Problem {
	var blocking []Problem
	for _, p := range problems {
		if !p.Warning {
			blocking = append(blocking, p)
		}
	}

	return blocking
}

// Open puts a draft intake live: applicants can apply from its opening day.
func Open(r *web.Request, intake models.AdmissionIntake) (models.AdmissionIntake, error) {
	err := db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.AdmissionIntake]().With("programmes.programme").
			WhereEq("id", intake.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.IntakeDraft {
			return auth.Deny("This intake is already open.")
		}
		if problems := Blocking(Check(current, date.Today(ctx))); len(problems) > 0 {
			return NotReady{problems[0]}
		}

		before := current
		user := models.CurrentUser(tx)
		if err := model.Update(ctx, &current, db.Values{
			"status": models.IntakeOpen, "opened_by_id": user.ID, "opened_at": date.Now(ctx),
		}); err != nil {
			return err
		}
		intake = current

		return audit.Record(tx, audit.Entry{
			Action: "admission_intake.opened", Subject: &audit.Subject{Type: Subject, ID: current.ID},
			Before: before, After: current,
		})
	})

	return intake, err
}

// Close stops an open intake taking applications. by is nil when the
// intake's closing day passed.
func Close(ctx context.Context, intake models.AdmissionIntake, by *web.Request) (models.AdmissionIntake, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.AdmissionIntake]().WhereEq("id", intake.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.IntakeOpen {
			return auth.Deny("Only an open intake can be closed.")
		}

		before := current
		if err := model.Update(ctx, &current, db.Values{"status": models.IntakeClosed, "closed_at": date.Now(ctx)}); err != nil {
			return err
		}
		intake = current
		entry := audit.Entry{
			Action: "admission_intake.closed", Subject: &audit.Subject{Type: Subject, ID: current.ID},
			Before: before, After: current,
		}
		if by != nil {
			return audit.Record(by.WithContext(ctx), entry)
		}

		return audit.System(ctx, entry)
	})

	return intake, err
}

// Sweep closes the open intakes whose closing day has passed.
func Sweep(ctx context.Context) (int, error) {
	closed := 0
	var failed []error
	due := model.Query[models.AdmissionIntake]().WhereEq("status", models.IntakeOpen).
		Where("closes_on", "<", date.Today(ctx))
	for intake, err := range due.LazyByID(ctx, 100) {
		if err != nil {
			return closed, errors.Join(append(failed, err)...)
		}
		if _, err := Close(ctx, intake, nil); err != nil {
			slog.ErrorContext(ctx, "admissions: couldn't close an intake", "intake_id", intake.ID, "error", err)
			failed = append(failed, fmt.Errorf("intake %d: %w", intake.ID, err))
			continue
		}
		closed++
	}

	return closed, errors.Join(failed...)
}
