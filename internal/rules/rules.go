// Package rules 是阈值与持续期数规则：把逐格判定结果变成可写台账的差异条目。
//
// 两档阈值：绝对差（百分点）与相对差；连续命中达到设定期数才算持续偏离，
// 只差一期的只做观察，不占科室整改精力。阈值表是院内口径，不是官方规定，
// 因此单独放在 data/rule_table.yaml，不混进口径字典。
package rules

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Threshold 是一档阈值。
type Threshold struct {
	AbsDiffPP   float64 `yaml:"abs_diff_pp" json:"abs_diff_pp"`
	RelDiff     float64 `yaml:"rel_diff" json:"rel_diff"`
	Consecutive int     `yaml:"consecutive_periods" json:"consecutive_periods"`
}

// Override 是单个指标的阈值覆盖。
type Override struct {
	AbsDiffPP   float64 `yaml:"abs_diff_pp" json:"abs_diff_pp"`
	RelDiff     float64 `yaml:"rel_diff" json:"rel_diff"`
	Consecutive int     `yaml:"consecutive_periods" json:"consecutive_periods"`
}

// RuleTable 是阈值表。
type RuleTable struct {
	Meta struct {
		Note       string `yaml:"note" json:"note"`
		Scope      string `yaml:"scope" json:"scope"`
		Maintainer string `yaml:"maintainer" json:"maintainer"`
	} `yaml:"meta" json:"meta"`
	Defaults struct {
		Ratio    Threshold `yaml:"ratio" json:"ratio"`
		Workload Threshold `yaml:"workload" json:"workload"`
	} `yaml:"defaults" json:"defaults"`
	Overrides map[string]Override `yaml:"overrides" json:"overrides"`
}

// Load 读取阈值表。
func Load(path string) (*RuleTable, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取阈值表 %s: %w", path, err)
	}
	var t RuleTable
	if err := yaml.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("解析阈值表 %s: %w", path, err)
	}
	if t.Defaults.Ratio.Consecutive <= 0 {
		return nil, fmt.Errorf("阈值表 %s 缺少 defaults.ratio.consecutive_periods", path)
	}
	return &t, nil
}

// For 取某指标适用的阈值：先看覆盖表，再按指标形态取默认档。
func (t *RuleTable) For(ind *caliber.Indicator) Threshold {
	if ind != nil {
		if o, ok := t.Overrides[ind.Code]; ok {
			th := Threshold{AbsDiffPP: o.AbsDiffPP, RelDiff: o.RelDiff, Consecutive: o.Consecutive}
			if th.AbsDiffPP == 0 {
				th.AbsDiffPP = t.Defaults.Ratio.AbsDiffPP
			}
			if th.RelDiff == 0 {
				th.RelDiff = t.Defaults.Ratio.RelDiff
			}
			if th.Consecutive == 0 {
				th.Consecutive = t.Defaults.Ratio.Consecutive
			}
			return th
		}
	}
	if ind != nil && ind.ValueKind == caliber.ValueKindWorkload {
		return t.Defaults.Workload
	}
	return t.Defaults.Ratio
}

// Describe 生成阈值的人读描述。
func (th Threshold) Describe() string {
	return fmt.Sprintf("绝对差 ≥ %s 个百分点 或 相对差 ≥ %s，连续 %d 期算持续偏离",
		strconv.FormatFloat(th.AbsDiffPP, 'f', -1, 64),
		strconv.FormatFloat(th.RelDiff*100, 'f', -1, 64),
		th.Consecutive)
}

