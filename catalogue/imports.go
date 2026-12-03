package catalogue

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// Problem is one reason a spreadsheet row can't be imported. Row counts the
// header as row 1, as the spreadsheet does.
type Problem struct {
	Row     int    `json:"row"`
	Problem string `json:"problem"`
	// Column names the cell at fault, when one cell is.
	Column string            `json:"column,omitempty"`
	Cells  map[string]string `json:"cells,omitempty"`
}

// Report is what an import would do: how many rows are ready, and what is
// wrong with the rest.
type Report struct {
	Rows   int       `json:"rows"`
	Ready  int       `json:"ready"`
	Errors []Problem `json:"errors"`
}

var columns = []string{"code", "title", "title_fr", "credits", "lecture_hours", "tutorial_hours", "practical_hours", "department"}

var codePattern = regexp.MustCompile(`^[A-Z0-9-]{2,20}$`)

var ErrHeader = errors.New("catalogue: the first row must name the columns: " + strings.Join(columns, ", "))

// ReadCourses reads a CSV of courses. Rows whose code is already in the bank
// update that course. may reports whether the importer may change courses
// of a department; rows for other departments are problems.
func ReadCourses(ctx context.Context, in io.Reader, may func(models.Department) bool) ([]models.Course, []Problem, error) {
	reader := csv.NewReader(in)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, nil, ErrHeader
	}
	at := map[string]int{}
	for i, name := range header {
		at[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, string(rune(0xFEFF)))))] = i
	}
	for _, required := range []string{"code", "title", "credits", "department"} {
		if _, ok := at[required]; !ok {
			return nil, nil, ErrHeader
		}
	}

	departments, err := model.Query[models.Department]().Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	byCode := map[string]models.Department{}
	for _, d := range departments {
		byCode[d.Code] = d
	}

	var (
		courses  []models.Course
		problems []Problem
		seen     = map[string]int{}
		rows     = map[int]map[string]string{}
	)
	for line := 2; ; line++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			problems = append(problems, Problem{Row: line, Problem: "This row can't be read as CSV."})
			continue
		}
		cell := func(name string) string {
			if i, ok := at[name]; ok && i < len(record) {
				return strings.TrimSpace(record[i])
			}
			return ""
		}
		if strings.Join(record, "") == "" {
			continue
		}

		cells := make(map[string]string, len(columns))
		for _, name := range columns {
			cells[name] = cell(name)
		}
		rows[line] = cells

		course, column, problem := parseCourse(cell, byCode)
		if problem == "" {
			if first, dup := seen[course.Code]; dup {
				column, problem = "code", fmt.Sprintf("%s also appears on row %d.", course.Code, first)
			} else if department := byCode[strings.ToUpper(cell("department"))]; !may(department) {
				column, problem = "department", fmt.Sprintf("You can't add courses to %s.", department.Code)
			}
		}
		if problem != "" {
			problems = append(problems, Problem{Row: line, Problem: problem, Column: column, Cells: cells})
			continue
		}
		seen[course.Code] = line
		courses = append(courses, course)
	}

	courses, err = existing(ctx, courses, departments, may, &problems, seen, rows)
	slices.SortFunc(problems, func(a, b Problem) int { return a.Row - b.Row })

	return courses, problems, err
}

// existing points rows at courses already in the bank, and refuses rows that
// would move a course out of a department the importer can't change.
func existing(ctx context.Context, courses []models.Course, departments []models.Department, may func(models.Department) bool, problems *[]Problem, seen map[string]int, rows map[int]map[string]string) ([]models.Course, error) {
	if len(courses) == 0 {
		return courses, nil
	}
	codes := make([]string, len(courses))
	for i, c := range courses {
		codes[i] = c.Code
	}
	found, err := model.Query[models.Course]().WhereIn("code", codes).Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.Department{}
	for _, d := range departments {
		byID[d.ID] = d
	}
	current := map[string]models.Course{}
	for _, c := range found {
		current[c.Code] = c
	}

	for i := range courses {
		was, ok := current[courses[i].Code]
		if !ok {
			continue
		}
		if !may(byID[was.DepartmentID]) {
			line := seen[courses[i].Code]
			*problems = append(*problems, Problem{
				Row: line, Column: "code", Cells: rows[line],
				Problem: fmt.Sprintf("%s belongs to %s, which you can't change.", was.Code, byID[was.DepartmentID].Code),
			})
			courses[i].ID = -1
			continue
		}
		courses[i].ID = was.ID
		courses[i].CoordinatorID = was.CoordinatorID
		courses[i].Shared = was.Shared
		courses[i].CreatedAt = was.CreatedAt
	}

	return slices.DeleteFunc(courses, func(c models.Course) bool { return c.ID == -1 }), nil
}

func parseCourse(cell func(string) string, departments map[string]models.Department) (models.Course, string, string) {
	code := strings.ToUpper(cell("code"))
	if !codePattern.MatchString(code) {
		return models.Course{}, "code", "The code must be 2 to 20 letters, digits or dashes."
	}
	title := cell("title")
	if title == "" || len(title) > 255 {
		return models.Course{}, "title", "The title is missing or longer than 255 characters."
	}
	department, ok := departments[strings.ToUpper(cell("department"))]
	if !ok {
		return models.Course{}, "department", fmt.Sprintf("There's no department with the code %q.", cell("department"))
	}
	credits, err := strconv.Atoi(cell("credits"))
	if err != nil || credits < 1 || credits > 30 {
		return models.Course{}, "credits", "Credits must be a whole number from 1 to 30."
	}

	hours := [3]int16{}
	for i, name := range []string{"lecture_hours", "tutorial_hours", "practical_hours"} {
		value := cell(name)
		if value == "" {
			continue
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 || n > 999 {
			return models.Course{}, name, strings.ReplaceAll(name, "_", " ") + " must be a whole number from 0 to 999."
		}
		hours[i] = int16(n)
	}

	course := models.Course{
		DepartmentID: department.ID, Code: code, Title: title, Credits: int16(credits),
		LectureHours: hours[0], TutorialHours: hours[1], PracticalHours: hours[2],
	}
	if fr := cell("title_fr"); fr != "" {
		course.TitleFr = &fr
	}

	return course, "", ""
}
