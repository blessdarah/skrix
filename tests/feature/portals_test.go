package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestEachPortalRendersItsHomePage(t *testing.T) {
	portals := map[string]string{
		"/staff":   "Staff/Home",
		"/student": "Student/Home",
	}

	for path, component := range portals {
		t.Run(path, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)

			client.ActingAs(&user).Get(path).AssertOK().AssertInertia(component)
		})
	}
}

func TestTheApplicantPortalIsPublic(t *testing.T) {
	tests.New(t).Get("/apply").AssertOK().AssertInertia("Apply/Home")
}

func TestGuestsAreSentToSignInFromStaffAndStudentPortals(t *testing.T) {
	for _, path := range []string{"/staff", "/student"} {
		t.Run(path, func(t *testing.T) {
			tests.New(t).Get(path).AssertRedirect("/login")
		})
	}
}
