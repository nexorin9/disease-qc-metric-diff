package ui

// Workbench 是主工作台（左侧导航 + 页头 + 内容区）。
type Workbench struct {
	Layout Layout
	State  *AppState
}

// NewWorkbench 构造工作台。
func NewWorkbench(width int, pending int) *Workbench {
	layout := NewLayout(width, NavItems)
	layout.Content = RenderState(StateLoading, "")
	return &Workbench{Layout: layout, State: NewAppState(pending)}
}

// Render 输出工作台骨架。
func (w *Workbench) Render() string {
	return w.Layout.Render()
}
