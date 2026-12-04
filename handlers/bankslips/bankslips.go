// Package bankslips is the bursary's queue of bank slips to check against the
// bank statement.
package bankslips

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
	"app/payments"
	"app/uploads"
)

type Row struct {
	models.BankSlip
	URL string `json:"url"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Finance, models.View)); err != nil {
		return web.Fail(err)
	}
	slips, err := model.Query[models.BankSlip]().With("user", "payment", "stored_file", "reviewed_by").
		OrderByDesc("created_at").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]Row, 0, len(slips))
	for _, slip := range slips {
		url, err := uploads.SignedURL(r, *slip.StoredFile)
		if err != nil {
			return web.Fail(err)
		}
		rows = append(rows, Row{slip, url})
	}

	return inertia.Render("Money/Payments", inertia.Props{
		"slips":     rows,
		"canReview": payments.MayReview(r) == nil,
	})
}
