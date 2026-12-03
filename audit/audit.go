// Package audit is the only way audit events are written.
package audit

import (
	"context"
	"encoding/json"
	"net/netip"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type Subject struct {
	Type string
	ID   int64
}

type Entry struct {
	Action  string
	Subject *Subject
	Before  any
	After   any
	// Actor overrides the signed-in user, for the moment of signing in.
	Actor *models.User
}

// Record writes an event for a request: its user, the role and scope they
// are acting under, and their IP address.
func Record(r *web.Request, entry Entry) error {
	event, err := newEvent(entry)
	if err != nil {
		return err
	}

	actor := entry.Actor
	if actor == nil {
		actor = models.CurrentUser(r)
	}
	if actor != nil {
		event.ActorID = &actor.ID
	}

	if actor != nil && entry.Actor == nil {
		active, err := access.Active(r)
		if err != nil {
			return err
		}
		if active != nil {
			event.RoleAssignmentID = &active.ID
			event.ScopeType = &active.ScopeType
			event.ScopeID = active.ScopeID
			if active.Role != nil {
				event.RoleKey = &active.Role.Key
			}
		}
	}

	if ip, err := netip.ParseAddr(r.IP()); err == nil {
		event.IP = &ip
	}

	return model.Create(r, &event)
}

// System writes an event from outside a request: one no person caused, such
// as a scheduled expiry, or one an engine makes for its Actor.
func System(ctx context.Context, entry Entry) error {
	event, err := newEvent(entry)
	if err != nil {
		return err
	}
	if entry.Actor != nil {
		event.ActorID = &entry.Actor.ID
	}

	return model.Create(ctx, &event)
}

func newEvent(entry Entry) (models.AuditEvent, error) {
	event := models.AuditEvent{Action: entry.Action}

	if entry.Subject != nil {
		event.SubjectType = &entry.Subject.Type
		event.SubjectID = &entry.Subject.ID
	}

	var err error
	if event.Before, err = snapshot(entry.Before); err != nil {
		return event, err
	}
	if event.After, err = snapshot(entry.After); err != nil {
		return event, err
	}

	return event, nil
}

func snapshot(value any) (*db.JSON[json.RawMessage], error) {
	if value == nil {
		return nil, nil
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	return new(db.NewJSON(json.RawMessage(encoded))), nil
}
