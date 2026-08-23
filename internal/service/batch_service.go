package service

import (
	"strings"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/store"
)

// BatchService 发掘批次编排：创建、查询、状态流转（记录中→整理中→已封存）。
type BatchService struct {
	batches *store.BatchStore
}

// NewBatchService 构造批次服务。
func NewBatchService(db *store.DB) *BatchService {
	return &BatchService{batches: store.NewBatchStore(db)}
}

// Create 创建新批次（初始状态：记录中）。
func (s *BatchService) Create(name, site string) (*model.ExcavationBatch, error) {
	name = strings.TrimSpace(name)
	site = strings.TrimSpace(site)
	if name == "" {
		return nil, model.NewAppError(422, "name_required", "batch name is required", nil)
	}
	if site == "" {
		return nil, model.NewAppError(422, "site_required", "site is required", nil)
	}
	b := &model.ExcavationBatch{Name: name, Site: site, Status: model.BatchRecording}
	if err := s.batches.Create(b); err != nil {
		return nil, err
	}
	return b, nil
}

// Get 按 ID 读取批次。
func (s *BatchService) Get(id string) (*model.ExcavationBatch, error) {
	return s.batches.Get(id)
}

// List 列出全部批次。
func (s *BatchService) List() ([]*model.ExcavationBatch, error) {
	return s.batches.List()
}

// Curate 批次进入整理中：停止导入，开始匹配与假设。
func (s *BatchService) Curate(id string) (*model.ExcavationBatch, error) {
	b, err := s.batches.Get(id)
	if err != nil {
		return nil, err
	}
	if !b.Status.CanTransition(model.BatchCurating) {
		return nil, model.NewAppError(409, "invalid_transition",
			"only recording batch can be curated (current: "+string(b.Status)+")", nil)
	}
	return s.batches.Transition(id, model.BatchCurating, b.Version)
}

// Seal 封存批次：研究结论冻结，不再接受任何变更。
func (s *BatchService) Seal(id string) (*model.ExcavationBatch, error) {
	b, err := s.batches.Get(id)
	if err != nil {
		return nil, err
	}
	if !b.Status.CanTransition(model.BatchSealed) {
		return nil, model.NewAppError(409, "invalid_transition",
			"only curating batch can be sealed (current: "+string(b.Status)+")", nil)
	}
	return s.batches.Transition(id, model.BatchSealed, b.Version)
}
