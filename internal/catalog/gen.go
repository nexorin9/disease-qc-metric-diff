package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	"github.com/xuri/excelize/v2"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
)

// GenResult 记录生成物与规模。
type GenResult struct {
	Rows      int      `json:"rows"`
	DeptFiles []string `json:"dept_files"`
	System    string   `json:"system_file"`
	Expected  string   `json:"expected_file"`
}

// GenerateFiles 生成报送表 xlsx、系统侧 JSON 与预期结果文件。
func GenerateFiles(d *caliber.Dictionary, opts CorpusOptions, outDir string) (GenResult, error) {
	rows, err := GenerateCorpus(d, opts)
	if err != nil {
		return GenResult{}, err
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return GenResult{}, err
	}
	result := GenResult{Rows: len(rows), DeptFiles: []string{}}
	byDept := map[string][]CorpusRow{}
	for _, r := range rows {
		byDept[r.DeptCode] = append(byDept[r.DeptCode], r)
	}
	for dept, deptRows := range byDept {
		f := excelize.NewFile()
		sheet := "指标填报"
		f.SetSheetName("Sheet1", sheet)
		headers := []string{"indicator_code", "dept_code", "period", "caliber_version", "numerator", "denominator", "caliber_note"}
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sheet, cell, h)
		}
		for ri, r := range deptRows {
			values := []interface{}{r.IndicatorCode, r.DeptCode, r.Period, r.CaliberVersion, r.Numerator, r.Denominator, r.CaliberNote}
			for ci, v := range values {
				cell, _ := excelize.CoordinatesToCellName(ci+1, ri+2)
				f.SetCellValue(sheet, cell, v)
			}
		}
		path := filepath.Join(outDir, dept+"_indicator.xlsx")
		if err := f.SaveAs(path); err != nil {
			f.Close()
			return GenResult{}, err
		}
		f.Close()
		result.DeptFiles = append(result.DeptFiles, path)
	}
	system := struct {
		Items []map[string]interface{} `json:"items"`
	}{Items: []map[string]interface{}{}}
	for _, r := range rows {
		system.Items = append(system.Items, map[string]interface{}{
			"indicator_code": r.IndicatorCode, "dept_code": r.DeptCode, "period": r.Period,
			"numerator": r.SystemNumerator, "denominator": r.SystemDenominator,
			"caliber_version": r.SystemVersion, "caliber_note": r.CaliberNote,
			"case_codes":   map[string]int{"I21": 1 + (r.Numerator % 9)},
			"stats_window": map[string]string{"from": r.Period + "-01", "to": r.Period + "-28"},
		})
	}
	result.System = filepath.Join(outDir, "system_counts.json")
	raw, _ := json.MarshalIndent(system, "", "  ")
	if err := os.WriteFile(result.System, raw, 0644); err != nil {
		return GenResult{}, err
	}
	expected := struct {
		Seed             int64 `json:"seed"`
		Rows             int   `json:"rows"`
		Dirty            int   `json:"dirty"`
		VersionConflicts int   `json:"version_conflicts"`
	}{Seed: opts.Seed, Rows: len(rows)}
	for _, r := range rows {
		if r.Dirty {
			expected.Dirty++
		}
		if r.Conflict {
			expected.VersionConflicts++
		}
	}
	result.Expected = filepath.Join(outDir, "expected.json")
	raw, _ = json.MarshalIndent(expected, "", "  ")
	if err := os.WriteFile(result.Expected, raw, 0644); err != nil {
		return GenResult{}, err
	}
	result.DeptFiles = sortedStrings(result.DeptFiles)
	return result, nil
}

func sortedStrings(in []string) []string {
	for i := 1; i < len(in); i++ {
		for j := i; j > 0 && in[j] < in[j-1]; j-- {
			in[j], in[j-1] = in[j-1], in[j]
		}
	}
	return in
}

// ParseCount 供命令行解析生成规模参数。
func ParseCount(raw string, fallback int) int {
	if v, err := strconv.Atoi(raw); err == nil && v > 0 {
		return v
	}
	return fallback
}
