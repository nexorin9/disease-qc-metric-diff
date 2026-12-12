package ui

import (
	"fmt"
	"html"
	"strings"
)

// Button 渲染一个带状态的按钮（四态由 CSS 类承载）。
func Button(label, variant, state string) string {
	class := "btn"
	if variant != "" {
		class += " btn-" + variant
	}
	if state != "" {
		class += " is-" + state
	}
	return fmt.Sprintf(`<button class="%s" type="button">%s</button>`, class, html.EscapeString(label))
}

// TextField 渲染输入框：label 常驻在上方，不使用 placeholder 当 label。
func TextField(label, name, value, state, hint string) string {
	class := "input"
	if state != "" {
		class += " is-" + state
	}
	out := fmt.Sprintf(`<label class="field"><span>%s</span><input class="%s" name="%s" value="%s" /></label>`,
		html.EscapeString(label), class, html.EscapeString(name), html.EscapeString(value))
	if hint != "" {
		out += fmt.Sprintf(`<span class="field-hint">%s</span>`, html.EscapeString(hint))
	}
	return out
}

// StatusTag 渲染状态标签：颜色之外必须有文字。
func StatusTag(status string) string {
	kind := "neutral"
	switch status {
	case "confirmed", "resolved", "ok":
		kind = "success"
	case "pending_review", "pending_writeback":
		kind = "warning"
	case "caliber_mismatch", "ambiguous", "source_unavailable":
		kind = "danger"
	}
	return fmt.Sprintf(`<span class="tag tag-%s">%s</span>`, kind, html.EscapeString(status))
}

// TableHeader 渲染粘性表头。
func TableHeader(columns []string) string {
	cells := []string{}
	for _, c := range columns {
		cells = append(cells, "<th>"+html.EscapeString(c)+"</th>")
	}
	return "<thead><tr>" + strings.Join(cells, "") + "</tr></thead>"
}
