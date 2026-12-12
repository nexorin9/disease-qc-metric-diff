package ingest

import "strings"

// ValidateColumns 返回缺失的必填列（已按别名映射）。
func ValidateColumns(headers []string) []string {
	mapped := map[string]bool{}
	for _, h := range headers {
		if c := CanonicalColumn(h); c != "" {
			mapped[c] = true
		}
	}
	out := []string{}
	for _, c := range []string{ColIndicatorCode, ColDeptCode, ColPeriod, ColCaliberVer, ColNumerator, ColDenominator} {
		if !mapped[c] {
			out = append(out, c)
		}
	}
	return out
}

// ValidatePeriod 校验期间格式。
func ValidatePeriod(p string) bool { return periodRe.MatchString(strings.TrimSpace(p)) }
