package attribution

import (
	"fmt"
	"regexp"
)

var patientPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\d{17}[\dXx]`),                     // 证件号
	regexp.MustCompile(`(住院号|患者姓名|身份证|病案号)\s*[:：]?\s*\S+`), // 患者标识字段
	regexp.MustCompile(`1[3-9]\d{9}`),                      // 手机号
}

// Redact 本地脱敏闸门：只允许科室级计数与诊断编码分布，命中患者标识即拒绝外发。
func Redact(req Request) error {
	fields := []string{req.Definition, req.CaliberNote, req.SourceRef, req.IndicatorCode}
	for code := range req.CaseCodes {
		if code != "" {
			fields = append(fields, code)
		}
	}
	for _, text := range fields {
		for _, pattern := range patientPatterns {
			if pattern.MatchString(text) {
				return &Error{Code: ErrRedactBlocked, Err: fmt.Errorf("入参含患者可识别字段，拒绝外发")}
			}
		}
	}
	return nil
}
