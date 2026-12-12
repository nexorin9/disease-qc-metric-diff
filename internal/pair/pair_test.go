package pair

import (
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

func testDict(t *testing.T) *caliber.Dictionary {
	t.Helper()
	d, err := caliber.Load("../../data/caliber_dictionary.yaml")
	if err != nil {
		t.Fatalf("加载口径字典失败: %v", err)
	}
	return d
}

func filing(code, dept, period, version, note string, num, den int) model.FilingRow {
	return model.FilingRow{
		Key:            model.Key{DeptCode: dept, IndicatorCode: code, Period: period},
		CaliberVersion: version,
		Numerator:      num,
		Denominator:    den,
		CaliberNote:    note,
		SourceFile:     "filing.csv",
		SourceRow:      2,
	}
}

func system(code, dept, period, version, note string, num, den int) model.SystemRow {
	return model.SystemRow{
		Key:            model.Key{DeptCode: dept, IndicatorCode: code, Period: period},
		CaliberVersion: version,
		Numerator:      num,
		Denominator:    den,
		CaliberNote:    note,
		SourceFile:     "system.json",
		SourceRow:      1,
	}
}

// judgeOne 跑一个格子判定，返回结论。
func judgeOne(t *testing.T, f model.FilingRow, s model.SystemRow) model.Cell {
	t.Helper()
	cells := Judge([]model.FilingRow{f}, []model.SystemRow{s}, testDict(t))
	if len(cells) != 1 {
		t.Fatalf("应只判定 1 个格子，实际 %d", len(cells))
	}
	return cells[0]
}

// TestJudge_OK 校验口径一致时允许求差。
func TestJudge_OK(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 399, 400),
		system("MER-TQ-04", "0301", "2026-10", "2021.1", "", 400, 400))
	if cell.Verdict != model.VerdictOK {
		t.Fatalf("判定 = %s，期望 ok（理由 %s）", cell.Verdict, cell.Reason)
	}
	if cell.Delta == nil || *cell.Delta != -0.25 {
		t.Fatalf("差值 = %v，期望 -0.25", cell.Delta)
	}
	if len(cell.Basis) == 0 || cell.Basis[0].IndicatorCode != "MER-TQ-04" {
		t.Fatalf("依据应指向 MER-TQ-04: %+v", cell.Basis)
	}
}

// TestJudge_CaliberScopeViolation 校验填报侧口径与官方口径不符时拒不出差值。
func TestJudge_CaliberScopeViolation(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-05", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 399, 400),
		system("MER-TQ-05", "0301", "2026-10", "2021.1", "", 400, 400))
	if cell.Verdict != model.VerdictCaliberScopeViolation {
		t.Fatalf("判定 = %s，期望 caliber_scope_violation", cell.Verdict)
	}
	if cell.Delta != nil {
		t.Fatalf("拒不出差值时不应有差值，实际 %v", *cell.Delta)
	}
	if cell.OfficialScp != "同期出院手术患者病历总数" || cell.DeclaredScp != "同期出院患者病历总数" {
		t.Fatalf("两侧口径记录不对: %+v", cell)
	}
}

// TestJudge_CaliberVersionMismatch 校验两侧口径版本不一致时拒绝。
func TestJudge_CaliberVersionMismatch(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 399, 400),
		system("MER-TQ-04", "0301", "2026-10", "2011.1", "", 400, 400))
	if cell.Verdict != model.VerdictCaliberVersionMismatch {
		t.Fatalf("判定 = %s，期望 caliber_version_mismatch", cell.Verdict)
	}
	if cell.Delta != nil {
		t.Fatal("拒不出差值时不应有差值")
	}
}

// TestJudge_CaliberVersionUnregistered 校验未登记的口径版本被拒。
func TestJudge_CaliberVersionUnregistered(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 399, 400),
		system("MER-TQ-04", "0301", "2026-10", "2010.1", "", 400, 400))
	if cell.Verdict != model.VerdictCaliberVersionUnregistered {
		t.Fatalf("判定 = %s，期望 caliber_version_unregistered", cell.Verdict)
	}
}

