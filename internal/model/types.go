// Package model 定义数字音频母带修复决策复核台的核心实体、
// 状态机与领域错误。所有实体以时间区段（毫秒）和分贝值表达
// 音频证据，避免对完整波形依赖，使系统可在轻量摘要上运行。
package model

import "time"

// AssetStatus 描述音频资产的生命周期。
type AssetStatus string

const (
	AssetPending    AssetStatus = "待分析"
	AssetReviewable AssetStatus = "可复核"
	AssetRepairing  AssetStatus = "修复中"
	AssetDelivered  AssetStatus = "已交付"
	AssetArchived   AssetStatus = "已封存"
)

// SegmentStatus 描述单个时间区段的检测与保护状态。
type SegmentStatus string

const (
	SegmentUndetected      SegmentStatus = "未检测"
	SegmentFlawed          SegmentStatus = "存在瑕疵"
	SegmentPendingConfirm  SegmentStatus = "待人工确认"
	SegmentProtected       SegmentStatus = "已保护"
	SegmentProcessed       SegmentStatus = "已处理"
)

// CandidateStatus 描述修复候选的评估与采纳状态。
type CandidateStatus string

const (
	CandidatePending    CandidateStatus = "待评估"
	CandidateUsable     CandidateStatus = "可用"
	CandidateOverMask   CandidateStatus = "超出掩码"
	CandidateApproved   CandidateStatus = "被批准"
	CandidateRejected   CandidateStatus = "被拒绝"
	CandidateSuperseded CandidateStatus = "被替代"
)

// PlanStatus 描述修复方案的状态机。
type PlanStatus string

const (
	PlanDraft         PlanStatus = "草案"
	PlanConflict      PlanStatus = "存在冲突"
	PlanPendingSign   PlanStatus = "待签核"
	PlanDelivered     PlanStatus = "已交付"
	PlanRevising      PlanStatus = "修订中"
)

// FlawKind 描述检测到的瑕疵类型。
type FlawKind string

const (
	FlawPop            FlawKind = "爆音"
	FlawDropout        FlawKind = "磁带掉带"
	FlawNarrowbandNoise FlawKind = "窄带噪声"
)

// RepairOp 描述修复操作类型。
type RepairOp string

const (
	OpDeclick      RepairOp = "去爆音"
	OpInterpolate  RepairOp = "插值"
	OpDenoise      RepairOp = "降噪"
	OpKeepOriginal RepairOp = "保留原样"
)

// AudioAsset 是一条待修复的声音档案，以指纹唯一标识。
type AudioAsset struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	Fingerprint  string      `json:"fingerprint"`
	DurationMS   int64       `json:"duration_ms"`
	SampleRate   int         `json:"sample_rate"`
	Status       AssetStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	DeliveredAt  *time.Time  `json:"delivered_at,omitempty"`
}

// Segment 是一个连续的时间区段及其频谱摘要。
type Segment struct {
	ID          string        `json:"id"`
	AssetID     string        `json:"asset_id"`
	StartMS     int64         `json:"start_ms"`
	EndMS       int64         `json:"end_ms"`
	PeakDB      float64       `json:"peak_db"`
	RMSDB       float64       `json:"rms_db"`
	Status      SegmentStatus `json:"status"`
	FlawCount   int           `json:"flaw_count"`
	CreatedAt   time.Time     `json:"created_at"`
}

// Flaw 是检测器归档的一处瑕疵证据。
type Flaw struct {
	ID          string    `json:"id"`
	AssetID     string    `json:"asset_id"`
	SegmentID   string    `json:"segment_id"`
	Kind        FlawKind  `json:"kind"`
	StartMS     int64     `json:"start_ms"`
	EndMS       int64     `json:"end_ms"`
	Confidence  float64   `json:"confidence"`
	DetectorVer string    `json:"detector_version"`
	CreatedAt   time.Time `json:"created_at"`
}

// RepairCandidate 是一个可解释的局部修复操作。
type RepairCandidate struct {
	ID           string          `json:"id"`
	AssetID      string          `json:"asset_id"`
	SegmentID    string          `json:"segment_id"`
	Op           RepairOp        `json:"op"`
	StartMS      int64           `json:"start_ms"`
	EndMS        int64           `json:"end_ms"`
	MaskStartMS  int64           `json:"mask_start_ms"`
	MaskEndMS    int64           `json:"mask_end_ms"`
	AnchorDB     float64         `json:"anchor_db"`
	LoudnessDB   float64         `json:"loudness_db"`
	AlgorithmVer string          `json:"algorithm_version"`
	Status       CandidateStatus `json:"status"`
	ApprovedBy   string          `json:"approved_by,omitempty"`
	RejectReason string          `json:"reject_reason,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// ProtectedRegion 是修复师人工标记、不可被候选覆盖的频段/时间区。
type ProtectedRegion struct {
	ID        string    `json:"id"`
	AssetID   string    `json:"asset_id"`
	StartMS   int64     `json:"start_ms"`
	EndMS     int64     `json:"end_ms"`
	Label     string    `json:"label"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

// PlanOperation 是方案中的一条操作记录（不可重叠、顺序固定）。
type PlanOperation struct {
	Position    int       `json:"position"`
	CandidateID string    `json:"candidate_id"`
	Op          RepairOp  `json:"op"`
	StartMS     int64     `json:"start_ms"`
	EndMS       int64     `json:"end_ms"`
	AlgorithmVer string   `json:"algorithm_version"`
}

// RepairPlan 是一组已批准候选构成的可回放修复方案。
type RepairPlan struct {
	ID           string           `json:"id"`
	AssetID      string           `json:"asset_id"`
	Version      int              `json:"version"`
	Status       PlanStatus       `json:"status"`
	Fingerprint  string           `json:"fingerprint"`
	Operations   []PlanOperation  `json:"operations,omitempty"`
	ApprovedBy   string           `json:"approved_by,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	DeliveredAt  *time.Time       `json:"delivered_at,omitempty"`
	SupersededBy string           `json:"superseded_by,omitempty"`
}
