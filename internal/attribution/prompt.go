package attribution

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// BuildRequest 组装结构化提示请求体，返回请求体与脱敏入参哈希。
func BuildRequest(req Request, modelName string) ([]byte, string, error) {
	hash, err := canonicalHash(req)
	if err != nil {
		return nil, "", err
	}
	codes := make([]string, 0, len(req.CaseCodes))
	for code := range req.CaseCodes {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	codeLines := []string{}
	for _, code := range codes {
		codeLines = append(codeLines, fmt.Sprintf("%s:%d", code, req.CaseCodes[code]))
	}
	note, truncated := TruncateNote(req.CaliberNote, 200)
	prompt := strings.Join([]string{
		"你是医院质控办的口径核查助手。只做口径与流程层面的归因，不输出诊断或治疗建议。",
		fmt.Sprintf("指标：%s %s", req.IndicatorCode, req.Definition),
		fmt.Sprintf("分子口径：%s；分母口径：%s", req.NumeratorFormula, req.DenominatorFormula),
		fmt.Sprintf("出处：%s", req.SourceRef),
		fmt.Sprintf("科室填报 %.2f%%，系统侧 %.2f%%", req.FilingValue, req.SystemValue),
		fmt.Sprintf("系统侧诊断编码分布（科室级计数）：%s", strings.Join(codeLines, ", ")),
		fmt.Sprintf("科室口径说明：%s", note),
	}, "\n")
	if truncated {
		prompt += "\n（口径说明已截断至 200 字）"
	}
	payload := map[string]interface{}{
		"model": modelName,
		"messages": []map[string]string{
			{"role": "system", "content": "输出 JSON，字段 summary / missing_case_categories / likely_caliber_reason / suggested_check / confidence。"},
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]interface{}{
			"type": "json_schema",
			"json_schema": map[string]interface{}{
				"name": "qc_attribution",
				"schema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"summary":                 map[string]string{"type": "string"},
						"missing_case_categories": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object"}},
						"likely_caliber_reason":   map[string]string{"type": "string"},
						"suggested_check":         map[string]string{"type": "string"},
						"confidence":              map[string]string{"type": "string"},
					},
					"required": []string{"summary", "missing_case_categories", "likely_caliber_reason", "suggested_check", "confidence"},
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	return body, hash, err
}

// TruncateNote 截断口径说明到指定字数并标记 truncated。
func TruncateNote(note string, max int) (string, bool) {
	runes := []rune(note)
	if len(runes) <= max {
		return note, false
	}
	return string(runes[:max]), true
}
