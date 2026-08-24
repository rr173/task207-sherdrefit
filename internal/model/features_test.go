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

// sherdWithFeatures 构造一个边缘特征齐备的陶片，便于在状态间切换。
func sherdWithFeatures(status SherdStatus) *Sherd {
	return &Sherd{
		Status:      status,
		EdgeProfile: EdgeProfile{Points: []float64{0, 1, 0, -1}, Length: 2},
	}
}

// 已确认归组的陶片不应再次参与候选边计算，否则会重新出现在重算结果中，
// 干扰研究复核。该用例锁定 IsMatchCandidate 在 grouped / excluded /
// undescribed 状态下均返回 false，仅 matchable 才放行。
func TestSherdIsMatchCandidateExcludesGroupedAndOthers(t *testing.T) {
	tests := []struct {
		status SherdStatus
		want   bool
	}{
		{SherdMatchable, true},
		{SherdGrouped, false},
		{SherdExcluded, false},
		{SherdUndescribed, false},
	}
	for _, tc := range tests {
		if got := sherdWithFeatures(tc.status).IsMatchCandidate(); got != tc.want {
			t.Fatalf("IsMatchCandidate(%s) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

// 缺失边缘特征的 matchable 陶片仍不可参与候选边计算。
func TestSherdIsMatchCandidateRequiresEdgeFeatures(t *testing.T) {
	sh := &Sherd{Status: SherdMatchable, EdgeProfile: EdgeProfile{Points: []float64{0, 1}, Length: 2}}
	if sh.IsMatchCandidate() {
		t.Fatal("matchable sherd without edge features must not be a match candidate")
	}
}
