package service

import (
	"strings"

	"task207-sherdrefit/internal/evidence"
	"task207-sherdrefit/internal/hypothesis"
	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/store"
)

// HypothesisService 拼接假设编排：组合碎片、证据、确认/否决与互斥冲突。
type HypothesisService struct {
	hypotheses *store.HypothesisStore
	evidence   *store.EvidenceStore
	conflicts  *store.ConflictStore
	sherds     *store.SherdStore
	batches    *store.BatchStore
}

// NewHypothesisService 构造假设服务。
func NewHypothesisService(db *store.DB) *HypothesisService {
	return &HypothesisService{
		hypotheses: store.NewHypothesisStore(db),
		evidence:   store.NewEvidenceStore(db),
		conflicts:  store.NewConflictStore(db),
		sherds:     store.NewSherdStore(db),
		batches:    store.NewBatchStore(db),
	}
}

// Create 创建拼接假设（草拟态），校验成员陶片均属于同一批次且非排除状态。
func (s *HypothesisService) Create(batchID, name string, members []string) (*model.Hypothesis, error) {
	batch, err := s.batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	if batch.Status == model.BatchSealed {
		return nil, model.NewAppError(409, "batch_sealed", "cannot create hypothesis on sealed batch", nil)
	}
	if strings.TrimSpace(name) == "" {
		return nil, model.NewAppError(422, "name_required", "hypothesis name is required", nil)
	}
	if len(members) < 2 {
		return nil, model.NewAppError(422, "members_insufficient", "hypothesis requires at least 2 members", nil)
	}
	if err := s.validateMembers(batchID, members); err != nil {
		return nil, err
	}
	h := &model.Hypothesis{
		BatchID: batchID,
		Name:    name,
		Members: dedupe(members),
		Status:  model.HypothesisDraft,
	}
	if err := s.hypotheses.Create(h); err != nil {
		return nil, err
	}
	return h, nil
}

// Get 按 ID 读取假设。
func (s *HypothesisService) Get(id string) (*model.Hypothesis, error) {
	return s.hypotheses.Get(id)
}

// ListByBatch 列出批次假设。
func (s *HypothesisService) ListByBatch(batchID string) ([]*model.Hypothesis, error) {
	return s.hypotheses.ListByBatch(batchID)
}

// AddMembers 追加成员陶片（乐观锁）。
func (s *HypothesisService) AddMembers(id string, memberIDs []string, expectedVersion int) (*model.Hypothesis, error) {
	h, err := s.hypotheses.Get(id)
	if err != nil {
		return nil, err
	}
	if h.Status == model.HypothesisConfirmed || h.Status == model.HypothesisRejected {
		return nil, model.NewAppError(409, "hypothesis_locked", "confirmed/rejected hypothesis cannot change members", nil)
	}
	if err := s.validateMembers(h.BatchID, memberIDs); err != nil {
		return nil, err
	}
	return s.hypotheses.AddMembers(id, memberIDs, expectedVersion)
}

