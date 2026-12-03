package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSessionRolesExpireOnceTheirPeriodEnds(t *testing.T) {
	client := tests.New(t)
	jury := roleNamed(t, client, "jury_member")
	over := client.Create(factories.RoleAssignment.For("role", jury), func(a *models.RoleAssignment) {
		a.StartsAt = client.Now().Add(-48 * time.Hour)
		a.EndsAt = new(client.Now().Add(-time.Hour))
	})
	running := client.Create(factories.RoleAssignment.For("role", jury), func(a *models.RoleAssignment) {
		a.EndsAt = new(client.Now().Add(time.Hour))
	})
	permanent := client.Create(factories.RoleAssignment)

	client.Command("roles:expire").AssertSuccessful().AssertErrorOutputContains("Expired 1 role assignments.")

	client.AssertDatabaseMissing("role_assignments", db.Values{"id": over.ID, "expired_at": nil})
	client.AssertDatabaseHas("role_assignments", db.Values{"id": running.ID, "expired_at": nil})
	client.AssertDatabaseHas("role_assignments", db.Values{"id": permanent.ID, "expired_at": nil})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "access.role_expired", "subject_id": over.ID, "actor_id": nil})
}
