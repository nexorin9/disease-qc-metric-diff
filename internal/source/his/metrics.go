package his

import (
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Metrics 对齐参考实现的 scrape / discovery 计数思路。
type Metrics struct {
	Targets            int `json:"targets_reachable_attempts"`
	Failures           int `json:"request_failures"`
	DuplicateTimestamp int `json:"duplicate_timestamp_samples"`
	OutOfOrder         int `json:"out_of_order_samples"`
}

// RecordRows 记录重复时间戳与乱序样本（按 stats_window.from 判定）。
func (m *Metrics) RecordRows(rows []model.SystemRow, indicator string) {
	seen := map[string]bool{}
	last := ""
	for _, r := range rows {
		if r.IndicatorCode != indicator {
			continue
		}
		stamp := r.Period + "|" + r.StatsWindow.From
		if seen[stamp] {
			m.DuplicateTimestamp++
		}
		seen[stamp] = true
		if last != "" && r.StatsWindow.From < last {
			m.OutOfOrder++
		}
		last = r.StatsWindow.From
	}
}
