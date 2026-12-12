package ui

import (
	"fmt"
	"html"
)

// EmptyState 按视图给出业务化文案与下一步动作，不留空白表格。
func EmptyState(name ViewName) string {
	hints := map[ViewName]string{
		ViewPending:    "本期没有待核对条目，可切换期间或点击「立即跑一轮」。",
		ViewContinuous: "本期没有连续 3 期偏离的条目，单期偏离仍在待核对视图中观察。",
		ViewCaliber:    "本期无口径变更，可在口径字典中确认基线版本。",
		ViewNotify:     "本期没有通知记录，人工确认条目后才会发送。",
	}
	return fmt.Sprintf(`<div class="empty" role="status"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 7h16M4 12h16M4 17h10"/></svg><p>%s</p></div>`,
		html.EscapeString(hints[name]))
}
