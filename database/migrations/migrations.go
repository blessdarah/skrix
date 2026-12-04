package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_100000_add_profile_columns_to_users_table", Run: addProfileColumnsToUsersTable},
	{Name: "2026_12_03_100100_create_roles_table", Run: createRolesTable},
	{Name: "2026_12_03_100200_create_role_assignments_table", Run: createRoleAssignmentsTable},
	{Name: "2026_12_03_100300_create_audit_events_table", Run: createAuditEventsTable},
	{Name: "2026_12_03_200000_create_stored_files_table", Run: createStoredFilesTable},
	{Name: "2026_12_03_200100_create_institutions_table", Run: createInstitutionsTable},
	{Name: "2026_12_03_200200_create_faculties_and_departments_tables", Run: createFacultiesAndDepartmentsTables},
	{Name: "2026_12_03_200300_create_calendar_tables", Run: createCalendarTables},
	{Name: "2026_12_03_200400_create_approval_tables", Run: createApprovalTables},
	{Name: "2026_12_03_300000_create_courses_tables", Run: createCoursesTables},
	{Name: "2026_12_03_300100_create_programmes_tables", Run: createProgrammesTables},
	{Name: "2026_12_03_300200_create_curricula_tables", Run: createCurriculaTables},
	{Name: "2026_12_03_300300_create_grading_tables", Run: createGradingTables},
	{Name: "2026_12_03_400000_create_fee_tables", Run: createFeeTables},
	{Name: "2026_12_03_400100_create_ledger_tables", Run: createLedgerTables},
	{Name: "2026_12_03_400200_create_holds_table", Run: createHoldsTable},
	{Name: "2026_12_03_400300_create_scholarship_schemes_table", Run: createScholarshipSchemesTable},
	{Name: "2026_12_03_400400_create_scholarship_awards_tables", Run: createScholarshipAwardsTables},
	{Name: "2026_12_04_400500_create_bank_slips_table", Run: createBankSlipsTable},
	{Name: "2026_12_04_500000_create_admission_intakes_tables", Run: createAdmissionIntakesTables},
	{Name: "2026_12_04_500100_create_applications_tables", Run: createApplicationsTables},
	{Name: "2026_12_04_500200_add_fee_payment_to_applications", Run: addFeePaymentToApplications},
	{Name: "2026_12_04_500300_allow_reapplying_after_withdrawal", Run: allowReapplyingAfterWithdrawal},
	{Name: "2026_12_04_500400_add_reviews_to_application_documents", Run: addReviewsToApplicationDocuments},
	{Name: "2026_12_04_500500_add_decisions_to_applications", Run: addDecisionsToApplications},
}
