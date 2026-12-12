package rules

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

func testTable(t *testing.T) *RuleTable {
	t.Helper()
	tbl, err := Load("../../data/rule_table.yaml")
	if err != nil {
		t.Fatalf("加载阈值表失败: %v", err)
	}
	return tbl
}

func cell(period string, filing, sys float64) model.Cell {
	fv, sv, delta := filing, sys, filing-sys
	return model.Cell{
		Key:         model.Key{DeptCode: "0301", IndicatorCode: "MER-TL-03", Period: period},
		Verdict:     model.VerdictOK,
		FilingValue: &fv,
		SystemValue: &sv,
		Delta:       &delta,
	}
}

// TestEvaluate_WithinThresholdNoEntry 校验阈值内的差异不出条目。
func TestEvaluate_WithinThresholdNoEntry(t *testing.T) {
	entries := Evaluate([]model.Cell{cell("2026-10", 99.0, 99.2)}, testTable(t), testDict(t))
	if len(entries) != 0 {
		t.Fatalf("阈值内不应出条目，实际 %d 条", len(entries))
	}
}

// TestEvaluate_SingleDeviation 校验只差一期判单期偏离。
func TestEvaluate_SingleDeviation(t *testing.T) {
	entries := Evaluate([]model.Cell{cell("2026-10", 90.0, 100.0)}, testTable(t), testDict(t))
	if len(entries) != 1 {
		t.Fatalf("应出 1 条条目，实际 %d", len(entries))
	}
	if entries[0].AnomalyKind != model.AnomalySingleDeviation {
		t.Fatalf("异常类型 = %s，期望 single_deviation", entries[0].AnomalyKind)
	}
	if entries[0].Status != model.StatusDetected {
		t.Fatalf("状态 = %s，期望 detected", entries[0].Status)
	}
}

// TestEvaluate_ContinuousDeviation 校验连续三期判持续偏离。
func TestEvaluate_ContinuousDeviation(t *testing.T) {
	cells := []model.Cell{
		cell("2026-08", 90.0, 100.0),
		cell("2026-09", 90.0, 100.0),
		cell("2026-10", 90.0, 100.0),
	}
	entries := Evaluate(cells, testTable(t), testDict(t))
	if len(entries) != 3 {
		t.Fatalf("应出 3 条条目，实际 %d", len(entries))
	}
	byPeriod := map[string]model.Entry{}
	for _, e := range entries {
		byPeriod[e.Period] = e
	}
	if byPeriod["2026-10"].AnomalyKind != model.AnomalyContinuousDeviation {
		t.Fatalf("末期异常类型 = %s，期望 continuous_deviation", byPeriod["2026-10"].AnomalyKind)
	}
	if byPeriod["2026-10"].Consecutive != 3 {
		t.Fatalf("连续期数 = %d，期望 3", byPeriod["2026-10"].Consecutive)
	}
	for _, p := range []string{"2026-08", "2026-09"} {
		if byPeriod[p].AnomalyKind != model.AnomalySingleDeviation {
			t.Fatalf("%s 异常类型 = %s，期望 single_deviation（连续未满前只做观察）", p, byPeriod[p].AnomalyKind)
		}
	}
}

// TestEvaluate_GapBreaksConsecutive 校验中间缺月会打断连续。
func TestEvaluate_GapBreaksConsecutive(t *testing.T) {
	cells := []model.Cell{
		cell("2026-08", 90.0, 100.0),
		cell("2026-10", 90.0, 100.0),
	}
	entries := Evaluate(cells, testTable(t), testDict(t))
	for _, e := range entries {
		if e.AnomalyKind == model.AnomalyContinuousDeviation {
			t.Fatalf("缺月不应判持续偏离: %+v", e)
		}
	}
}

// TestEvaluate_RefusalBecomesEntry 校验口径被拒的格子会出条目且没有差值。
func TestEvaluate_RefusalBecomesEntry(t *testing.T) {
	c := model.Cell{
		Key:     model.Key{DeptCode: "0301", IndicatorCode: "MER-TQ-05", Period: "2026-10"},
		Verdict: model.VerdictCaliberScopeViolation,
		Reason:  "填报侧声明的分母口径与官方口径不一致",
	}
	entries := Evaluate([]model.Cell{c}, testTable(t), testDict(t))
	if len(entries) != 1 {
		t.Fatalf("应出 1 条条目，实际 %d", len(entries))
	}
	if entries[0].AnomalyKind != model.AnomalyCaliberRefused {
		t.Fatalf("异常类型 = %s，期望 caliber_refused", entries[0].AnomalyKind)
	}
	if entries[0].Delta != nil {
		t.Fatal("被拒的格子不应有差值")
	}
}

// TestEvaluate_ThresholdOverride 校验指标级阈值覆盖生效。
func TestEvaluate_ThresholdOverride(t *testing.T) {
	tbl := testTable(t)
	ind, _ := testDict(t).Lookup("MER-TQ-04")
	th := tbl.For(ind)
	if th.AbsDiffPP != 0.5 {
		t.Fatalf("MER-TQ-04 阈值 = %v，期望 0.5", th.AbsDiffPP)
	}
	ind2, _ := testDict(t).Lookup("MER-TL-03")
	if tbl.For(ind2).AbsDiffPP != 1.0 {
		t.Fatalf("MER-TL-03 阈值 = %v，期望 1.0", tbl.For(ind2).AbsDiffPP)
	}
}
