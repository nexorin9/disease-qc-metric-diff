package pair

import (
	"fmt"
	"regexp"
)

var semanticVersionRe = regexp.MustCompile(`^\d{4}\.\d+$`)

// CompareBaseline 比较当前版本与字典基线版本：
// legacy_caliber（旧版但可继续，需标记）/ caliber_mismatch（两侧版本不一致）/ caliber_unknown（缺版本）。
func CompareBaseline(current, other, baseline string) string {
	if current == "" || other == "" {
		return "caliber_unknown"
	}
	if !semanticVersionRe.MatchString(current) || !semanticVersionRe.MatchString(other) {
		return "caliber_unknown"
	}
	if current != other {
		return "caliber_mismatch"
	}
	if baseline != "" && current != baseline {
		return "legacy_caliber"
	}
	return "ok"
}

// BaselineReason 生成人可读的基线比较说明。
func BaselineReason(state, current, other, baseline string) string {
	switch state {
	case "caliber_unknown":
		return fmt.Sprintf("口径版本缺失或格式非法（报送 %q / 系统 %q），拒绝求差", current, other)
	case "caliber_mismatch":
		return fmt.Sprintf("两侧口径版本不一致（报送 %s / 系统 %s），拒绝求差", current, other)
	case "legacy_caliber":
		return fmt.Sprintf("当前口径 %s 早于字典基线 %s，允许求差但标记为历史口径", current, baseline)
	default:
		return "口径版本与字典基线一致，允许求差"
	}
}
