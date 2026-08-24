package service

import (
	"encoding/json"
	"strings"

	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/store"
)

// VersionService 研究版本编排：快照构建、共享与冻结。
type VersionService struct {
	versions   *store.VersionStore
	batches    *store.BatchStore
	sherds     *store.SherdStore
	matches    *store.MatchStore
	hypotheses *store.HypothesisStore
	evidence   *store.EvidenceStore
	conflicts  *store.ConflictStore
}

// NewVersionService 构造版本服务。
func NewVersionService(db *store.DB) *VersionService {
	return &VersionService{
		versions:   store.NewVersionStore(db),
		batches:    store.NewBatchStore(db),
		sherds:     store.NewSherdStore(db),
		matches:    store.NewMatchStore(db),
		hypotheses: store.NewHypothesisStore(db),
		evidence:   store.NewEvidenceStore(db),
		conflicts:  store.NewConflictStore(db),
	}
}

// snapshot 研究版本快照的结构化内容。
type snapshot struct {
	Batch       model.ExcavationBatch       `json:"batch"`
	Sherds      []*model.Sherd              `json:"sherds"`
	Edges       []model.CandidateEdge       `json:"candidate_edges"`
	Hypotheses  []*model.Hypothesis         `json:"hypotheses"`
	Conflicts   []*model.Conflict           `json:"conflicts"`
	EvidenceMap map[string][]model.Evidence `json:"evidence_by_hypothesis"`
}

// BuildSnapshot 聚合批次当前全部研究结论为 JSON 快照。
func (s *VersionService) BuildSnapshot(batchID string) ([]byte, error) {
	batch, err := s.batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	sherds, err := s.sherds.ListByBatch(batchID)
	if err != nil {
		return nil, err
	}
	edges, err := s.matches.ListByBatch(batchID)
	if err != nil {
		return nil, err
	}
	hyps, err := s.hypotheses.ListByBatch(batchID)
	if err != nil {
		return nil, err
	}
	conflicts, err := s.conflicts.ListByBatch(batchID)
	if err != nil {
		return nil, err
	}
	em := make(map[string][]model.Evidence, len(hyps))
	for _, h := range hyps {
		evs, err := s.evidence.ListByHypothesis(h.ID)
		if err != nil {
			return nil, err
		}
		em[h.ID] = evs
	}
	return json.Marshal(snapshot{
		Batch:       *batch,
		Sherds:      sherds,
		Edges:       edges,
		Hypotheses:  hyps,
		Conflicts:   conflicts,
		EvidenceMap: em,
	})
}

// Create 基于当前批次状态创建草稿研究版本。
func (s *VersionService) Create(batchID, note string) (*model.ResearchVersion, error) {
	if _, err := s.batches.Get(batchID); err != nil {
		return nil, err
	}
	snap, err := s.BuildSnapshot(batchID)
	if err != nil {
		return nil, err
	}
	v := &model.ResearchVersion{
		BatchID:  batchID,
		Status:   model.VersionDraft,
		Snapshot: snap,
		Note:     strings.TrimSpace(note),
	}
	if err := s.versions.Create(v); err != nil {
		return nil, err
	}
	return v, nil
}

// Get 按 ID 读取研究版本。
func (s *VersionService) Get(id string) (*model.ResearchVersion, error) {
	return s.versions.Get(id)
}

// ListByBatch 列出批次研究版本。
func (s *VersionService) ListByBatch(batchID string) ([]*model.ResearchVersion, error) {
	return s.versions.ListByBatch(batchID)
}

// Share 版本进入共享态。
func (s *VersionService) Share(id string) (*model.ResearchVersion, error) {
	v, err := s.versions.Get(id)
	if err != nil {
		return nil, err
	}
	if v.Status == model.VersionFrozen {
		return nil, model.ErrFrozen
	}
	return s.versions.SetStatus(id, model.VersionShared)
}

// Freeze 冻结版本（不可改写），并把批次内既有冻结版本降级为替代版本。
func (s *VersionService) Freeze(id string) (*model.ResearchVersion, error) {
	v, err := s.versions.Get(id)
	if err != nil {
		return nil, err
	}
	if v.Status == model.VersionFrozen {
		return v, nil // 幂等
	}
	if !v.Status.CanFreeze() {
		return nil, model.ErrInvalidTransition
	}
	// 先把批次内既有冻结版本降级为替代版本，再把新版本置为冻结：
	// 若在冻结新版本之后再 Supersede，会因 WHERE status='frozen' 把刚冻结的新版本一并降级，
	// 导致当前结论基准（新冻结版本）与旧冻结版本一起变为替代状态。
	if err := s.versions.Supersede(v.BatchID); err != nil {
		return nil, err
	}
	if _, err := s.versions.SetStatus(id, model.VersionFrozen); err != nil {
		return nil, err
	}
	return s.versions.Get(id)
}
