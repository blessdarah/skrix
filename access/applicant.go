package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// ApplicantRole is granted at sign-up and kept when the applicant becomes a
// student, so one account carries them from application to graduation.
const ApplicantRole = "applicant"

// Applicant lets only people holding the applicant role into the
// application form.
type Applicant struct{}

func (Applicant) Handle(r *web.Request, next web.Next) *web.Response {
	is, err := IsApplicant(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !is {
		return web.Fail(auth.Deny("The application form is for applicants."))
	}

	return next(r)
}

// IsApplicant reports whether the user holds the applicant role now.
func IsApplicant(r *web.Request, user *models.User) (bool, error) {
	assignments, err := Assignments(r, user)
	if err != nil {
		return false, err
	}
	for _, a := range assignments {
		if a.Role != nil && a.Role.Key == ApplicantRole {
			return true, nil
		}
	}

	return false, nil
}
