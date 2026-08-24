package acceptance

import (
	"testing"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/service"
)

func TestBug09_DraftVersionMustBeSharedBeforeFreeze(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/version-state.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	batch, err := app.Batches.Create("Version state", "Test site")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Batches.Curate(batch.ID); err != nil {
		t.Fatal(err)
	}
	v, err := app.Versions.Create(batch.ID, "draft")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Versions.Freeze(v.ID); err == nil {
		t.Fatal("draft version unexpectedly froze without being shared")
	}
	got, err := app.Versions.Get(v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.VersionDraft {
		t.Fatalf("draft version changed to %s after rejected freeze", got.Status)
	}
}
