package ui

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Filter 是列表筛选条件；与导出参数共用同一套定义。
type Filter struct {
	Dept      string `json:"dept"`
	Indicator string `json:"indicator"`
	Anomaly   string `json:"anomaly"`
	Status    string `json:"status"`
	Period    string `json:"period"`
}

// Apply 按多条件组合筛选（AND 语义）。
func (f Filter) Apply(entries []model.Entry) []model.Entry {
	out := make([]model.Entry, 0, len(entries))
	for _, e := range entries {
		if f.Dept != "" && e.DeptCode != f.Dept {
			continue
		}
		if f.Indicator != "" && e.IndicatorCode != f.Indicator {
			continue
		}
		if f.Anomaly != "" && e.AnomalyKind != f.Anomaly {
			continue
		}
		if f.Status != "" && e.Status != f.Status {
			continue
		}
		if f.Period != "" && e.Period != f.Period {
			continue
		}
		out = append(out, e)
	}
	return out
}

// ExportParams 返回与筛选条件一致的导出参数。
func (f Filter) ExportParams() url.Values {
	q := url.Values{}
	if f.Dept != "" {
		q.Set("dept", f.Dept)
	}
	if f.Indicator != "" {
		q.Set("indicator", f.Indicator)
	}
	if f.Anomaly != "" {
		q.Set("anomaly", f.Anomaly)
	}
	if f.Status != "" {
		q.Set("status", f.Status)
	}
	if f.Period != "" {
		q.Set("period", f.Period)
	}
	return q
}

// FilterFromQuery 从查询参数构造筛选条件。
func FilterFromQuery(q url.Values) Filter {
	return Filter{Dept: q.Get("dept"), Indicator: q.Get("indicator"), Anomaly: q.Get("anomaly"),
		Status: q.Get("status"), Period: q.Get("period")}
}

// AbsDelta 返回差值的绝对值，用于排序。
func AbsDelta(e model.Entry) float64 {
	if e.Delta == nil {
		return 0
	}
	if *e.Delta < 0 {
		return -*e.Delta
	}
	return *e.Delta
}

// SortKey 是排序字段。
type SortKey string

const (
	SortByDelta    SortKey = "delta"
	SortByPeriod   SortKey = "period"
	SortByDuration SortKey = "duration"
)

// Sort 稳定排序；排序依据可解释，不使用黑箱评分。
func Sort(entries []model.Entry, key SortKey) []model.Entry {
	out := append([]model.Entry{}, entries...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0; j-- {
			if !less(out[j], out[j-1], key) {
				break
			}
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func less(a, b model.Entry, key SortKey) bool {
	switch key {
	case SortByDelta:
		return AbsDelta(a) > AbsDelta(b)
	case SortByDuration:
		return a.Consecutive > b.Consecutive
	default:
		return strings.Compare(a.Period, b.Period) < 0
	}
}

// ParseLimit 从查询参数解析分页大小（1-500）。
func ParseLimit(raw string, fallback int) int {
	if v, err := strconv.Atoi(raw); err == nil && v > 0 && v <= 500 {
		return v
	}
	return fallback
}
