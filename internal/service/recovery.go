package service

import (
	"context"
	"fmt"
)

// Recover 重启恢复：校验数据库可打开并返回环境摘要。
// 本实现中数据库由 store 在启动时打开并迁移，恢复语义在于：
// 打开同一数据库文件后，历史资产、区段、候选、方案均立即可查。
// 对未完成方案的区段锁，应用层采用「重启后由人工重新加锁」策略，
// 锁表保留记录便于审计，但不再阻塞新操作（幂等重放）。
func (s *Service) Recover(ctx context.Context) (map[string]any, error) {
	assets, err := s.store.ListAssets(ctx)
	if err != nil {
		return nil, fmt.Errorf("重启恢复失败：%w", err)
	}
	summary := map[string]any{
		"status":      "ok",
		"asset_count": len(assets),
	}
	return summary, nil
}
