package model

import "testing"

// TestBatchCanTransitionEnforcesStateMachine 锁定批次状态机的边界约束：
// recording → curating → sealed，不允许从记录中直接封存（跳过整理阶段）。
// 该回归覆盖一处历史缺陷：CanTransition 曾只校验双方枚举合法，
// 导致 recording→seal 可绕过候选匹配与假设整理直接封存。
func TestBatchCanTransitionEnforcesStateMachine(t *testing.T) {
	cases := []struct {
		from, to BatchStatus
		want     bool
	}{
		// 合法前向迁移。
		{BatchRecording, BatchCurating, true},
		{BatchCurating, BatchSealed, true},
		// 自迁移：同一状态视为合法（幂等友好，不改变状态）。
		{BatchRecording, BatchRecording, true},
		{BatchCurating, BatchCurating, true},
		{BatchSealed, BatchSealed, true},
		// 非法：从记录中直接封存——必须先经过整理阶段。
		{BatchRecording, BatchSealed, false},
		// 非法：封存后不可回退到记录或整理。
		{BatchSealed, BatchRecording, false},
		{BatchSealed, BatchCurating, false},
		// 非法：整理后不可回退到记录。
		{BatchCurating, BatchRecording, false},
	}
	for _, c := range cases {
		got := c.from.CanTransition(c.to)
		if got != c.want {
			t.Errorf("CanTransition(%s→%s) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}
