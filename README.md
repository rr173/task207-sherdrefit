# task207-sherdrefit · 考古陶片拼接假设证据台

面向考古研究者的陶片拼接假设证据管理服务。研究者登记陶片的结构化特征（边缘曲率、釉色层、断口标记），服务计算边缘相容度与釉色连续性生成候选拼接边；研究者组合碎片形成可反驳的拼接假设、添加支持/否决证据、标记互斥冲突并冻结研究版本。

## 业务闭环

登记发掘批次 → 导入陶片特征（照片哈希幂等） → 计算候选拼接边 → 创建/组合拼接假设 → 添加证据与冲突 → 确认/否决假设 → 冻结研究版本 → 追加观测派生替代版本。

## 核心实体与状态机

| 实体 | 状态 |
|------|------|
| 发掘批次 | recording → curating → sealed |
| 陶片 | undescribed → matchable → grouped / excluded |
| 拼接假设 | draft → awaiting_evidence → confirmed / rejected（互斥时标记 mutually_exclusive） |
| 研究版本 | draft → shared → frozen → superseded |

## 标准命令

```bash
# 构建 / 静态检查 / 测试
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...

# 端到端自检（不启动服务，退出码 0/1）
go run ./cmd/sherdrefit --smoke-test

# 启动服务
go run ./cmd/sherdrefit --addr :8080 --db sherdrefit.db
```

## API 入口（统一 /api 前缀）

- 批次：`POST/GET /api/batches`、`GET /api/batches/{id}`、`POST /api/batches/{id}/curate`、`/seal`
- 陶片：`POST/GET /api/batches/{id}/sherds`、`GET/PUT /api/sherds/{id}`、`POST /api/sherds/{id}/exclude`
- 候选边：`POST /api/batches/{id}/matches/compute`、`GET /api/batches/{id}/matches`、`GET /api/matches/{id}`
- 假设：`POST/GET /api/batches/{id}/hypotheses`、`GET /api/hypotheses/{id}`、`POST .../members`、`POST/GET .../evidence`、`POST .../confirm`、`.../reject`、`.../conflict`
- 冲突：`GET /api/batches/{id}/conflicts`、`POST /api/conflicts/{id}/resolve`
- 版本：`POST/GET /api/batches/{id}/versions`、`GET /api/versions/{id}`、`POST /api/versions/{id}/freeze`
- 系统：`GET /api/health`、`GET /api/selfcheck`、`GET /api/stats`
- Web：`GET /`（研究者复核页面）

## 关键不变量

- 同一陶片只能归属一个确认组（已归组陶片不可重复入组、不可改特征、不可排除）。
- 互斥假设不可同时确认：确认时校验成员陶片与其它已确认假设是否共享陶片。
- 同一照片哈希幂等，重复导入返回既有陶片。
- 冻结研究版本不可改写，发布新版本自动把旧冻结版本降级为替代版本。
- 并发写入通过乐观锁版本号协调，冲突返回 409 version_conflict。

## 持久化

SQLite（`modernc.org/sqlite`，纯 Go 驱动，CGO 无关）。建表清单：`batches`、`sherds`、`sherd_break_marks`、`candidate_edges`、`hypotheses`、`hypothesis_members`、`evidence`、`conflicts`、`research_versions`。重启后重开同一数据库即可恢复全部研究状态。
