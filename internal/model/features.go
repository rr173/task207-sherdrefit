package model

import (
	"math"
	"strings"
)

// EdgeProfile 陶片边缘的结构化曲率特征。
//
// Points 为沿边缘逆时针方向均匀采样的曲率值序列（单位 1/cm）。
// 长度不小于 3，否则无法参与相容度计算。
type EdgeProfile struct {
	Points []float64
	Length float64 // 边缘实际长度（cm）
}

// GlazeLayer 陶片釉色层描述，用于釉色连续性判定。
type GlazeLayer struct {
	Color     string  // 釉色名（如 celadon / brown / white）
	Thickness float64 // 釉层厚度（mm）
	Texture   string  // 表面纹理描述
}

// BreakMarkKind 断口标记类别：凸起或凹陷。
type BreakMarkKind string

const (
	// BreakMarkConvex 凸起断口。
	BreakMarkConvex BreakMarkKind = "convex"
	// BreakMarkConcave 凹陷断口。
	BreakMarkConcave BreakMarkKind = "concave"
)

// BreakMark 沿边缘的一个可辨识断口标记。
type BreakMark struct {
	Kind     BreakMarkKind
	Position float64 // 沿边缘归一化位置 0..1
	Width    float64 // 标记宽度（mm）
}

// Validate 校验边缘特征是否可用于匹配计算。
func (e EdgeProfile) Validate() error {
	if len(e.Points) < 3 {
		return NewAppError(422, "edge_points_insufficient", "edge profile requires at least 3 curvature samples", nil)
	}
	for _, p := range e.Points {
		if math.IsNaN(p) || math.IsInf(p, 0) {
			return NewAppError(422, "edge_points_invalid", "edge curvature contains NaN or Inf", nil)
		}
	}
	if e.Length <= 0 {
		return NewAppError(422, "edge_length_invalid", "edge length must be positive", nil)
	}
	return nil
}

// Validate 校验釉色层描述。
func (g GlazeLayer) Validate() error {
	if strings.TrimSpace(g.Color) == "" {
		return NewAppError(422, "glaze_color_required", "glaze color is required", nil)
	}
	if g.Thickness < 0 {
		return NewAppError(422, "glaze_thickness_invalid", "glaze thickness cannot be negative", nil)
	}
	return nil
}

// Validate 校验断口标记。
func (m BreakMark) Validate() error {
	if m.Kind != BreakMarkConvex && m.Kind != BreakMarkConcave {
		return NewAppError(422, "break_mark_kind_invalid", "break mark kind must be convex or concave", nil)
	}
	if m.Position < 0 || m.Position > 1 {
		return NewAppError(422, "break_mark_position_invalid", "break mark position must be within [0,1]", nil)
	}
	if m.Width <= 0 {
		return NewAppError(422, "break_mark_width_invalid", "break mark width must be positive", nil)
	}
	return nil
}

// HasEdgeFeatures 判断陶片是否已录入可匹配的边缘特征。
func (s *Sherd) HasEdgeFeatures() bool {
	return len(s.EdgeProfile.Points) >= 3 && s.EdgeProfile.Length > 0
}

// IsMatchCandidate reports whether a sherd may participate in a candidate
// computation. Only a matchable sherd is eligible: sherds locked into a
// confirmed group (grouped) or ruled out (excluded), as well as those still
// awaiting features (undescribed), must not re-enter candidate results on
// recompute — they are filtered out here so the matching service and the
// engine share one notion of eligibility.
func (s *Sherd) IsMatchCandidate() bool {
	return s.Status == SherdMatchable && s.HasEdgeFeatures()
}
