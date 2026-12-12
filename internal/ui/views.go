package ui

import (
	"fmt"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/notify"
)

// ViewName 是四视图之一。
type ViewName string

const (
	ViewPending    ViewName = "待核对"
	ViewContinuous ViewName = "持续偏离"
	ViewCaliber    ViewName = "口径变更"
	ViewNotify     ViewName = "通知状态"
)

// ViewData 是四视图共用的数据装载结果。
type ViewData struct {
	Name    ViewName       `json:"name"`
	Entries []model.Entry  `json:"entries"`
	Metrics notify.Metrics `json:"metrics"`
}

// LoadView 按视图装载数据。
func LoadView(name ViewName, entries []model.Entry, metrics notify.Metrics) ViewData {
	out := ViewData{Name: name, Entries: []model.Entry{}, Metrics: metrics}
	for _, e := range entries {
		switch name {
		case ViewPending:
			if e.Status == model.StatusDetected || e.Status == model.StatusPendingReview {
				out.Entries = append(out.Entries, e)
			}
		case ViewContinuous:
			if e.AnomalyKind == model.AnomalyContinuousDeviation {
				out.Entries = append(out.Entries, e)
			}
		case ViewCaliber:
			if e.AnomalyKind == model.AnomalyCaliberMismatch || e.AnomalyKind == model.AnomalyAmbiguous {
				out.Entries = append(out.Entries, e)
			}
		case ViewNotify:
			// 通知状态视图以四项计数为主，不重复列出条目。
		}
	}
	return out
}

// RenderView 渲染一个视图（空数据显示业务化占位）。
func RenderView(data ViewData) string {
	if data.Name == ViewNotify {
		return fmt.Sprintf(`<div class="metrics"><div>已发 %d</div><div>丢弃 %d</div><div>失败 %d</div><div>待发 %d</div></div>`,
			data.Metrics.SentTotal, data.Metrics.DroppedTotal, data.Metrics.ErrorsTotal, data.Metrics.QueueLength)
	}
	if len(data.Entries) == 0 {
		return EmptyState(data.Name)
	}
	return TableHeader([]string{"科室", "指标", "期间", "口径版本", "填报数", "系统数", "差值", "异常类型", "状态"}) +
		renderRows(data.Entries)
}

func renderRows(entries []model.Entry) string {
	out := `<tbody>`
	for _, e := range entries {
		out += fmt.Sprintf(`<tr data-key="%s"><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td class="num">%s</td><td class="num">%s</td><td class="num">%s</td><td>%s</td><td>%s</td></tr>`,
			e.Key.String(), e.DeptCode, e.IndicatorCode, e.Period, e.CaliberVersion,
			formatPtr(e.FilingValue), formatPtr(e.SystemValue), formatPtr(e.Delta), e.AnomalyKind, StatusTag(e.Status))
	}
	return out + `</tbody>`
}

func formatPtr(v *float64) string {
	if v == nil {
		return "—"
	}
	return fmt.Sprintf("%.2f", *v)
}
