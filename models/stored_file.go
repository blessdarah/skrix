package models

import (
	"time"

	"go.laravel.com/auth"
)

// StoredFile is a document kept on the private disk. It is only ever served
// through an authorized handler or a short-lived signed URL.
type StoredFile struct {
	ID           int64     `json:"id"`
	Disk         string    `json:"-"`
	Path         string    `json:"-"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	UploadedByID *int64    `json:"uploaded_by_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ViewStoredFile lets the uploader see their own file. Modules that attach
// files to records grant wider access through their own abilities.
func ViewStoredFile(file *StoredFile) auth.Ability[User] {
	return func(user *User) error {
		if file.UploadedByID == nil || *file.UploadedByID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
