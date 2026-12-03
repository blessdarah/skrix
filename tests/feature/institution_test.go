package feature_test

import (
	"bytes"
	"image"
	"image/png"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/support/matricule"
	"app/tests"
)

func settings(overrides map[string]any) map[string]any {
	values := map[string]any{
		"name":             "Demo University",
		"short_name":       "du",
		"languages":        []string{"en", "fr"},
		"default_locale":   "en",
		"matricule_format": "{prefix}{yy}{campus}{seq:4}",
		"modules":          []string{"academics", "students"},
	}
	for k, v := range overrides {
		values[k] = v
	}

	return values
}

func TestAdministratorsSeeTheSetupWizardUntilItIsFinished(t *testing.T) {
	client := tests.New(t)
	admin, _ := staffWith(t, client, "system_administrator", models.ScopeUniversity, nil)

	client.ActingAs(&admin).Get("/staff").
		AssertProp("institution.setupComplete", false).
		AssertProp("institution.canSetUp", true)

	client.ActingAs(&admin).Get("/staff/setup").AssertOK().AssertInertia("Setup/Institution")
}

func TestFinishingSetupSavesTheInstitution(t *testing.T) {
	client := tests.New(t)
	admin, _ := staffWith(t, client, "system_administrator", models.ScopeUniversity, nil)

	client.ActingAs(&admin).PutJSON("/staff/setup", settings(map[string]any{"complete": true})).
		AssertRedirect("/staff").
		AssertFlash("status", "setupComplete")

	institution, err := models.CurrentInstitution(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if institution.ShortName != "DU" || institution.SetupCompletedAt == nil {
		t.Errorf("want a finished setup for DU, got %+v", institution)
	}
	if got := institution.Modules.V; len(got) != 2 || got[0] != "academics" {
		t.Errorf("modules = %v", got)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "institution.updated", "actor_id": admin.ID})

	client.ActingAs(&admin).Get("/staff").AssertProp("institution.setupComplete", true)
}

func TestSetupRejectsUnusableSettings(t *testing.T) {
	client := tests.New(t)
	admin, _ := staffWith(t, client, "system_administrator", models.ScopeUniversity, nil)

	client.ActingAs(&admin).PutJSON("/staff/setup", settings(map[string]any{"matricule_format": "{prefix}{yy}"})).AssertInvalid("matricule_format")
	client.ActingAs(&admin).PutJSON("/staff/setup", settings(map[string]any{"languages": []string{"en"}, "default_locale": "fr"})).AssertInvalid("default_locale")
	client.ActingAs(&admin).PutJSON("/staff/setup", settings(map[string]any{"modules": []string{"dancing"}})).AssertInvalid("modules.0")
}

func TestOnlyFoundationEditorsChangeSettings(t *testing.T) {
	client := tests.New(t)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, new(int64(1)))

	client.ActingAs(&lecturer).Get("/staff/setup").AssertForbidden()
	client.ActingAs(&lecturer).PutJSON("/staff/setup", settings(nil)).AssertForbidden()
}

func TestTheLogoGoesOnThePublicDisk(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin, _ := staffWith(t, client, "system_administrator", models.ScopeUniversity, nil)
	client.ActingAs(&admin).PutJSON("/staff/setup", settings(nil))

	var logo bytes.Buffer
	if err := png.Encode(&logo, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Upload("/staff/setup/logo", nil, webtest.File{Field: "logo", Name: "logo.png", Content: logo.Bytes()}).AssertRedirect("/")

	institution, err := models.CurrentInstitution(client.Context())
	if err != nil || institution.LogoPath == nil {
		t.Fatalf("want a logo path, got %+v (%v)", institution, err)
	}
	client.Disk("public").AssertExists(*institution.LogoPath)
}

func TestScriptableSVGLogosAreRefused(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin, _ := staffWith(t, client, "system_administrator", models.ScopeUniversity, nil)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(document.cookie)</script></svg>`)

	client.ActingAs(&admin).Upload("/staff/setup/logo", nil, webtest.File{Field: "logo", Name: "logo.svg", Content: svg}).AssertInvalid("logo")
}

func TestCampusCodesAreUnique(t *testing.T) {
	client := tests.New(t)
	admin, _ := staffWith(t, client, "system_administrator", models.ScopeUniversity, nil)

	client.ActingAs(&admin).Post("/staff/setup/campuses", url.Values{"code": {"a"}, "name": {"Main campus"}})
	client.AssertDatabaseHas("campuses", db.Values{"code": "A", "name": "Main campus"})

	client.ActingAs(&admin).Post("/staff/setup/campuses", url.Values{"code": {"A"}, "name": {"Second"}}).AssertInvalid("code")

	campus, err := model.Query[models.Campus]().WhereEq("code", "A").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Put("/staff/setup/campuses/"+itoa(campus.ID), url.Values{"code": {"A"}, "name": {"Main campus, Molyko"}}).AssertValid()
	client.AssertDatabaseHas("campuses", db.Values{"id": campus.ID, "name": "Main campus, Molyko"})
}

func TestMatriculesFollowTheInstitutionsPattern(t *testing.T) {
	cases := []struct {
		pattern string
		parts   matricule.Parts
		want    string
	}{
		{"{prefix}{yy}{campus}{seq:4}", matricule.Parts{Prefix: "du", Campus: "a", Year: 2026, Sequence: 142}, "DU26A0142"},
		{"{faculty}/{yyyy}/{seq:5}", matricule.Parts{Faculty: "sci", Year: 2026, Sequence: 7}, "SCI/2026/00007"},
		{"{prefix}{seq}", matricule.Parts{Prefix: "DU", Sequence: 12}, "DU0012"},
	}
	for _, c := range cases {
		if got := matricule.Format(c.pattern, c.parts); got != c.want {
			t.Errorf("Format(%q) = %q, want %q", c.pattern, got, c.want)
		}
	}

	for _, bad := range []string{"{prefix}{yy}", "{prefix}{month}{seq}"} {
		if matricule.Check(bad) == nil {
			t.Errorf("Check(%q) should fail", bad)
		}
	}
}
