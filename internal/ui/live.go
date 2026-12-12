package ui

// Refresh 联动刷新视图与角标计数。
func (w *Workbench) Refresh(pending int, view ViewName) {
	w.State.PendingCount = pending
	w.State.CurrentView = view
}

// RequestRun 由「立即跑一轮」按钮或托盘菜单触发；串行化由调度器保证。
func (w *Workbench) RequestRun() {
	w.State.RunRequested = true
}