// Evaluate 把逐格判定变成差异条目。
//
// 条目只收三类：口径被拒绝、缺报 / 未取到、超阈值偏离。
// 口径一致且差值在阈值内的格子不出条目（只进运行摘要）。
func Evaluate(cells []model.Cell, table *RuleTable, dict *caliber.Dictionary) []model.Entry {
	runs := consecutiveRuns(cells, table, dict)
	entries := make([]model.Entry, 0, len(cells))
	for _, c := range cells {
		if c.Verdict != model.VerdictOK {
			kind := model.AnomalyCaliberRefused
			switch c.Verdict {
			case model.VerdictMissingReport:
				kind = model.AnomalyMissingReport
			case model.VerdictSourceMissing:
				kind = model.AnomalySourceMissing
			}
			entries = append(entries, model.Entry{
				Key:            c.Key,
				CaliberVersion: c.CaliberVer,
				FilingValue:    c.FilingValue,
				SystemValue:    c.SystemValue,
				Delta:          c.Delta,
				Verdict:        c.Verdict,
				AnomalyKind:    kind,
				Status:         model.StatusDetected,
				Reason:         c.Reason,
				Basis:          c.Basis,
			})
			continue
		}
		if c.Delta == nil {
			continue
		}
		ind, _ := dict.Lookup(c.IndicatorCode)
		th := table.For(ind)
		if !exceeds(c, th) {
			continue
		}
		run := runs[c.Key.String()]
		kind := model.AnomalySingleDeviation
		if run >= th.Consecutive {
			kind = model.AnomalyContinuousDeviation
		}
		entries = append(entries, model.Entry{
			Key:            c.Key,
			CaliberVersion: c.CaliberVer,
			FilingValue:    c.FilingValue,
			SystemValue:    c.SystemValue,
			Delta:          c.Delta,
			Verdict:        c.Verdict,
			AnomalyKind:    kind,
			Status:         model.StatusDetected,
			Reason:         deviationReason(c, th),
			Consecutive:    run,
			Threshold:      th.Describe(),
			Basis:          c.Basis,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].AnomalyKind != entries[j].AnomalyKind {
			return entries[i].AnomalyKind < entries[j].AnomalyKind
		}
		return entries[i].Key.String() < entries[j].Key.String()
	})
	return entries
}

// exceeds 判断差值是否超过阈值。
func exceeds(c model.Cell, th Threshold) bool {
	if c.Delta == nil {
		return false
	}
	abs := *c.Delta
	if abs < 0 {
		abs = -abs
	}
	if th.AbsDiffPP > 0 && abs >= th.AbsDiffPP {
		return true
	}
	if th.RelDiff > 0 && c.SystemValue != nil && *c.SystemValue != 0 {
		rel := abs / *c.SystemValue
		if rel >= th.RelDiff {
			return true
		}
	}
	return false
}

// deviationReason 生成超阈值条目的说明。
func deviationReason(c model.Cell, th Threshold) string {
	delta := 0.0
	if c.Delta != nil {
		delta = *c.Delta
	}
	return fmt.Sprintf("报送侧 %s%% 与系统侧 %s%% 相差 %.2f 个百分点（%s）",
		formatValue(c.FilingValue), formatValue(c.SystemValue), delta, th.Describe())
}

// formatValue 格式化可空数值。
func formatValue(v *float64) string {
	if v == nil {
		return "—"
	}
	return strconv.FormatFloat(*v, 'f', 2, 64)
}

// consecutiveRuns 计算每个格子的连续命中期数。
//
// 连续以自然月相邻为准（2026-09 与 2026-10 连续，中间缺月则断开）；
// 口径被拒绝或未取到的格子会打断连续性。
func consecutiveRuns(cells []model.Cell, table *RuleTable, dict *caliber.Dictionary) map[string]int {
	groups := map[string][]model.Cell{}
	for _, c := range cells {
		gk := c.DeptCode + "|" + c.IndicatorCode
		groups[gk] = append(groups[gk], c)
	}
	runs := map[string]int{}
	for _, g := range groups {
		sort.Slice(g, func(i, j int) bool { return g[i].Period < g[j].Period })
		run := 0
		prev := ""
		for _, c := range g {
			ind, _ := dict.Lookup(c.IndicatorCode)
			th := table.For(ind)
			switch {
			case c.Verdict != model.VerdictOK:
				run = 0
			case exceeds(c, th):
				if prev != "" && monthGap(prev, c.Period) == 1 {
					run++
				} else {
					run = 1
				}
			default:
				run = 0
			}
			runs[c.Key.String()] = run
			prev = c.Period
		}
	}
	return runs
}

// monthGap 计算两个期间相差几个月（2026-09 → 2026-10 = 1）。
func monthGap(from, to string) int {
	fy, fm, ok := splitPeriod(from)
	if !ok {
		return -1
	}
	ty, tm, ok := splitPeriod(to)
	if !ok {
		return -1
	}
	return (ty-fy)*12 + (tm - fm)
}

// splitPeriod 拆出期间中的年与月。
func splitPeriod(p string) (int, int, bool) {
	parts := strings.Split(p, "-")
	if len(parts) != 2 {
		return 0, 0, false
	}
	y, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return y, m, true
}
