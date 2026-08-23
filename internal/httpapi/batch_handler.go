package httpapi

import "net/http"

// createBatchReq 创建批次请求体。
type createBatchReq struct {
	Name string `json:"name"`
	Site string `json:"site"`
}

func (s *Server) handleCreateBatch(w http.ResponseWriter, r *http.Request) {
	var req createBatchReq
	if !decodeJSON(w, r, &req) {
		return
	}
	b, err := s.app.Batches.Create(req.Name, req.Site)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) handleListBatches(w http.ResponseWriter, r *http.Request) {
	batches, err := s.app.Batches.List()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, batches)
}

func (s *Server) handleGetBatch(w http.ResponseWriter, r *http.Request) {
	b, err := s.app.Batches.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleCurateBatch(w http.ResponseWriter, r *http.Request) {
	b, err := s.app.Batches.Curate(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleSealBatch(w http.ResponseWriter, r *http.Request) {
	b, err := s.app.Batches.Seal(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}
