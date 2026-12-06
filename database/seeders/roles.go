package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type perms = models.Permissions

// The BRD's "who can do what" matrix. Still to add once decided: Dean of
// Students (D-06), timetable and registry officers.
var roleCatalogue = []models.Role{
	{Key: "vice_chancellor", Name: "Vice-Chancellor", ScopeType: models.ScopeUniversity, Permissions: db.NewJSON(perms{"foundation": "A", "lifecycle": "V", "teaching": "V", "assessment": "V", "finance": "V", "campus": "V", "people": "A"})},
	{Key: "deputy_vc_teaching", Name: "Deputy Vice-Chancellor, teaching", ScopeType: models.ScopeUniversity, Permissions: db.NewJSON(perms{"foundation": "A", "lifecycle": "V", "teaching": "A", "assessment": "A", "campus": "V", "people": "V"})},
	{Key: "registrar", Name: "Registrar", ScopeType: models.ScopeUniversity, Permissions: db.NewJSON(perms{"foundation": "E", "lifecycle": "EAP", "teaching": "V", "assessment": "P", "finance": "V", "campus": "V", "people": "V"})},
	{Key: "director_academic_affairs", Name: "Director of Academic Affairs", ScopeType: models.ScopeUniversity, Permissions: db.NewJSON(perms{"foundation": "E", "lifecycle": "V", "teaching": "EA", "assessment": "EA", "people": "V"})},
	{Key: "bursar", Name: "Bursar", ScopeType: models.ScopeUniversity, Permissions: db.NewJSON(perms{"lifecycle": "V", "finance": "AP", "campus": "V", "people": "V"})},
	{Key: "dean", Name: "Dean / Director", ScopeType: models.ScopeFaculty, Permissions: db.NewJSON(perms{"foundation": "A", "lifecycle": "A", "teaching": "A", "assessment": "A", "finance": "V", "campus": "V", "people": "V"})},
	{Key: "vice_dean_programmes", Name: "Vice-Dean, programmes", ScopeType: models.ScopeFaculty, Permissions: db.NewJSON(perms{"foundation": "E", "lifecycle": "A", "teaching": "EA", "assessment": "A", "finance": "V", "people": "V"})},
	{Key: "head_of_department", Name: "Head of Department", ScopeType: models.ScopeDepartment, Permissions: db.NewJSON(perms{"foundation": "E", "lifecycle": "A", "teaching": "EA", "assessment": "A", "people": "V"})},
	{Key: "course_coordinator", Name: "Course coordinator", ScopeType: models.ScopeCourseOffering, Permissions: db.NewJSON(perms{"foundation": "V", "lifecycle": "V", "teaching": "E", "assessment": "A"})},
	{Key: "lecturer", Name: "Lecturer", ScopeType: models.ScopeCourseOffering, Permissions: db.NewJSON(perms{"foundation": "V", "lifecycle": "V", "teaching": "E", "assessment": "E", "campus": "V", "people": "E"})},
	{Key: "admissions_officer", Name: "Admissions officer", ScopeType: models.ScopeFaculty, Permissions: db.NewJSON(perms{"foundation": "V", "lifecycle": "E", "finance": "V"})},
	{Key: "exams_officer", Name: "Exams officer", ScopeType: models.ScopeFaculty, Permissions: db.NewJSON(perms{"foundation": "V", "lifecycle": "V", "teaching": "V", "assessment": "E"})},
	{Key: "jury_member", Name: "Jury member", ScopeType: models.ScopeSession, SessionRole: true, Permissions: db.NewJSON(perms{"lifecycle": "V", "assessment": "A"})},
	{Key: "cashier", Name: "Cashier / bursary clerk", ScopeType: models.ScopeOffice, Permissions: db.NewJSON(perms{"lifecycle": "V", "finance": "E"})},
	{Key: "hall_warden", Name: "Hall warden", ScopeType: models.ScopeHall, Permissions: db.NewJSON(perms{"lifecycle": "V", "finance": "V", "campus": "EA"})},
	{Key: "librarian", Name: "Librarian", ScopeType: models.ScopeOffice, Permissions: db.NewJSON(perms{"lifecycle": "V", "campus": "EA"})},
	{Key: "medical_officer", Name: "Medical officer, counsellor", ScopeType: models.ScopeOffice, Permissions: db.NewJSON(perms{"campus": "EA"})},
	{Key: "system_administrator", Name: "System administrator", ScopeType: models.ScopeUniversity, Permissions: db.NewJSON(perms{"foundation": "E", "people": "EA"})},
	{Key: "student", Name: "Student", ScopeType: models.ScopeSelf, Permissions: db.NewJSON(perms{"foundation": "V", "lifecycle": "E", "teaching": "E", "assessment": "V", "finance": "E", "campus": "E", "people": "E"})},
	{Key: "applicant", Name: "Applicant", ScopeType: models.ScopeSelf, Permissions: db.NewJSON(perms{"lifecycle": "E"})},
}

// roles keeps the catalogue in step with the matrix; running it again
// updates names and permissions without touching assignments.
func roles(ctx context.Context) error {
	_, err := model.Upsert(ctx, roleCatalogue, []string{"key"}, "name", "scope_type", "permissions", "session_role")

	return err
}
