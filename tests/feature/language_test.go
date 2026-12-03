package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestTheLocaleDefaultsToEnglish(t *testing.T) {
	client := tests.New(t)

	client.Get("/staff").AssertOK().AssertProp("locale", "en")
}

func TestTheLocaleFollowsTheBrowserLanguage(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept-Language", "fr-CM,fr;q=0.9,en;q=0.8").Get("/staff").AssertProp("locale", "fr")
}

func TestUnsupportedBrowserLanguagesFallBackToEnglish(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept-Language", "de-DE").Get("/staff").AssertProp("locale", "en")
}

func TestChoosingALanguageIsRememberedAndReturnsToThePage(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Referer", "/student").
		Put("/language", url.Values{"locale": {"fr"}}).
		AssertRedirect("/student").
		AssertSessionHas("locale", "fr").
		AssertInertia("Student/Home").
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
