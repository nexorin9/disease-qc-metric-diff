package ingest

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// XLSXAdapter 读取 Excel 报送表（.xlsx）。
// 工作表优先取「指标填报」，没有则取第一张有内容的工作表。
type XLSXAdapter struct{}

// Name 返回形态名。
func (XLSXAdapter) Name() string { return "xlsx" }

// Extensions 返回支持的扩展名。
func (XLSXAdapter) Extensions() []string { return []string{".xlsx"} }

// Read 读取一个 xlsx 文件。
func (XLSXAdapter) Read(path string) ([]model.FilingRow, []model.RowError, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("打开 %s: %w", path, err)
	}
	defer f.Close()

	sheet, err := pickSheet(f)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	records, err := f.GetRows(sheet)
	if err != nil {
		return nil, nil, fmt.Errorf("读取工作表 %s（%s）: %w", sheet, path, err)
	}
	if len(records) == 0 {
		return nil, nil, fmt.Errorf("%s 的工作表 %s 是空的", path, sheet)
	}
	header := records[0]
	cols := make([]string, len(header))
	known := 0
	for i, h := range header {
		cols[i] = CanonicalColumn(h)
		if cols[i] != "" {
			known++
		}
	}
	if known == 0 {
		return nil, nil, fmt.Errorf("%s 的工作表 %s 没有可识别的列", path, sheet)
	}
	if missing := missingColumns(cols); len(missing) > 0 {
		return nil, nil, fmt.Errorf("%s 的工作表 %s 缺少必填列: %s", path, sheet, strings.Join(missing, "、"))
	}
	var rows []model.FilingRow
	var rowErrs []model.RowError
	for i, rec := range records[1:] {
		rowNum := i + 2
		if isBlankRecord(rec) {
			continue
		}
		raw := rawRow{}
		for j, c := range cols {
			if c == "" || j >= len(rec) {
				continue
			}
			raw[c] = rec[j]
		}
		row, rowErr := buildFiling(raw, path, rowNum)
		if rowErr != nil {
			rowErrs = append(rowErrs, *rowErr)
			continue
		}
		rows = append(rows, row)
	}
	return rows, rowErrs, nil
}

// pickSheet 选出要读的工作表：优先「指标填报」，否则取第一张非空表。
func pickSheet(f *excelize.File) (string, error) {
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return "", fmt.Errorf("工作簿没有工作表")
	}
	for _, s := range sheets {
		if strings.TrimSpace(s) == "指标填报" {
			return s, nil
		}
	}
	for _, s := range sheets {
		rows, err := f.GetRows(s)
		if err == nil && len(rows) > 0 {
			return s, nil
		}
	}
	return "", fmt.Errorf("工作簿所有工作表都是空的")
}
