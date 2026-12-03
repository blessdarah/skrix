package catalogue

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

// Placement is one place a course sits in a programme's curriculum.
type Placement struct {
	ProgrammeID   int64                   `json:"programme_id"`
	ProgrammeCode string                  `json:"programme_code"`
	ProgrammeName string                  `json:"programme_name"`
	CurriculumID  int64                   `json:"curriculum_id"`
	IntakeYear    int16                   `json:"intake_year"`
	Status        models.CurriculumStatus `json:"status"`
	Level         int16                   `json:"level"`
	Semester      int16                   `json:"semester"`
	Kind          models.CourseKind       `json:"kind"`
}

// UsedIn counts, for each course, the programmes whose curricula include it.
func UsedIn(ctx context.Context, courseIDs []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(courseIDs))
	if len(courseIDs) == 0 {
		return out, nil
	}

	rows, err := db.Select[struct {
		CourseID   int64
		Programmes int
	}](ctx, `select cc.course_id, count(distinct c.programme_id) as programmes
		from curriculum_courses cc join curricula c on c.id = cc.curriculum_id
		where cc.course_id in (?) group by cc.course_id`, db.In(courseIDs))
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.CourseID] = row.Programmes
	}

	return out, nil
}

// Placements lists every curriculum that includes a course, newest intake
// first within each programme.
func Placements(ctx context.Context, courseID int64) ([]Placement, error) {
	return db.Select[Placement](ctx, `select p.id as programme_id, p.code as programme_code, p.name as programme_name,
			c.id as curriculum_id, c.intake_year, c.status, cc.level, cc.semester, cc.kind
		from curriculum_courses cc
		join curricula c on c.id = cc.curriculum_id
		join programmes p on p.id = c.programme_id
		where cc.course_id = ?
		order by p.code, c.intake_year desc`, courseID)
}

// Glance summarises the course bank: how many courses, how many are shared
// with other departments, how many no curriculum uses, and their credits.
type Glance struct {
	Total   int `json:"total"`
	Shared  int `json:"shared"`
	Unused  int `json:"unused"`
	Credits int `json:"credits"`
}

func Summarise(ctx context.Context) (Glance, error) {
	return db.SelectOne[Glance](ctx, `select count(*) as total,
			count(*) filter (where shared) as shared,
			count(*) filter (where not exists (select 1 from curriculum_courses cc where cc.course_id = courses.id)) as unused,
			coalesce(sum(credits), 0) as credits
		from courses`)
}
