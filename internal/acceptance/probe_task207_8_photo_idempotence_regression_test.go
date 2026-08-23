package acceptance

import (
	"testing"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/service"
)

func TestBug08_PhotoHashImportIsIdempotent(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/photo-idempotence.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	batch, err := app.Batches.Create("Photo identity", "Test site")
	if err != nil {
		t.Fatal(err)
	}
	first, err := app.Sherds.Create(batch.ID, "original", "same-photo", model.EdgeProfile{}, model.GlazeLayer{Color: "celadon"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Sherds.Create(batch.ID, "edited-label", "same-photo", model.EdgeProfile{}, model.GlazeLayer{Color: "celadon"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.Label != "original" {
		t.Fatalf("duplicate photo changed identity: first=%+v second=%+v", first, second)
	}
}
