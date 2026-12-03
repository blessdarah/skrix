package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func roleNamed(t *testing.T, client *laraveltest.Client, key string) models.Role {
	t.Helper()

	role, err := model.Query[models.Role]().WhereEq("key", key).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return role
}

func TestTheRoleCatalogueFollowsTheBRDMatrix(t *testing.T) {
	client := tests.New(t)

	registrar := roleNamed(t, client, "registrar")
	if !registrar.Grants(models.Foundation, models.View) || registrar.Grants(models.CampusLife, models.Enter) {
		t.Error("entering a domain should include seeing it, and nothing more")
	}
	if !registrar.Grants(models.Assessment, models.Publish) || registrar.Grants(models.Assessment, models.Enter) {
		t.Errorf("registrar should publish results without entering them, got %v", registrar.Permissions.V)
	}

	if jury := roleNamed(t, client, "jury_member"); !jury.SessionRole || jury.ScopeType != models.ScopeSession {
		t.Errorf("jury member should be a session role, got %+v", jury)
	}
}

func TestTheFirstCurrentRoleIsActiveByDefault(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.RoleAssignment)
	client.Create(factories.RoleAssignment.For("user", first.User))
	client.Create(factories.RoleAssignment.For("user", first.User), func(a *models.RoleAssignment) {
		a.StartsAt = client.Now().Add(-time.Hour)
		a.EndsAt = new(client.Now().Add(-time.Minute))
	})

	page := client.ActingAs(first.User).Get("/staff")

	if got := page.Prop[int64]("auth.activeRoleId"); got != first.ID {
		t.Errorf("active role = %d, want the first assignment %d", got, first.ID)
	}
	if roles := page.Prop[[]any]("auth.roles"); len(roles) != 2 {
		t.Errorf("got %d current roles, want 2: the ended one is left out", len(roles))
	}
}

func TestSwitchingRoleIsRememberedAndAudited(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.RoleAssignment)
	second := client.Create(factories.RoleAssignment.For("user", first.User))

	client.ActingAs(first.User).WithHeader("Referer", "/staff").
		Put("/active-role", url.Values{"assignment_id": {strconv.FormatInt(second.ID, 10)}}).
		AssertRedirect("/staff")

	if got := client.ActingAs(first.User).Get("/staff").Prop[int64]("auth.activeRoleId"); got != second.ID {
		t.Errorf("active role = %d, want %d", got, second.ID)
	}

	client.AssertDatabaseHas("audit_events", db.Values{
		"actor_id":           first.UserID,
		"action":             "access.role_switched",
		"role_assignment_id": second.ID,
		"subject_id":         second.ID,
	})
}

func TestNobodyCanSwitchToARoleTheyDoNotHold(t *testing.T) {
	client := tests.New(t)
	mine := client.Create(factories.RoleAssignment)
	theirs := client.Create(factories.RoleAssignment)
	ended := client.Create(factories.RoleAssignment.For("user", mine.User), func(a *models.RoleAssignment) {
		a.ExpiredAt = new(client.Now())
	})

	for _, id := range []int64{theirs.ID, ended.ID} {
		client.ActingAs(mine.User).
			Put("/active-role", url.Values{"assignment_id": {strconv.FormatInt(id, 10)}}).
			AssertInvalid("assignment_id")
	}
}

func TestListsAreLimitedToTheActiveScope(t *testing.T) {
	client := tests.New(t)
	department := client.Create(factories.RoleAssignment, func(a *models.RoleAssignment) { a.ScopeID = new(int64(42)) })
	client.Create(factories.RoleAssignment, func(a *models.RoleAssignment) { a.ScopeID = new(int64(7)) })
	columns := access.Columns{models.ScopeDepartment: "scope_id", models.ScopeSelf: "user_id"}

	count := func(active *models.RoleAssignment, columns access.Columns) int {
		t.Helper()
		n, err := model.Query[models.RoleAssignment]().Scope(access.Within[models.RoleAssignment](active, columns)).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	all := count(&models.RoleAssignment{ScopeType: models.ScopeUniversity}, columns)
	if all < 2 {
		t.Errorf("a university role should see every row, saw %d", all)
	}
	if n := count(&department, columns); n != 1 {
		t.Errorf("a department role should see its department's row only, saw %d", n)
	}
	if n := count(&models.RoleAssignment{ScopeType: models.ScopeSelf, UserID: department.UserID}, columns); n != 1 {
		t.Errorf("a student should see only their own rows, saw %d", n)
	}
	if n := count(&models.RoleAssignment{ScopeType: models.ScopeHall, ScopeID: new(int64(1))}, columns); n != 0 {
		t.Errorf("a scope the model can't filter by should see nothing, saw %d", n)
	}
	if n := count(nil, columns); n != 0 {
		t.Errorf("no active role should see nothing, saw %d", n)
	}
}
