package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "roles", Run: roles},
	{Name: "database", Run: database},
}

// database gives local development one staff member who holds two roles, to
// try the role switcher, and one student. Both use the password "password".
func database(ctx context.Context) error {
	staff, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.Phone = new("+237677000001")
	})
	if err != nil {
		return err
	}

	for _, grant := range []struct {
		role    string
		scope   models.ScopeType
		scopeID int64
	}{
		{"head_of_department", models.ScopeDepartment, 1},
		{"lecturer", models.ScopeCourseOffering, 1},
	} {
		if err := assign(ctx, staff, grant.role, grant.scope, &grant.scopeID); err != nil {
			return err
		}
	}

	student, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test Student"
		user.Email = "student@example.com"
		user.Phone = new("+237677000002")
	})
	if err != nil {
		return err
	}

	return assign(ctx, student, "student", models.ScopeSelf, nil)
}

func assign(ctx context.Context, user models.User, key string, scope models.ScopeType, scopeID *int64) error {
	role, err := model.Query[models.Role]().WhereEq("key", key).Sole(ctx)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.RoleAssignment{UserID: user.ID, RoleID: role.ID, ScopeType: scope, ScopeID: scopeID})
}
