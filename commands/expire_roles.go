package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/models"
)

// ExpireRoles ends session roles, such as invigilator or jury member, once
// their period is over, so nobody keeps powers the session no longer needs.
type ExpireRoles struct{}

func (*ExpireRoles) Name() string        { return "roles:expire" }
func (*ExpireRoles) Description() string { return "Expire role assignments whose period has ended" }

func (*ExpireRoles) Run(ctx context.Context, c *console.Console) error {
	now := date.Now(ctx)

	due, err := model.Query[models.RoleAssignment]().
		WhereNull("expired_at").
		WhereNotNull("ends_at").
		WhereLe("ends_at", now).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, assignment := range due {
		if err := model.Update(ctx, &assignment, db.Values{"expired_at": now}); err != nil {
			return err
		}

		err := audit.System(ctx, audit.Entry{
			Action:  "access.role_expired",
			Subject: &audit.Subject{Type: "role_assignment", ID: assignment.ID},
			Before:  map[string]any{"expired_at": nil, "ends_at": assignment.EndsAt},
			After:   map[string]any{"expired_at": now},
		})
		if err != nil {
			return err
		}
	}

	c.Infof("Expired %d role assignments.", len(due))

	return nil
}
