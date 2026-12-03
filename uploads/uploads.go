// Package uploads keeps documents on the private disk and records them, so
// every download goes through a permission check or a signed, expiring link.
package uploads

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

const disk = "local"

// LinkLifetime is how long a signed download link works.
const LinkLifetime = 10 * time.Minute

// Store saves an upload under dir with a random name and records who sent it.
func Store(r *web.Request, upload *web.Upload, dir string) (models.StoredFile, error) {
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
		return models.StoredFile{}, err
	}

	return file, nil
}

// SignedURL returns a link that downloads the file without signing in, for
// LinkLifetime. Check the reader may see the file before handing one out.
func SignedURL(ctx context.Context, file models.StoredFile) (string, error) {
	return storage.Use(file.Disk).TemporaryURL(ctx, file.Path, LinkLifetime)
}
