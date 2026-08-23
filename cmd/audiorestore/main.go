// 数字音频母带修复决策复核台入口。
// 支持 --addr（HTTP 监听地址）、--db（SQLite 路径）、--smoke-test（自检）。
// smoke-test 模式不启动长驻服务，而是走完端到端场景并关闭重开数据库
// 验证持久化与重启恢复，最后以 0 退出。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"task174-audiorestore/internal/demo"
	"task174-audiorestore/internal/httpapi"
	"task174-audiorestore/internal/service"
	"task174-audiorestore/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dbPath := flag.String("db", "audiorestore.db", "SQLite database path")
	smoke := flag.Bool("smoke-test", false, "run embedded end-to-end self-check")
	flag.Parse()

	if err := run(*addr, *dbPath, *smoke); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(addr, dbPath string, smoke bool) error {
	// 第一次打开：迁移建表并跑演示场景。
	s, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	svc := service.New(s)
	if _, err := svc.Recover(context.Background()); err != nil {
		s.Close()
		return fmt.Errorf("重启恢复：%w", err)
	}

	if smoke {
		result, err := demo.Seed(context.Background(), svc)
		if err != nil {
			s.Close()
			return err
		}
		// 关闭并重新打开同一数据库，验证持久化与重启恢复。
		if err := s.Close(); err != nil {
			return err
		}
		s2, err := store.Open(dbPath)
		if err != nil {
			return fmt.Errorf("重开数据库失败：%w", err)
		}
		defer s2.Close()
		svc2 := service.New(s2)
		asset, err := svc2.GetAsset(context.Background(), result.AssetID)
		if err != nil {
			return fmt.Errorf("重启恢复校验：%w", err)
		}
		if asset.Status == "" {
			return fmt.Errorf("重启后资产状态为空")
		}
		plan, err := svc2.GetPlan(context.Background(), result.PlanID)
		if err != nil {
			return fmt.Errorf("重启后方案不可查：%w", err)
		}
		fmt.Printf("smoke test passed: asset=%s status=%s plan=%s v%d ops=%d\n",
			asset.ID, asset.Status, plan.ID, plan.Version, len(plan.Operations))
		return nil
	}

	api := httpapi.New(svc)
	log.Printf("audiorestore service listening on %s", addr)
	return http.ListenAndServe(addr, api)
}
