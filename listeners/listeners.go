package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(SyncCurriculum),
	laravel.Listen(SyncFeeStructure),
	laravel.Listen(SyncScholarshipScheme),
	laravel.Listen(LiftPaidHolds),
	laravel.Listen(SubmitPaidApplication),
}
