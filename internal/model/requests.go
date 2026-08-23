package model

import (
	"strings"
	"time"
)

// CreateAssetRequest 登记一条音频资产。
type CreateAssetRequest struct {
	Title      string `json:"title"`
	Fingerprint string `json:"fingerprint"`
	DurationMS int64  `json:"duration_ms"`
	SampleRate int    `json:"sample_rate"`
}

func (r *CreateAssetRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return &ValidationError{Field: "title", Message: "标题不能为空"}
	}
	if len(strings.TrimSpace(r.Fingerprint)) < 16 {
		return &ValidationError{Field: "fingerprint", Message: "资产指纹长度不足 16 字符"}
	}
	if r.DurationMS <= 0 {
		return &ValidationError{Field: "duration_ms", Message: "时长必须大于 0"}
	}
	if r.SampleRate <= 0 {
		return &ValidationError{Field: "sample_rate", Message: "采样率必须大于 0"}
	}
	return nil
}

// SegmentSummary 是一段频谱摘要的写入负载。
type SegmentSummary struct {
	StartMS int64   `json:"start_ms"`
	EndMS   int64   `json:"end_ms"`
	PeakDB  float64 `json:"peak_db"`
	RMSDB   float64 `json:"rms_db"`
}

func (s *SegmentSummary) Validate() error {
	if s.StartMS < 0 || s.EndMS <= s.StartMS {
		return &ValidationError{Field: "start_ms/end_ms", Message: "区段时间非法"}
	}
	return nil
}

// WriteSegmentRequest 批量写入资产区段摘要。
type WriteSegmentRequest struct {
	Segments []SegmentSummary `json:"segments"`
}

// FlawInput 归档一条瑕疵证据。
type FlawInput struct {
	SegmentID  string   `json:"segment_id"`
	Kind       FlawKind `json:"kind"`
	StartMS    int64    `json:"start_ms"`
	EndMS      int64    `json:"end_ms"`
	Confidence float64  `json:"confidence"`
}

// GenerateCandidatesRequest 对一个区段生成全部候选操作。
type GenerateCandidatesRequest struct {
	SegmentIDs []string `json:"segment_ids"`
}

// ProtectRegionRequest 设置人工保护区。
type ProtectRegionRequest struct {
	StartMS int64  `json:"start_ms"`
	EndMS   int64  `json:"end_ms"`
	Label   string `json:"label"`
}

// ApproveCandidateRequest 批准候选时附带的签核人。
type ApproveCandidateRequest struct {
	ApprovedBy string `json:"approved_by"`
}

// RejectCandidateRequest 拒绝候选时附带的理由。
type RejectCandidateRequest struct {
	ApprovedBy string `json:"approved_by"`
	Reason     string `json:"reason"`
}

// CreatePlanRequest 从已批准候选创建方案。
type CreatePlanRequest struct {
	ApprovedBy string `json:"approved_by"`
}

// SignOffRequest 方案签核。
type SignOffRequest struct {
	ApprovedBy string `json:"approved_by"`
}

// ReviseRequest 基于已交付方案发起修订。
type ReviseRequest struct {
	ApprovedBy string `json:"approved_by"`
	Reason     string `json:"reason"`
}

// TimeNow 返回带时区的当前时间，便于测试替换。
var TimeNow = time.Now
