package ui

// ListColumns 是四视图共用列定义（与 catalog 导出列保持一致）。
var ListColumns = []string{"科室", "指标", "期间", "口径版本", "填报数", "系统数", "差值", "异常类型", "状态"}

// RenderList 渲染列表骨架：粘性表头 + 数值列右对齐由 CSS 保证。
func RenderList(body string) string {
	return `<div class="table-wrap"><table class="entry-table">` + TableHeader(ListColumns) + body + `</table></div>`
}
