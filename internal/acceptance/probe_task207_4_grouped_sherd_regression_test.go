package acceptance

import (
	"testing"

	"task207-sherdrefit/internal/match"
	"task207-sherdrefit/internal/model"
)

func TestBug04_GroupedSherdIsNotRematched(t *testing.T) {
	base := []float64{0, 1, 0, -1, 0}
	grouped := model.Sherd{ID: "grouped", Status: model.SherdGrouped, EdgeProfile: model.EdgeProfile{Points: base, Length: 10}, GlazeLayer: model.GlazeLayer{Color: "celadon", Thickness: 1}}
	matchable := model.Sherd{ID: "matchable", Status: model.SherdMatchable, EdgeProfile: model.EdgeProfile{Points: []float64{0, -1, 0, 1, 0}, Length: 10}, GlazeLayer: model.GlazeLayer{Color: "celadon", Thickness: 1}}
	edges := match.NewEngine().Compute([]*model.Sherd{&grouped, &matchable})
	if len(edges) != 0 {
		t.Fatalf("grouped sherd was reintroduced into matching: %+v", edges)
	}
}
