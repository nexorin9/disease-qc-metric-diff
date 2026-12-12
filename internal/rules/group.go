package rules

import (
	"math"
	"sort"
	"strconv"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// GroupSummary 是科室 × 指标的归并汇总。
type GroupSummary struct {
	DeptCode      string         `json:"dept_code"`
	IndicatorCode string         `json:"indicator_code"`
	Entries       int            `json:"entries"`
	Kinds         map[string]int `json:"kinds"`
	AvgDelta      float64        `json:"avg_delta"`
	MaxDelta      float64        `json:"max_delta"`
	MaxKey        string         `json:"max_key"`
}

// GroupEntries 按 (dept_code, indicator_code) 归并条目。
func GroupEntries(entries []model.Entry) []GroupSummary {
	index := map[string]*GroupSummary{}
	order := []string{}
	for _, e := range entries {
		key := e.DeptCode + "|" + e.IndicatorCode
		g, ok := index[key]
		if !ok {
			g = &GroupSummary{DeptCode: e.DeptCode, IndicatorCode: e.IndicatorCode, Kinds: map[string]int{}}
			index[key] = g
			order = append(order, key)
		}
		g.Entries++
		g.Kinds[e.AnomalyKind]++
		if e.Delta == nil {
			continue
		}
		d := *e.Delta
		if d < 0 {
			d = -d
		}
		g.AvgDelta += d
		if d > g.MaxDelta {
			g.MaxDelta = d
			g.MaxKey = e.Key.String()
		}
	}
	out := make([]GroupSummary, 0, len(order))
	for _, key := range order {
		g := index[key]
		if g.Entries > 0 {
			g.AvgDelta = math.Round(g.AvgDelta/float64(g.Entries)*100) / 100
		}
		out = append(out, *g)
	}
	return out
}

// PriorityEntry 是交办排序的一条可解释依据。
type PriorityEntry struct {
	Group    GroupSummary `json:"group"`
	Pending  int          `json:"pending"`
	MaxDelta float64      `json:"max_delta"`
	Reason   string       `json:"reason"`
}

// PrioritySort 按待核对条目数 + 最大偏离排序，并给出可追溯依据。
func PrioritySort(groups []GroupSummary, pending map[string]int) []PriorityEntry {
	out := make([]PriorityEntry, 0, len(groups))
	for _, g := range groups {
		key := g.DeptCode + "|" + g.IndicatorCode
		p := pending[key]
		out = append(out, PriorityEntry{Group: g, Pending: p, MaxDelta: g.MaxDelta,
			Reason: "待核对 " + itoa(p) + " 条，最大偏离 " + ftoa(g.MaxDelta) + "，最大偏离条目 " + g.MaxKey})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Pending != out[j].Pending {
			return out[i].Pending > out[j].Pending
		}
		if out[i].MaxDelta != out[j].MaxDelta {
			return out[i].MaxDelta > out[j].MaxDelta
		}
		return out[i].Group.DeptCode < out[j].Group.DeptCode
	})
	return out
}

func itoa(v int) string     { return strconv.Itoa(v) }
func ftoa(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
