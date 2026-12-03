package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var FeeStructure = factory.New(func(fake *factory.Faker) models.FeeStructure {
	return models.FeeStructure{
		Code:   strings.ToUpper(fake.Unique().Alphanumeric(6)),
		Name:   "Faculty of " + fake.Word(),
		Status: models.FeeStructureDraft,
	}
}).For("academic_year", AcademicYear).For("created_by", User)
