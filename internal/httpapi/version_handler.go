package httpapi

import "net/http"

// versionReq 创建研究版本请求体。
type versionReq struct {
	Note string `json:"note"`
}

func (s *Server) handleCreateVersion(w http.ResponseWriter, r *http.Request) {
	var req versionReq
	if !decodeJSON(w, r, &req) {
		return
	}
	v, err := s.app.Versions.Create(r.PathValue("id"), req.Note)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleListVersions(w http.ResponseWriter, r *http.Request) {
	vs, err := s.app.Versions.ListByBatch(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, vs)
}

func (s *Server) handleGetVersion(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Versions.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleFreezeVersion(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Versions.Freeze(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
