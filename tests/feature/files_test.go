package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/uploads"
)

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

func storedFile(t *testing.T, client *laraveltest.Client, owner models.User) models.StoredFile {
	t.Helper()

	if err := storage.Use("local").Put(client.Context(), "documents/slip.pdf", []byte("%PDF-1.7 slip")); err != nil {
		t.Fatal(err)
	}

	return client.Create(factories.StoredFile, func(f *models.StoredFile) {
		f.Path, f.Size, f.UploadedByID = "documents/slip.pdf", 13, &owner.ID
	})
}

func TestUploadersCanDownloadTheirOwnFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	owner := client.Create(factories.User)
	file := storedFile(t, client, owner)

	client.ActingAs(&owner).Get("/files/" + itoa(file.ID)).AssertOK().AssertSee("%PDF-1.7 slip")
}

func TestOtherPeopleCannotTellAPrivateFileExists(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	file := storedFile(t, client, client.Create(factories.User))
	stranger := client.Create(factories.User)

	client.ActingAs(&stranger).Get("/files/" + itoa(file.ID)).AssertNotFound()
	client.NewBrowser().Get("/files/" + itoa(file.ID)).AssertRedirect("/login")
}

func TestSignedLinksWorkWithoutSigningInUntilTheyExpire(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	file := storedFile(t, client, client.Create(factories.User))

	link, err := uploads.SignedURL(client.Context(), file)
	if err != nil {
		t.Fatal(err)
	}

	guest := client.NewBrowser()
	guest.Get(link).AssertOK().AssertSee("%PDF-1.7 slip")

	client.Travel(uploads.LinkLifetime + time.Second)
	guest.Get(link).AssertNotFound()
}
