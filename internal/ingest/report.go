package ingest

import (
	"fmt"
	"sort"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// RowReport 是逐行错误报告：坏行进报告，好行继续解析。
type RowReport struct {
	model.RowError
	RawValue string `json:"raw_value,omitempty"`
}

// ReportBuilder 收集行级错误并保持稳定顺序。
type ReportBuilder struct{ rows []RowReport }

// Add 追加一条行级错误。
func (b *ReportBuilder) Add(code, file, column, message, raw string, row int) {
	b.rows = append(b.rows, RowReport{RowError: model.RowError{
		Code: code, File: file, Row: row, Column: column, Message: message,
	}, RawValue: raw})
}

// Rows 返回按文件、行号排序的报告副本。
func (b *ReportBuilder) Rows() []RowReport {
	out := append([]RowReport{}, b.rows...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Row < out[j].Row
	})
	return out
}

// String 给出一行摘要，便于进 run 摘要。
func (r RowReport) String() string {
	return fmt.Sprintf("%s:%d %s %s", r.File, r.Row, r.Code, r.Message)
}
