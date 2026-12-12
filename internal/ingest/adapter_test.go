package ingest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// 三个形态共用的同一份业务数据：同一个报送行，用 CSV / XLSX / JSON 三种形态读出来，
// 必须装配成完全一样的内部结构——这是取数适配层的契约。
func sampleFilingRow() map[string]string {
	return map[string]string{
		"indicator_code":  "MER-TQ-04",
		"dept_code":       "0301",
		"period":          "2026-10",
		"caliber_version": "2021.1",
		"numerator":       "396",
		"denominator":     "400",
		"caliber_note":    "分母口径：同期出院患者病历总数",
	}
}

func writeCSVFixture(t *testing.T, rows []map[string]string) string {
	t.Helper()
	cols := []string{"indicator_code", "dept_code", "period", "caliber_version", "numerator", "denominator", "caliber_note"}
	path := filepath.Join(t.TempDir(), "filing.csv")
	var sb []byte
	sb = append(sb, []byte(join(cols, ","))...)
	sb = append(sb, '\n')
	for _, r := range rows {
		vals := make([]string, len(cols))
		for i, c := range cols {
			vals[i] = r[c]
		}
		sb = append(sb, []byte(join(vals, ","))...)
		sb = append(sb, '\n')
	}
	if err := os.WriteFile(path, sb, 0o644); err != nil {
		t.Fatalf("写 CSV 夹具失败: %v", err)
	}
	return path
}

func join(items []string, sep string) string {
	out := ""
	for i, it := range items {
		if i > 0 {
			out += sep
		}
		out += it
	}
	return out
}

func writeXLSXFixture(t *testing.T, rows []map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "indicator.xlsx")
	f := excelize.NewFile()
	defer f.Close()
	idx, err := f.NewSheet("指标填报")
	if err != nil {
		t.Fatalf("建工作表失败: %v", err)
	}
	f.SetActiveSheet(idx)
	f.DeleteSheet("Sheet1")
	header := []any{"指标编号", "科室代码", "期间", "口径版本", "分子", "分母", "口径说明"}
	if err := f.SetSheetRow("指标填报", "A1", &header); err != nil {
		t.Fatalf("写表头失败: %v", err)
	}
	for i, r := range rows {
		row := []any{
			r["indicator_code"], r["dept_code"], r["period"], r["caliber_version"],
			atoiOrZero(r["numerator"]), atoiOrZero(r["denominator"]), r["caliber_note"],
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow("指标填报", cell, &row); err != nil {
			t.Fatalf("写数据行失败: %v", err)
		}
	}
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("保存 xlsx 失败: %v", err)
	}
	return path
}

func writeJSONFixture(t *testing.T, rows []map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "filing.json")
	var sb []byte
	sb = append(sb, '[')
	for i, r := range rows {
		if i > 0 {
			sb = append(sb, ',')
		}
		sb = append(sb, '{')
		first := true
		for _, k := range []string{"indicator_code", "dept_code", "period", "caliber_version", "numerator", "denominator", "caliber_note"} {
			if !first {
				sb = append(sb, ',')
			}
			first = false
			sb = append(sb, []byte(`"`+k+`":"`+r[k]+`"`)...)
		}
		sb = append(sb, '}')
	}
	sb = append(sb, ']')
	if err := os.WriteFile(path, sb, 0o644); err != nil {
		t.Fatalf("写 JSON 夹具失败: %v", err)
	}
	return path
}

// atoiOrZero 把字符串转成整数（测试夹具用）。
func atoiOrZero(s string) int {
	n := 0
	neg := false
	for i, r := range s {
		if i == 0 && r == '-' {
			neg = true
			continue
		}
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	if neg {
		return -n
	}
	return n
}

// TestAdapters_SameDataSameRows 是取数适配层的核心契约：
// 同一份业务数据的三种形态，读出来必须是同一组内部行。
func TestAdapters_SameDataSameRows(t *testing.T) {
	row := sampleFilingRow()
	csvPath := writeCSVFixture(t, []map[string]string{row})
	xlsxPath := writeXLSXFixture(t, []map[string]string{row})
	jsonPath := writeJSONFixture(t, []map[string]string{row})

	csvRows, csvErrs, err := CSVAdapter{}.Read(csvPath)
	if err != nil {
		t.Fatalf("读 CSV 失败: %v", err)
	}
	xlsxRows, xlsxErrs, err := XLSXAdapter{}.Read(xlsxPath)
	if err != nil {
		t.Fatalf("读 xlsx 失败: %v", err)
	}
	jsonRows, jsonErrs, err := JSONAdapter{}.Read(jsonPath)
	if err != nil {
		t.Fatalf("读 JSON 失败: %v", err)
	}
	if len(csvErrs) != 0 || len(xlsxErrs) != 0 || len(jsonErrs) != 0 {
		t.Fatalf("三种形态都不应有行级错误: csv=%v xlsx=%v json=%v", csvErrs, xlsxErrs, jsonErrs)
	}
	if len(csvRows) != 1 || len(xlsxRows) != 1 || len(jsonRows) != 1 {
		t.Fatalf("三种形态都应读出 1 行: csv=%d xlsx=%d json=%d", len(csvRows), len(xlsxRows), len(jsonRows))
	}
	base := csvRows[0]
	for name, got := range map[string]model.FilingRow{"xlsx": xlsxRows[0], "json": jsonRows[0]} {
		if got.Key != base.Key {
			t.Errorf("%s 形态的配对键 = %v，期望 %v", name, got.Key, base.Key)
		}
		if got.CaliberVersion != base.CaliberVersion {
			t.Errorf("%s 形态的口径版本 = %q，期望 %q", name, got.CaliberVersion, base.CaliberVersion)
		}
		if got.Numerator != base.Numerator || got.Denominator != base.Denominator {
			t.Errorf("%s 形态的分子分母 = %d/%d，期望 %d/%d", name, got.Numerator, got.Denominator, base.Numerator, base.Denominator)
		}
		if got.CaliberNote != base.CaliberNote {
			t.Errorf("%s 形态的口径说明 = %q，期望 %q", name, got.CaliberNote, base.CaliberNote)
		}
	}
}

// TestCSV_ChineseHeader 校验中文列头映射。
func TestCSV_ChineseHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "zh.csv")
	content := "指标编号,科室代码,期间,口径版本,分子,分母,口径说明\nMER-TQ-04,0301,2026-10,2021.1,396,400,分母口径：同期出院患者病历总数\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写夹具失败: %v", err)
	}
	rows, errs, err := CSVAdapter{}.Read(path)
	if err != nil {
		t.Fatalf("读 CSV 失败: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("不应有行级错误: %v", errs)
	}
	if len(rows) != 1 || rows[0].IndicatorCode != "MER-TQ-04" || rows[0].Numerator != 396 {
		t.Fatalf("中文列头解析结果不对: %+v", rows)
	}
}

