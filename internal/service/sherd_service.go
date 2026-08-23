package service

import (
	"strings"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/store"
)

// SherdService 陶片编排：登记、特征更新、幂等与排除。
type SherdService struct {
	sherds  *store.SherdStore
	batches *store.BatchStore
}

// NewSherdService 构造陶片服务。
func NewSherdService(db *store.DB) *SherdService {
	return &SherdService{sherds: store.NewSherdStore(db), batches: store.NewBatchStore(db)}
}

// Create 登记陶片。同一照片哈希幂等：重复导入返回已有陶片而非新建。
func (s *SherdService) Create(batchID, label, photoHash string, edge model.EdgeProfile, glaze model.GlazeLayer, marks []model.BreakMark) (*model.Sherd, error) {
	batch, err := s.batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	if batch.Status == model.BatchSealed {
		return nil, model.NewAppError(409, "batch_sealed", "cannot add sherd to sealed batch", nil)
	}
	if strings.TrimSpace(label) == "" {
		return nil, model.NewAppError(422, "label_required", "sherd label is required", nil)
	}
	photoHash = strings.TrimSpace(photoHash)
	if photoHash == "" {
		return nil, model.NewAppError(422, "photo_hash_required", "photo hash is required", nil)
	}
	if err := glaze.Validate(); err != nil {
		return nil, err
	}
	// 幂等：相同照片返回已有陶片。
	if existing, err := s.sherds.GetByPhotoHash(photoHash); err == nil {
		if existing.SamePhoto(&model.Sherd{PhotoHash: photoHash}) {
			return existing, nil
		}
	} else if err != model.ErrNotFound {
		return nil, err
	}

	status := model.SherdUndescribed
	sh := &model.Sherd{
		BatchID:     batchID,
		Label:       label,
		PhotoHash:   photoHash,
		EdgeProfile: edge,
		GlazeLayer:  glaze,
		BreakMarks:  marks,
		Status:      status,
	}
	// 边缘特征齐备则立即可匹配。
	if sh.HasEdgeFeatures() {
		if err := edge.Validate(); err != nil {
			return nil, err
		}
		for _, m := range marks {
			if err := m.Validate(); err != nil {
				return nil, err
			}
		}
		sh.Status = model.SherdMatchable
	}
	if err := s.sherds.Create(sh); err != nil {
		return nil, err
	}
	return sh, nil
}

// Get 按 ID 读取陶片。
func (s *SherdService) Get(id string) (*model.Sherd, error) {
	return s.sherds.Get(id)
}

// ListByBatch 列出批次陶片。
func (s *SherdService) ListByBatch(batchID string) ([]*model.Sherd, error) {
	return s.sherds.ListByBatch(batchID)
}

// Update 更新陶片特征（乐观锁）。已归组或已封存批次的陶片不可改特征。
func (s *SherdService) Update(id, label string, edge model.EdgeProfile, glaze model.GlazeLayer, marks []model.BreakMark, expectedVersion int) (*model.Sherd, error) {
	cur, err := s.sherds.Get(id)
	if err != nil {
		return nil, err
	}
	batch, err := s.batches.Get(cur.BatchID)
	if err != nil {
		return nil, err
	}
	if batch.Status == model.BatchSealed {
		return nil, model.NewAppError(409, "batch_sealed", "cannot update sherd in sealed batch", nil)
	}
	if cur.Status == model.SherdGrouped {
		return nil, model.NewAppError(409, "sherd_grouped", "grouped sherd features are locked", nil)
	}
	if err := edge.Validate(); err != nil {
		return nil, err
	}
	if err := glaze.Validate(); err != nil {
		return nil, err
	}
	for _, m := range marks {
		if err := m.Validate(); err != nil {
			return nil, err
		}
	}
	cur.Label = label
	cur.EdgeProfile = edge
	cur.GlazeLayer = glaze
	cur.BreakMarks = marks
	// 补齐特征后进入可匹配状态。
	if cur.Status == model.SherdUndescribed && cur.HasEdgeFeatures() {
		cur.Status = model.SherdMatchable
	}
	return s.sherds.Update(cur, expectedVersion)
}

// Exclude 排除陶片：判定为无关碎片，不再参与匹配。已归组陶片不可排除。
func (s *SherdService) Exclude(id string, expectedVersion int) (*model.Sherd, error) {
	cur, err := s.sherds.Get(id)
	if err != nil {
		return nil, err
	}
	batch, err := s.batches.Get(cur.BatchID)
	if err != nil {
		return nil, err
	}
	if batch.Status == model.BatchSealed {
		return nil, model.NewAppError(409, "batch_sealed", "cannot exclude sherd in sealed batch", nil)
	}
	if cur.Status == model.SherdGrouped {
		return nil, model.NewAppError(409, "sherd_grouped", "grouped sherd cannot be excluded", nil)
	}
	if cur.Status == model.SherdExcluded {
		return cur, nil // 幂等
	}
	if err := s.sherds.SetStatus(id, model.SherdExcluded, expectedVersion); err != nil {
		return nil, err
	}
	return s.sherds.Get(id)
}
