package match

import "task207-sherdrefit/internal/model"

// 综合得分的权重：边缘曲率为主，釉色与断口为辅。
const (
	weightEdge  = 0.50
	weightGlaze = 0.25
	weightBreak = 0.25
)

// CandidateScore 计算两片陶片的候选拼接边综合得分（0..1）。
func CandidateScore(a, b model.Sherd) model.CandidateEdge {
	edge := CurvatureCompat(b.EdgeProfile.Points, a.EdgeProfile.Points, b.EdgeProfile.Length, a.EdgeProfile.Length)
	glaze := GlazeContinuity(a.GlazeLayer, b.GlazeLayer)
	breakMatch := BreakMarkMatch(a.BreakMarks, b.BreakMarks)
	score := weightEdge*edge + weightGlaze*glaze + weightBreak*breakMatch
	return model.CandidateEdge{
		SherdA:          a.ID,
		SherdB:          b.ID,
		EdgeCompat:      edge,
		GlazeContinuity: glaze,
		BreakMatch:      breakMatch,
		Score:           score,
	}
}