// TestAdapters_DirtyRowReportedGoodRowContinues 校验坏行进报告、好行继续解析。
func TestAdapters_DirtyRowReportedGoodRowContinues(t *testing.T) {
	bad := sampleFilingRow()
	bad["numerator"] = "三百九十六"
	good := sampleFilingRow()
	good["indicator_code"] = "MER-TQ-05"
	path := writeCSVFixture(t, []map[string]string{bad, good})
	rows, errs, err := CSVAdapter{}.Read(path)
	if err != nil {
		t.Fatalf("读 CSV 失败: %v", err)
	}
	if len(rows) != 1 || rows[0].IndicatorCode != "MER-TQ-05" {
		t.Fatalf("好行应继续解析，坏行应被剔除，实际行数 %d", len(rows))
	}
	if len(errs) != 1 {
		t.Fatalf("应有 1 条行级错误，实际 %d", len(errs))
	}
	if errs[0].Code != model.ErrNotANumber {
		t.Fatalf("错误码 = %q，期望 %q", errs[0].Code, model.ErrNotANumber)
	}
	if errs[0].Row != 2 || errs[0].Column != "numerator" {
		t.Fatalf("错误定位不对: %+v", errs[0])
	}
}

// TestAdapters_RequiredFieldMissing 校验必填列缺失的行被报错。
func TestAdapters_RequiredFieldMissing(t *testing.T) {
	row := sampleFilingRow()
	row["caliber_version"] = ""
	path := writeCSVFixture(t, []map[string]string{row})
	rows, errs, err := CSVAdapter{}.Read(path)
	if err != nil {
		t.Fatalf("读 CSV 失败: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("缺必填列的行不应进解析结果，实际 %d 行", len(rows))
	}
	if len(errs) != 1 || errs[0].Code != model.ErrRequiredFieldMissing || errs[0].Column != "caliber_version" {
		t.Fatalf("行级错误不对: %+v", errs)
	}
}

// TestAdapters_FileLevelErrors 校验文件级问题（缺列、乱格式）报错而不是整批丢弃。
func TestAdapters_FileLevelErrors(t *testing.T) {
	dir := t.TempDir()
	badHeader := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(badHeader, []byte("a,b,c\n1,2,3\n"), 0o644); err != nil {
		t.Fatalf("写夹具失败: %v", err)
	}
	csvAdapter := CSVAdapter{}
	if _, _, err := csvAdapter.Read(badHeader); err == nil {
		t.Fatal("没有可识别列的表头应报错")
	}
	if _, _, err := csvAdapter.Read(filepath.Join(dir, "nope.csv")); err == nil {
		t.Fatal("不存在的文件应报错")
	}
}

// TestDetectFiling 校验按扩展名选适配器与不支持形态的报错。
func TestDetectFiling(t *testing.T) {
	a, err := DetectFiling("x.csv")
	if err != nil || a.Name() != "csv" {
		t.Fatalf("csv 适配器选择不对: %v %v", a, err)
	}
	a, err = DetectFiling("x.xlsx")
	if err != nil || a.Name() != "xlsx" {
		t.Fatalf("xlsx 适配器选择不对: %v %v", a, err)
	}
	if _, err := DetectFiling("x.doc"); err == nil {
		t.Fatal("不支持的形态应报错")
	}
}

// TestSystemFileAdapter 校验系统侧文件形态的解析（含 items 包裹与 case_codes）。
func TestSystemFileAdapter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "system.json")
	content := `{"items":[{"dept_code":"0301","indicator_code":"MER-TQ-04","period":"2026-10",
	  "numerator":400,"denominator":400,"caliber_version":"2021.1",
	  "caliber_note":"分母口径：同期出院患者病历总数",
	  "case_codes":{"S72.001":8},"stats_window":{"from":"2026-10-01","to":"2026-10-28"}}]}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写夹具失败: %v", err)
	}
	rows, errs, err := SystemFileAdapter{}.Read(path)
	if err != nil {
		t.Fatalf("读系统侧文件失败: %v", err)
	}
	if len(errs) != 0 || len(rows) != 1 {
		t.Fatalf("应读出 1 行且无错误: rows=%d errs=%v", len(rows), errs)
	}
	if rows[0].Numerator != 400 || rows[0].CaseCodes["S72.001"] != 8 {
		t.Fatalf("系统行解析不对: %+v", rows[0])
	}
	if rows[0].StatsWindow.To != "2026-10-28" {
		t.Fatalf("统计窗口解析不对: %+v", rows[0].StatsWindow)
	}
}
