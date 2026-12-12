package ui

import "strings"

// Layout 是中后台三段布局容器。
type Layout struct {
	Width       int
	Nav         []string
	Current     string
	HeaderTitle string
	Content     string
}

// NewLayout 构造布局；窄屏折叠侧栏。
func NewLayout(width int, nav []string) Layout {
	return Layout{Width: width, Nav: nav, Current: navFirst(nav), HeaderTitle: "质控差异核查工作台"}
}

func navFirst(nav []string) string {
	if len(nav) > 0 {
		return nav[0]
	}
	return ""
}

// SidebarCollapsed 返回侧栏是否折叠（768 档折叠）。
func (l Layout) SidebarCollapsed() bool { return l.Width > 0 && l.Width <= 768 }

// Render 输出布局 HTML 骨架。
func (l Layout) Render() string {
	aside := "sidebar"
	if l.SidebarCollapsed() {
		aside += " collapsed"
	}
	return strings.Join([]string{
		`<div class="workbench">`,
		`<aside class="` + aside + `">` + renderNav(l.Nav, l.Current) + `</aside>`,
		`<main class="content"><header class="page-header"><h1>` + l.HeaderTitle + `</h1>` + RenderHeader() + `</header>`,
		`<section class="content-body">` + l.Content + `</section></main></div>`,
	}, "")
}
