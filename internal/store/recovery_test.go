package store

import (
	"testing"

	"task207-sherdrefit/internal/model"
)

func TestBatchPersistsAcrossReopen(t *testing.T) {
	dbPath := t.TempDir() + "/recovery.db"

	db, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	batches := NewBatchStore(db)
	want := &model.ExcavationBatch{Name: "Trench-9", Site: "河姆渡遗址", Status: model.BatchRecording}
	if err := batches.Create(want); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := NewBatchStore(db).Get(want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != want.Name || got.Site != want.Site || got.Status != model.BatchRecording || got.Version != 1 {
		t.Fatalf("reopened batch changed: got %+v", got)
	}
}
