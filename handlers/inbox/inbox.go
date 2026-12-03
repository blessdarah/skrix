package inbox

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/approvals"
	"app/models"
)

type item struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Link        *string   `json:"link"`
	SubjectType string    `json:"subject_type"`
	SubmittedBy string    `json:"submitted_by"`
	SubmittedAt time.Time `json:"submitted_at"`
	Step        string    `json:"step"`
	StepNumber  int       `json:"step_number"`
	Steps       int       `json:"steps"`
}

func Index(r *web.Request) *web.Response {
	waiting, err := approvals.Waiting(r, r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	items := make([]item, 0, len(waiting))
	for _, request := range waiting {
		entry := item{
			ID:          request.ID,
			Title:       request.Title,
			Link:        request.Link,
			SubjectType: request.SubjectType,
			SubmittedAt: request.SubmittedAt,
			StepNumber:  request.CurrentStep + 1,
			Steps:       len(request.Chain.V),
		}
		if request.SubmittedBy != nil {
			entry.SubmittedBy = request.SubmittedBy.Name
		}
		if step := request.Step(); step != nil {
			entry.Step = step.Label
		}
		items = append(items, entry)
	}

	return inertia.Render("Staff/Inbox", inertia.Props{"items": items})
}
