// Package courseimportchecks reads a course spreadsheet and reports what an
// import would do, without saving anything.
package courseimportchecks

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/catalogue"
	"app/models"
)

type Spreadsheet struct {
	File *web.Upload `json:"file"`
}

func (Spreadsheet) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.Can(r, models.Foundation, models.Enter))
}

func (f *Spreadsheet) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.File, rule.Extensions("csv"), rule.Max(10240)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Spreadsheet]()
	if err != nil {
		return web.Fail(err)
	}

	courses, problems, err := Read(r, form.File)
	if errors.Is(err, catalogue.ErrHeader) {
		return web.Invalid("file", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(catalogue.Report{Rows: len(courses) + len(problems), Ready: len(courses), Errors: problems})
}

// Read parses the spreadsheet for the person sending it, so rows for
// departments they can't change come back as problems.
func Read(r *web.Request, upload *web.Upload) ([]models.Course, []catalogue.Problem, error) {
	may, err := access.DepartmentCheck(r, models.Foundation, models.Enter)
	if err != nil {
		return nil, nil, err
	}

	file, err := upload.Open()
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	return catalogue.ReadCourses(r, file, may)
}
