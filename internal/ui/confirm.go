package ui

import "html"

// ConfirmGuard 是破坏性操作的二次确认守卫。
type ConfirmGuard struct {
	Confirmed bool
}

// Block 在未二次确认时返回 true，调用方不得发起任何出站调用。
func (g ConfirmGuard) Block() bool { return !g.Confirmed }

// ConfirmDialog 渲染原生 dialog 二次确认框（Esc 关闭、焦点回归由页面脚本保证）。
func ConfirmDialog(title, body string) string {
	return `<dialog class="confirm-dialog"><h2>` + escape(title) + `</h2><p>` + escape(body) + `</p>` +
		`<div class="dialog-actions">` + Button("取消", "secondary", "default") + Button("确认", "danger", "default") + `</div></dialog>`
}

func escape(s string) string {
	return html.EscapeString(s)
}
