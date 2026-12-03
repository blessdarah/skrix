package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Module keys match the staff rail; a module switched off disappears there.
const (
	ModuleAcademics  = "academics"
	ModuleAdmissions = "admissions"
	ModuleStudents   = "students"
	ModuleMoney      = "money"
	ModuleCampus     = "campus"
	ModuleStaff      = "staff"
	ModuleReports    = "reports"
)

var Modules = []string{ModuleAcademics, ModuleAdmissions, ModuleStudents, ModuleMoney, ModuleCampus, ModuleStaff, ModuleReports}

// Institution holds the one row of settings for the university running the
// system.
type Institution struct {
	ID               int64             `json:"id"`
	Name             string            `json:"name"`
	ShortName        string            `json:"short_name"`
	LogoPath         *string           `json:"logo_path"`
	Languages        db.JSON[[]string] `json:"languages" db:",default"`
	DefaultLocale    string            `json:"default_locale" db:",default"`
	MatriculeFormat  string            `json:"matricule_format" db:",default"`
	Modules          db.JSON[[]string] `json:"modules" db:",default"`
	SetupCompletedAt *time.Time        `json:"setup_completed_at"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type Campus struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	City      *string   `json:"city"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Campus) TableName() string { return "campuses" }

// CurrentInstitution returns the settings row, or an unsaved one with the
// defaults when setup hasn't started.
func CurrentInstitution(ctx context.Context) (Institution, error) {
	institution, err := model.Query[Institution]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return Institution{
			Languages:       db.NewJSON([]string{"en", "fr"}),
			DefaultLocale:   "en",
			MatriculeFormat: "{prefix}{yy}{campus}{seq:4}",
			Modules:         db.NewJSON(slices.Clone(Modules)),
		}, nil
	}

	return institution, err
}
