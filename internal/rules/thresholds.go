package rules

import (
	"fmt"
	"os"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// LoadThresholds 从 RULE_TABLE_PATH 指定的文件加载阈值表。
func LoadThresholds(path string) (*RuleTable, error) {
	if path == "" {
		path = os.Getenv("RULE_TABLE_PATH")
	}
	if path == "" {
		return nil, fmt.Errorf("RULE_TABLE_PATH 未配置")
	}
	return Load(path)
}

// Observation 记录「未配阈值只观察、不产条目」的保守语义。
type Observation struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

// ThresholdFor 返回指标阈值；缺阈值时返回观察记录而不是默认放行。
func ThresholdFor(table *RuleTable, indicator string, observations *[]Observation) (Threshold, bool) {
	if table == nil {
		if observations != nil {
			*observations = append(*observations, Observation{Key: indicator, Reason: "阈值表缺失，只观察不产条目"})
		}
		return Threshold{}, false
	}
	if override, ok := table.Overrides[indicator]; ok && override.Consecutive > 0 {
		return Threshold{AbsDiffPP: override.AbsDiffPP, RelDiff: override.RelDiff, Consecutive: override.Consecutive}, true
	}
	if table.Defaults.Ratio.Consecutive <= 0 {
		if observations != nil {
			*observations = append(*observations, Observation{Key: indicator, Reason: "未配置阈值，只观察不产条目"})
		}
		return Threshold{}, false
	}
	return table.Defaults.Ratio, true
}

// CellAnomaly 检查缺报 / 未取到一侧，产出异常类型。
func CellAnomaly(c model.Cell) string {
	switch c.Verdict {
	case model.VerdictMissingReport:
		return model.AnomalyMissingReport
	case model.VerdictSourceMissing:
		return model.AnomalySourceUnavailable
	default:
		return ""
	}
}
