package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/catalogue"
	"app/models"
)

// demoCatalogue gives the demo a small course bank, a BSc programme with an
// option, and a draft curriculum for next year's intake.
func demoCatalogue(ctx context.Context, computing, maths models.Department, hod models.User, intake int16) error {
	type demoCourse struct {
		department           models.Department
		code, title, titleFr string
		credits              int16
		requires             []string
	}
	courses := map[string]*models.Course{}
	for _, c := range []demoCourse{
		{maths, "MTH201", "Calculus I", "Analyse I", 6, nil},
		{maths, "MTH202", "Linear Algebra", "Algèbre linéaire", 6, nil},
		{computing, "CSC201", "Introduction to Programming", "Introduction à la programmation", 6, nil},
		{computing, "CSC202", "Discrete Structures", "Structures discrètes", 4, []string{"MTH201"}},
		{computing, "CSC203", "Computer Organisation", "Architecture des ordinateurs", 4, nil},
		{computing, "CSC204", "Digital Literacy", "Culture numérique", 2, nil},
		{computing, "CSC301", "Data Structures and Algorithms", "Structures de données et algorithmes", 6, []string{"CSC201", "CSC202"}},
		{computing, "CSC302", "Databases", "Bases de données", 6, []string{"CSC201"}},
		{computing, "CSC303", "Operating Systems", "Systèmes d'exploitation", 6, []string{"CSC203"}},
		{computing, "CSC304", "Web Development", "Développement web", 4, []string{"CSC201"}},
	} {
		course := models.Course{DepartmentID: c.department.ID, Code: c.code, Title: c.title, TitleFr: new(c.titleFr), Credits: c.credits, LectureHours: c.credits * 6, TutorialHours: c.credits * 3, Shared: c.department.ID == maths.ID}
		var prerequisites []catalogue.Prerequisite
		for i, code := range c.requires {
			prerequisites = append(prerequisites, catalogue.Prerequisite{CourseID: courses[code].ID, Alternative: int16(i + 1)})
		}
		if err := catalogue.Save(ctx, &course, prerequisites, nil); err != nil {
			return err
		}
		courses[c.code] = &course
	}

	programme := models.Programme{
		DepartmentID: computing.ID, Code: "BSC-CSC", Name: "BSc Computer Science", NameFr: new("Licence en informatique"),
		Cycle: models.CycleLicence, DurationYears: 3, FirstLevel: 200, ApprovedCap: new(int32(80)),
		EntryRequirements:   new("Two GCE A Level passes, including Mathematics."),
		EntryRequirementsFr: new("Baccalauréat C, D ou E, ou deux GCE A Level dont les mathématiques."),
	}
	if err := model.Create(ctx, &programme); err != nil {
		return err
	}
	software := models.ProgrammeOption{ProgrammeID: programme.ID, Code: "SE", Name: "Software Engineering", NameFr: new("Génie logiciel")}
	if err := model.Create(ctx, &software); err != nil {
		return err
	}

	curriculum := models.Curriculum{ProgrammeID: programme.ID, IntakeYear: intake, Status: models.CurriculumDraft, CreatedByID: hod.ID}
	if err := model.Create(ctx, &curriculum); err != nil {
		return err
	}
	for _, e := range []struct {
		code            string
		level, semester int16
		kind            models.CourseKind
	}{
		{"MTH201", 200, 1, models.CourseCore},
		{"CSC201", 200, 1, models.CourseCore},
		{"CSC203", 200, 1, models.CourseCore},
		{"CSC204", 200, 1, models.CourseElective},
		{"MTH202", 200, 2, models.CourseCore},
		{"CSC202", 200, 2, models.CourseCore},
		{"CSC301", 300, 1, models.CourseCore},
		{"CSC302", 300, 1, models.CourseCore},
		{"CSC303", 300, 2, models.CourseCore},
		{"CSC304", 300, 2, models.CourseElective},
	} {
		entry := models.CurriculumCourse{CurriculumID: curriculum.ID, CourseID: courses[e.code].ID, Level: e.level, Semester: e.semester, Kind: e.kind}
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
	}
	term := models.CurriculumTerm{CurriculumID: curriculum.ID, Level: 200, Semester: 1, MinCredits: 16, MaxCredits: 30}

	return model.Create(ctx, &term)
}
