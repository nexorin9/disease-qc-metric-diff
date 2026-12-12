// Package model 领域底座（扩展）：四元实体键、带标签样本、差异条目与状态机。
// 既有 Key/Entry 仍是 CLI 主路径的产物结构；本文件提供规范化实体与状态机，
// 供配对、规则、归因、台账、通知与审计共同引用。
package model

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// EntityKey 是四元实体键：科室 × 指标 × 期间 × 口径版本。
type EntityKey struct {
	DeptCode       string `json:"dept_code"`
	IndicatorCode  string `json:"indicator_code"`
	Period         string `json:"period"`
	CaliberVersion string `json:"caliber_version"`
}

var periodRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// Normalize 规范化实体键：去空白、指标码大写、校验期间与口径版本。
func (k EntityKey) Normalize() (EntityKey, error) {
	out := EntityKey{
		DeptCode:       strings.TrimSpace(k.DeptCode),
		IndicatorCode:  strings.ToUpper(strings.TrimSpace(k.IndicatorCode)),
		Period:         strings.TrimSpace(k.Period),
		CaliberVersion: strings.TrimSpace(k.CaliberVersion),
	}
	if out.DeptCode == "" || out.IndicatorCode == "" {
		return EntityKey{}, errors.New("dept_code 与 indicator_code 不得为空")
	}
	if !periodRe.MatchString(out.Period) {
		return EntityKey{}, fmt.Errorf("period %q 须为 yyyy-mm", out.Period)
	}
	if out.CaliberVersion == "" {
		return EntityKey{}, errors.New("caliber_version 不得为空")
	}
	return out, nil
}

// String 返回稳定键串，用于幂等键与审计定位。
func (k EntityKey) String() string {
	return fmt.Sprintf("%s|%s|%s|%s", k.DeptCode, k.IndicatorCode, k.Period, k.CaliberVersion)
}

// LegacyKey 转换为 CLI 产物使用的三元键。
func (k EntityKey) LegacyKey() Key {
	return Key{DeptCode: k.DeptCode, IndicatorCode: k.IndicatorCode, Period: k.Period}
}

// Sample 是带标签样本（源侧取值的最小单位）。
type Sample struct {
	Tags   map[string]string `json:"tags"`
	Value  float64           `json:"value"`
	Source string            `json:"source"`
	Period string            `json:"period"`
}

// MetricValue 是系统侧指标值，含归因所需的诊断编码分布与统计窗口。
type MetricValue struct {
	Numerator      int            `json:"numerator"`
	Denominator    int            `json:"denominator"`
	CaliberVersion string         `json:"caliber_version"`
	CaliberNote    string         `json:"caliber_note"`
	CaseCodes      map[string]int `json:"case_codes,omitempty"`
	StatsWindow    StatsWindow    `json:"stats_window"`
}

// MissingCaseCategory 是模型归因中的缺失病例类别。
type MissingCaseCategory struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ModelMeta 是可审计的模型调用元数据。
type ModelMeta struct {
	Model         string `json:"model"`
	Endpoint      string `json:"endpoint"`
	PromptVersion string `json:"prompt_version"`
	RequestHash   string `json:"request_hash"`
	LatencyMS     int64  `json:"latency_ms"`
	Tokens        int    `json:"tokens"`
	Status        string `json:"status"`
	ErrorCode     string `json:"error_code,omitempty"`
}

// Attribution 是模型归因草稿，模型永不写业务状态。
type Attribution struct {
	Summary               string                `json:"summary"`
	MissingCaseCategories []MissingCaseCategory `json:"missing_case_categories"`
	LikelyCaliberReason   string                `json:"likely_caliber_reason"`
	SuggestedCheck        string                `json:"suggested_check"`
	Confidence            string                `json:"confidence"`
	NeedsHumanReview      bool                  `json:"needs_human_review,omitempty"`
	Status                string                `json:"status"`
	ErrorCode             string                `json:"error_code,omitempty"`
	Meta                  ModelMeta             `json:"model_meta"`
}

// Discrepancy 是带完整业务状态的差异条目。
type Discrepancy struct {
	Key            EntityKey   `json:"key"`
	FilingValue    *float64    `json:"filing_value"`
	SystemValue    *float64    `json:"system_value"`
	Delta          *float64    `json:"delta"`
	CaliberVersion string      `json:"caliber_version"`
	AnomalyKind    string      `json:"anomaly_kind"`
	SecondaryKinds []string    `json:"secondary_kinds,omitempty"`
	Attribution    Attribution `json:"attribution"`
	Status         string      `json:"status"`
	RunID          string      `json:"run_id"`
	Reason         string      `json:"reason,omitempty"`
}

// 业务状态常量。
const (
	StatusPendingReview    = "pending_review"
	StatusConfirmed        = "confirmed"
	StatusResolved         = "resolved"
	StatusDismissed        = "dismissed"
	StatusPendingWriteback = "pending_writeback"
)

// ErrIllegalTransition 是非法状态迁移错误码。
var ErrIllegalTransition = errors.New("illegal_status_transition")

// CanTransition 判断状态迁移是否合法。模型只写 attribution，不参与此表。
func CanTransition(from, to string) bool {
	allowed := map[string]map[string]bool{
		StatusDetected:         {StatusPendingReview: true, StatusPendingWriteback: true, StatusDismissed: true},
		StatusPendingWriteback: {StatusPendingReview: true, StatusDismissed: true},
		StatusPendingReview:    {StatusConfirmed: true, StatusDismissed: true},
		StatusConfirmed:        {StatusResolved: true, StatusDismissed: true},
		StatusResolved:         {},
		StatusDismissed:        {},
	}
	return allowed[from][to]
}

// 异常类型枚举（含 CLI 主路径已有常量）。
const (
	AnomalyCaliberMismatch     = "caliber_mismatch"
	AnomalyAmbiguous           = "ambiguous"
	AnomalySourceUnavailable   = "source_unavailable"
	AnomalySameValueDiffSource = "same_value_diff_source"
)

// AnomalyKinds 是所有合法异常类型。
var AnomalyKinds = []string{
	AnomalyCaliberMismatch, AnomalyAmbiguous, AnomalySourceUnavailable,
	AnomalyMissingReport, AnomalyContinuousDeviation, AnomalySameValueDiffSource,
}

// IsAnomalyKind 判断异常类型是否合法。
func IsAnomalyKind(kind string) bool {
	for _, k := range AnomalyKinds {
		if k == kind {
			return true
		}
	}
	return false
}
