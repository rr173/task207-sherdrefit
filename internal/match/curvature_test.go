package match

import (
	"math"
	"testing"
)

// wave 生成三角波曲率序列。
func wave(n, period int) []float64 {
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		p := float64(i%period) / float64(period)
		switch {
		case p < 0.25:
			out[i] = 4 * p
		case p < 0.75:
			out[i] = 2 - 4*p
		default:
			out[i] = 4*p - 4
		}
	}
	return out
}

func reverse(in []float64) []float64 {
	out := make([]float64, len(in))
	for i, v := range in {
		out[len(in)-1-i] = v
	}
	return out
}

func TestCurvatureCompatComplementary(t *testing.T) {
	a := wave(16, 16)
	b := reverse(a)
	got := CurvatureCompat(a, b, 10.0, 10.0)
	if got < 0.85 {
		t.Fatalf("expected high compatibility for complementary edges, got %.3f", got)
	}
}

func TestCurvatureCompatUnrelated(t *testing.T) {
	a := wave(16, 16)
	c := make([]float64, 16) // 恒定曲率（直线边缘）
	for i := range c {
		c[i] = 3.0
	}
	got := CurvatureCompat(a, c, 10.0, 10.0)
	if got > 0.55 {
		t.Fatalf("expected low compatibility for unrelated edges, got %.3f", got)
	}
}

func TestCurvatureCompatLengthMismatch(t *testing.T) {
	a := wave(16, 16)
	b := reverse(a)
	got := CurvatureCompat(a, b, 10.0, 30.0)
	if got >= 1.0 {
		t.Fatalf("length mismatch should reduce compatibility, got %.3f", got)
	}
}

func TestResamplePreservesLength(t *testing.T) {
	in := wave(7, 7)
	out := resample(in, 32)
	if len(out) != 32 {
		t.Fatalf("expected 32 samples, got %d", len(out))
	}
	for _, v := range out {
		if math.IsNaN(v) {
			t.Fatal("resample produced NaN")
		}
	}
}

func TestPearsonPerfect(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{2, 4, 6, 8, 10}
	if r := pearson(x, y); math.Abs(r-1) > 1e-9 {
		t.Fatalf("expected perfect correlation, got %.6f", r)
	}
}

func TestPearsonNegative(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{-1, -2, -3, -4, -5}
	if r := pearson(x, y); math.Abs(r+1) > 1e-9 {
		t.Fatalf("expected perfect negative correlation, got %.6f", r)
	}
}
