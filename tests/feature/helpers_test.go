package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

// staffWith creates a user holding one seeded role at a scope.
func staffWith(t *testing.T, client *laraveltest.Client, roleKey string, scope models.ScopeType, scopeID *int64) (models.User, models.RoleAssignment) {
	t.Helper()

	assignment := client.Create(factories.RoleAssignment.For("role", roleNamed(t, client, roleKey)), func(a *models.RoleAssignment) {
		a.ScopeType, a.ScopeID = scope, scopeID
	})

	return *assignment.User, assignment
}
