package acceptance

import (
	"testing"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/service"
)

func TestBug05_BatchCannotSkipCuration(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/batch-transition.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	batch, err := app.Batches.Create("Transition", "Test site")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Batches.Seal(batch.ID); err == nil {
		t.Fatal("sealing recording batch unexpectedly succeeded")
	}
	got, err := app.Batches.Get(batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.BatchRecording {
		t.Fatalf("batch changed to %s after rejected transition", got.Status)
	}
}
