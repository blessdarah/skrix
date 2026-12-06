package admissions

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Applicant files hold identity and exam documents, so a faculty or
// department role only reaches applications that chose one of its
// programmes, and intakes its programmes take part in. University roles
// reach them all; any other scope reaches none.

// VisibleApplications limits an application query to the active role's reach.
func VisibleApplications(r *web.Request) (func(*model.Builder[models.Application]) *model.Builder[models.Application], error) {
	where, args, err := reach(r, "application_choices c join programmes p on p.id = c.programme_id", "c.application_id = applications.id")
	if err != nil {
		return nil, err
	}

	return func(q *model.Builder[models.Application]) *model.Builder[models.Application] {
		if where == "" {
			return q
		}

		return q.WhereRaw(where, args...)
	}, nil
}

// VisibleIntakes limits an intake query to the active role's reach.
func VisibleIntakes(r *web.Request) (func(*model.Builder[models.AdmissionIntake]) *model.Builder[models.AdmissionIntake], error) {
	where, args, err := reach(r, "admission_intake_programmes ip join programmes p on p.id = ip.programme_id", "ip.admission_intake_id = admission_intakes.id")
	if err != nil {
		return nil, err
	}

	return func(q *model.Builder[models.AdmissionIntake]) *model.Builder[models.AdmissionIntake] {
		if where == "" {
			return q
		}

		return q.WhereRaw(where, args...)
	}, nil
}

// reach returns the condition that a programme joined as p, through from and
// link, sits in the active role's faculty or department, or "" for a
// university role.
func reach(r *web.Request, from, link string) (string, []any, error) {
	active, err := access.Active(r)
	if err != nil {
		return "", nil, err
	}
	if active == nil {
		return "1 = 0", nil, nil
	}
	exists := "exists (select 1 from " + from + " join departments d on d.id = p.department_id where " + link + " and "
	switch {
	case active.ScopeType == models.ScopeUniversity:
		return "", nil, nil
	case active.ScopeType == models.ScopeFaculty && active.ScopeID != nil:
		return exists + "d.faculty_id = ?)", []any{*active.ScopeID}, nil
	case active.ScopeType == models.ScopeDepartment && active.ScopeID != nil:
		return exists + "d.id = ?)", []any{*active.ScopeID}, nil
	default:
		return "1 = 0", nil, nil
	}
}

// VisibleOffers limits an offer query to the active role's reach, by the
// programme the place is in.
func VisibleOffers(r *web.Request) (func(*model.Builder[models.Offer]) *model.Builder[models.Offer], error) {
	where, args, err := reach(r, "programmes p", "p.id = offers.programme_id")
	if err != nil {
		return nil, err
	}

	return func(q *model.Builder[models.Offer]) *model.Builder[models.Offer] {
		if where == "" {
			return q
		}

		return q.WhereRaw(where, args...)
	}, nil
}

// ReachesFaculty reports whether the active role covers a whole faculty: a
// university role covers every faculty, a faculty role only its own.
func ReachesFaculty(r *web.Request, facultyID int64) (bool, error) {
	active, err := access.Active(r)
	if err != nil || active == nil {
		return false, err
	}
	switch active.ScopeType {
	case models.ScopeUniversity:
		return true, nil
	case models.ScopeFaculty:
		return active.ScopeID != nil && *active.ScopeID == facultyID, nil
	default:
		return false, nil
	}
}

// reachesProgrammes reports whether every programme given sits in the active
// role's reach, so a faculty's officer decides only on its own programmes.
func reachesProgrammes(r *web.Request, ids []int64) (bool, error) {
	where, args, err := reach(r, "programmes p", "p.id = q.id")
	if err != nil || where == "" || len(ids) == 0 {
		return err == nil, err
	}
	rows, err := db.Select[struct{ Outside int }](r,
		"select count(*) as outside from programmes q where q.id in (?) and not "+where,
		append([]any{db.In(ids)}, args...)...)
	if err != nil {
		return false, err
	}

	return rows[0].Outside == 0, nil
}
