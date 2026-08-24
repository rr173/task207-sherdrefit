// Package match 实现陶片拼接候选边的计算：边缘曲率相容度、釉色连续性与断口标记匹配。
//
// 拼接的核心假设：两片陶片若原属同一器壁，则一片的边缘轮廓与另一片沿拼接缝互补，
// 故比较时对其中一片的曲率序列做反向再求形状相似度。
package match

import "math"

// sampleLen 曲率序列重采样的固定点数。
const sampleLen = 32

// CurvatureCompat 计算两片陶片边缘曲率序列的相容度（0..1）。
//
// 步骤：线性插值重采样到相同长度 → 反转 B（拼接互补）→ Pearson 相关系数映射到
// [0,1] 作为形状分数 → 结合边缘长度接近度加权。
func CurvatureCompat(a, b []float64, lenA, lenB float64) float64 {
	if len(a) < 3 || len(b) < 3 {
		return 0
	}
	ra := resample(a, sampleLen)
	rb := resample(reverse(b), sampleLen)
	r := pearson(ra, rb)
	// 拼接边缘互补：反转后正相关才算形状匹配；负相关或不相关都不匹配。
	shape := math.Max(0, r)
	lengthCompat := lengthCompatibility(lenA, lenB)
	return 0.6*shape + 0.4*lengthCompat
}

// resample 用线性插值把序列重采样到固定长度 n。
func resample(src []float64, n int) []float64 {
	if len(src) == 0 {
		return make([]float64, n)
	}
	if len(src) == n {
		out := make([]float64, n)
		copy(out, src)
		return out
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		// 源坐标：把 [0, n) 映射到 [0, len(src)-1]。
		pos := float64(i) * float64(len(src)-1) / float64(n-1)
		lo := int(math.Floor(pos))
		hi := lo + 1
		if hi >= len(src) {
			hi = len(src) - 1
		}
		frac := pos - float64(lo)
		out[i] = src[lo]*(1-frac) + src[hi]*frac
	}
	return out
}

// reverse 反转曲率序列，用于拼接互补方向对齐。
func reverse(src []float64) []float64 {
	out := make([]float64, len(src))
	for i, v := range src {
		out[len(src)-1-i] = v
	}
	return out
}

// pearson 计算 Pearson 相关系数（-1..1）。标准差为 0 时返回 0。
func pearson(x, y []float64) float64 {
	if len(x) != len(y) || len(x) == 0 {
		return 0
	}
	var sx, sy, sxx, syy, sxy float64
	for i := range x {
		sx += x[i]
		sy += y[i]
	}
	n := float64(len(x))
	mx, my := sx/n, sy/n
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	if sxx == 0 || syy == 0 {
		return 0
	}
	return sxy / math.Sqrt(sxx*syy)
}

// lengthCompatibility 边缘长度接近度（0..1）。
func lengthCompatibility(lenA, lenB float64) float64 {
	mx := math.Max(lenA, lenB)
	if mx <= 0 {
		return 0
	}
	return 1 - math.Abs(lenA-lenB)/mx
}
