package match

import (
	"testing"

	"task207-sherdrefit/internal/model"
)

// reverseSeq 反转曲率序列（与 cmd/sherdrefit 同义，避免跨包依赖）。
func reverseSeq(in []float64) []float64 {
	out := make([]float64, len(in))
	for i, v := range in {
		out[len(in)-1-i] = v
	}
	return out
}

// featureProfile 构造一组互补且釉色、断口吻合的可匹配陶片，使两片必然产出高分候选边。
func featureProfile(points []float64, length float64, color string, thick float64, mark model.BreakMark) model.Sherd {
	return model.Sherd{
		Status:      model.SherdMatchable,
		EdgeProfile: model.EdgeProfile{Points: points, Length: length},
		GlazeLayer:  model.GlazeLayer{Color: color, Thickness: thick},
		BreakMarks:  []model.BreakMark{mark},
	}
}

// 已归入确认组的陶片不应再次参与候选边计算：即便它仍携带完整边缘特征，
// 重算时也必须被引擎过滤，否则会重新出现在候选结果中干扰复核。
func TestEngineSkipsGroupedSherds(t *testing.T) {
	base := wave(16, 16)
	convex := model.BreakMark{Kind: model.BreakMarkConvex, Position: 0.30, Width: 4.0}
	concave := model.BreakMark{Kind: model.BreakMarkConcave, Position: 0.70, Width: 4.2}

	a := featureProfile(base, 10.0, "celadon", 1.2, convex)
	a.ID = "sherd-a"
	b := featureProfile(reverseSeq(base), 10.0, "celadon", 1.3, concave)
	b.ID = "sherd-b"

	// 对照：两片均可匹配时，a-b 必然产出候选边。
	edges := NewEngine().Compute([]*model.Sherd{&a, &b})
	if findEdge(edges, "sherd-a", "sherd-b") == nil {
		t.Fatalf("expected a-b candidate edge, got %d edges", len(edges))
	}

	// 把 b 标记为已归组：重算后 a-b 不应再出现。
	b.Status = model.SherdGrouped
	groupID := "h-confirmed"
	b.GroupID = &groupID
	edges = NewEngine().Compute([]*model.Sherd{&a, &b})
	if e := findEdge(edges, "sherd-a", "sherd-b"); e != nil {
		t.Fatalf("grouped sherd must not re-enter candidate results, got edge %+v", e)
	}
}

// 排除与待描述状态同样不得参与候选边计算。
func TestEngineSkipsExcludedAndUndescribedSherds(t *testing.T) {
	base := wave(16, 16)
	convex := model.BreakMark{Kind: model.BreakMarkConvex, Position: 0.30, Width: 4.0}
	concave := model.BreakMark{Kind: model.BreakMarkConcave, Position: 0.70, Width: 4.2}

	a := featureProfile(base, 10.0, "celadon", 1.2, convex)
	a.ID = "sherd-a"
	b := featureProfile(reverseSeq(base), 10.0, "celadon", 1.3, concave)
	b.ID = "sherd-b"

	b.Status = model.SherdExcluded
	if edges := NewEngine().Compute([]*model.Sherd{&a, &b}); findEdge(edges, "sherd-a", "sherd-b") != nil {
		t.Fatal("excluded sherd must not produce candidate edges")
	}

	b.Status = model.SherdUndescribed
	b.EdgeProfile.Points = []float64{0, 1} // 特征不足
	if edges := NewEngine().Compute([]*model.Sherd{&a, &b}); findEdge(edges, "sherd-a", "sherd-b") != nil {
		t.Fatal("undescribed sherd without features must not produce candidate edges")
	}
}

// findEdge 在候选边集合中查找 (a,b) 的边（顺序无关），未找到返回 nil。
func findEdge(edges []model.CandidateEdge, a, b string) *model.CandidateEdge {
	for i := range edges {
		e := &edges[i]
		if (e.SherdA == a && e.SherdB == b) || (e.SherdA == b && e.SherdB == a) {
			return e
		}
	}
	return nil
}
