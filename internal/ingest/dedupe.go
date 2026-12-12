package ingest

import (
	"fmt"
	"sort"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Conflict 是同一四元键不同值的冲突记录，绝不静默取首条。
type Conflict struct {
	Key      string   `json:"key"`
	Values   []int    `json:"values"`
	Files    []string `json:"files"`
	Decision string   `json:"decision"`
}

// DedupeResult 是去重结果。
type DedupeResult struct {
	Rows       []model.FilingRow `json:"rows"`
	Duplicates int               `json:"duplicates"`
	Conflicts  []Conflict        `json:"conflicts"`
}

// Dedupe 按四元键去重：完全重复取首条并计数；同键不同值产出冲突记录。
func Dedupe(rows []model.FilingRow) DedupeResult {
	index := map[string]int{}
	out := DedupeResult{Rows: []model.FilingRow{}, Conflicts: []Conflict{}}
	for _, r := range rows {
		key := fmt.Sprintf("%s|%s|%s|%s", r.DeptCode, r.IndicatorCode, r.Period, r.CaliberVersion)
		i, seen := index[key]
		if !seen {
			index[key] = len(out.Rows)
			out.Rows = append(out.Rows, r)
			continue
		}
		first := out.Rows[i]
		if first.Numerator == r.Numerator && first.Denominator == r.Denominator && first.CaliberNote == r.CaliberNote {
			out.Duplicates++
			continue
		}
		c := Conflict{Key: key, Values: []int{first.Numerator, r.Numerator}, Files: []string{first.SourceFile, r.SourceFile},
			Decision: "conflict_reported: 同键不同值，不静默取一条"}
		out.Conflicts = append(out.Conflicts, c)
	}
	sort.Slice(out.Conflicts, func(i, j int) bool { return out.Conflicts[i].Key < out.Conflicts[j].Key })
	return out
}
