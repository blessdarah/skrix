package factories

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Faculty = factory.New(func(fake *factory.Faker) models.Faculty {
	return models.Faculty{
		Kind: models.KindFaculty,
		Code: strings.ToUpper(fake.Unique().Alphanumeric(6)),
		Name: "Faculty of " + fake.Word(),
	}
})

var Department = factory.New(func(fake *factory.Faker) models.Department {
	return models.Department{
		Code: strings.ToUpper(fake.Unique().Alphanumeric(6)),
		Name: "Department of " + fake.Word(),
	}
}).For("faculty", Faculty)

var AcademicYear = factory.New(func(fake *factory.Faker) models.AcademicYear {
	start := fake.Now().AddDate(0, -2, 0)

	return models.AcademicYear{
		Name:     fake.Unique().Alphanumeric(9),
		StartsOn: date.Of(start),
		EndsOn:   date.Of(start.AddDate(1, 0, 0)),
	}
})

var CalendarWindow = factory.New(func(fake *factory.Faker) models.CalendarWindow {
	return models.CalendarWindow{
		Kind:      models.WindowRegistration,
		ScopeType: models.ScopeUniversity,
		OpensAt:   fake.Now().Add(-24 * time.Hour),
		ClosesAt:  fake.Now().Add(24 * time.Hour),
	}
}).For("academic_year", AcademicYear)

var StoredFile = factory.New(func(fake *factory.Faker) models.StoredFile {
	return models.StoredFile{
		Disk:         "local",
		Path:         "documents/" + fake.Unique().Alphanumeric(12) + ".pdf",
		OriginalName: fake.Word() + ".pdf",
		MimeType:     "application/pdf",
		Size:         1024,
	}
})

var Course = factory.New(func(fake *factory.Faker) models.Course {
	return models.Course{
		Code:    strings.ToUpper(fake.Unique().Alphanumeric(7)),
		Title:   fake.Words(3),
		Credits: int16(fake.Number(2, 6)),
	}
}).For("department", Department)

var Programme = factory.New(func(fake *factory.Faker) models.Programme {
	return models.Programme{
		Code:          strings.ToUpper(fake.Unique().Alphanumeric(7)),
		Name:          "BSc " + fake.Word(),
		Cycle:         models.CycleLicence,
		DurationYears: 3,
		FirstLevel:    200,
	}
}).For("department", Department)

var Curriculum = factory.New(func(fake *factory.Faker) models.Curriculum {
	return models.Curriculum{
		IntakeYear: int16(fake.Number(2027, 2099)),
		Status:     models.CurriculumDraft,
	}
}).For("programme", Programme).For("created_by", User)
