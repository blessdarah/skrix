// Package uploads keeps documents on the private disk and records them, so
// every download goes through a permission check or a signed, expiring link.
package uploads

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// LinkLifetime is how long a signed download link works.
const LinkLifetime = 10 * time.Minute

// Disk is where uploads go: the configured default disk, such as a Laravel
// Cloud bucket in production, but never the public one, since these files
// are identity and payment evidence.
func Disk(ctx context.Context) string {
	if disk := config.From(ctx).Filesystems.Default; disk != "" && disk != "public" {
		return disk
	}

	return "local"
}

// Store saves an upload under dir with a random name and records who sent it.
// When the record can't be written the file is removed again. A caller that
// stores inside a transaction calls Discard if the transaction fails.
func Store(r *web.Request, upload *web.Upload, dir string) (models.StoredFile, error) {
	disk := Disk(r)
	path, err := upload.Store(r, storage.Use(disk), dir)
	if err != nil {
		return models.StoredFile{}, err
	}

	file := models.StoredFile{
		Disk:         disk,
		Path:         path,
		OriginalName: upload.Name,
		MimeType:     upload.ContentType(),
		Size:         upload.Size,
	}
	if user := models.CurrentUser(r); user != nil {
		file.UploadedByID = &user.ID
	}

	if err := model.Create(r, &file); err != nil {
		return models.StoredFile{}, errors.Join(err, storage.Use(disk).Delete(context.WithoutCancel(r), path))
	}

	return file, nil
}

// Discard removes a stored file whose record didn't survive, such as after a
// rolled-back transaction. It runs even if the request was cancelled, and
// only logs a failure, since the caller is already returning an error.
func Discard(ctx context.Context, file models.StoredFile) {
	if file.Path == "" {
		return
	}
	if err := storage.Use(file.Disk).Delete(context.WithoutCancel(ctx), file.Path); err != nil {
		slog.ErrorContext(ctx, "uploads: couldn't remove a file left without a record", "disk", file.Disk, "path", file.Path, "error", err)
	}
}

// Forget deletes a stored file nothing refers to any more, its record and
// then its blob. Call it after the transaction that dropped the last
// reference; the change it follows has already been made, so a failure is
// logged rather than returned.
func Forget(ctx context.Context, id int64) {
	file, err := model.Find[models.StoredFile](ctx, id)
	if err == nil {
		err = model.Delete(ctx, &file)
	}
	if err != nil {
		slog.ErrorContext(ctx, "uploads: couldn't forget a file nothing refers to", "stored_file_id", id, "error", err)
		return
	}
	Discard(ctx, file)
}

// SignedURL returns a link that downloads the file without signing in, for
// LinkLifetime. Check the reader may see the file before handing one out.
func SignedURL(ctx context.Context, file models.StoredFile) (string, error) {
	return storage.Use(file.Disk).TemporaryURL(ctx, file.Path, LinkLifetime)
}
