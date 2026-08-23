package acceptance

import (
	"sync"
	"testing"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/service"
)

func TestBug06_ConcurrentConfirmPreservesSingleOwner(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/confirm-race.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	batch, err := app.Batches.Create("Concurrent confirm", "Test site")
	if err != nil {
		t.Fatal(err)
	}
	makeSherd := func(label string) *model.Sherd {
		sh, createErr := app.Sherds.Create(batch.ID, label, "hash-"+label,
			model.EdgeProfile{Points: []float64{0, 1, 0}, Length: 3},
			model.GlazeLayer{Color: "celadon", Thickness: 1}, nil)
		if createErr != nil {
			t.Fatal(createErr)
		}
		return sh
	}
	a, b, c := makeSherd("a"), makeSherd("b"), makeSherd("c")
	h1, err := app.Hypotheses.Create(batch.ID, "left", []string{a.ID, b.ID})
	if err != nil {
		t.Fatal(err)
	}
	h2, err := app.Hypotheses.Create(batch.ID, "right", []string{a.ID, c.ID})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if i%2 == 0 {
				_, _ = app.Hypotheses.Confirm(h1.ID, h1.Version)
			} else {
				_, _ = app.Hypotheses.Confirm(h2.ID, h2.Version)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	got1, err := app.Hypotheses.Get(h1.ID)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := app.Hypotheses.Get(h2.ID)
	if err != nil {
		t.Fatal(err)
	}
	confirmed := 0
	if got1.Status == model.HypothesisConfirmed {
		confirmed++
	}
	if got2.Status == model.HypothesisConfirmed {
		confirmed++
	}
	if confirmed != 1 {
		t.Fatalf("concurrent confirmation produced %d confirmed hypotheses: %s/%s", confirmed, got1.Status, got2.Status)
	}
	sh, err := app.Sherds.Get(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sh.GroupID == nil {
		t.Fatal("shared sherd has no owner")
	}
}
