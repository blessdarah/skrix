package seeders

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/admissions"
	"app/database/factories"
	"app/models"
)

// Every demo account uses the password "password".
type demoPerson struct {
	name, email, phone string
}

func demoInstitution(ctx context.Context) error {
	institution := models.Institution{Name: "Demo University", ShortName: "DU"}
	if err := model.Create(ctx, &institution); err != nil {
		return err
	}

	campus := models.Campus{Code: "A", Name: "Main campus", City: new("Buea")}
	if err := model.Create(ctx, &campus); err != nil {
		return err
	}

	science := models.Faculty{Kind: models.KindFaculty, Code: "SCI", Name: "Faculty of Science", NameFr: new("Faculté des sciences"), CampusID: &campus.ID}
	if err := model.Create(ctx, &science); err != nil {
		return err
	}
	computing := models.Department{FacultyID: science.ID, Code: "CSC", Name: "Computer Science", NameFr: new("Informatique")}
	maths := models.Department{FacultyID: science.ID, Code: "MTH", Name: "Mathematics", NameFr: new("Mathématiques")}
	for _, d := range []*models.Department{&computing, &maths} {
		if err := model.Create(ctx, d); err != nil {
			return err
		}
	}

	people := map[string]models.User{}
	for key, p := range map[string]demoPerson{
		"admin":     {"Amina Njoya", "admin@example.com", "+237677000010"},
		"registrar": {"Paul Ekane", "registrar@example.com", "+237677000011"},
		"officer":   {"Che Divine Neba", "officer@example.com", "+237677000017"},
		"dean":      {"Grace Fon", "dean@example.com", "+237677000012"},
		"hodCsc":    {"Test User", "test@example.com", "+237677000001"},
		"hodMth":    {"Samuel Tabi", "maths@example.com", "+237677000013"},
		"lecturer":  {"Clarisse Mbah", "lecturer@example.com", "+237677000014"},
		"student":   {"Test Student", "student@example.com", "+237677000002"},
		"bursar":    {"Ngum Comfort Bih", "bursar@example.com", "+237677000015"},
		"vc":        {"Ebai Rose Mbi", "vc@example.com", "+237677000016"},
		"applicant": {"Achu Melvis Bih", "applicant@example.com", "+237677123456"},
	} {
		user, err := factories.User.Create(ctx, func(u *models.User) {
			u.Name, u.Email, u.Phone = p.name, p.email, new(p.phone)
		})
		if err != nil {
			return err
		}
		people[key] = user
	}

	grants := []struct {
		person, role string
		scope        models.ScopeType
		scopeID      *int64
	}{
		{"admin", "system_administrator", models.ScopeUniversity, nil},
		{"registrar", "registrar", models.ScopeUniversity, nil},
		{"officer", "admissions_officer", models.ScopeFaculty, &science.ID},
		{"bursar", "bursar", models.ScopeUniversity, nil},
		{"vc", "vice_chancellor", models.ScopeUniversity, nil},
		{"hodCsc", "lecturer", models.ScopeCourseOffering, new(int64(1))},
		{"lecturer", "lecturer", models.ScopeCourseOffering, new(int64(2))},
		{"student", "student", models.ScopeSelf, nil},
		{"applicant", "applicant", models.ScopeSelf, nil},
	}
	for _, g := range grants {
		if err := assign(ctx, people[g.person], g.role, g.scope, g.scopeID); err != nil {
			return err
		}
	}

	for _, a := range []struct {
		person, role string
		scope        models.ScopeType
		unit         int64
	}{
		{"dean", "dean", models.ScopeFaculty, science.ID},
		{"hodCsc", "head_of_department", models.ScopeDepartment, computing.ID},
		{"hodMth", "head_of_department", models.ScopeDepartment, maths.ID},
	} {
		if _, _, err := access.Appoint(ctx, people[a.person], a.role, a.scope, a.unit); err != nil {
			return err
		}
	}

	if err := demoCatalogue(ctx, computing, maths, people["hodCsc"], int16(time.Now().Year()+1)); err != nil {
		return err
	}

	if err := demoCalendar(ctx, science.ID); err != nil {
		return err
	}

	if err := demoFees(ctx, science.ID, people["student"], people["bursar"]); err != nil {
		return err
	}

	return demoIntake(ctx, people["registrar"])
}

