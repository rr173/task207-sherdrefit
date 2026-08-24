package httpapi

import "net/http"

// hypothesisReq 创建假设请求体。
type hypothesisReq struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

// evidenceReq 添加证据请求体。
type evidenceReq struct {
	Kind        string   `json:"kind"`
	Description string   `json:"description"`
	Supports    bool     `json:"supports"`
	SherdRefs   []string `json:"sherd_refs"`
}

// membersReq 追加成员请求体。
type membersReq struct {
	Members []string `json:"members"`
	Version int      `json:"version"`
}

// conflictReq 标记冲突请求体。
type conflictReq struct {
	OtherID string `json:"other_id"`
	Kind    string `json:"kind"`
}

func (s *Server) handleCreateHypothesis(w http.ResponseWriter, r *http.Request) {
	var req hypothesisReq
	if !decodeJSON(w, r, &req) {
		return
	}
	h, err := s.app.Hypotheses.Create(r.PathValue("id"), req.Name, req.Members)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, h)
}

func (s *Server) handleListHypotheses(w http.ResponseWriter, r *http.Request) {
	hs, err := s.app.Hypotheses.ListByBatch(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hs)
}

func (s *Server) handleGetHypothesis(w http.ResponseWriter, r *http.Request) {
	h, err := s.app.Hypotheses.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *Server) handleAddMembers(w http.ResponseWriter, r *http.Request) {
	var req membersReq
	if !decodeJSON(w, r, &req) {
		return
	}
	h, err := s.app.Hypotheses.AddMembers(r.PathValue("id"), req.Members, req.Version)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *Server) handleAddEvidence(w http.ResponseWriter, r *http.Request) {
	var req evidenceReq
	if !decodeJSON(w, r, &req) {
		return
	}
	e, err := s.app.Hypotheses.AddEvidence(r.PathValue("id"), req.Kind, req.Description, req.Supports, req.SherdRefs)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) handleListEvidence(w http.ResponseWriter, r *http.Request) {
	evs, err := s.app.Hypotheses.ListEvidence(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, evs)
}

func (s *Server) handleConfirmHypothesis(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version int `json:"version"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	h, err := s.app.Hypotheses.Confirm(r.PathValue("id"), req.Version)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *Server) handleRejectHypothesis(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version int `json:"version"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	h, err := s.app.Hypotheses.Reject(r.PathValue("id"), req.Version)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *Server) handleMarkConflict(w http.ResponseWriter, r *http.Request) {
	var req conflictReq
	if !decodeJSON(w, r, &req) {
		return
	}
	c, err := s.app.Hypotheses.MarkConflict(r.PathValue("id"), req.OtherID, req.Kind)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) handleListConflicts(w http.ResponseWriter, r *http.Request) {
	cs, err := s.app.Hypotheses.ListConflicts(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

func (s *Server) handleResolveConflict(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Resolution string `json:"resolution"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	c, err := s.app.Hypotheses.ResolveConflict(r.PathValue("id"), req.Resolution)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
