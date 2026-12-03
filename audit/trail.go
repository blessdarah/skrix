package audit

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// Change is one recorded action on a subject, for a record's history tab.
type Change struct {
	Action string    `json:"action"`
	At     time.Time `json:"at"`
	Actor  *string   `json:"actor"`
}

// Trail lists the latest recorded actions on a subject, newest first, with
// who took them.
func Trail(ctx context.Context, subject Subject, limit int) ([]Change, error) {
	events, err := model.Query[models.AuditEvent]().
		WhereEq("subject_type", subject.Type).WhereEq("subject_id", subject.ID).
		OrderByDesc("at").OrderByDesc("id").Limit(limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	actorIDs := []int64{}
	for _, e := range events {
		if e.ActorID != nil {
			actorIDs = append(actorIDs, *e.ActorID)
		}
	}
	names := map[int64]string{}
	if len(actorIDs) > 0 {
		users, err := model.Query[models.User]().WhereIn("id", actorIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, u := range users {
			names[u.ID] = u.Name
		}
	}

	trail := make([]Change, len(events))
	for i, e := range events {
		trail[i] = Change{Action: e.Action, At: e.At}
		if e.ActorID != nil {
			if name, ok := names[*e.ActorID]; ok {
				trail[i].Actor = &name
			}
		}
	}

	return trail, nil
}
