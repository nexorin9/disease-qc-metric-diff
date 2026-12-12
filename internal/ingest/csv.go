package ingest

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// CSVAdapter 读取表格导出件（.csv）。
// 院内导出常见 GBK 编码，文件不是合法 UTF-8 时按 GBK 解码并记一条编码提示。
type CSVAdapter struct{}

// Name 返回形态名。
func (CSVAdapter) Name() string { return "csv" }

// Extensions 返回支持的扩展名。
func (CSVAdapter) Extensions() []string { return []string{".csv"} }

// Read 读取一个 CSV 文件。
func (CSVAdapter) Read(path string) ([]model.FilingRow, []model.RowError, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("读取 %s: %w", path, err)
	}
	var rowErrs []model.RowError
	if !utf8.Valid(raw) {
		decoded, _, err := transform.Bytes(simplifiedchinese.GBK.NewDecoder(), raw)
		if err != nil {
			return nil, nil, fmt.Errorf("%s 不是 UTF-8 且按 GBK 解码失败: %w", path, err)
		}
		raw = decoded
		rowErrs = append(rowErrs, model.RowError{
			Code: model.ErrBadEncoding, File: path, Row: 0, Column: "",
			Message: "文件不是 UTF-8，已按 GBK 解码",
		})
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("解析 %s: %w", path, err)
	}
	if len(records) == 0 {
		return nil, nil, fmt.Errorf("%s 是空文件，没有表头", path)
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
		return nil, nil, fmt.Errorf("%s 的表头没有可识别的列（支持中文列头或英文列名）", path)
	}
	missing := missingColumns(cols)
	if len(missing) > 0 {
		return nil, nil, fmt.Errorf("%s 缺少必填列: %s", path, strings.Join(missing, "、"))
	}
	var rows []model.FilingRow
	for i, rec := range records[1:] {
		rowNum := i + 2 // 含表头
		if isBlankRecord(rec) {
			continue
		}
		raw2 := rawRow{}
		for j, c := range cols {
			if c == "" || j >= len(rec) {
				continue
			}
			raw2[c] = rec[j]
		}
		row, rowErr := buildFiling(raw2, path, rowNum)
		if rowErr != nil {
			rowErrs = append(rowErrs, *rowErr)
			continue
		}
		rows = append(rows, row)
	}
	return rows, rowErrs, nil
}

// missingColumns 返回表头里缺失的必填列。
func missingColumns(cols []string) []string {
	seen := map[string]bool{}
	for _, c := range cols {
		if c != "" {
			seen[c] = true
		}
	}
	var out []string
	for _, c := range required {
		if !seen[c] {
			out = append(out, c)
		}
	}
	return out
}

// isBlankRecord 判断整行是否全为空。
func isBlankRecord(rec []string) bool {
	for _, v := range rec {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

// readAllCSV 供系统侧 CSV 形态复用：返回记录切片。
func readAllCSV(path string) ([][]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(raw) {
		decoded, _, err := transform.Bytes(simplifiedchinese.GBK.NewDecoder(), raw)
		if err != nil {
			return nil, fmt.Errorf("按 GBK 解码失败: %w", err)
		}
		raw = decoded
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	return r.ReadAll()
}

// csvSystemRows 供系统侧文件适配器使用。
func csvSystemRows(path string) ([]model.SystemRow, []model.RowError, error) {
	records, err := readAllCSV(path)
	if err != nil {
		return nil, nil, fmt.Errorf("读取 %s: %w", path, err)
	}
	if len(records) == 0 {
		return nil, nil, fmt.Errorf("%s 是空文件，没有表头", path)
	}
	cols := make([]string, len(records[0]))
	for i, h := range records[0] {
		cols[i] = CanonicalColumn(h)
	}
	if len(missingColumns(cols)) > 0 {
		return nil, nil, fmt.Errorf("%s 缺少必填列: %s", path, strings.Join(missingColumns(cols), "、"))
	}
	var rows []model.SystemRow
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
		row, rowErr := buildSystem(raw, path, rowNum)
		if rowErr != nil {
			rowErrs = append(rowErrs, *rowErr)
			continue
		}
		rows = append(rows, row)
	}
	return rows, rowErrs, nil
}
