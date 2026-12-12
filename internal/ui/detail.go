package ui

import (
	"fmt"
	"html"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// DetailViewModel 是条目详情展开区的视图模型。
type DetailViewModel struct {
	Entry  model.Entry `json:"entry"`
	Events []string    `json:"events"`
}

// RenderDetail 渲染两侧数值、口径出处、归因草稿与审计时间线。
func RenderDetail(detail DetailViewModel) string {
	e := detail.Entry
	attribution := "归因未生成"
	if e.Reason != "" {
		attribution = e.Reason
	}
	source := ""
	if len(e.Basis) > 0 {
		source = fmt.Sprintf("%s %s", e.Basis[0].DocNo, e.Basis[0].File)
	}
	events := ""
	for _, event := range detail.Events {
		events += `<li>` + html.EscapeString(event) + `</li>`
	}
	return fmt.Sprintf(`<section class="detail"><h2>%s %s</h2><dl>`+
		`<dt>填报 / 系统 / 差值</dt><dd class="num">%s / %s / %s</dd>`+
		`<dt>口径版本与出处</dt><dd>%s · %s</dd>`+
		`<dt>归因草稿</dt><dd>%s</dd></dl>`+
		`<ol class="timeline">%s</ol>`+
		`<div class="detail-actions">%s%s</div></section>`,
		html.EscapeString(e.IndicatorCode), html.EscapeString(e.Period),
		formatPtr(e.FilingValue), formatPtr(e.SystemValue), formatPtr(e.Delta),
		html.EscapeString(e.CaliberVersion), html.EscapeString(source), html.EscapeString(attribution),
		events, Button("确认", "primary", "default"), Button("忽略", "danger", "default"))
}
