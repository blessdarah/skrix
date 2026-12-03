package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheSignInPageRenders(t *testing.T) {
	tests.New(t).Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestStaffSignInWithEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"login": {user.Email}, "password": {"password"}}).
		AssertRedirect("/staff").
		AssertAuthenticatedAs(&user)
}

func TestSignInEmailIgnoresCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "ngozi@example.com" })

	client.Post("/login", url.Values{"login": {"Ngozi@Example.com"}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestSignInWithPhoneHoweverItIsWritten(t *testing.T) {
	for _, typed := range []string{"6 77 12 34 56", "677-123-456", "237677123456", "+237 677 12 34 56"} {
		t.Run(typed, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User, func(u *models.User) { u.Phone = new("+237677123456") })

			client.Post("/login", url.Values{"login": {typed}, "password": {"password"}}).AssertAuthenticatedAs(&user)
		})
	}
}

func TestStudentsLandInTheirPortal(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	student := roleNamed(t, client, "student")
	client.Create(factories.RoleAssignment.For("user", user).For("role", student), func(a *models.RoleAssignment) {
		a.ScopeType, a.ScopeID = models.ScopeSelf, nil
	})

	client.Post("/login", url.Values{"login": {user.Email}, "password": {"password"}}).AssertRedirect("/student")
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"login": {user.Email}, "password": {"wrong"}}).AssertInvalid("login").AssertGuest()
}

func TestDeactivatedAccountsCannotSignIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Status = models.UserDeactivated })

	client.Post("/login", url.Values{"login": {user.Email}, "password": {"password"}}).AssertInvalid("login").AssertGuest()
}

func TestDeactivatingAnAccountEndsItsSession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"login": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	if _, err := db.Exec(client.Context(), "update users set status = 'deactivated' where id = ?", user.ID); err != nil {
		t.Fatal(err)
	}

	client.Get("/staff").AssertRedirect("/login")
}

func TestSignInIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	attempt := url.Values{"login": {user.Email}, "password": {"wrong"}}

	for range 5 {
		client.Post("/login", attempt).AssertInvalid("login")
	}

	client.Post("/login", url.Values{"login": {user.Email}, "password": {"password"}}).AssertInvalid("login").AssertGuest()
}

func TestSigningInAndOutIsAudited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"login": {user.Email}, "password": {"password"}})
	client.AssertDatabaseHas("audit_events", db.Values{"actor_id": user.ID, "action": "auth.signed_in"})

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.AssertDatabaseHas("audit_events", db.Values{"actor_id": user.ID, "action": "auth.signed_out"})
}

func TestSignedInUsersSkipTheSignInPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/home")
}
