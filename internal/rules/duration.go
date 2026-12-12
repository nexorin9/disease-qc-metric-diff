package rules

import (
	"sort"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// GroupCells 按科室 × 指标归并格子，按期间升序排列。
func GroupCells(cells []model.Cell) map[string][]model.Cell {
	out := map[string][]model.Cell{}
	for _, c := range cells {
		key := c.DeptCode + "|" + c.IndicatorCode
		out[key] = append(out[key], c)
	}
	for _, g := range out {
		sort.Slice(g, func(i, j int) bool { return g[i].Period < g[j].Period })
	}
	return out
}

// ConsecutiveRuns 计算连续命中期数；中间缺月或命中失败即中断。
func ConsecutiveRuns(cells []model.Cell, table *RuleTable) (map[string]int, map[string]bool) {
	runs := map[string]int{}
	gaps := map[string]bool{}
	for _, g := range GroupCells(cells) {
		count := 0
		prev := ""
		for _, c := range g {
			th, configured := ThresholdFor(table, c.IndicatorCode, nil)
			result := CompareDual(c, th, configured)
			switch {
			case result.Deviation:
				if prev != "" && monthGap(prev, c.Period) == 1 {
					count++
				} else {
					count = 1
					if prev != "" && monthGap(prev, c.Period) > 1 {
						gaps[c.Key.String()] = true
					}
				}
			case c.Verdict != model.VerdictOK:
				count = 0
			default:
				count = 0
			}
			runs[c.Key.String()] = count
			prev = c.Period
		}
	}
	return runs, gaps
}

// UpgradeContinuous 判定是否升级为持续偏离。
func UpgradeContinuous(run, required int) bool { return required > 0 && run >= required }