// AddEvidence 为假设添加证据；支持性证据把草拟态推进到待证据态。
func (s *HypothesisService) AddEvidence(hypID, kind, description string, supports bool, sherdRefs []string) (*model.Evidence, error) {
	h, err := s.hypotheses.Get(hypID)
	if err != nil {
		return nil, err
	}
	if h.Status == model.HypothesisConfirmed || h.Status == model.HypothesisRejected {
		return nil, model.NewAppError(409, "hypothesis_locked", "cannot add evidence to terminal hypothesis", nil)
	}
	kind = strings.TrimSpace(kind)
	description = strings.TrimSpace(description)
	if kind == "" || description == "" {
		return nil, model.NewAppError(422, "evidence_required", "evidence kind and description are required", nil)
	}
	e := &model.Evidence{
		HypothesisID: hypID,
		Kind:         kind,
		Description:  description,
		Supports:     supports,
		SherdRefs:    sherdRefs,
	}
	if err := s.evidence.Add(e); err != nil {
		return nil, err
	}
	if supports && h.Status == model.HypothesisDraft {
		if _, err := s.hypotheses.Transition(hypID, model.HypothesisAwaitingEvidence, h.Version); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// ListEvidence 列出假设证据。
func (s *HypothesisService) ListEvidence(hypID string) ([]model.Evidence, error) {
	return s.evidence.ListByHypothesis(hypID)
}

// Confirm 确认假设。强制不变量：成员陶片不得归属其它确认组；与其它已确认假设不得共享陶片。
func (s *HypothesisService) Confirm(id string, expectedVersion int) (*model.Hypothesis, error) {
	h, err := s.hypotheses.Get(id)
	if err != nil {
		return nil, err
	}
	if h.Status == model.HypothesisConfirmed {
		return h, nil // 幂等
	}
	if h.Status == model.HypothesisRejected {
		return nil, model.NewAppError(409, "hypothesis_rejected", "rejected hypothesis cannot be confirmed", nil)
	}
	all, err := s.hypotheses.ListByBatch(h.BatchID)
	if err != nil {
		return nil, err
	}
	g := hypothesis.NewGraph(all)

	// 不变量 1：成员陶片不可已归属其它确认组。
	for _, m := range h.Members {
		owners := g.SherdOwners(m)
		if len(owners) > 0 {
			return nil, model.NewAppError(409, "shared_sherd",
				"sherd "+m+" already belongs to confirmed hypothesis "+owners[0], model.ErrSharedSherd)
		}
	}
	// 不变量 2：不可与已确认假设共享陶片。
	if owner, ok := hypothesis.HasSharedSherd(h, g.Confirmed()); ok {
		return nil, model.NewAppError(409, "mutual_exclusion",
			"hypothesis shares sherd with confirmed hypothesis "+owner, model.ErrMutualExclusion)
	}

	confirmed, err := s.hypotheses.Transition(id, model.HypothesisConfirmed, expectedVersion)
	if err != nil {
		return nil, err
	}
	// 锁定成员陶片归属。
	for _, m := range h.Members {
		sh, err := s.sherds.Get(m)
		if err != nil {
			return nil, err
		}
		if sh.Status == model.SherdGrouped && (sh.GroupID == nil || *sh.GroupID != id) {
			return nil, model.NewAppError(409, "shared_sherd", "sherd "+m+" already grouped", model.ErrSharedSherd)
		}
		if err := s.sherds.SetGroup(m, &id, sh.Version); err != nil {
			return nil, err
		}
	}
	return confirmed, nil
}

// Reject 否决假设（终态）。
func (s *HypothesisService) Reject(id string, expectedVersion int) (*model.Hypothesis, error) {
	h, err := s.hypotheses.Get(id)
	if err != nil {
		return nil, err
	}
	if h.Status == model.HypothesisRejected {
		return h, nil // 幂等
	}
	if h.Status == model.HypothesisConfirmed {
		return nil, model.NewAppError(409, "hypothesis_confirmed", "confirmed hypothesis cannot be rejected", nil)
	}
	return s.hypotheses.Transition(id, model.HypothesisRejected, expectedVersion)
}

// MarkConflict 标记两条假设显式互斥。
func (s *HypothesisService) MarkConflict(hypA, hypB, kind string) (*model.Conflict, error) {
	a, err := s.hypotheses.Get(hypA)
	if err != nil {
		return nil, err
	}
	b, err := s.hypotheses.Get(hypB)
	if err != nil {
		return nil, err
	}
	if a.BatchID != b.BatchID {
		return nil, model.NewAppError(422, "cross_batch_conflict", "hypotheses must belong to the same batch", nil)
	}
	if kind == "" {
		kind = hypothesis.KindMutualExclusion
	}
	c := &model.Conflict{
		BatchID:     a.BatchID,
		HypothesisA: func() string { x, _ := model.CanonicalPair(hypA, hypB); return x }(),
		HypothesisB: func() string { _, y := model.CanonicalPair(hypA, hypB); return y }(),
		Kind:        kind,
	}
	if err := s.conflicts.Add(c); err != nil {
		return nil, err
	}
	return c, nil
}

// ListConflicts 列出批次冲突。
func (s *HypothesisService) ListConflicts(batchID string) ([]*model.Conflict, error) {
	return s.conflicts.ListByBatch(batchID)
}

// ResolveConflict 解决冲突。
func (s *HypothesisService) ResolveConflict(id, resolution string) (*model.Conflict, error) {
	return s.conflicts.Resolve(id, strings.TrimSpace(resolution))
}

// Report 生成假设证据报告。
func (s *HypothesisService) Report(hypID string) (string, error) {
	h, err := s.hypotheses.Get(hypID)
	if err != nil {
		return "", err
	}
	evs, err := s.evidence.ListByHypothesis(hypID)
	if err != nil {
		return "", err
	}
	return evidence.BuildReport(h, evs), nil
}

// validateMembers 校验成员陶片属于批次且未排除。
func (s *HypothesisService) validateMembers(batchID string, members []string) error {
	seen := make(map[string]struct{})
	for _, m := range members {
		if _, dup := seen[m]; dup {
			return model.NewAppError(422, "duplicate_member", "duplicate member sherd "+m, nil)
		}
		seen[m] = struct{}{}
		sh, err := s.sherds.Get(m)
		if err != nil {
			return err
		}
		if sh.BatchID != batchID {
			return model.NewAppError(422, "cross_batch_member", "sherd "+m+" does not belong to batch "+batchID, nil)
		}
		if sh.Status == model.SherdExcluded {
			return model.NewAppError(422, "excluded_member", "sherd "+m+" is excluded", nil)
		}
	}
	return nil
}

// dedupe 去重并保持顺序。
func dedupe(in []string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
