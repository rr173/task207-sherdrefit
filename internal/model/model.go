// Package model 定义考古陶片拼接假设证据台的领域实体与状态机。
//
// 核心实体：发掘批次、陶片、候选拼接边、拼接假设、证据、冲突、研究版本。
// 状态机流转在 service 层通过本包的类型与方法强制约束。
package model

import "time"

// BatchStatus 发掘批次状态。
type BatchStatus string

const (
	// BatchRecording 记录中：持续导入陶片与照片特征。
	BatchRecording BatchStatus = "recording"
	// BatchCurating 整理中：停止导入，进入匹配与假设阶段。
	BatchCurating BatchStatus = "curating"
	// BatchSealed 已封存：研究结论冻结，不可再变更。
	BatchSealed BatchStatus = "sealed"
)

// Valid 校验状态是否为合法枚举值。
func (s BatchStatus) Valid() bool {
	switch s {
	case BatchRecording, BatchCurating, BatchSealed:
		return true
	default:
		return false
	}
}

// batchTransitions 发掘批次合法的前向状态迁移边。
// recording → curating → sealed，封存后不可再迁移。
var batchTransitions = map[BatchStatus]map[BatchStatus]struct{}{
	BatchRecording: {BatchCurating: {}},
	BatchCurating:  {BatchSealed: {}},
}

// CanTransition reports whether a batch may move to the target state.
// 强制批次状态机边界：recording → curating → sealed，
// 不允许从记录中直接封存跳过整理（候选匹配与假设整理）阶段。
func (s BatchStatus) CanTransition(target BatchStatus) bool {
	if !s.Valid() || !target.Valid() {
		return false
	}
	if s == target {
		return true
	}
	edges, ok := batchTransitions[s]
	if !ok {
		return false
	}
	_, allowed := edges[target]
	return allowed
}

// ExcavationBatch 一次发掘批次，是陶片与研究的顶层容器。
type ExcavationBatch struct {
	ID        string
	Name      string
	Site      string
	Status    BatchStatus
	Version   int // 乐观锁版本号，并发写入冲突时递增返回
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SherdStatus 陶片状态。
type SherdStatus string

const (
	// SherdUndescribed 待描述：已登记但尚未录入边缘/釉色/断口特征。
	SherdUndescribed SherdStatus = "undescribed"
	// SherdMatchable 可匹配：特征齐备，可参与候选边计算。
	SherdMatchable SherdStatus = "matchable"
	// SherdGrouped 已归组：已被某个已确认拼接假设锁定。
	SherdGrouped SherdStatus = "grouped"
	// SherdExcluded 排除：判定为无关碎片，不再参与匹配。
	SherdExcluded SherdStatus = "excluded"
)

// Valid 校验陶片状态枚举。
func (s SherdStatus) Valid() bool {
	switch s {
	case SherdUndescribed, SherdMatchable, SherdGrouped, SherdExcluded:
		return true
	default:
		return false
	}
}

// Sherd 陶片，携带边缘曲率、釉色层与断口标记三类结构化特征。
type Sherd struct {
	ID          string
	BatchID     string
	Label       string
	PhotoHash   string // 照片内容哈希，全局幂等键
	EdgeProfile EdgeProfile
	GlazeLayer  GlazeLayer
	BreakMarks  []BreakMark
	Status      SherdStatus
	GroupID     *string // 归属确认组（拼接假设 ID），已归组时非空
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CandidateEdge 两片陶片之间的候选拼接边，由匹配算法计算得出。
type CandidateEdge struct {
	ID              string
	BatchID         string
	SherdA          string
	SherdB          string
	EdgeCompat      float64 // 边缘曲率相容度 0..1
	GlazeContinuity float64 // 釉色连续性 0..1
	BreakMatch      float64 // 断口标记匹配度 0..1
	Score           float64 // 综合得分 0..1
	ComputedAt      time.Time
}

// HypothesisStatus 拼接假设状态。
type HypothesisStatus string

const (
	// HypothesisDraft 草拟：已组合碎片，尚无证据。
	HypothesisDraft HypothesisStatus = "draft"
	// HypothesisAwaitingEvidence 待证据：已有部分证据，等待补强。
	HypothesisAwaitingEvidence HypothesisStatus = "awaiting_evidence"
	// HypothesisMutuallyExclusive 互斥：与其它假设共享陶片，不可同时确认。
	HypothesisMutuallyExclusive HypothesisStatus = "mutually_exclusive"
	// HypothesisConfirmed 已确认：证据充分且无互斥冲突，锁定成员陶片。
	HypothesisConfirmed HypothesisStatus = "confirmed"
	// HypothesisRejected 已否决：被证据否定或人工否决。
	HypothesisRejected HypothesisStatus = "rejected"
)

// Valid 校验假设状态枚举。
func (s HypothesisStatus) Valid() bool {
	switch s {
	case HypothesisDraft, HypothesisAwaitingEvidence, HypothesisMutuallyExclusive, HypothesisConfirmed, HypothesisRejected:
		return true
	default:
		return false
	}
}

// Hypothesis 拼接假设：把若干陶片组合为一条可反驳的复原主张。
type Hypothesis struct {
	ID        string
	BatchID   string
	Name      string
	Members   []string // 成员陶片 ID 有序列表
	Status    HypothesisStatus
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Evidence 假设的证据，支持或否决一条假设。
type Evidence struct {
	ID           string
	HypothesisID string
	Kind         string // break_fit / glaze / measurement / photo / note
	Description  string
	Supports     bool     // true=支持，false=否决
	SherdRefs    []string // 关联陶片 ID
	CreatedAt    time.Time
}

// Conflict 假设之间的冲突：共享陶片或显式互斥。
type Conflict struct {
	ID          string
	BatchID     string
	HypothesisA string
	HypothesisB string
	Kind        string // shared_sherd / mutual_exclusion
	Resolved    bool
	Resolution  string
	CreatedAt   time.Time
}

// VersionStatus 研究版本状态。
type VersionStatus string

const (
	// VersionDraft 草稿：尚未发布的研究快照。
	VersionDraft VersionStatus = "draft"
	// VersionShared 共享：可协作查看，仍可替换。
	VersionShared VersionStatus = "shared"
	// VersionFrozen 冻结：不可改写，作为结论基准。
	VersionFrozen VersionStatus = "frozen"
	// VersionSuperseded 替代：被后续冻结版本取代。
	VersionSuperseded VersionStatus = "superseded"
)

// Valid 校验版本状态枚举。
func (s VersionStatus) Valid() bool {
	switch s {
	case VersionDraft, VersionShared, VersionFrozen, VersionSuperseded:
		return true
	default:
		return false
	}
}

// ResearchVersion 一次研究版本快照，冻结后不可改写。
type ResearchVersion struct {
	ID        string
	BatchID   string
	Status    VersionStatus
	VersionNo int    // 批次内单调递增
	Snapshot  []byte // 研究结论快照（JSON）
	Note      string
	CreatedAt time.Time
}
