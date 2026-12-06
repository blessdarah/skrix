package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/academicrules"
	"app/handlers/academicyears"
	"app/handlers/activerole"
	"app/handlers/admissionapplications"
	"app/handlers/admissiondecisions"
	"app/handlers/admissionletters"
	"app/handlers/admissionlettertests"
	"app/handlers/admissionlistapprovals"
	"app/handlers/admissionlistreturns"
	"app/handlers/admissionlists"
	"app/handlers/admissionrequests"
	"app/handlers/admissionreviews"
	"app/handlers/applicationchoices"
	"app/handlers/applicationcontacts"
	"app/handlers/applicationdecisions"
	"app/handlers/applicationdocuments"
	"app/handlers/applicationexams"
	"app/handlers/applicationletterpdfs"
	"app/handlers/applicationletters"
	"app/handlers/applicationoffers"
	"app/handlers/applicationpayments"
	"app/handlers/applicationpersonal"
	"app/handlers/applications"
	"app/handlers/applicationsubmissions"
	"app/handlers/applicationwithdrawals"
	"app/handlers/appointments"
	"app/handlers/bankslipdecisions"
	"app/handlers/bankslips"
	"app/handlers/campuses"
	"app/handlers/caprequests"
	"app/handlers/correctionapprovals"
	"app/handlers/correctionreturns"
	"app/handlers/courseimportchecks"
	"app/handlers/courseimports"
	"app/handlers/courses"
	"app/handlers/curricula"
	"app/handlers/curriculumcourses"
	"app/handlers/curriculumpublications"
	"app/handlers/curriculumsubmissions"
	"app/handlers/curriculumterms"
	"app/handlers/departments"
	"app/handlers/documentrequests"
	"app/handlers/documentverifications"
	"app/handlers/faculties"
	"app/handlers/feestructurecopies"
	"app/handlers/feestructures"
	"app/handlers/feestructuresubmissions"
	"app/handlers/files"
	"app/handlers/gradescales"
	"app/handlers/helpreplies"
	"app/handlers/helprequests"
	"app/handlers/home"
	"app/handlers/inbox"
	"app/handlers/inboxapprovals"
	"app/handlers/inboxreturns"
	"app/handlers/institution"
	"app/handlers/institutionlogo"
	"app/handlers/intakeclosures"
	"app/handlers/intakeopenings"
	"app/handlers/intakeprogrammes"
	"app/handlers/intakes"
	"app/handlers/language"
	"app/handlers/letterverifications"
	"app/handlers/offeracceptances"
	"app/handlers/offerdeclines"
	"app/handlers/offerpayments"
	"app/handlers/offerreleases"
	"app/handlers/offers"
	"app/handlers/programmeoffers"
	"app/handlers/programmeoptions"
	"app/handlers/programmes"
	"app/handlers/requestanswers"
	"app/handlers/requestcorrections"
	"app/handlers/scholarshipawards"
	"app/handlers/scholarshipnominationdecisions"
	"app/handlers/scholarshipnominations"
	"app/handlers/scholarshipschemes"
	"app/handlers/scholarshipschemesubmissions"
	"app/handlers/semesters"
	"app/handlers/sessions"
	"app/handlers/studentbankslips"
	"app/handlers/studentfees"
	"app/handlers/studentpayments"
	"app/handlers/waitlistoffers"
	"app/handlers/welcome"
	"app/handlers/windows"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Put("/language", language.Update).Name("language.update")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
	})

	route.Prefix("/verify").Name("verify.").Middleware(middleware.ThrottlePerMinute(30).WithBucket("verify")).Group(func(route *routing.Router) {
		route.Get("/", letterverifications.Index).Name("index")
		route.Get("/{code}", letterverifications.Show).Name("show")
	})

	route.Prefix("/apply").Name("apply.").Group(func(route *routing.Router) {
		route.Inertia("/", "Apply/Home").Name("home")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/home", home.Show).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Put("/active-role", activerole.Update).Name("active-role.update")
		route.Get("/files/{file}", files.Show).Name("files.show")

		route.Prefix("/staff").Name("staff.").Middleware(access.Staff{}).Group(func(route *routing.Router) {
			route.Inertia("/", "Staff/Home").Name("home")

			route.Get("/inbox", inbox.Index).Name("inbox")
			route.Post("/inbox/{request}/approval", inboxapprovals.Store).Name("inbox.approval")
			route.Post("/inbox/{request}/return", inboxreturns.Store).Name("inbox.return")

			route.Get("/setup", institution.Edit).Name("setup")
			route.Put("/setup", institution.Update).Name("setup.update")
			route.Post("/setup/logo", institutionlogo.Store).Name("setup.logo")
			route.Post("/setup/campuses", campuses.Store).Name("campuses.store")
			route.Put("/setup/campuses/{campus}", campuses.Update).Name("campuses.update")

			route.Prefix("/academics").Name("academics.").Group(func(route *routing.Router) {
				route.Get("/structure", faculties.Index).Name("structure")
				route.Post("/faculties", faculties.Store).Name("faculties.store")
				route.Put("/faculties/{faculty}", faculties.Update).Name("faculties.update")
				route.Post("/departments", departments.Store).Name("departments.store")
				route.Put("/departments/{department}", departments.Update).Name("departments.update")
				route.Post("/appointments", appointments.Store).Name("appointments.store")

				route.Get("/calendar", academicyears.Index).Name("calendar")
				route.Post("/years", academicyears.Store).Name("years.store")
				route.Put("/years/{year}", academicyears.Update).Name("years.update")
				route.Post("/years/{year}/semesters", semesters.Store).Name("semesters.store")
				route.Put("/semesters/{semester}", semesters.Update).Name("semesters.update")
				route.Post("/years/{year}/windows", windows.Store).Name("windows.store")
				route.Put("/windows/{window}", windows.Update).Name("windows.update")

				route.Get("/courses", courses.Index).Name("courses")
				route.Post("/courses", courses.Store).Name("courses.store")
				route.Get("/courses/{course}", courses.Show).Name("courses.show")
				route.Put("/courses/{course}", courses.Update).Name("courses.update")
				route.Post("/course-import-checks", courseimportchecks.Store).Name("course-import-checks.store")
				route.Get("/course-imports/create", courseimports.Create).Name("course-imports.create")
				route.Post("/course-imports", courseimports.Store).Name("course-imports.store")

				route.Get("/programmes", programmes.Index).Name("programmes")
				route.Post("/programmes", programmes.Store).Name("programmes.store")
				route.Get("/programmes/{programme}", programmes.Show).Name("programmes.show")
				route.Put("/programmes/{programme}", programmes.Update).Name("programmes.update")
				route.Post("/programmes/{programme}/options", programmeoptions.Store).Name("programme-options.store")
				route.Put("/options/{option}", programmeoptions.Update).Name("programme-options.update")

				route.Post("/programmes/{programme}/curricula", curricula.Store).Name("curricula.store")
				route.Get("/curricula/{curriculum}", curricula.Show).Name("curricula.show")
				route.Post("/curricula/{curriculum}/courses", curriculumcourses.Store).Name("curriculum-courses.store")
				route.Delete("/curriculum-courses/{entry}", curriculumcourses.Destroy).Name("curriculum-courses.destroy")
				route.Put("/curricula/{curriculum}/terms", curriculumterms.Update).Name("curriculum-terms.update")
				route.Post("/curricula/{curriculum}/submission", curriculumsubmissions.Store).Name("curriculum-submissions.store")
				route.Post("/curricula/{curriculum}/publication", curriculumpublications.Store).Name("curriculum-publications.store")

				route.Get("/rules", academicrules.Edit).Name("rules")
				route.Put("/rules", academicrules.Update).Name("rules.update")
				route.Get("/rules/grade-scale", gradescales.Edit).Name("grade-scale.edit")
			})

			route.Prefix("/money").Name("money.").Group(func(route *routing.Router) {
				route.Get("/fee-structures", feestructures.Index).Name("fee-structures")
				route.Post("/fee-structures", feestructures.Store).Name("fee-structures.store")
				route.Get("/fee-structures/{structure}", feestructures.Show).Name("fee-structures.show")
				route.Put("/fee-structures/{structure}", feestructures.Update).Name("fee-structures.update")
				route.Delete("/fee-structures/{structure}", feestructures.Destroy).Name("fee-structures.destroy")
				route.Post("/fee-structures/{structure}/submission", feestructuresubmissions.Store).Name("fee-structure-submissions.store")
				route.Get("/scholarships", scholarshipschemes.Index).Name("scholarships")
				route.Post("/scholarships", scholarshipschemes.Store).Name("scholarships.store")
				route.Get("/scholarships/{scheme}", scholarshipschemes.Show).Name("scholarships.show")
				route.Put("/scholarships/{scheme}", scholarshipschemes.Update).Name("scholarships.update")
				route.Delete("/scholarships/{scheme}", scholarshipschemes.Destroy).Name("scholarships.destroy")
				route.Post("/scholarships/{scheme}/submission", scholarshipschemesubmissions.Store).Name("scholarship-submissions.store")
				route.Get("/scholarships/{scheme}/nominations/create", scholarshipnominations.Create).Name("scholarship-nominations.create")
				route.Post("/scholarships/{scheme}/nominations", scholarshipnominations.Store).Name("scholarship-nominations.store")
				route.Get("/scholarships/{scheme}/nominations/{nomination}", scholarshipnominations.Show).Name("scholarship-nominations.show")
				route.Post("/scholarships/{scheme}/nominations/{nomination}/decision", scholarshipnominationdecisions.Store).Name("scholarship-nomination-decisions.store")
				route.Delete("/scholarships/{scheme}/awards/{award}", scholarshipawards.Destroy).Name("scholarship-awards.destroy")
				route.Get("/payments", bankslips.Index).Name("payments")
				route.Post("/slips/{slip}/decision", bankslipdecisions.Store).Name("bank-slip-decisions.store")
				route.Post("/fee-structure-copies", feestructurecopies.Store).Name("fee-structure-copies.store")
			})
		})

		route.Prefix("/staff/students").Name("staff.students.").Middleware(access.Staff{}).Group(func(route *routing.Router) {
			route.Get("/admissions", intakes.Index).Name("admissions")
			route.Post("/intakes", intakes.Store).Name("intakes.store")
			route.Get("/intakes/{intake}", intakes.Show).Name("intakes.show")
			route.Put("/intakes/{intake}", intakes.Update).Name("intakes.update")
			route.Delete("/intakes/{intake}", intakes.Destroy).Name("intakes.destroy")
			route.Put("/intakes/{intake}/programmes", intakeprogrammes.Update).Name("intake-programmes.update")
			route.Post("/intakes/{intake}/opening", intakeopenings.Store).Name("intake-openings.store")
			route.Post("/intakes/{intake}/closure", intakeclosures.Store).Name("intake-closures.store")
			route.Post("/intakes/{intake}/cap-requests", caprequests.Store).Name("cap-requests.store")
			route.Get("/applications", admissionapplications.Index).Name("applications.index")
			route.Get("/applications/{application}", admissionapplications.Show).Name("applications.show")
			route.Post("/applications/{application}/documents/{document}/verification", documentverifications.Store).Name("document-verifications.store")
			route.Post("/applications/{application}/documents/{document}/requests", documentrequests.Store).Name("document-requests.store")
			route.Delete("/applications/{application}/decision", admissiondecisions.Destroy).Name("decisions.destroy")
			route.Get("/reviews", admissionreviews.Index).Name("reviews.index")
			route.Post("/reviews/decisions", admissiondecisions.Store).Name("decisions.store")
			route.Post("/admission-lists", admissionlists.Store).Name("admission-lists.store")
			route.Get("/admission-lists/{list}", admissionlists.Show).Name("admission-lists.show")
			route.Post("/admission-lists/{list}/approval", admissionlistapprovals.Store).Name("admission-list-approvals.store")
			route.Post("/admission-lists/{list}/return", admissionlistreturns.Store).Name("admission-list-returns.store")
			route.Get("/admission-lists/{list}/letters", admissionletters.Index).Name("admission-letters.index")
			route.Post("/admission-lists/{list}/letters", admissionletters.Store).Name("admission-letters.store")
			route.Post("/admission-lists/{list}/letter-tests", admissionlettertests.Store).Name("admission-letter-tests.store")
			route.Get("/offers", offers.Index).Name("offers.index")
			route.Post("/offers/releases", offerreleases.Store).Name("offer-releases.store")
			route.Get("/offers/{programme}", programmeoffers.Index).Name("programme-offers.index")
			route.Post("/offers/{programme}/waitlist-offers", waitlistoffers.Store).Name("waitlist-offers.store")
			route.Get("/requests", admissionrequests.Index).Name("requests.index")
			route.Get("/requests/{request}", admissionrequests.Show).Name("requests.show")
			route.Post("/requests/{request}/answers", requestanswers.Store).Name("request-answers.store")
			route.Post("/requests/{request}/corrections", requestcorrections.Store).Name("request-corrections.store")
			route.Post("/requests/{request}/correction-approvals", correctionapprovals.Store).Name("correction-approvals.store")
			route.Post("/requests/{request}/correction-returns", correctionreturns.Store).Name("correction-returns.store")
		})

		route.Prefix("/apply/applications").Name("apply.applications.").Middleware(access.Applicant{}).Group(func(route *routing.Router) {
			route.Get("/", applications.Index).Name("index")
			route.Post("/", applications.Store).Name("store")
			route.Get("/{application}", applications.Show).Name("show")
			route.Put("/{application}/personal", applicationpersonal.Update).Name("personal.update")
			route.Put("/{application}/choices", applicationchoices.Update).Name("choices.update")
			route.Put("/{application}/exam", applicationexams.Update).Name("exam.update")
			route.Post("/{application}/documents", applicationdocuments.Store).Name("documents.store")
			route.Delete("/{application}/documents/{document}", applicationdocuments.Destroy).Name("documents.destroy")
			route.Post("/{application}/submission", applicationsubmissions.Store).Name("submission.store")
			route.Post("/{application}/payment", applicationpayments.Store).Name("payment.store")
			route.Delete("/{application}/payment", applicationpayments.Destroy).Name("payment.destroy")
			route.Put("/{application}/contact", applicationcontacts.Update).Name("contact.update")
			route.Post("/{application}/withdrawal", applicationwithdrawals.Store).Name("withdrawal.store")
			route.Get("/{application}/decision", applicationdecisions.Show).Name("decision.show")
			route.Get("/{application}/letter", applicationletters.Show).Name("letter.show")
			route.Get("/{application}/letter/pdf", applicationletterpdfs.Show).Name("letter.pdf")
			route.Get("/{application}/offer", applicationoffers.Show).Name("offer.show")
			route.Post("/{application}/offer/payment", offerpayments.Store).Name("offer.payment.store")
			route.Delete("/{application}/offer/payment", offerpayments.Destroy).Name("offer.payment.destroy")
			route.Post("/{application}/offer/acceptance", offeracceptances.Store).Name("offer.acceptance.store")
			route.Post("/{application}/offer/decline", offerdeclines.Store).Name("offer.decline.store")
		})

		route.Prefix("/apply/requests").Name("apply.requests.").Middleware(access.Applicant{}).Group(func(route *routing.Router) {
			route.Get("/", helprequests.Index).Name("index")
			route.Get("/create", helprequests.Create).Name("create")
			route.Post("/", helprequests.Store).Name("store")
			route.Get("/{request}", helprequests.Show).Name("show")
			route.Post("/{request}/replies", helpreplies.Store).Name("replies.store")
		})

		route.Prefix("/student").Name("student.").Group(func(route *routing.Router) {
			route.Inertia("/", "Student/Home").Name("home")
			route.Get("/fees", studentfees.Index).Name("fees")
			route.Get("/fees/pay", studentpayments.Create).Name("payments.create")
			route.Post("/fees/payments", studentpayments.Store).Name("payments.store")
			route.Delete("/fees/payments/{payment}", studentpayments.Destroy).Name("payments.destroy")
			route.Get("/fees/slips/create", studentbankslips.Create).Name("bank-slips.create")
			route.Post("/fees/slips", studentbankslips.Store).Name("bank-slips.store")
			route.Get("/fees/slips/{slip}", studentbankslips.Show).Name("bank-slips.show")
			route.Delete("/fees/slips/{slip}", studentbankslips.Destroy).Name("bank-slips.destroy")
		})
	})

	if cfg.App.Debug {
		route.Inertia("/_ui", "Dev/Components").Name("dev.components")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
