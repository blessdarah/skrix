package seeders

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/ledger"
	"app/models"
)

// demoFees prices the BSc for the current year, invoices the demo student
// with the first instalment past due, and records part of it paid at the desk,
// which leaves them on a fee hold. Two scholarship schemes, one approved and
// one a draft, start the Scholarships list, with four Level 300 classmates
// to nominate for the approved one.
func demoFees(ctx context.Context, facultyID int64, student, bursar models.User) error {
	year, err := model.Query[models.AcademicYear]().WhereEq("is_current", true).Sole(ctx)
	if err != nil {
		return err
	}
	programme, err := model.Query[models.Programme]().OrderBy("id").First(ctx)
	if err != nil {
		return err
	}

	structure := models.FeeStructure{
		AcademicYearID: year.ID, FacultyID: &facultyID, Code: "FS-SCI", Name: "Faculty of Science, undergraduate",
		Status: models.FeeStructureApproved, HoldGraceDays: 3, CreatedByID: bursar.ID,
	}
	if err := model.Create(ctx, &structure); err != nil {
		return err
	}

	today := date.Today(ctx)
	items := []models.FeeItem{
		{Name: "Registration", AmountNational: 50000, AmountCEMAC: 50000, AmountInternational: 75000},
		{Name: "Tuition", AmountNational: 250000, AmountCEMAC: 300000, AmountInternational: 600000},
		{Name: "Medical and sports", AmountNational: 10000, AmountCEMAC: 10000, AmountInternational: 15000},
		{Name: "Hall of residence", AmountNational: 120000, AmountCEMAC: 120000, AmountInternational: 180000, Optional: true},
	}
	for i, item := range items {
		item.FeeStructureID, item.Position = structure.ID, int16(i)
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
	}
	instalments := []models.FeeInstalment{
		{Name: "First instalment", Share: 50, DueOn: today.AddDays(-5)},
		{Name: "Second instalment", Share: 30, DueOn: today.AddDays(45)},
		{Name: "Third instalment", Share: 20, DueOn: today.AddDays(120)},
	}
	for i, instalment := range instalments {
		instalment.FeeStructureID, instalment.Position = structure.ID, int16(i)
		if err := model.Create(ctx, &instalment); err != nil {
			return err
		}
	}
	for _, level := range []int16{200, 300} {
		if err := model.Create(ctx, &models.FeeCoverage{FeeStructureID: structure.ID, ProgrammeID: programme.ID, Level: level}); err != nil {
			return err
		}
	}

	schemes := []models.ScholarshipScheme{
		{
			Code: "VCM", Name: "Vice-Chancellor's Merit Award", Kind: models.SchemeFull, Value: 100,
			Covers: db.NewJSON([]string{"Tuition"}), Renewal: models.RenewalWhileEligible, BudgetCap: 2500000,
			Conditions: db.NewJSON([]models.SchemeRule{{Field: "cgpa", Op: "gte", Value: "3.6"}, {Field: "level", Op: "gte", Value: "300"}}),
			Status:     models.SchemeApproved,
		},
		{
			Code: "WIS", Name: "Women in STEM Bursary", Kind: models.SchemeFixed, Value: 75000,
			Covers: db.NewJSON([]string{"Tuition"}), Renewal: models.RenewalYearly, BudgetCap: 2250000,
			Conditions: db.NewJSON([]models.SchemeRule{{Field: "faculty", Op: "eq", Value: strconv.FormatInt(facultyID, 10)}, {Field: "gender", Op: "eq", Value: "female"}}),
			Status:     models.SchemeDraft,
		},
	}
	for _, scheme := range schemes {
		scheme.AcademicYearID, scheme.CreatedByID = year.ID, bursar.ID
		if err := model.Create(ctx, &scheme); err != nil {
			return err
		}
	}

	if _, err := ledger.Issue(ctx, student, structure, programme.ID, 200, models.CategoryNational, &bursar.ID); err != nil {
		return err
	}
	if _, err := ledger.Record(ctx, ledger.Receipt{
		UserID: student.ID, Amount: 100000, Channel: models.ChannelCash, Status: models.PaymentSucceeded, RecordedBy: &bursar.ID,
	}); err != nil {
		return err
	}

	// Level 300 classmates the Merit Award's rules match, to nominate.
	for i, name := range []string{"Mbah Precious Lum", "Che Ignatius Ndze", "Fobang Rita Akwa", "Tangwa Kelvin Mbu"} {
		classmate, err := factories.User.Create(ctx, func(u *models.User) {
			u.Name, u.Email = name, "student"+strconv.Itoa(i+2)+"@example.com"
		})
		if err != nil {
			return err
		}
		if err := assign(ctx, classmate, "student", models.ScopeSelf, nil); err != nil {
			return err
		}
		if _, err := ledger.Issue(ctx, classmate, structure, programme.ID, 300, models.CategoryNational, &bursar.ID); err != nil {
			return err
		}
	}

	return nil
}
