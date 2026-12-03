package access

import (
	"go.laravel.com/auth"

	"app/models"
)

// Duties records who did what to a record that moves through approval, such
// as a marks sheet or a refund.
type Duties struct {
	EnteredByID  int64
	ApprovedByID *int64
}

// MayApprove enforces separation of duties: whoever entered a record can't
// approve it, including while acting for the person who entered it.
func MayApprove(record Duties, active *models.RoleAssignment) auth.Ability[models.User] {
	return func(user *models.User) error {
		if actsAs(user, active, record.EnteredByID) {
			return auth.Deny("You entered this record, so someone else must approve it.")
		}

		return nil
	}
}

// MayPublish refuses whoever entered or approved the record.
func MayPublish(record Duties, active *models.RoleAssignment) auth.Ability[models.User] {
	return func(user *models.User) error {
		if actsAs(user, active, record.EnteredByID) {
			return auth.Deny("You entered this record, so someone else must publish it.")
		}

		if record.ApprovedByID != nil && actsAs(user, active, *record.ApprovedByID) {
			return auth.Deny("You approved this record, so someone else must publish it.")
		}

		return nil
	}
}

func actsAs(user *models.User, active *models.RoleAssignment, userID int64) bool {
	if user.ID == userID {
		return true
	}

	return active != nil && active.ActingForID != nil && *active.ActingForID == userID
}
