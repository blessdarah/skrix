package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Role = factory.New(func(fake *factory.Faker) models.Role {
	return models.Role{
		Key:         fake.Unique().Slug(),
		Name:        fake.Words(2),
		ScopeType:   models.ScopeDepartment,
		Permissions: db.NewJSON(models.Permissions{models.Teaching: "VEA"}),
	}
})

var RoleAssignment = factory.New(func(fake *factory.Faker) models.RoleAssignment {
	return models.RoleAssignment{
		ScopeType: models.ScopeDepartment,
		ScopeID:   new(int64(fake.Number(1, 100000))),
		StartsAt:  fake.Now().Add(-time.Hour),
	}
}).For("user", User).For("role", Role)
