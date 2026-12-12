package rules

import "github.com/chaosforge/disease-qc-metric-diff/internal/model"

// CompareResult 是双档阈值判定结果。
type CompareResult struct {
	Deviation bool   `json:"deviation"`
	Hit       string `json:"hit"`
	ZeroDen   bool   `json:"zero_denominator"`
	Missing   bool   `json:"missing_threshold"`
	Observed  string `json:"observation,omitempty"`
}

// CompareDual 双档判定：绝对差与相对差任一命中即偏离；分母为 0 只用绝对差。
func CompareDual(c model.Cell, th Threshold, configured bool) CompareResult {
	if !configured {
		return CompareResult{Missing: true, Observed: "未配置阈值，只观察不产条目"}
	}
	if c.Delta == nil {
		return CompareResult{}
	}
	abs := *c.Delta
	if abs < 0 {
		abs = -abs
	}
	zeroDen := c.SystemValue == nil || *c.SystemValue == 0
	if th.AbsDiffPP > 0 && abs >= th.AbsDiffPP {
		return CompareResult{Deviation: true, Hit: "absolute", ZeroDen: zeroDen}
	}
	if zeroDen {
		return CompareResult{ZeroDen: true, Observed: "系统侧分母为 0，只用绝对差，不静默除零"}
	}
	if th.RelDiff > 0 && abs / *c.SystemValue >= th.RelDiff {
		return CompareResult{Deviation: true, Hit: "relative"}
	}
	return CompareResult{}
}
