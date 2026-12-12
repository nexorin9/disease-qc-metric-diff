package ui

import (
	"fmt"
	"sort"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// DepartmentGroup 是按科室折叠的分组。
type DepartmentGroup struct {
	Dept    string        `json:"dept"`
	Entries []model.Entry `json:"entries"`
}

// GroupByDept 按科室分组，组内条目保持原顺序。
func GroupByDept(entries []model.Entry) []DepartmentGroup {
	index := map[string]*DepartmentGroup{}
	order := []string{}
	for _, e := range entries {
		g, ok := index[e.DeptCode]
		if !ok {
			g = &DepartmentGroup{Dept: e.DeptCode}
			index[e.DeptCode] = g
			order = append(order, e.DeptCode)
		}
		g.Entries = append(g.Entries, e)
	}
	sort.Strings(order)
	out := make([]DepartmentGroup, 0, len(order))
	for _, dept := range order {
		out = append(out, *index[dept])
	}
	return out
}

// RenderGroups 渲染可折叠分组（默认展开第一组）。
func RenderGroups(groups []DepartmentGroup) string {
	out := ""
	for i, g := range groups {
		open := ""
		if i == 0 {
			open = " open"
		}
		out += fmt.Sprintf(`<details class="group"%s><summary>%s（%d 条）</summary><ul>`, open, g.Dept, len(g.Entries))
		for _, e := range g.Entries {
			out += fmt.Sprintf(`<li>%s %s %s %s</li>`, e.IndicatorCode, e.Period, e.AnomalyKind, StatusTag(e.Status))
		}
		out += `</ul></details>`
	}
	return out
}
