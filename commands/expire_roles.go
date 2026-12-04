package commands

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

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

	due := model.Query[models.RoleAssignment]().
		WhereNull("expired_at").
		WhereNotNull("ends_at").
		WhereLe("ends_at", now)

	expired := 0
	var failed []error
	for assignment, err := range due.LazyByID(ctx, 100) {
		if err != nil {
			return errors.Join(append(failed, err)...)
		}
		if err := expire(ctx, assignment, now); err != nil {
			slog.ErrorContext(ctx, "roles: couldn't expire an assignment", "role_assignment_id", assignment.ID, "error", err)
			failed = append(failed, fmt.Errorf("role assignment %d: %w", assignment.ID, err))
			continue
		}
		expired++
	}

	c.Infof("Expired %d role assignments.", expired)

	return errors.Join(failed...)
}

func expire(ctx context.Context, assignment models.RoleAssignment, now time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &assignment, db.Values{"expired_at": now}); err != nil {
			return err
		}

		return audit.System(ctx, audit.Entry{
			Action:  "access.role_expired",
			Subject: &audit.Subject{Type: "role_assignment", ID: assignment.ID},
			Before:  map[string]any{"expired_at": nil, "ends_at": assignment.EndsAt},
			After:   map[string]any{"expired_at": now},
		})
	})
}
