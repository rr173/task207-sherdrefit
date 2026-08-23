package match

import (
	"testing"

	"task207-sherdrefit/internal/model"
)

func TestBreakMarkMatchComplementary(t *testing.T) {
	a := []model.BreakMark{{Kind: model.BreakMarkConvex, Position: 0.3, Width: 4.0}}
	b := []model.BreakMark{{Kind: model.BreakMarkConcave, Position: 0.7, Width: 4.2}}
	if got := BreakMarkMatch(a, b); got < 0.9 {
		t.Fatalf("expected high break mark match, got %.3f", got)
	}
}

func TestBreakMarkMatchMismatchedKind(t *testing.T) {
	a := []model.BreakMark{{Kind: model.BreakMarkConvex, Position: 0.3, Width: 4.0}}
	b := []model.BreakMark{{Kind: model.BreakMarkConvex, Position: 0.7, Width: 4.0}}
	if got := BreakMarkMatch(a, b); got != 0 {
		t.Fatalf("expected zero match for same-kind marks, got %.3f", got)
	}
}

func TestBreakMarkMatchNoMarks(t *testing.T) {
	if got := BreakMarkMatch(nil, nil); got != 0.5 {
		t.Fatalf("expected neutral 0.5 for no marks, got %.3f", got)
	}
}

func TestGlazeContinuitySameColor(t *testing.T) {
	a := model.GlazeLayer{Color: "celadon", Thickness: 1.2}
	b := model.GlazeLayer{Color: "青瓷", Thickness: 1.3} // 同义分组
	if got := GlazeContinuity(a, b); got < 0.9 {
		t.Fatalf("expected high glaze continuity for same color group, got %.3f", got)
	}
}

func TestGlazeContinuityDifferentColor(t *testing.T) {
	a := model.GlazeLayer{Color: "celadon", Thickness: 1.2}
	b := model.GlazeLayer{Color: "brown", Thickness: 2.0}
	if got := GlazeContinuity(a, b); got > 0.5 {
		t.Fatalf("expected low glaze continuity for different colors, got %.3f", got)
	}
}
