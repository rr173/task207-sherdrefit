package match

import (
	"math"
	"strings"

	"task207-sherdrefit/internal/model"
)

// glazeAliases 常见釉色的同义分组，用于颜色连续性判定。
var glazeAliases = map[string]string{
	"celadon": "green", "青瓷": "green", "green": "green",
	"brown": "brown", "棕": "brown", "褐": "brown",
	"white": "white", "白": "white",
	"black": "black", "黑": "black",
	"red": "red", "红": "red", "赤": "red",
}

// normalizeGlaze 归一化釉色到分组键。
func normalizeGlaze(color string) string {
	c := strings.ToLower(strings.TrimSpace(color))
	if g, ok := glazeAliases[c]; ok {
		return g
	}
	return c
}

// GlazeContinuity 计算两片陶片釉色连续性（0..1）。
//
// 颜色一致性（同组）与釉层厚度接近度加权。
func GlazeContinuity(a, b model.GlazeLayer) float64 {
	colorMatch := 0.0
	if normalizeGlaze(a.Color) == normalizeGlaze(b.Color) {
		colorMatch = 1.0
	}
	thick := thicknessContinuity(a.Thickness, b.Thickness)
	return 0.6*colorMatch + 0.4*thick
}

// thicknessContinuity 釉层厚度接近度（0..1）。
func thicknessContinuity(a, b float64) float64 {
	mx := math.Max(math.Max(a, b), 1.0) // 避免厚度接近 0 时除零
	return 1 - math.Min(math.Abs(a-b)/mx, 1)
}
