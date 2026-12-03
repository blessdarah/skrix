package feature_test

import (
	"testing"

	"app/tests"
)

func TestEachPortalRendersItsHomePage(t *testing.T) {
	portals := map[string]string{
		"/staff":   "Staff/Home",
		"/student": "Student/Home",
		"/apply":   "Apply/Home",
	}

	for path, component := range portals {
		t.Run(path, func(t *testing.T) {
			tests.New(t).Get(path).AssertOK().AssertInertia(component)
		})
	}
}
