// Package ui 是本地 Web 核查工作台的视图层：Go 侧负责视图模型与筛选排序，
// 静态资源在 web/ 下，视觉令牌见 web/tokens.css（与 UI_BASELINE 对齐）。
package ui

import "image/color"

// PrimaryColor 是唯一主色的 Go 侧声明（网页侧以 CSS 变量为准）。
var PrimaryColor = color.RGBA{R: 15, G: 74, B: 92, A: 255}

// Token 是设计令牌的一条记录。
type Token struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Tokens 返回界面用到的语义令牌；与 web/tokens.css 保持一致。
func Tokens() []Token {
	return []Token{
		{"color.primary", "#0F4A5C"}, {"color.danger", "#B42318"},
		{"color.warning", "#B54708"}, {"color.success", "#067647"}, {"color.info", "#175CD3"},
		{"space.4", "16px"}, {"space.8", "32px"}, {"radius.button", "6px"},
		{"font.base", "0.875rem"}, {"font.table", "0.8125rem"},
	}
}

// HasDuplicateTokenKeys 检查令牌键唯一性。
func HasDuplicateTokenKeys(tokens []Token) bool {
	seen := map[string]bool{}
	for _, t := range tokens {
		if seen[t.Name] {
			return true
		}
		seen[t.Name] = true
	}
	return false
}
