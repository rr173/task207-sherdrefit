package hypothesis

import (
	"testing"

	"task207-sherdrefit/internal/model"
)

func TestSharedSherds(t *testing.T) {
	a := []string{"s1", "s2", "s3"}
	b := []string{"s3", "s4"}
	got := SharedSherds(a, b)
	if len(got) != 1 || got[0] != "s3" {
		t.Fatalf("expected shared [s3], got %v", got)
	}
}

func TestSharedSherdsNone(t *testing.T) {
	if got := SharedSherds([]string{"s1"}, []string{"s2"}); len(got) != 0 {
		t.Fatalf("expected no shared sherds, got %v", got)
	}
}

func TestHasSharedSherd(t *testing.T) {
	target := &model.Hypothesis{ID: "h1", Members: []string{"s1", "s2"}}
	confirmed := []*model.Hypothesis{
		{ID: "h2", Members: []string{"s2", "s3"}, Status: model.HypothesisConfirmed},
	}
	owner, ok := HasSharedSherd(target, confirmed)
	if !ok || owner != "h2" {
		t.Fatalf("expected shared sherd with h2, got %v / %v", owner, ok)
	}
}

func TestHasSharedSherdNone(t *testing.T) {
	target := &model.Hypothesis{ID: "h1", Members: []string{"s1", "s2"}}
	confirmed := []*model.Hypothesis{
		{ID: "h2", Members: []string{"s3", "s4"}, Status: model.HypothesisConfirmed},
	}
	if _, ok := HasSharedSherd(target, confirmed); ok {
		t.Fatal("expected no shared sherd")
	}
}

func TestConflictsDetectsPair(t *testing.T) {
	hyps := []*model.Hypothesis{
		{ID: "h1", BatchID: "b1", Members: []string{"s1", "s2"}},
		{ID: "h2", BatchID: "b1", Members: []string{"s2", "s3"}},
		{ID: "h3", BatchID: "b1", Members: []string{"s4", "s5"}},
	}
	cs := Conflicts(hyps)
	if len(cs) != 1 {
		t.Fatalf("expected exactly 1 conflict, got %d", len(cs))
	}
	if cs[0].HypothesisA != "h1" || cs[0].HypothesisB != "h2" {
		t.Fatalf("expected conflict between h1 and h2, got %s/%s", cs[0].HypothesisA, cs[0].HypothesisB)
	}
}

// TestConflictsCanonicalOrderRegardlessOfInputOrder 确保 (A,B) 与 (B,A)
// 两条输入产生同一条已归一化冲突，而不生成两个方向不同的记录。
func TestConflictsCanonicalOrderRegardlessOfInputOrder(t *testing.T) {
	forward := []*model.Hypothesis{
		{ID: "h2", BatchID: "b1", Members: []string{"s1", "s2"}},
		{ID: "h1", BatchID: "b1", Members: []string{"s2", "s3"}},
	}
	reverse := []*model.Hypothesis{
		{ID: "h1", BatchID: "b1", Members: []string{"s2", "s3"}},
		{ID: "h2", BatchID: "b1", Members: []string{"s1", "s2"}},
	}
	cf := Conflicts(forward)
	cr := Conflicts(reverse)
	if len(cf) != 1 || len(cr) != 1 {
		t.Fatalf("expected 1 conflict each direction, got %d / %d", len(cf), len(cr))
	}
	if cf[0].HypothesisA != cr[0].HypothesisA || cf[0].HypothesisB != cr[0].HypothesisB {
		t.Fatalf("conflict identity differs by input order: fwd=%s/%s rev=%s/%s",
			cf[0].HypothesisA, cf[0].HypothesisB, cr[0].HypothesisA, cr[0].HypothesisB)
	}
	if cf[0].HypothesisA > cf[0].HypothesisB {
		t.Fatalf("conflict pair not stored in canonical order: %s/%s",
			cf[0].HypothesisA, cf[0].HypothesisB)
	}
}

func TestGraphSherdOwners(t *testing.T) {
	g := NewGraph([]*model.Hypothesis{
		{ID: "h1", Members: []string{"s1", "s2"}, Status: model.HypothesisConfirmed},
		{ID: "h2", Members: []string{"s2", "s3"}, Status: model.HypothesisDraft},
	})
	owners := g.SherdOwners("s2")
	if len(owners) != 1 || owners[0] != "h1" {
		t.Fatalf("expected s2 owned only by confirmed h1, got %v", owners)
	}
}
