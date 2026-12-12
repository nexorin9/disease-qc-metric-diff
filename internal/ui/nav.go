package ui

import (
	"fmt"
	"html"
)

// NavItems 是左侧导航的四项入口。
var NavItems = []string{"待核对", "持续偏离", "口径变更", "通知状态"}

func renderNav(items []string, current string) string {
	out := `<nav aria-label="主导航">`
	for _, item := range items {
		class := "nav-item"
		if item == current {
			class += " is-active"
		}
		out += fmt.Sprintf(`<button class="%s" data-view="%s">%s</button>`, class, html.EscapeString(item), html.EscapeString(item))
	}
	return out + `</nav>`
}

// SwitchNav 切换当前导航项，返回是否成功。
func (l *Layout) SwitchNav(item string) bool {
	for _, name := range l.Nav {
		if name == item {
			l.Current = item
			return true
		}
	}
	return false
}
