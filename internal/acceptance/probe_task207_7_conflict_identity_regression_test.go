package acceptance

import (
	"testing"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/service"
)

func TestBug07_ConflictPairIsOrderIndependent(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/conflict.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	batch, err := app.Batches.Create("Conflict identity", "Test site")
	if err != nil {
		t.Fatal(err)
	}
	createSherd := func(label string) string {
		sh, createErr := app.Sherds.Create(batch.ID, label, "hash-"+label, model.EdgeProfile{}, model.GlazeLayer{Color: "celadon"}, nil)
		if createErr != nil {
			t.Fatal(createErr)
		}
		return sh.ID
	}
	a, b, c, d := createSherd("a"), createSherd("b"), createSherd("c"), createSherd("d")
	h1, err := app.Hypotheses.Create(batch.ID, "one", []string{a, b})
	if err != nil {
		t.Fatal(err)
	}
	h2, err := app.Hypotheses.Create(batch.ID, "two", []string{c, d})
	if err != nil {
		t.Fatal(err)
	}
	first, err := app.Hypotheses.MarkConflict(h1.ID, h2.ID, "manual")
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Hypotheses.MarkConflict(h2.ID, h1.ID, "manual")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatalf("reverse conflict created a second identity: %s vs %s", first.ID, second.ID)
	}
	conflicts, err := app.Hypotheses.ListConflicts(batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 1 {
		t.Fatalf("stored %d conflicts, want 1", len(conflicts))
	}
}
