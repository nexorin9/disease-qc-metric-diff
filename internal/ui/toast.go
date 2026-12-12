package ui

// ToastKind 是提示类型。
type ToastKind string

const (
	ToastSuccess ToastKind = "success"
	ToastWarning ToastKind = "warning"
	ToastError   ToastKind = "error"
)

// RenderToast 渲染单条 toast；同一时刻最多一个，4 秒自动消失。
func RenderToast(kind ToastKind, message string) string {
	return `<div class="toast toast-` + string(kind) + `" role="status" data-timeout="4000">` +
		escape(message) + `<button class="toast-close" type="button" aria-label="关闭提示">×</button></div>`
}
