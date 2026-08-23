# 评测说明（BENZHI）

本文档面向自动化评测，说明 task207-sherdrefit 的构建、运行、API 与端到端自检契约。

## 环境

- Go：1.26.3（`GOTOOLCHAIN=local`，`CGO_ENABLED=0`）
- 依赖：`modernc.org/sqlite v1.52.0`（纯 Go，离线可构建）
- 组件版本锁：`component-versions.json`（go 1.26.3 / sqlite 3.46.1）

## 构建命令（均须真实通过，退出码 0）

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
```

## 端到端自检契约（--smoke-test）

`go run ./cmd/sherdrefit --smoke-test` 不启动长驻服务，而是执行完整业务闭环后以退出码 0 结束：

1. 登记批次并导入四片陶片（a/b 边缘互补、c/d 边缘互补，釉色与断口不同）；
2. 计算候选边，断言互补组得分显著高于跨组配对；
3. 补充断口证据后确认假设(a,b)、否决假设(c,d)；
4. 验证互斥不变量：复用已归组陶片的新假设确认失败；
5. 冻结版本 v1，追加照片后发布 v2，断言 v1 降级为替代版本；
6. 关闭重开同一数据库，断言批次/陶片/候选边/假设/冻结版本全量恢复。

输出末行 `SMOKE TEST OK`，任何断言失败退出码非 0。

## Docker 双架构

```bash
# 构建（amd64 默认，可传 arm64）
bash build_benzhi_docker.sh my-project linux/amd64
bash build_benzhi_docker.sh my-project linux/arm64

# 运行自检
docker run --rm my-project:latest          # 默认执行 --smoke-test
docker run --rm my-project:latest /app/sherdrefit --smoke-test
```

镜像入口：`ENTRYPOINT ["/app/sherdrefit"]`，`CMD ["--smoke-test"]`；追加路径参数会被 flag 解析当作位置参数，请勿在 `docker run` 里追加 `/app/...` 路径。

## HTTP API 契约

统一 JSON 响应信封：成功 `{"data": ...}`，失败 `{"error": "...", "code": "..."}`。

关键端点（前缀 `/api`）：

- `POST /api/batches` `{"name","site"}` → 批次
- `POST /api/batches/{id}/sherds` `{"label","photo_hash","edge_points","edge_length","glaze_color","glaze_thickness","break_marks"}` → 陶片（同哈希幂等）
- `POST /api/batches/{id}/matches/compute` → 候选拼接边（含 edge_compat/glaze_continuity/break_match/score）
- `POST /api/batches/{id}/hypotheses` `{"name","members"}` → 假设
- `POST /api/hypotheses/{id}/evidence` `{"kind","description","supports","sherd_refs"}` → 证据
- `POST /api/hypotheses/{id}/confirm` `{"version"}` → 确认（校验互斥与共享陶片）
- `POST /api/versions/{id}/freeze` → 冻结版本
- `GET /api/selfcheck` → 统计聚合 + 不变量自检
