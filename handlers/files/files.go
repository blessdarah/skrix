package files

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.StoredFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewStoredFile(&file)); err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(storage.From(r).Disk(file.Disk), file.Path)
}
