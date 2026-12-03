package activerole

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
)

type Choice struct {
	AssignmentID int64 `json:"assignment_id"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AssignmentID, rule.Required))
}

func Update(r *web.Request) *web.Response {
	choice, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}

	previous, err := access.Active(r)
	if err != nil {
		return web.Fail(err)
	}

	chosen, ok, err := access.Choose(r, choice.AssignmentID)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Invalid("assignment_id", "You don't hold that role right now.")
	}

	entry := audit.Entry{
		Action:  "access.role_switched",
		Subject: &audit.Subject{Type: "role_assignment", ID: chosen.ID},
		After:   map[string]any{"role_assignment_id": chosen.ID},
	}
	if previous != nil {
		entry.Before = map[string]any{"role_assignment_id": previous.ID}
	}
	if err := audit.Record(r, entry); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