// TestJudge_CaliberVersionMalformed 校验非法版本号被拒。
func TestJudge_CaliberVersionMalformed(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-04", "0301", "2026-10", "2021", "分母口径：同期出院患者病历总数", 399, 400),
		system("MER-TQ-04", "0301", "2026-10", "2021.1", "", 400, 400))
	if cell.Verdict != model.VerdictCaliberVersionMalformed {
		t.Fatalf("判定 = %s，期望 caliber_version_malformed", cell.Verdict)
	}
}

// TestJudge_IndicatorUnknown 校验未知指标编号被拒。
func TestJudge_IndicatorUnknown(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-99", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 399, 400),
		system("MER-TQ-99", "0301", "2026-10", "2021.1", "", 400, 400))
	if cell.Verdict != model.VerdictIndicatorUnknown {
		t.Fatalf("判定 = %s，期望 indicator_unknown", cell.Verdict)
	}
}

// TestJudge_WorkloadFormulaIncomplete 校验人均负担类按口径输入不完整拒绝。
func TestJudge_WorkloadFormulaIncomplete(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-HR-01", "0301", "2026-10", "2021.1", "分母口径：同期住院病案管理人员 / 出院患者病历总数", 120, 12),
		system("MER-HR-01", "0301", "2026-10", "2021.1", "", 118, 12))
	if cell.Verdict != model.VerdictFormulaInputIncomplete {
		t.Fatalf("判定 = %s，期望 formula_input_incomplete", cell.Verdict)
	}
}

// TestJudge_DenominatorZero 校验分母为 0 被拒。
func TestJudge_DenominatorZero(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 0, 0),
		system("MER-TQ-04", "0301", "2026-10", "2021.1", "", 400, 400))
	if cell.Verdict != model.VerdictDenominatorZero {
		t.Fatalf("判定 = %s，期望 denominator_zero", cell.Verdict)
	}
}

// TestJudge_NumeratorExceedsDenominator 校验分子大于分母报错。
func TestJudge_NumeratorExceedsDenominator(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 500, 400),
		system("MER-TQ-04", "0301", "2026-10", "2021.1", "", 400, 400))
	if cell.Verdict != model.VerdictNumeratorExceedsDenominator {
		t.Fatalf("判定 = %s，期望 numerator_exceeds_denominator", cell.Verdict)
	}
}

// TestJudge_CardinalityConflict 校验同一键多行被拒。
func TestJudge_CardinalityConflict(t *testing.T) {
	f1 := filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 399, 400)
	f2 := filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 380, 400)
	cells := Judge([]model.FilingRow{f1, f2}, nil, testDict(t))
	if len(cells) != 1 || cells[0].Verdict != model.VerdictCardinalityConflict {
		t.Fatalf("判定 = %+v，期望 cardinality_conflict", cells)
	}
}

// TestJudge_MissingReportAndSourceMissing 校验缺报与未取到的区分。
func TestJudge_MissingReportAndSourceMissing(t *testing.T) {
	s := system("MER-TQ-04", "0301", "2026-10", "2021.1", "", 400, 400)
	cells := Judge(nil, []model.SystemRow{s}, testDict(t))
	if len(cells) != 1 || cells[0].Verdict != model.VerdictMissingReport {
		t.Fatalf("判定 = %+v，期望 missing_report", cells)
	}
	f := filing("MER-TQ-04", "0301", "2026-10", "2021.1", "分母口径：同期出院患者病历总数", 399, 400)
	cells = Judge([]model.FilingRow{f}, nil, testDict(t))
	if len(cells) != 1 || cells[0].Verdict != model.VerdictSourceMissing {
		t.Fatalf("判定 = %+v，期望 source_missing", cells)
	}
}

// TestJudge_ScopeUndeclared 校验没声明口径时拒不出差值。
func TestJudge_ScopeUndeclared(t *testing.T) {
	cell := judgeOne(t,
		filing("MER-TQ-04", "0301", "2026-10", "2021.1", "按本院惯例统计", 399, 400),
		system("MER-TQ-04", "0301", "2026-10", "2021.1", "", 400, 400))
	if cell.Verdict != model.VerdictCaliberScopeUndeclared {
		t.Fatalf("判定 = %s，期望 caliber_scope_undeclared", cell.Verdict)
	}
}