// demoIntake opens a January intake for the current year, taking
// applications from a few days ago for a month, so the applicant can apply.
func demoIntake(ctx context.Context, registrar models.User) error {
	year, err := model.Query[models.AcademicYear]().WhereEq("is_current", true).Sole(ctx)
	if err != nil {
		return err
	}
	programmes, err := model.Query[models.Programme]().OrderBy("code").Get(ctx)
	if err != nil {
		return err
	}
	today := date.Today(ctx)
	opens, closes := today.AddDays(-5), today.AddDays(30)
	lists, letters, accept := closes.AddDays(14), closes.AddDays(21), closes.AddDays(35)
	now := date.Now(ctx)
	intake := models.AdmissionIntake{
		AcademicYearID: year.ID, Code: admissions.Code(year, "January intake"), Name: "January intake",
		NameFr: new("Session de janvier"), Status: models.IntakeOpen, OpensOn: &opens, ClosesOn: &closes,
		ListDueOn: &lists, LettersBy: &letters, AcceptBy: &accept, MaxChoices: 3, FormFee: 10000,
		AcceptanceFee: 50000, Documents: db.NewJSON(slices.Clone(admissions.DefaultDocuments)),
		CreatedByID: registrar.ID, OpenedByID: &registrar.ID, OpenedAt: &now,
	}
	if err := model.Create(ctx, &intake); err != nil {
		return err
	}
	for i, p := range programmes {
		offer := models.IntakeProgramme{AdmissionIntakeID: intake.ID, ProgrammeID: p.ID, Places: int32(60 - 20*min(i, 2)), Route: models.RouteOnFile}
		if err := model.Create(ctx, &offer); err != nil {
			return err
		}
	}

	return nil
}

// demoCalendar places the current year around today, so some windows are
// open and some closed whenever the demo is seeded.
func demoCalendar(ctx context.Context, facultyID int64) error {
	now := date.Now(ctx)
	start := time.Date(now.Year(), time.October, 1, 0, 0, 0, 0, time.UTC)
	if now.Before(start) {
		start = start.AddDate(-1, 0, 0)
	}

	year := models.AcademicYear{
		Name:      start.Format("2006") + "/" + start.AddDate(1, 0, 0).Format("06"),
		StartsOn:  date.Of(start),
		EndsOn:    date.Of(start.AddDate(0, 10, -1)),
		IsCurrent: true,
	}
	if err := model.Create(ctx, &year); err != nil {
		return err
	}

	first := models.Semester{AcademicYearID: year.ID, Number: 1, Name: "First semester", StartsOn: date.Of(start), EndsOn: date.Of(start.AddDate(0, 4, -1))}
	second := models.Semester{AcademicYearID: year.ID, Number: 2, Name: "Second semester", StartsOn: date.Of(start.AddDate(0, 4, 0)), EndsOn: date.Of(start.AddDate(0, 10, -1))}
	for _, s := range []*models.Semester{&first, &second} {
		if err := model.Create(ctx, s); err != nil {
			return err
		}
	}

	day := 24 * time.Hour
	windows := []models.CalendarWindow{
		{Kind: models.WindowRegistration, SemesterID: &first.ID, OpensAt: now.Add(-7 * day), ClosesAt: now.Add(14 * day)},
		{Kind: models.WindowAddDrop, SemesterID: &first.ID, OpensAt: now.Add(7 * day), ClosesAt: now.Add(21 * day)},
		{Kind: models.WindowMarksEntry, SemesterID: &first.ID, ScopeType: models.ScopeFaculty, ScopeID: &facultyID, OpensAt: now.Add(60 * day), ClosesAt: now.Add(75 * day)},
		{Kind: models.WindowAdmission, OpensAt: now.Add(-60 * day), ClosesAt: now.Add(-10 * day)},
	}
	for _, w := range windows {
		w.AcademicYearID = year.ID
		if w.ScopeType == "" {
			w.ScopeType = models.ScopeUniversity
		}
		if err := model.Create(ctx, &w); err != nil {
			return err
		}
	}

	return nil
}

func assign(ctx context.Context, user models.User, key string, scope models.ScopeType, scopeID *int64) error {
	role, err := model.Query[models.Role]().WhereEq("key", key).Sole(ctx)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.RoleAssignment{UserID: user.ID, RoleID: role.ID, ScopeType: scope, ScopeID: scopeID})
}
