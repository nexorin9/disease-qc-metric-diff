// Package model 定义单病种 / 病案质控指标差异分析的领域模型：配对键、取数行、
// 行级错误、判定结论与差异条目。
//
// 本包不依赖任何外部系统，是取数适配层、口径字典层、配对层与规则层之间
// 唯一的公共结构约定。
package model

import "fmt"

// Key 标识一个「科室 × 指标 × 期间」的配对格子，是逐格配对与幂等的基础键。
type Key struct {
	DeptCode      string `json:"dept_code"`
	IndicatorCode string `json:"indicator_code"`
	Period        string `json:"period"`
}

// String 返回可读且稳定的键表示，用于日志、条目定位与幂等键派生。
func (k Key) String() string {
	return fmt.Sprintf("%s|%s|%s", k.DeptCode, k.IndicatorCode, k.Period)
}

// FilingRow 是科室报送表的一行（入站读，目录投递、只读）。
type FilingRow struct {
	Key
	CaliberVersion string `json:"caliber_version"`
	Numerator      int    `json:"numerator"`
	Denominator    int    `json:"denominator"`
	CaliberNote    string `json:"caliber_note"`
	SourceFile     string `json:"source_file"`
	SourceRow      int    `json:"source_row"`
}

// SystemRow 是系统侧（院内 HIS 病案统计）的一行（出站读）。
type SystemRow struct {
	Key
	CaliberVersion string         `json:"caliber_version"`
	Numerator      int            `json:"numerator"`
	Denominator    int            `json:"denominator"`
	CaliberNote    string         `json:"caliber_note"`
	CaseCodes      map[string]int `json:"case_codes,omitempty"`
	StatsWindow    StatsWindow    `json:"stats_window"`
	SourceFile     string         `json:"source_file"`
	SourceRow      int            `json:"source_row"`
}

// StatsWindow 是系统数的统计窗口，供归因与人工核对使用。
type StatsWindow struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// RowError 是取数阶段的行级错误：坏行进报告，好行继续解析，不整表丢弃。
type RowError struct {
	Code    string `json:"code"`
	File    string `json:"file"`
	Row     int    `json:"row"`
	Column  string `json:"column"`
	Message string `json:"message"`
}

// Error 让 RowError 满足 error 接口，便于在需要时直接返回。
func (e RowError) Error() string {
	return fmt.Sprintf("%s %s 第%d行 列%s: %s", e.Code, e.File, e.Row, e.Column, e.Message)
}

// 取数阶段的错误码（行级）。
const (
	ErrRequiredFieldMissing = "required_field_missing"
	ErrNotANumber           = "not_a_number"
	ErrNegativeNumber       = "negative_number"
	ErrMalformedPeriod      = "malformed_period"
	ErrMalformedCaliber     = "malformed_caliber_version"
	ErrBadEncoding          = "bad_encoding"
	ErrUnsupportedForm      = "unsupported_form"
)

// Verdict 是一个配对格子的判定结论。结论只有两类：可以求差（ok），
// 或者带着明确原因拒绝求差（其余）。不允许出现「看起来合理但口径不明」的差值。
type Verdict string

const (
	// VerdictOK 表示两侧口径一致、数值合法，可以求差。
	VerdictOK Verdict = "ok"
	// VerdictIndicatorUnknown 表示指标编号不在登记的 27 项指标内。
	VerdictIndicatorUnknown Verdict = "indicator_unknown"
	// VerdictCaliberVersionMalformed 表示口径版本号格式非法。
	VerdictCaliberVersionMalformed Verdict = "caliber_version_malformed"
	// VerdictCaliberVersionUnregistered 表示口径版本未在版本登记表中登记。
	VerdictCaliberVersionUnregistered Verdict = "caliber_version_unregistered"
	// VerdictCaliberVersionMismatch 表示两侧口径版本不一致。
	VerdictCaliberVersionMismatch Verdict = "caliber_version_mismatch"
	// VerdictCaliberScopeViolation 表示填报侧声明的分母口径与官方口径不符。
	VerdictCaliberScopeViolation Verdict = "caliber_scope_violation"
	// VerdictCaliberScopeUndeclared 表示填报侧没有声明可识别的分母口径。
	VerdictCaliberScopeUndeclared Verdict = "caliber_scope_undeclared"
	// VerdictFormulaInputIncomplete 表示官方公式含两列报送表承载不了的因子。
	VerdictFormulaInputIncomplete Verdict = "formula_input_incomplete"
	// VerdictDenominatorZero 表示分母为 0，官方公式不可计算。
	VerdictDenominatorZero Verdict = "denominator_zero"
	// VerdictNumeratorExceedsDenominator 表示分子大于分母，与官方公式矛盾。
	VerdictNumeratorExceedsDenominator Verdict = "numerator_exceeds_denominator"
	// VerdictCardinalityConflict 表示同一配对键出现多行，无法一一配对。
	VerdictCardinalityConflict Verdict = "cardinality_conflict"
	// VerdictMissingReport 表示系统侧有该格、科室没有报（缺报）。
	VerdictMissingReport Verdict = "missing_report"
	// VerdictSourceMissing 表示科室报了、系统侧本次没有取到该格。
	VerdictSourceMissing Verdict = "source_missing"
)

// Refusing 判断该结论是否为「拒绝出差值」。
func (v Verdict) Refusing() bool { return v != VerdictOK }

// Basis 是一条判定依据：指向官方原文的位置与原文摘录，供人工复核。
type Basis struct {
	IndicatorCode string `json:"indicator_code"`
	Field         string `json:"field"`
	DocNo         string `json:"doc_no"`
	File          string `json:"file"`
	Page          int    `json:"page"`
	Excerpt       string `json:"excerpt"`
}

// Cell 是一个配对格子的判定结果。
type Cell struct {
	Key
	Verdict      Verdict  `json:"verdict"`
	Reason       string   `json:"reason"`
	Basis        []Basis  `json:"basis"`
	FilingValue  *float64 `json:"filing_value"`
	SystemValue  *float64 `json:"system_value"`
	Delta        *float64 `json:"delta"`
	CaliberVer   string   `json:"caliber_version"`
	DeclaredScp  string   `json:"declared_scope,omitempty"`
	OfficialScp  string   `json:"official_scope,omitempty"`
	FilingRows   int      `json:"filing_rows"`
	SystemRows   int      `json:"system_rows"`
	FilingSource string   `json:"filing_source,omitempty"`
	SystemSource string   `json:"system_source,omitempty"`
}

// AnomalyKind 是差异条目的异常分类。
const (
	AnomalyContinuousDeviation = "continuous_deviation"
	AnomalySingleDeviation     = "single_deviation"
	AnomalyMissingReport       = "missing_report"
	AnomalySourceMissing       = "source_missing"
	AnomalyCaliberRefused      = "caliber_refused"
)

// Status 是检出时的初始状态；完整状态机（含人工确认与回写）见 domain.go。
const (
	StatusDetected = "detected"
)

// Entry 是写台账 / 发通知的差异条目。
type Entry struct {
	Key
	CaliberVersion string   `json:"caliber_version"`
	FilingValue    *float64 `json:"filing_value"`
	SystemValue    *float64 `json:"system_value"`
	Delta          *float64 `json:"delta"`
	Verdict        Verdict  `json:"verdict"`
	AnomalyKind    string   `json:"anomaly_kind"`
	Status         string   `json:"status"`
	Reason         string   `json:"reason"`
	Consecutive    int      `json:"consecutive_periods,omitempty"`
	Threshold      string   `json:"threshold,omitempty"`
	Basis          []Basis  `json:"basis"`
}
