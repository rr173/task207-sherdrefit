package model

import (
	"math"
	"testing"
)

func TestEdgeProfileValidateRejectsNonFiniteSamples(t *testing.T) {
	for _, sample := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		err := (EdgeProfile{Points: []float64{0, sample, 1}, Length: 2}).Validate()
		if err == nil {
			t.Fatalf("expected non-finite sample %v to be rejected", sample)
		}
	}
}

func TestBreakMarkValidateAcceptsClosedPositionBounds(t *testing.T) {
	for _, position := range []float64{0, 1} {
		if err := (BreakMark{Kind: BreakMarkConvex, Position: position, Width: 1}).Validate(); err != nil {
			t.Fatalf("position %.1f should be valid: %v", position, err)
		}
	}
}
