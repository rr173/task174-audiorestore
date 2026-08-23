# BENZHI_README · 评测说明

## 项目

数字音频母带修复决策复核台（task174-audiorestore）。
Go 1.26.3 全栈 Web 应用，SQLite 持久化。

## 构建与验证命令

```bash
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet   ./...
CGO_ENABLED=0 go test  ./...
go run ./cmd/audiorestore --db audiorestore.db --smoke-test
```

## --smoke-test 契约

- 不启动长驻服务；
- 登记资产 → 写区段摘要 → 归档爆音/掉带瑕疵 → 生成候选 →
  设置人声保护区 → 重评估拒绝覆盖保护区的候选 → 批准可用候选 →
  建方案 → 签核 → 交付冻结 → 冻结回放校验 → 发起修订；
- 关闭并重新打开同一数据库，验证资产与方案可查（重启恢复）；
- 全程任一断言失败即非零退出；成功打印
  `smoke test passed: asset=... status=已交付 plan=... v1 ops=N`。

## Docker 双架构

```bash
bash build_benzhi_docker.sh task174-audiorestore linux/amd64
bash build_benzhi_docker.sh task174-audiorestore linux/arm64
docker run --rm --platform linux/amd64 task174-audiorestore --smoke-test
docker run --rm --platform linux/arm64 task174-audiorestore --smoke-test
```

Dockerfile 已设 ENTRYPOINT 指向可执行文件、CMD 默认 `--smoke-test`，
评测直接追加 flag（不传 `/app/audiorestore` 路径参数）。

## 数据规模

- 生产 Go 文件：34（不含测试）
- 生产代码行：约 3400（不含测试与前端）
- HTTP API：27 个（前缀 /api）
- 业务包：asset / detect / candidate / constraint / plan / service / httpapi / store / model
