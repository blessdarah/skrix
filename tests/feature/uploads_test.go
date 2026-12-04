package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func storedFiles(t *testing.T, client *laraveltest.Client) []models.StoredFile {
	t.Helper()

	files, err := model.Query[models.StoredFile]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return files
}

func blobs(t *testing.T, client *laraveltest.Client, dir string) []string {
	t.Helper()

	var paths []string
	for path, err := range client.Disk("local").AllFiles(context.Background(), dir) {
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}

	return paths
}

func TestFilesNothingRefersToAreDeleted(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)
	birth := func(name string) {
		t.Helper()
		as.Upload(f.path+"/documents", map[string][]string{"key": {"birth_certificate"}},
			webtest.File{Field: "file", Name: name, Content: []byte("%PDF-1.7 " + name)}).AssertValid()
	}

	birth("draft-1.pdf")
	first := storedFiles(t, client)[0]
	birth("draft-2.pdf")
	client.Disk("local").AssertMissing(first.Path)
	if got := storedFiles(t, client); len(got) != 1 || got[0].OriginalName != "draft-2.pdf" {
		t.Fatalf("files = %+v, want only the copy in use after replacing it in the draft", got)
	}

	complete(t, client, f)
	as.Post(f.submission, nil).AssertRedirect(f.path)
	submittedCopy := storedFiles(t, client)[0]
	birth("v2.pdf")
	birth("v3.pdf")
	names := []string{}
	for _, file := range storedFiles(t, client) {
		names = append(names, file.OriginalName)
	}
	if len(names) != 2 || names[0] != "v2.pdf" || names[1] != "v3.pdf" {
		t.Fatalf("files = %v, want the latest copy and the one it replaced", names)
	}
	client.Disk("local").AssertMissing(submittedCopy.Path)
	if got := blobs(t, client, "applications"); len(got) != 2 {
		t.Fatalf("blobs = %v, want the two copies still referred to", got)
	}

	kept := storedFiles(t, client)[0]
	as.PostJSON(f.path+"/withdrawal", nil).AssertRedirect(f.path)
	client.Disk("local").AssertMissing(kept.Path)
	if got := storedFiles(t, client); len(got) != 1 || got[0].OriginalName != "v3.pdf" {
		t.Fatalf("files = %+v, want only the latest copy once the application is withdrawn", got)
	}
	client.AssertDatabaseHas("application_documents", db.Values{"key": "birth_certificate", "previous_stored_file_id": nil})
}

func TestAFileIsRemovedWhenItsRecordCannotBeWritten(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := heldStudent(t, client)
	for _, statement := range []string{
		"create function refuse_slips() returns trigger language plpgsql as $$ begin raise exception 'refused for the test'; end $$",
		"create trigger refuse_slips before insert on bank_slips for each row execute function refuse_slips()",
	} {
		if _, err := db.Exec(client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}

	sendSlip(client, f.student, "AFB 9", "90000").AssertServerError()
	if got := blobs(t, client, "bank-slips"); len(got) != 0 {
		t.Fatalf("blobs = %v, want the slip removed after its record failed", got)
	}
	client.AssertDatabaseCount("stored_files", 0)
	client.AssertDatabaseCount("bank_slips", 0)
}
