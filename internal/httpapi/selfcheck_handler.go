package httpapi

import (
	"net/http"

	"task207-sherdrefit/internal/model"
)

// stats 统计聚合。
type stats struct {
	Batches       int `json:"batches"`
	Sherds        int `json:"sherds"`
	Matchable     int `json:"matchable_sherds"`
	CandidateEdges int `json:"candidate_edges"`
	Hypotheses    int `json:"hypotheses"`
	Confirmed     int `json:"confirmed_hypotheses"`
	Conflicts     int `json:"conflicts"`
	Versions      int `json:"research_versions"`
}

// selfCheckReport 自检报告。
type selfCheckReport struct {
	Status    string   `json:"status"`
	Stats     stats    `json:"stats"`
	Violations []string `json:"invariant_violations"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	st, _, err := s.collectStats()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// handleSelfCheck 只读自检：统计聚合 + 关键不变量核验。
func (s *Server) handleSelfCheck(w http.ResponseWriter, r *http.Request) {
	st, violations, err := s.collectStats()
	if err != nil {
		writeErr(w, err)
		return
	}
	status := "ok"
	if len(violations) > 0 {
		status = "degraded"
	}
	writeJSON(w, http.StatusOK, selfCheckReport{Status: status, Stats: st, Violations: violations})
}

// collectStats 遍历批次聚合统计，并核验「确认假设成员必已归组」不变量。
func (s *Server) collectStats() (stats, []string, error) {
	batches, err := s.app.Batches.List()
	if err != nil {
		return stats{}, nil, err
	}
	var st stats
	var violations []string
	st.Batches = len(batches)

	for _, b := range batches {
		sherds, err := s.app.Sherds.ListByBatch(b.ID)
		if err != nil {
			return stats{}, nil, err
		}
		st.Sherds += len(sherds)
		grouped := make(map[string]string)
		for _, sh := range sherds {
			if sh.Status == model.SherdMatchable {
				st.Matchable++
			}
			if sh.GroupID != nil {
				grouped[sh.ID] = *sh.GroupID
			}
		}

		edges, err := s.app.Matches.ListByBatch(b.ID)
		if err != nil {
			return stats{}, nil, err
		}
		st.CandidateEdges += len(edges)

		hyps, err := s.app.Hypotheses.ListByBatch(b.ID)
		if err != nil {
			return stats{}, nil, err
		}
		st.Hypotheses += len(hyps)
		for _, h := range hyps {
			if h.Status != model.HypothesisConfirmed {
				continue
			}
			st.Confirmed++
			for _, m := range h.Members {
				if owner, ok := grouped[m]; !ok || owner != h.ID {
					violations = append(violations, "confirmed hypothesis "+h.ID+" member "+m+" not grouped correctly")
				}
			}
		}

		conflicts, err := s.app.Hypotheses.ListConflicts(b.ID)
		if err != nil {
			return stats{}, nil, err
		}
		st.Conflicts += len(conflicts)

		versions, err := s.app.Versions.ListByBatch(b.ID)
		if err != nil {
			return stats{}, nil, err
		}
		st.Versions += len(versions)
	}
	return st, violations, nil
}
