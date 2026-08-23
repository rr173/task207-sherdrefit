package httpapi

import (
	"net/http"

	"task207-sherdrefit/internal/service"
)

// Server HTTP 服务，持有应用编排与路由。
type Server struct {
	app *service.App
}

// New 构造 HTTP 服务。
func New(app *service.App) *Server { return &Server{app: app} }

// Handler 装配全部路由（统一 /api 前缀）。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// 批次
	mux.HandleFunc("POST /api/batches", s.handleCreateBatch)
	mux.HandleFunc("GET /api/batches", s.handleListBatches)
	mux.HandleFunc("GET /api/batches/{id}", s.handleGetBatch)
	mux.HandleFunc("POST /api/batches/{id}/curate", s.handleCurateBatch)
	mux.HandleFunc("POST /api/batches/{id}/seal", s.handleSealBatch)

	// 陶片
	mux.HandleFunc("POST /api/batches/{id}/sherds", s.handleCreateSherd)
	mux.HandleFunc("GET /api/batches/{id}/sherds", s.handleListSherds)
	mux.HandleFunc("GET /api/sherds/{id}", s.handleGetSherd)
	mux.HandleFunc("PUT /api/sherds/{id}", s.handleUpdateSherd)
	mux.HandleFunc("POST /api/sherds/{id}/exclude", s.handleExcludeSherd)

	// 候选边
	mux.HandleFunc("POST /api/batches/{id}/matches/compute", s.handleComputeMatches)
	mux.HandleFunc("GET /api/batches/{id}/matches", s.handleListMatches)
	mux.HandleFunc("GET /api/matches/{id}", s.handleGetMatch)

	// 假设
	mux.HandleFunc("POST /api/batches/{id}/hypotheses", s.handleCreateHypothesis)
	mux.HandleFunc("GET /api/batches/{id}/hypotheses", s.handleListHypotheses)
	mux.HandleFunc("GET /api/hypotheses/{id}", s.handleGetHypothesis)
	mux.HandleFunc("POST /api/hypotheses/{id}/members", s.handleAddMembers)
	mux.HandleFunc("POST /api/hypotheses/{id}/evidence", s.handleAddEvidence)
	mux.HandleFunc("GET /api/hypotheses/{id}/evidence", s.handleListEvidence)
	mux.HandleFunc("POST /api/hypotheses/{id}/confirm", s.handleConfirmHypothesis)
	mux.HandleFunc("POST /api/hypotheses/{id}/reject", s.handleRejectHypothesis)
	mux.HandleFunc("POST /api/hypotheses/{id}/conflict", s.handleMarkConflict)

	// 冲突
	mux.HandleFunc("GET /api/batches/{id}/conflicts", s.handleListConflicts)
	mux.HandleFunc("POST /api/conflicts/{id}/resolve", s.handleResolveConflict)

	// 研究版本
	mux.HandleFunc("POST /api/batches/{id}/versions", s.handleCreateVersion)
	mux.HandleFunc("GET /api/batches/{id}/versions", s.handleListVersions)
	mux.HandleFunc("GET /api/versions/{id}", s.handleGetVersion)
	mux.HandleFunc("POST /api/versions/{id}/freeze", s.handleFreezeVersion)

	// 系统
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/selfcheck", s.handleSelfCheck)
	mux.HandleFunc("GET /api/stats", s.handleStats)

	// Web 页面
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /static/", s.handleStatic)

	return mux
}
