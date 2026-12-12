package pair

import (
	"fmt"
	"strings"
)

// Explain 为四类拒绝生成人可读中文说明并附候选键清单。
func Explain(kind string, candidates []string, expected string) string {
	keys := "无"
	if len(candidates) > 0 {
		keys = strings.Join(candidates, "、")
	}
	var text string
	switch kind {
	case "ambiguous":
		text = fmt.Sprintf("同一科室/指标/期间出现多个口径版本（候选：%s），无法确定应按哪一版配对，因此拒绝出差值", keys)
	case "caliber_mismatch":
		text = fmt.Sprintf("两侧口径版本或分母口径不一致（候选：%s；期望口径：%s），拒绝出差值", keys, expected)
	case "missing_report":
		text = fmt.Sprintf("系统侧有该格而科室未报送（候选：%s），按缺报条目化，不出差值", keys)
	case "source_unavailable":
		text = fmt.Sprintf("科室已报送但系统侧本期未取到（候选：%s），标注 source_unavailable，绝不当作 0", keys)
	default:
		text = fmt.Sprintf("该格被拒绝（候选：%s）", keys)
	}
	return text
}
