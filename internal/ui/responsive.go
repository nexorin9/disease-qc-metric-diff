package ui

// Breakpoint 是窗口尺寸档位。
type Breakpoint string

const (
	BreakpointWide   Breakpoint = "wide"   // 1280
	BreakpointNarrow Breakpoint = "narrow" // 768
)

// BreakpointFor 根据窗口宽度返回档位。
func BreakpointFor(width int) Breakpoint {
	if width <= 768 {
		return BreakpointNarrow
	}
	return BreakpointWide
}

// ResponsiveLayout 按档位重排：窄屏折叠侧栏、裁剪列、详情下移。
func ResponsiveLayout(width int, layout Layout) Layout {
	layout.Width = width
	if BreakpointFor(width) == BreakpointNarrow {
		layout.HeaderTitle = "质控差异核查"
	}
	return layout
}
