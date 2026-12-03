package access

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Appoint gives a user a role over a unit, such as Dean of a faculty, and
// ends whoever held that role there before: a unit has one Dean, one HOD.
// It returns the new assignment and the ones it ended.
func Appoint(ctx context.Context, user models.User, roleKey string, scope models.ScopeType, scopeID int64) (models.RoleAssignment, []models.RoleAssignment, error) {
	var appointed models.RoleAssignment
	var ended []models.RoleAssignment

	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Locking the role makes appointments to it take turns, so two made at
		// once can't both find the post empty and leave two holders.
		role, err := model.Query[models.Role]().WhereEq("key", roleKey).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		ended, err = model.Query[models.RoleAssignment]().
			WhereEq("role_id", role.ID).
			WhereEq("scope_type", scope).
			WhereEq("scope_id", scopeID).
			Scope(models.ActiveAssignments(now)).
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return err
		}

		for i := range ended {
			if err := model.Update(ctx, &ended[i], db.Values{"ends_at": now, "expired_at": now}); err != nil {
				return err
			}
		}

		// A second earlier so the new term never overlaps the one just ended.
		appointed = models.RoleAssignment{UserID: user.ID, RoleID: role.ID, ScopeType: scope, ScopeID: &scopeID, StartsAt: now.Add(-time.Second)}

		return model.Create(ctx, &appointed)
	})

	return appointed, ended, err
}

// Holders returns who currently holds each of the roles at units of one
// kind, keyed by unit ID, such as the Dean of every faculty.
func Holders(ctx context.Context, roleKey string, scope models.ScopeType) (map[int64]models.User, error) {
	role, err := model.Query[models.Role]().WhereEq("key", roleKey).Sole(ctx)
	if err != nil {
		return nil, err
	}

	assignments, err := model.Query[models.RoleAssignment]().
		With("user").
		WhereEq("role_id", role.ID).
		WhereEq("scope_type", scope).
		Scope(models.ActiveAssignments(date.Now(ctx))).
		OrderBy("starts_at").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	holders := make(map[int64]models.User, len(assignments))
	for _, a := range assignments {
		if a.ScopeID != nil && a.User != nil {
			holders[*a.ScopeID] = *a.User
		}
	}

	return holders, nil
}
