package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/support/phone"
)

type UserStatus string

const (
	UserInvited     UserStatus = "invited"
	UserActive      UserStatus = "active"
	UserDeactivated UserStatus = "deactivated"
)

type User struct {
	ID                     int64      `json:"id"`
	Name                   string     `json:"name"`
	Email                  string     `json:"email"`
	Phone                  *string    `json:"phone"`
	Locale                 string     `json:"locale" db:",default"`
	PhotoPath              *string    `json:"photo_path"`
	Status                 UserStatus `json:"status" db:",default"`
	EmailVerifiedAt        *time.Time `json:"email_verified_at"`
	Password               string     `json:"-"`
	RememberToken          *string    `json:"-"`
	TwoFactorSecret        *string    `json:"-"`
	TwoFactorRecoveryCodes *string    `json:"-"`
	TwoFactorConfirmedAt   *time.Time `json:"-"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	RoleAssignments []RoleAssignment `json:"role_assignments,omitzero" model:"has_many"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Users signs people in by email or phone number, and keeps anyone who isn't
// active out of an existing session on their next request.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("status", UserActive).Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, login string) (*User, error) {
	query := model.Query[User]()
	if number := phone.Normalize(login); number != "" {
		query = query.WhereEq("phone", number)
	} else {
		query = query.WhereEq("email", strings.ToLower(strings.TrimSpace(login)))
	}

	user, err := query.First(ctx)

	return auth.Found(&user, err)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) SMSNumber() string {
	if u.Phone == nil {
		return ""
	}

	return *u.Phone
}
