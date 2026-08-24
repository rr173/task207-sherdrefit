package hypothesis

import "task207-sherdrefit/internal/model"

// ConflictKind 冲突类型。
const (
	// KindSharedSherd 共享陶片：两条假设包含同一片陶片，无法同时成立。
	KindSharedSherd = "shared_sherd"
	// KindMutualExclusion 显式互斥：研究者标记两条假设互斥。
	KindMutualExclusion = "mutual_exclusion"
)

// Conflicts 在假设集合中找出全部互斥对（共享陶片或显式互斥）。
//
// 返回的每对 (A,B) 按 ID 字典序归一化，避免重复。
func Conflicts(hypotheses []*model.Hypothesis) []model.Conflict {
	var out []model.Conflict
	for i := 0; i < len(hypotheses); i++ {
		for j := i + 1; j < len(hypotheses); j++ {
			a, b := hypotheses[i], hypotheses[j]
			shared := SharedSherds(a.Members, b.Members)
			if len(shared) == 0 {
				continue
			}
			kind := KindSharedSherd
			if a.Status == model.HypothesisMutuallyExclusive || b.Status == model.HypothesisMutuallyExclusive {
				kind = KindMutualExclusion
			}
			// 同一对假设的冲突无方向，按 ID 字典序归一化以复用同一条记录。
			ha, hb := model.CanonicalPair(a.ID, b.ID)
			out = append(out, model.Conflict{
				BatchID:     a.BatchID,
				HypothesisA: ha,
				HypothesisB: hb,
				Kind:        kind,
			})
		}
	}
	return out
}

// HasSharedSherd 判断目标假设与任一已确认假设是否共享陶片。
func HasSharedSherd(target *model.Hypothesis, confirmed []*model.Hypothesis) (string, bool) {
	for _, c := range confirmed {
		if c.ID == target.ID {
			continue
		}
		if shared := SharedSherds(target.Members, c.Members); len(shared) > 0 {
			return c.ID, true
		}
	}
	return "", false
}
