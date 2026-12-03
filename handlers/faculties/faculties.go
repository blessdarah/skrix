package faculties

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

type person struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Index is the org chart: every faculty with its departments, and who leads
// each one.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}

	faculties, err := model.Query[models.Faculty]().With("departments", "campus").OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	deans, err := access.Holders(r, "dean", models.ScopeFaculty)
	if err != nil {
		return web.Fail(err)
	}
	heads, err := access.Holders(r, "head_of_department", models.ScopeDepartment)
	if err != nil {
		return web.Fail(err)
	}
	campuses, err := model.Query[models.Campus]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	canEdit, err := auth.Can(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
	if err != nil {
		return web.Fail(err)
	}

	people := []person{}
	if canEdit {
		users, err := model.Query[models.User]().WhereEq("status", models.UserActive).OrderBy("name").Limit(500).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, u := range users {
			people = append(people, person{u.ID, u.Name})
		}
	}

	return inertia.Render("Academics/Structure", inertia.Props{
		"faculties": faculties,
		"deans":     leaders(deans),
		"heads":     leaders(heads),
		"campuses":  campuses,
		"people":    people,
		"canEdit":   canEdit,
	})
}

func leaders(holders map[int64]models.User) map[int64]person {
	out := make(map[int64]person, len(holders))
	for unit, user := range holders {
		out[unit] = person{user.ID, user.Name}
	}

	return out
}

type Form struct {
	Kind           models.FacultyKind `json:"kind"`
	Code           string             `json:"code" transform:"uppercase"`
	Name           string             `json:"name"`
	NameFr         *string            `json:"name_fr"`
	CampusID       *int64             `json:"campus_id"`
	AffiliatedWith *string            `json:"affiliated_with"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Faculty]("code")
	if id := r.PathValue("faculty"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.KindFaculty, models.KindSchool, models.KindInstitute)),
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash, unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.NameFr, rule.Max(255)),
		rule.Field(&f.CampusID, model.Exists[models.Campus]()),
		rule.Field(&f.AffiliatedWith, rule.Max(255)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	faculty := models.Faculty{Kind: form.Kind, Code: form.Code, Name: form.Name, NameFr: form.NameFr, CampusID: form.CampusID, AffiliatedWith: affiliation(form)}
	if err := model.Create(r, &faculty); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "faculty.created", Subject: &audit.Subject{Type: "faculty", ID: faculty.ID}, After: faculty}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	faculty, err := model.FromRoute[models.Faculty](r, "faculty")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := faculty
	err = model.Update(r, &faculty, db.Values{
		"kind": form.Kind, "code": form.Code, "name": form.Name, "name_fr": form.NameFr,
		"campus_id": form.CampusID, "affiliated_with": affiliation(form),
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "faculty.updated", Subject: &audit.Subject{Type: "faculty", ID: faculty.ID}, Before: before, After: faculty}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Only affiliated institutes name a partner.
func affiliation(form Form) *string {
	if form.Kind != models.KindInstitute {
		return nil
	}

	return form.AffiliatedWith
}
