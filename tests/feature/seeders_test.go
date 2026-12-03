package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheDemoInstitutionSeedsLocally(t *testing.T) {
	client := tests.New(t)

	client.Command("db:seed database").AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"email": "admin@example.com"})
	client.AssertDatabaseHas("faculties", db.Values{"code": "SCI"})
}

func TestTheDemoInstitutionNeverSeedsAServer(t *testing.T) {
	for _, env := range []string{"staging", "production"} {
		t.Run(env, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": env}))

			client.Command("db:seed database --force").AssertSuccessful()

			client.AssertDatabaseMissing("users", db.Values{"email": "admin@example.com"})
		})
	}
}
