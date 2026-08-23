# task174-audiorestore · 数字音频母带修复决策复核台

声音档案修复师在网页中审查爆音、磁带掉带和窄带噪声的检测证据，
选择可解释的局部修复操作，形成可复现的母带修复方案。

## 业务闭环

1. 登记音频资产（带 SHA-256 指纹）并写入分段频谱摘要；
2. 检测器归档瑕疵证据（爆音 / 掉带 / 窄带噪声），区段标记为存在瑕疵；
3. 系统按区段生成修复候选（去爆音 / 插值 / 降噪 / 保留原样）并计算影响掩码；
4. 修复师比较候选影响掩码、响度锚点与相邻区段连续性，批准或拒绝；
5. 已批准候选构成不可重叠的方案，签核后交付冻结，导出可回放清单；
6. 新检测结果只能创建修订方案，已交付方案保留原始指纹与操作顺序。

## 核心状态机

- 资产：待分析 → 可复核 → 修复中 → 已交付 → 已封存
- 区段：未检测 → 存在瑕疵 → 待人工确认 → 已保护 / 已处理
- 候选：待评估 → 可用 → 被批准 / 被拒绝 / 超出掩码 / 被替代
- 方案：草案 → 存在冲突 → 待签核 → 已交付 → 修订中

## 标准命令

```bash
export GOTOOLCHAIN=local
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet   ./...
CGO_ENABLED=0 go test  ./...
go run ./cmd/audiorestore --db audiorestore.db --smoke-test   # 端到端自检
go run ./cmd/audiorestore --addr :8080 --db audiorestore.db    # 启动服务
```

## API 入口（前缀 /api）

| 能力 | 入口 |
| --- | --- |
| 资产登记 / 列表 / 详情 | POST/GET `/api/assets`、GET `/api/assets/{id}` |
| 资产状态推进 | POST `/api/assets/{id}/promote|begin-repair|archive` |
| 区段摘要写入 / 列表 | POST/GET `/api/assets/{id}/segments` |
| 瑕疵证据归档 / 列表 | POST/GET `/api/assets/{id}/flaws` |
| 候选生成 / 列表 | POST/GET `/api/assets/{id}/candidates` |
| 候选批准 / 拒绝 | POST `/api/candidates/{id}/approve|reject` |
| 保护区设置 / 列表 | POST/GET `/api/assets/{id}/protections` |
| 方案创建 / 列表 | POST/GET `/api/assets/{id}/plans` |
| 方案签核 / 交付 / 修订 | POST `/api/plans/{id}/signoff|deliver|revise` |
| 清单导出 / 回放校验 | GET `/api/plans/{id}/export|replay` |
| 概览 / 健康 | GET `/api/overview`、GET `/api/health` |

## 持久化

SQLite（modernc.org/sqlite，纯 Go 无 CGO）：资产、区段、瑕疵证据、
候选、保护区、方案、方案操作、区段锁。重复上传同一摘要由 UNIQUE
约束幂等拒绝；服务重启重开同一数据库后资产与方案立即可查。
