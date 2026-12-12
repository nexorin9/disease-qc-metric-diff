package ui

// AppState 是工作台常驻状态（托盘角标与视图联动的数据源）。
type AppState struct {
	PendingCount int      `json:"pending_count"`
	CurrentView  ViewName `json:"current_view"`
	RunRequested bool     `json:"run_requested"`
}

// NewAppState 构造常驻状态。
func NewAppState(pending int) *AppState {
	return &AppState{PendingCount: pending, CurrentView: ViewPending}
}

// Badge 返回托盘角标文案（无待核对时不显示数字）。
func (a *AppState) Badge() string {
	if a.PendingCount <= 0 {
		return ""
	}
	return itoa(a.PendingCount)
}

// Menu 返回托盘菜单项。
func (a *AppState) Menu() []string {
	return []string{"立即跑一轮", "打开主窗口", "退出"}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	digits := ""
	for v > 0 {
		digits = string(rune('0'+v%10)) + digits
		v /= 10
	}
	return digits
}
