package ingest

import (
	"fmt"
	"regexp"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

var (
	structureRe = regexp.MustCompile(`^[A-Z][A-Z0-9&._-]{2,23}$`)
	diagCodeRe  = regexp.MustCompile(`^[A-Z]\d{2}(\.\d{1,4})?$`)
)

// CodeIssue 是三层编码校验的问题项。
type CodeIssue struct {
	Layer   string `json:"layer"`
	Code    string `json:"code"`
	Column  string `json:"column"`
	Message string `json:"message"`
}

// ValidateThreeLayers 依次做结构层、字典层与业务层校验。
// 字典层依据医保编码规则的 ICD 结构（医保发〔2019〕55号）对 caliber_note 中
// 出现的编码做结构判别；完整字典以院内编码系统为准，此处不擅自扩充字典内容。
func ValidateThreeLayers(row model.FilingRow, extraCodes []string) []CodeIssue {
	issues := []CodeIssue{}
	if !structureRe.MatchString(row.IndicatorCode) {
		issues = append(issues, CodeIssue{Layer: "structure", Code: "code_structure_invalid", Column: "indicator_code",
			Message: fmt.Sprintf("指标编号 %q 不符合结构规则", row.IndicatorCode)})
	}
	for _, code := range extraCodes {
		if !diagCodeRe.MatchString(code) {
			issues = append(issues, CodeIssue{Layer: "dictionary", Code: "code_not_in_dictionary", Column: "caliber_note",
				Message: fmt.Sprintf("诊断编码 %q 不在 ICD 字典结构内", code)})
		}
	}
	if row.Denominator == 0 {
		issues = append(issues, CodeIssue{Layer: "business", Code: "zero_denominator", Column: "denominator", Message: "分母为 0，不可计算率"})
	}
	if row.Numerator > row.Denominator {
		issues = append(issues, CodeIssue{Layer: "business", Code: "numerator_exceeds_denominator", Column: "numerator", Message: "分子大于分母"})
	}
	return issues
}
