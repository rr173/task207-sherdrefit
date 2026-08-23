// Package hypothesis 维护拼接假设之间的关系图：成员归属与共享陶片检测。
package hypothesis

import "task207-sherdrefit/internal/model"

// Graph 假设关系图，提供成员与共享陶片的查询。
type Graph struct {
	hypotheses map[string]*model.Hypothesis
}

// NewGraph 从假设集合构建关系图。
func NewGraph(hypotheses []*model.Hypothesis) *Graph {
	g := &Graph{hypotheses: make(map[string]*model.Hypothesis, len(hypotheses))}
	for _, h := range hypotheses {
		g.hypotheses[h.ID] = h
	}
	return g
}

// Get 按 ID 取假设。
func (g *Graph) Get(id string) (*model.Hypothesis, bool) {
	h, ok := g.hypotheses[id]
	return h, ok
}

// Confirmed 返回全部已确认假设。
func (g *Graph) Confirmed() []*model.Hypothesis {
	var out []*model.Hypothesis
	for _, h := range g.hypotheses {
		if h.Status == model.HypothesisConfirmed {
			out = append(out, h)
		}
	}
	return out
}

// SharedSherds 返回两假设共享的陶片 ID 集合。
func SharedSherds(a, b []string) []string {
	set := make(map[string]struct{}, len(a))
	for _, s := range a {
		set[s] = struct{}{}
	}
	var out []string
	for _, s := range b {
		if _, ok := set[s]; ok {
			out = append(out, s)
		}
	}
	return out
}

// SherdOwners 返回陶片当前归属的已确认假设 ID（至多一个，由服务层不变量保证）。
func (g *Graph) SherdOwners(sherdID string) []string {
	var out []string
	for _, h := range g.hypotheses {
		if h.Status != model.HypothesisConfirmed {
			continue
		}
		for _, m := range h.Members {
			if m == sherdID {
				out = append(out, h.ID)
			}
		}
	}
	return out
}
