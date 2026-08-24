// Command sherdrefit 考古陶片拼接假设证据台入口。
//
// 支持三个标志：
//
//	--addr :8080         HTTP 监听地址
//	--db sherdrefit.db   SQLite 数据库路径
//	--smoke-test         不启动服务，执行端到端自检后退出（退出码 0/1）
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"task207-sherdrefit/internal/httpapi"
	"task207-sherdrefit/internal/model"
	"task207-sherdrefit/internal/service"
)

func main() {
	var (
		addr      = flag.String("addr", ":8080", "HTTP listen address")
		dbPath    = flag.String("db", "sherdrefit.db", "SQLite database path")
		smokeTest = flag.Bool("smoke-test", false, "run end-to-end smoke test and exit")
	)
	flag.Parse()

	if *smokeTest {
		if err := runSmoke(*dbPath); err != nil {
			log.Printf("SMOKE TEST FAILED: %v", err)
			os.Exit(1)
		}
		fmt.Println("SMOKE TEST OK")
		return
	}

	app, err := service.NewApp(*dbPath)
	if err != nil {
		log.Fatalf("init app: %v", err)
	}
	defer app.Close()

	srv := &http.Server{
		Addr:         *addr,
		Handler:      httpapi.New(app).Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	log.Printf("task207-sherdrefit listening on %s (db=%s)", *addr, *dbPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

// wave 生成三角波曲率序列（n 点，周期 period）。
func wave(n, period int) []float64 {
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		p := float64(i%period) / float64(period)
		// 0→1→-1→0 的三角波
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

// reverse 反转切片。
func reverse(in []float64) []float64 {
	out := make([]float64, len(in))
	for i, v := range in {
		out[len(in)-1-i] = v
	}
	return out
}

// sherdSpec 构造陶片特征的便捷参数。
type sherdSpec struct {
	label     string
	hash      string
	points    []float64
	length    float64
	glaze     string
	thick     float64
	breakMarks []model.BreakMark
}

func (sp sherdSpec) marks() []model.BreakMark {
	if sp.breakMarks == nil {
		return nil
	}
	return sp.breakMarks
}

// runSmoke 执行端到端场景（对齐 REQ-20260823-064 的端到端验收场景）：
//  1. 登记批次并导入四片陶片（a/b 互补、c/d 互补，釉色与断口各不相同）；
//  2. 计算候选边 → a-b、c-d 得分显著高于跨组配对的 a-c；
//  3. 补充断口证据后确认假设(a,b)、否决假设(c,d)；
//  4. 验证互斥不变量：复用已归组陶片 b 的新假设无法确认；
//  5. 冻结研究版本 v1，追加照片后发布 v2 → v1 自动降级为替代版本；
//  6. 关闭重开同一数据库验证持久化与重启恢复。
func runSmoke(dbPath string) error {
	_ = os.Remove(dbPath) // 从干净库开始
	app, err := service.NewApp(dbPath)
	if err != nil {
		return err
	}

	// 1) 登记批次并导入四片陶片
	batch, err := app.Batches.Create("Trench-7", "河姆渡遗址")
	if err != nil {
		return fmt.Errorf("create batch: %w", err)
	}
	base := wave(16, 16)
	specs := []sherdSpec{
		{"sherd-a", "sha-a", base, 10.0, "celadon", 1.2,
			[]model.BreakMark{{Kind: model.BreakMarkConvex, Position: 0.30, Width: 4.0}}},
		{"sherd-b", "sha-b", reverse(base), 10.0, "celadon", 1.3,
			[]model.BreakMark{{Kind: model.BreakMarkConcave, Position: 0.70, Width: 4.2}}},
		{"sherd-c", "sha-c", wave(16, 8), 12.0, "brown", 2.0,
			[]model.BreakMark{{Kind: model.BreakMarkConvex, Position: 0.40, Width: 6.0}}},
		{"sherd-d", "sha-d", reverse(wave(16, 8)), 12.0, "brown", 2.1,
			[]model.BreakMark{{Kind: model.BreakMarkConcave, Position: 0.60, Width: 6.1}}},
	}
	var ids = map[string]string{}
	for _, sp := range specs {
		sh, err := app.Sherds.Create(batch.ID, sp.label, sp.hash,
			model.EdgeProfile{Points: sp.points, Length: sp.length},
			model.GlazeLayer{Color: sp.glaze, Thickness: sp.thick},
			sp.marks())
		if err != nil {
			return fmt.Errorf("create sherd %s: %w", sp.label, err)
		}
		ids[sp.label] = sh.ID
		if sh.Status != model.SherdMatchable {
			return fmt.Errorf("sherd %s should be matchable, got %s", sp.label, sh.Status)
		}
	}

	// 2) 进入整理并计算候选边
	if _, err := app.Batches.Curate(batch.ID); err != nil {
		return fmt.Errorf("curate batch: %w", err)
	}
	edges, err := app.Matches.Compute(batch.ID)
	if err != nil {
		return fmt.Errorf("compute matches: %w", err)
	}
	scoreAB := findScore(edges, ids["sherd-a"], ids["sherd-b"])
	scoreCD := findScore(edges, ids["sherd-c"], ids["sherd-d"])
	scoreAC := findScore(edges, ids["sherd-a"], ids["sherd-c"])
	if scoreAB < 0.7 || scoreCD < 0.7 {
		return fmt.Errorf("expected high complementary scores, got ab=%.3f cd=%.3f", scoreAB, scoreCD)
	}
	if scoreAC > scoreAB {
		return fmt.Errorf("expected cross-group score lower than complementary, got ac=%.3f ab=%.3f", scoreAC, scoreAB)
	}

	// 3) 创建两组假设并分别确认/否决
	h1, err := app.Hypotheses.Create(batch.ID, "refit-a-b", []string{ids["sherd-a"], ids["sherd-b"]})
	if err != nil {
		return fmt.Errorf("create hypothesis a-b: %w", err)
	}
	h2, err := app.Hypotheses.Create(batch.ID, "refit-c-d", []string{ids["sherd-c"], ids["sherd-d"]})
	if err != nil {
		return fmt.Errorf("create hypothesis c-d: %w", err)
	}
	if _, err := app.Hypotheses.AddEvidence(h1.ID, "break_fit", "断口凸凹完全互补，位置吻合", true,
		[]string{ids["sherd-a"], ids["sherd-b"]}); err != nil {
		return fmt.Errorf("add evidence: %w", err)
	}
	// 添加证据触发状态流转（draft→awaiting_evidence），版本号递增，需重新获取。
	h1, err = app.Hypotheses.Get(h1.ID)
	if err != nil {
		return fmt.Errorf("reload hypothesis a-b: %w", err)
	}
	h1, err = app.Hypotheses.Confirm(h1.ID, h1.Version)
	if err != nil {
		return fmt.Errorf("confirm a-b: %w", err)
	}
	if h1.Status != model.HypothesisConfirmed {
		return fmt.Errorf("expected confirmed, got %s", h1.Status)
	}
	if _, err := app.Hypotheses.Reject(h2.ID, h2.Version); err != nil {
		return fmt.Errorf("reject c-d: %w", err)
	}

	// 4) 互斥不变量：复用已归组陶片 b 的新假设不可确认
	h3, err := app.Hypotheses.Create(batch.ID, "refit-b-c", []string{ids["sherd-b"], ids["sherd-c"]})
	if err != nil {
		return fmt.Errorf("create hypothesis b-c: %w", err)
	}
	if _, err := app.Hypotheses.Confirm(h3.ID, h3.Version); err == nil {
		return fmt.Errorf("expected mutual exclusion error for hypothesis reusing sherd-b")
	}

	// 5) 冻结研究版本 v1，追加照片后发布 v2
	v1, err := app.Versions.Create(batch.ID, "initial reconstruction")
	if err != nil {
		return fmt.Errorf("create version v1: %w", err)
	}
	// 草稿不能直接冻结，须先进入共享态作为结论基准前置条件
	v1, err = app.Versions.Share(v1.ID)
	if err != nil {
		return fmt.Errorf("share v1: %w", err)
	}
	if v1.Status != model.VersionShared {
		return fmt.Errorf("expected shared v1, got %s", v1.Status)
	}
	v1, err = app.Versions.Freeze(v1.ID)
	if err != nil {
		return fmt.Errorf("freeze v1: %w", err)
	}
	if v1.Status != model.VersionFrozen {
		return fmt.Errorf("expected frozen v1, got %s", v1.Status)
	}
	// 追加一张新照片（不同哈希）→ 新研究版本
	if _, err := app.Sherds.Create(batch.ID, "sherd-e", "sha-e",
		model.EdgeProfile{Points: wave(16, 5), Length: 9.0},
		model.GlazeLayer{Color: "celadon", Thickness: 1.4}, nil); err != nil {
		return fmt.Errorf("append sherd-e: %w", err)
	}
	v2, err := app.Versions.Create(batch.ID, "reconstruction with sherd-e")
	if err != nil {
		return fmt.Errorf("create version v2: %w", err)
	}
	// 同样须先共享再冻结
	if _, err := app.Versions.Share(v2.ID); err != nil {
		return fmt.Errorf("share v2: %w", err)
	}
	v2, err = app.Versions.Freeze(v2.ID)
	if err != nil {
		return fmt.Errorf("freeze v2: %w", err)
	}
	v1After, err := app.Versions.Get(v1.ID)
	if err != nil {
		return fmt.Errorf("get v1 after supersede: %w", err)
	}
	if v1After.Status != model.VersionSuperseded {
		return fmt.Errorf("expected v1 superseded, got %s", v1After.Status)
	}

	// 6) 重启恢复：关闭并重开同一数据库
	if err := app.Close(); err != nil {
		return err
	}
	app2, err := service.NewApp(dbPath)
	if err != nil {
		return fmt.Errorf("reopen db: %w", err)
	}
	defer app2.Close()

	batchB, err := app2.Batches.Get(batch.ID)
	if err != nil {
		return fmt.Errorf("reload batch: %w", err)
	}
	if batchB.Status != model.BatchCurating {
		return fmt.Errorf("batch status not recovered: %s", batchB.Status)
	}
	sherdsB, err := app2.Sherds.ListByBatch(batch.ID)
	if err != nil || len(sherdsB) != 5 {
		return fmt.Errorf("sherds not recovered: %d / %v", len(sherdsB), err)
	}
	h1B, err := app2.Hypotheses.Get(h1.ID)
	if err != nil {
		return fmt.Errorf("reload hypothesis: %w", err)
	}
	if h1B.Status != model.HypothesisConfirmed {
		return fmt.Errorf("hypothesis status not recovered: %s", h1B.Status)
	}
	edgesB, err := app2.Matches.ListByBatch(batch.ID)
	if err != nil || len(edgesB) == 0 {
		return fmt.Errorf("edges not recovered: %d / %v", len(edgesB), err)
	}
	v2B, err := app2.Versions.Get(v2.ID)
	if err != nil || v2B.Status != model.VersionFrozen {
		return fmt.Errorf("frozen version not recovered: %v", err)
	}

	fmt.Printf("smoke ok: batch=%s sherds=%d edges=%d confirmed=%s frozen_version=%d (superseded=%d)\n",
		batch.ID, len(sherdsB), len(edgesB), h1B.ID, v2B.VersionNo, v1After.VersionNo)
	return nil
}

// findScore 在候选边中查找 (a,b) 的得分，未找到返回 -1。
func findScore(edges []model.CandidateEdge, a, b string) float64 {
	for _, e := range edges {
		if (e.SherdA == a && e.SherdB == b) || (e.SherdA == b && e.SherdB == a) {
			return e.Score
		}
	}
	return -1
}
