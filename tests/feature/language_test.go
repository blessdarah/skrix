package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheLocaleDefaultsToEnglish(t *testing.T) {
	client := tests.New(t)

	client.Get("/apply").AssertOK().AssertProp("locale", "en")
}

func TestTheLocaleFollowsTheBrowserLanguage(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept-Language", "fr-CM,fr;q=0.9,en;q=0.8").Get("/apply").AssertProp("locale", "fr")
}

func TestUnsupportedBrowserLanguagesFallBackToEnglish(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept-Language", "de-DE").Get("/apply").AssertProp("locale", "en")
}

func TestChoosingALanguageIsRememberedAndReturnsToThePage(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Referer", "/apply").
		Put("/language", url.Values{"locale": {"fr"}}).
		AssertRedirect("/apply").
		AssertSessionHas("locale", "fr").
		AssertInertia("Apply/Home").
		AssertProp("locale", "fr")
}

func TestTheChosenLanguageWinsOverTheBrowserLanguage(t *testing.T) {
	client := tests.New(t)

	client.WithSession(map[string]any{"locale": "fr"}).
		WithHeader("Accept-Language", "en-US").
		Get("/apply").
		AssertProp("locale", "fr")
}

func TestOnlySupportedLanguagesCanBeChosen(t *testing.T) {
	client := tests.New(t)

	client.Put("/language", url.Values{"locale": {"de"}}).AssertInvalid("locale")
	client.Put("/language", url.Values{}).AssertInvalid("locale")
}

func TestTheAccountLanguageIsUsedAfterSigningIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Locale = "fr" })

	client.ActingAs(&user).WithHeader("Accept-Language", "en-US").Get("/staff").AssertProp("locale", "fr")
}

func TestChoosingALanguageWhileSignedInSavesItToTheAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/language", url.Values{"locale": {"fr"}})

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "locale": "fr"})
}
