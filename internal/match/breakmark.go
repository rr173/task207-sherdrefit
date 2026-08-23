package match

import (
	"math"

	"task207-sherdrefit/internal/model"
)

// breakMatchTolerance 断口标记位置匹配容差（归一化位置）。
const breakMatchTolerance = 0.15

// BreakMarkMatch 计算两片陶片断口标记的互补匹配度（0..1）。
//
// 拼接时一片的凸起应对应另一片的凹陷，且沿边缘位置互补（posA ≈ 1 - posB）。
// 采用贪心匹配：遍历 A 的标记，在 B 中寻找 kind 互补、位置互补、宽度相近的未匹配标记。
// 无任何标记时返回 0.5（无信息中性值），避免惩罚缺少断口观测的陶片。
func BreakMarkMatch(a, b []model.BreakMark) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0.5
	}
	denom := math.Max(float64(len(a)), float64(len(b)))
	if denom == 0 {
		return 0
	}
	used := make([]bool, len(b))
	matched := 0
	for _, ma := range a {
		best := -1
		bestDist := math.MaxFloat64
		for j, mb := range b {
			if used[j] || !complementary(ma.Kind, mb.Kind) {
				continue
			}
			posDist := math.Abs(ma.Position - (1 - mb.Position))
			if posDist > breakMatchTolerance {
				continue
			}
			widthDist := math.Abs(ma.Width-mb.Width) / math.Max(math.Max(ma.Width, mb.Width), 1)
			dist := posDist + widthDist
			if dist < bestDist {
				bestDist = dist
				best = j
			}
		}
		if best >= 0 {
			used[best] = true
			matched++
		}
	}
	return float64(matched) / denom
}

// complementary 判断凸凹是否互补。
func complementary(a, b model.BreakMarkKind) bool {
	return (a == model.BreakMarkConvex && b == model.BreakMarkConcave) ||
		(a == model.BreakMarkConcave && b == model.BreakMarkConvex)
}
