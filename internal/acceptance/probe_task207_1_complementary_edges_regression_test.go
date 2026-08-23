package acceptance

import (
	"testing"

	"task207-sherdrefit/internal/match"
	"task207-sherdrefit/internal/model"
)

func TestBug01_ComplementaryEdgesRemainMatchable(t *testing.T) {
	a := model.Sherd{ID: "a", Status: model.SherdMatchable, EdgeProfile: model.EdgeProfile{Points: []float64{0, 1, 0, -1, 0}, Length: 10}, GlazeLayer: model.GlazeLayer{Color: "celadon", Thickness: 1}}
	b := model.Sherd{ID: "b", Status: model.SherdMatchable, EdgeProfile: model.EdgeProfile{Points: []float64{0, -1, 0, 1, 0}, Length: 10}, GlazeLayer: model.GlazeLayer{Color: "celadon", Thickness: 1}}
	edge := match.CandidateScore(a, b)
	if edge.EdgeCompat < 0.85 || edge.Score < 0.75 {
		t.Fatalf("complementary edges lost their match score: edge=%.3f score=%.3f", edge.EdgeCompat, edge.Score)
	}
}
