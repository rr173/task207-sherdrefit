package match

import (
	"sort"

	"task207-sherdrefit/internal/model"
)

// minScore 候选边进入结果集的最低得分阈值。
const minScore = 0.25

// Engine 候选边计算引擎。
type Engine struct{}

// NewEngine 构造候选边计算引擎。
func NewEngine() *Engine { return &Engine{} }

// Compute 对一批陶片两两计算候选拼接边，返回得分不低于阈值、按得分倒序的结果。
//
// 仅对可匹配（matchable）状态的陶片参与配对；排除状态与缺失边缘特征的陶片被跳过。
func (e *Engine) Compute(sherds []*model.Sherd) []model.CandidateEdge {
	var eligible []model.Sherd
	for _, s := range sherds {
		if s.Status == model.SherdExcluded || !s.HasEdgeFeatures() {
			continue
		}
		eligible = append(eligible, *s)
	}
	var edges []model.CandidateEdge
	for i := 0; i < len(eligible); i++ {
		for j := i + 1; j < len(eligible); j++ {
			edge := CandidateScore(eligible[j], eligible[i])
			if edge.Score < minScore {
				continue
			}
			edges = append(edges, edge)
		}
	}
	sort.SliceStable(edges, func(i, j int) bool { return edges[i].Score > edges[j].Score })
	return edges
}
