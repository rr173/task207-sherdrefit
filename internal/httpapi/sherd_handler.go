package httpapi

import (
	"net/http"

	"task207-sherdrefit/internal/model"
)

// sherdReq 创建/更新陶片的请求体。
type sherdReq struct {
	Label       string              `json:"label"`
	PhotoHash   string              `json:"photo_hash"`
	EdgePoints  []float64           `json:"edge_points"`
	EdgeLength  float64             `json:"edge_length"`
	GlazeColor  string              `json:"glaze_color"`
	GlazeThick  float64             `json:"glaze_thickness"`
	GlazeTex    string              `json:"glaze_texture"`
	BreakMarks  []breakMarkReq      `json:"break_marks"`
	Version     int                 `json:"version"`
}

type breakMarkReq struct {
	Kind     string  `json:"kind"`
	Position float64 `json:"position"`
	Width    float64 `json:"width"`
}

func (r *sherdReq) edgeProfile() model.EdgeProfile {
	return model.EdgeProfile{Points: r.EdgePoints, Length: r.EdgeLength}
}

func (r *sherdReq) glazeLayer() model.GlazeLayer {
	return model.GlazeLayer{Color: r.GlazeColor, Thickness: r.GlazeThick, Texture: r.GlazeTex}
}

func (r *sherdReq) marks() []model.BreakMark {
	out := make([]model.BreakMark, 0, len(r.BreakMarks))
	for _, m := range r.BreakMarks {
		out = append(out, model.BreakMark{Kind: model.BreakMarkKind(m.Kind), Position: m.Position, Width: m.Width})
	}
	return out
}

func (s *Server) handleCreateSherd(w http.ResponseWriter, r *http.Request) {
	var req sherdReq
	if !decodeJSON(w, r, &req) {
		return
	}
	sh, err := s.app.Sherds.Create(
		r.PathValue("id"), req.Label, req.PhotoHash, req.edgeProfile(), req.glazeLayer(), req.marks())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sh)
}

func (s *Server) handleListSherds(w http.ResponseWriter, r *http.Request) {
	sherds, err := s.app.Sherds.ListByBatch(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sherds)
}

func (s *Server) handleGetSherd(w http.ResponseWriter, r *http.Request) {
	sh, err := s.app.Sherds.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sh)
}

func (s *Server) handleUpdateSherd(w http.ResponseWriter, r *http.Request) {
	var req sherdReq
	if !decodeJSON(w, r, &req) {
		return
	}
	sh, err := s.app.Sherds.Update(
		r.PathValue("id"), req.Label, req.edgeProfile(), req.glazeLayer(), req.marks(), req.Version)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sh)
}

func (s *Server) handleExcludeSherd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version int `json:"version"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	sh, err := s.app.Sherds.Exclude(r.PathValue("id"), req.Version)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sh)
}
