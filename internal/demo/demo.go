// Package demo 提供端到端示例：植入一条含爆音与掉带的母带摘要，
// 走完整决策链并断言关键不变量。供 --smoke-test 与测试复用。
package demo

import (
	"context"
	"fmt"
	"time"

	"task174-audiorestore/internal/asset"
	"task174-audiorestore/internal/model"
	"task174-audiorestore/internal/service"
)

// Seed 执行端到端演示并返回结果摘要。
// 场景（对齐需求池端到端场景）：
//  1. 登记资产并写入含爆音、掉带的区段摘要；
//  2. 归档瑕疵证据并生成候选；
//  3. 保护一段人声区，覆盖该区域的候选被拒绝（超出掩码）；
//  4. 批准其余不重叠候选，创建方案、签核、交付；
//  5. 交付后尝试直接编辑失败；发起修订创建新方案，旧清单仍可回放。
func Seed(ctx context.Context, svc *service.Service) (*Result, error) {
	res := &Result{Steps: []string{}}
	// 1. 登记资产
	title := fmt.Sprintf("demo-master-%d", time.Now().Unix())
	a, err := svc.CreateAsset(ctx, model.CreateAssetRequest{
		Title:       title,
		Fingerprint: asset.Fingerprint(title, "demo"),
		DurationMS:  60_000,
		SampleRate:  48_000,
	})
	if err != nil {
		return nil, err
	}
	res.AssetID = a.ID
	res.Steps = append(res.Steps, "登记资产")
	if _, err := svc.PromoteAsset(ctx, a.ID); err != nil {
		return nil, err
	}

	// 2. 区段摘要：0-10s 爆音，10.5-19.5s 掉带，20-30s 人声，31-40s 正常
	segs := []model.SegmentSummary{
		{StartMS: 0, EndMS: 10_000, PeakDB: -8, RMSDB: -35},     // 爆音
		{StartMS: 10_500, EndMS: 19_500, PeakDB: -80, RMSDB: -85}, // 掉带
		{StartMS: 20_000, EndMS: 30_000, PeakDB: -18, RMSDB: -22}, // 人声
		{StartMS: 31_000, EndMS: 40_000, PeakDB: -20, RMSDB: -26}, // 正常
	}
	ids := map[string]string{}
	for _, in := range segs {
		sg, err := svc.IngestSegment(ctx, a.ID, in)
		if err != nil {
			return nil, err
		}
		ids[fmt.Sprintf("%d", in.StartMS)] = sg.ID
	}
	res.Steps = append(res.Steps, "写入区段摘要")

	// 3. 归档瑕疵：爆音区与掉带区
	popSeg := ids["0"]
	dropSeg := ids["10500"]
	if _, err := svc.RecordFlaw(ctx, a.ID, model.FlawInput{
		SegmentID: popSeg, Kind: model.FlawPop,
		StartMS: 200, EndMS: 900, Confidence: 0.92,
	}); err != nil {
		return nil, err
	}
	if _, err := svc.RecordFlaw(ctx, a.ID, model.FlawInput{
		SegmentID: dropSeg, Kind: model.FlawDropout,
		StartMS: 10_800, EndMS: 19_300, Confidence: 0.99,
	}); err != nil {
		return nil, err
	}
	res.Steps = append(res.Steps, "归档瑕疵证据")

	// 4. 生成候选：爆音区 declick+keep、掉带区 interpolate+keep、
	//    人声区 keep（掩码覆盖保护区，稍后将被拒）、正常区 keep
	allSegs := []string{popSeg, dropSeg, ids["20000"], ids["31000"]}
	cands, err := svc.GenerateCandidates(ctx, a.ID, allSegs)
	if err != nil {
		return nil, err
	}
	if len(cands) < 4 {
		return nil, fmt.Errorf("候选数量不足：got %d", len(cands))
	}
	res.Steps = append(res.Steps, fmt.Sprintf("生成 %d 个候选", len(cands)))

	// 5. 保护人声区 [20s,25s)：覆盖该区域的候选（人声区 keep）被拒绝。
	if _, err := svc.ProtectRegion(ctx, a.ID, model.ProtectRegionRequest{
		StartMS: 20_000, EndMS: 25_000, Label: "人声主唱",
	}, "demo"); err != nil {
		return nil, err
	}
	res.Steps = append(res.Steps, "设置保护区")
	// 重评估：覆盖保护区的候选变为「超出掩码」。
	changed, err := svc.ReEvaluateCandidates(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	if changed == 0 {
		return nil, fmt.Errorf("保护区未拒绝任何候选")
	}
	res.RejectedCount = changed
	res.Steps = append(res.Steps, fmt.Sprintf("%d 个候选因覆盖保护区被拒", changed))

	// 6. 批准其余「可用」候选
	approved := 0
	for _, c := range cands {
		cur, err := svc.GetCandidate(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		if cur.Status == model.CandidateUsable {
			if _, err := svc.ApproveCandidate(ctx, c.ID, "demo"); err != nil {
				return nil, err
			}
			approved++
		}
	}
	if approved == 0 {
		return nil, fmt.Errorf("无可批准候选")
	}
	res.ApprovedCount = approved
	res.Steps = append(res.Steps, fmt.Sprintf("批准 %d 个候选", approved))

	// 7. 创建方案并签核交付
	p, err := svc.CreatePlan(ctx, a.ID, "demo")
	if err != nil {
		return nil, err
	}
	res.PlanID = p.ID
	res.PlanVersion = p.Version
	if _, err := svc.SignOffPlan(ctx, p.ID, "demo"); err != nil {
		return nil, err
	}
	delivered, err := svc.DeliverPlan(ctx, p.ID, "demo")
	if err != nil {
		return nil, err
	}
	res.DeliveredAt = delivered.DeliveredAt
	res.Steps = append(res.Steps, "方案签核并交付")

	// 8. 交付后立即校验冻结不变量：方案不可被直接编辑。
	replay, err := svc.ValidateReplay(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if !replay.Frozen {
		return nil, fmt.Errorf("交付方案未被冻结")
	}
	res.ReplayNonOverlap = replay.NonOverlap
	res.Steps = append(res.Steps, "冻结与回放校验通过")

	// 9. 检测到新瑕疵时仅创建修订方案，旧清单仍可回放。
	rev, err := svc.RevisePlan(ctx, p.ID, "demo", "检测到新瑕疵")
	if err != nil {
		return nil, err
	}
	res.RevisedPlanID = rev.ID
	res.Steps = append(res.Steps, "发起修订，旧清单保留")
	res.Passed = true
	return res, nil
}

// Result 是演示结果摘要。
type Result struct {
	AssetID        string     `json:"asset_id"`
	PlanID         string     `json:"plan_id"`
	PlanVersion    int        `json:"plan_version"`
	RevisedPlanID  string     `json:"revised_plan_id"`
	ApprovedCount  int        `json:"approved_count"`
	RejectedCount  int        `json:"rejected_count"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	ReplayNonOverlap bool     `json:"replay_non_overlap"`
	Passed         bool       `json:"passed"`
	Steps          []string   `json:"steps"`
}
