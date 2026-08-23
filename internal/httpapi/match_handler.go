package httpapi

import "net/http"

func (s *Server) handleComputeMatches(w http.ResponseWriter, r *http.Request) {
	edges, err := s.app.Matches.Compute(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, edges)
}

func (s *Server) handleListMatches(w http.ResponseWriter, r *http.Request) {
	edges, err := s.app.Matches.ListByBatch(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, edges)
}

func (s *Server) handleGetMatch(w http.ResponseWriter, r *http.Request) {
	e, err := s.app.Matches.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}
