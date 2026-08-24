package store

import (
	"testing"

	"task207-sherdrefit/internal/model"
)

// TestConflictStoreAddIdempotentAcrossDirections 确保 (A,B) 与 (B,A)
// 两条标记复用同一条冲突记录，且存储列始终归一化为字典序。
func TestConflictStoreAddIdempotentAcrossDirections(t *testing.T) {
	db, err := Open(t.TempDir() + "/conflicts.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := NewConflictStore(db)

	const kind = "mutual_exclusion"

	// 正向 (h2,h1) 归一化后应存为 (h1,h2)。
	c1 := &model.Conflict{BatchID: "b1", HypothesisA: "h2", HypothesisB: "h1", Kind: kind}
	if err := store.Add(c1); err != nil {
		t.Fatalf("add c1: %v", err)
	}
	if c1.HypothesisA != "h1" || c1.HypothesisB != "h2" {
		t.Fatalf("c1 not normalized: got %s/%s", c1.HypothesisA, c1.HypothesisB)
	}

	// 反向 (h1,h2) 标记必须复用同一条记录而非新建。
	c2 := &model.Conflict{BatchID: "b1", HypothesisA: "h1", HypothesisB: "h2", Kind: kind}
	if err := store.Add(c2); err != nil {
		t.Fatalf("add c2: %v", err)
	}
	if c1.ID != c2.ID {
		t.Fatalf("expected same conflict id across directions, got %q vs %q", c1.ID, c2.ID)
	}

	// 列表里只能有一条记录。
	all, err := store.ListByBatch("b1")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 stored conflict, got %d", len(all))
	}
	if all[0].HypothesisA != "h1" || all[0].HypothesisB != "h2" {
		t.Fatalf("stored conflict not canonical: got %s/%s",
			all[0].HypothesisA, all[0].HypothesisB)
	}
}
