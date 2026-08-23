// Package evidence 汇总假设的证据，生成可读的证据报告。
package evidence

import (
	"fmt"
	"strings"

	"task207-sherdrefit/internal/model"
)

// Summary 证据摘要：支持/否决计数。
type Summary struct {
	Supports int
	Refutes  int
}

// Summarize 统计证据列表。
func Summarize(evs []model.Evidence) Summary {
	var s Summary
	for _, e := range evs {
		if e.Supports {
			s.Supports++
		} else {
			s.Refutes++
		}
	}
	return s
}

// BuildReport 为假设构建证据报告（Markdown 文本）。
func BuildReport(h *model.Hypothesis, evs []model.Evidence) string {
	sum := Summarize(evs)
	var b strings.Builder
	fmt.Fprintf(&b, "# 拼接假设证据报告\n\n")
	fmt.Fprintf(&b, "- 假设：%s（%s）\n", h.Name, h.ID)
	fmt.Fprintf(&b, "- 状态：%s\n", h.Status)
	fmt.Fprintf(&b, "- 成员陶片：%s\n", strings.Join(h.Members, ", "))
	fmt.Fprintf(&b, "- 支持证据：%d 条；否决证据：%d 条\n\n", sum.Supports, sum.Refutes)

	if len(evs) == 0 {
		b.WriteString("（暂无证据）\n")
		return b.String()
	}
	b.WriteString("| 类型 | 结论 | 说明 | 关联陶片 |\n")
	b.WriteString("|------|------|------|----------|\n")
	for _, e := range evs {
		verdict := "否决"
		if e.Supports {
			verdict = "支持"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", e.Kind, verdict, e.Description, strings.Join(e.SherdRefs, ", "))
	}
	return b.String()
}
