package ui

// HeaderFields 是页头区字段。
type HeaderFields struct {
	Period string
	Dept   string
}

// RenderHeader 渲染本期选择、科室筛选、刷新与「立即跑一轮」。
func RenderHeader(fields ...HeaderFields) string {
	period, dept := "", ""
	if len(fields) > 0 {
		period, dept = fields[0].Period, fields[0].Dept
	}
	return `<div class="header-tools">` +
		TextField("本期", "period", period, "", "") +
		TextField("科室", "dept", dept, "", "") +
		Button("刷新", "secondary", "default") +
		Button("立即跑一轮", "primary", "default") +
		`</div>`
}
