package ui

// State 是四视图共用的交互态。
type State string

const (
	StateLoading State = "loading"
	StateEmpty   State = "empty"
	StateError   State = "error"
	StateReady   State = "ready"
)

// RenderState 渲染加载 / 空 / 错三态；错误态带可读原因与重试入口。
func RenderState(state State, message string) string {
	switch state {
	case StateLoading:
		return `<div class="skeleton" role="status" aria-live="polite"><span></span><span></span><span></span></div>`
	case StateEmpty:
		return EmptyState(ViewPending)
	case StateError:
		return `<div class="error-state" role="alert"><p>` + escape(message) + `</p>` + Button("重试", "secondary", "default") + `</div>`
	default:
		return ""
	}
}
