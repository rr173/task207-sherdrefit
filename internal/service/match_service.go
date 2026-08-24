package service

import (
	"task207-sherdrefit/internal/match"
	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/store"
)

// MatchService 候选拼接边编排：批量计算与查询。
type MatchService struct {
	matches *store.MatchStore
	sherds  *store.SherdStore
	batches *store.BatchStore
	engine  *match.Engine
}

// NewMatchService 构造候选边服务。
func NewMatchService(db *store.DB) *MatchService {
	return &MatchService{
		matches: store.NewMatchStore(db),
		sherds:  store.NewSherdStore(db),
		batches: store.NewBatchStore(db),
		engine:  match.NewEngine(),
	}
}

// Compute 对批次内全部可匹配陶片两两计算候选拼接边，覆盖式刷新存储。
func (s *MatchService) Compute(batchID string) ([]model.CandidateEdge, error) {
	batch, err := s.batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	if batch == nil {
		// 批次不存在：返回资源不存在错误，而非空指针崩溃。
		return nil, model.NewAppError(404, "batch_not_found", "batch not found: "+batchID, model.ErrNotFound)
	}
	if batch.Status == model.BatchSealed {
		return nil, model.NewAppError(409, "batch_sealed", "cannot compute matches on sealed batch", nil)
	}
	sherds, err := s.sherds.ListByBatch(batchID)
	if err != nil {
		return nil, err
	}
	var eligible int
	for _, sh := range sherds {
		if sh.Status == model.SherdMatchable {
			eligible++
		}
	}
	if eligible < 2 {
		return nil, model.NewAppError(422, "insufficient_sherds",
			"need at least 2 matchable sherds to compute candidate edges", nil)
	}
	edges := s.engine.Compute(sherds)
	if err := s.matches.ReplaceBatch(batchID, edges); err != nil {
		return nil, err
	}
	return s.matches.ListByBatch(batchID)
}

// ListByBatch 列出批次候选边。
func (s *MatchService) ListByBatch(batchID string) ([]model.CandidateEdge, error) {
	return s.matches.ListByBatch(batchID)
}

// Get 按 ID 读取候选边。
func (s *MatchService) Get(id string) (*model.CandidateEdge, error) {
	return s.matches.Get(id)
}
