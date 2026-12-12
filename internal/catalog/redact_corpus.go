package catalog

import (
	"regexp"
)

var piiPattern = regexp.MustCompile(`(\d{17}[\dXx]|住院号|患者姓名|身份证号|1[3-9]\d{9})`)

// RedactCheck 校验样例中不含患者可识别字段；诊断编码只保留编码与科室级计数。
func RedactCheck(rows []CorpusRow) bool {
	for _, r := range rows {
		if piiPattern.MatchString(r.CaliberNote) || piiPattern.MatchString(r.IndicatorCode) {
			return false
		}
	}
	return true
}
