package acceptance

import (
	"testing"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/service"
)

func TestBug02_FreezeKeepsNewestVersionCurrent(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/freeze.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	batch, err := app.Batches.Create("Freeze order", "Test site")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Batches.Curate(batch.ID); err != nil {
		t.Fatal(err)
	}
	v1, err := app.Versions.Create(batch.ID, "first")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Versions.Share(v1.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Versions.Freeze(v1.ID); err != nil {
		t.Fatal(err)
	}
	v2, err := app.Versions.Create(batch.ID, "second")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Versions.Share(v2.ID); err != nil {
		t.Fatal(err)
	}
	got, err := app.Versions.Freeze(v2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.VersionFrozen {
		t.Fatalf("newest version ended in %s, want frozen", got.Status)
	}
	old, err := app.Versions.Get(v1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if old.Status != model.VersionSuperseded {
		t.Fatalf("old version ended in %s, want superseded", old.Status)
	}
}
