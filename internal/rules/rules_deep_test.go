package rules

import (
	"strings"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

func deepCell(period string, filing, system float64, verdict model.Verdict) model.Cell {
	return model.Cell{Key: model.Key{DeptCode: "0301", IndicatorCode: "MER-TQ-05", Period: period},
		Verdict: verdict, FilingValue: &filing, SystemValue: &system, Delta: ptr(filing - system)}
}

func ptr(v float64) *float64 { return &v }

func table3() *RuleTable {
	t := &RuleTable{}
	t.Defaults.Ratio = Threshold{AbsDiffPP: 1, RelDiff: 0.02, Consecutive: 3}
	return t
}

func TestRules_Consecutive3_Item(t *testing.T) {
	cells := []model.Cell{deepCell("2026-01", 90, 80, model.VerdictOK), deepCell("2026-02", 90, 80, model.VerdictOK), deepCell("2026-03", 90, 80, model.VerdictOK)}
	runs, gaps := ConsecutiveRuns(cells, table3())
	if runs[cells[2].Key.String()] != 3 || gaps[cells[2].Key.String()] {
		t.Fatalf("runs %+v gaps %+v", runs, gaps)
	}
	if !UpgradeContinuous(3, 3) || UpgradeContinuous(2, 3) {
		t.Fatal("upgrade threshold wrong")
	}
}

func TestRules_Single1_NoItem(t *testing.T) {
	cells := []model.Cell{deepCell("2026-01", 90, 80, model.VerdictOK)}
	runs, _ := ConsecutiveRuns(cells, table3())
	if UpgradeContinuous(runs[cells[0].Key.String()], 3) {
		t.Fatal("single deviation must not upgrade")
	}
}

func TestRules_AbsentSide_MissingReport(t *testing.T) {
	c := model.Cell{Key: model.Key{DeptCode: "1", IndicatorCode: "X", Period: "2026-01"}, Verdict: model.VerdictMissingReport}
	if CellAnomaly(c) != model.AnomalyMissingReport {
		t.Fatal("missing report not detected")
	}
	c.Verdict = model.VerdictSourceMissing
	if CellAnomaly(c) != model.AnomalySourceUnavailable {
		t.Fatal("source unavailable not detected")
	}
}

func TestRules_AbsoluteHit(t *testing.T) {
	r := CompareDual(deepCell("2026-01", 91, 90, model.VerdictOK), table3().Defaults.Ratio, true)
	if !r.Deviation || r.Hit != "absolute" {
		t.Fatalf("absolute hit failed: %+v", r)
	}
}

func TestRules_RelativeHit(t *testing.T) {
	th := Threshold{AbsDiffPP: 5, RelDiff: 0.02, Consecutive: 1}
	r := CompareDual(deepCell("2026-01", 103, 100, model.VerdictOK), th, true)
	if !r.Deviation || r.Hit != "relative" {
		t.Fatalf("relative hit failed: %+v", r)
	}
}

func TestRules_ZeroDenominator_NoDivideByZero(t *testing.T) {
	r := CompareDual(deepCell("2026-01", 10, 0, model.VerdictOK), table3().Defaults.Ratio, true)
	if !r.ZeroDen || r.Hit != "absolute" {
		t.Fatalf("zero denominator must only use absolute: %+v", r)
	}
}

func TestRules_MissingThreshold_NoItem(t *testing.T) {
	r := CompareDual(deepCell("2026-01", 10, 0, model.VerdictOK), Threshold{}, false)
	if r.Deviation || !r.Missing || !strings.Contains(r.Observed, "只观察") {
		t.Fatalf("missing threshold semantics wrong: %+v", r)
	}
}

func TestRules_GapBreak_NoUpgrade(t *testing.T) {
	cells := []model.Cell{deepCell("2026-01", 90, 80, model.VerdictOK), deepCell("2026-03", 90, 80, model.VerdictOK)}
	runs, gaps := ConsecutiveRuns(cells, table3())
	if runs[cells[1].Key.String()] != 1 || !gaps[cells[1].Key.String()] {
		t.Fatalf("gap should break run: %+v %+v", runs, gaps)
	}
}

func TestRules_Classify_PriorityOrder(t *testing.T) {
	primary, secondary := ClassifyKinds([]string{"missing_report", "caliber_mismatch", "ambiguous"})
	if primary != "caliber_mismatch" || len(secondary) != 2 || secondary[0] != "ambiguous" {
		t.Fatalf("priority wrong: %s %v", primary, secondary)
	}
}

func TestRules_Group_CountsMatch(t *testing.T) {
	entries := []model.Entry{
		{Key: model.Key{DeptCode: "0301", IndicatorCode: "X", Period: "2026-01"}, Delta: ptr(2.0), AnomalyKind: "single_deviation"},
		{Key: model.Key{DeptCode: "0301", IndicatorCode: "X", Period: "2026-02"}, Delta: ptr(4.0), AnomalyKind: "missing_report"},
	}
	groups := GroupEntries(entries)
	if len(groups) != 1 || groups[0].Entries != 2 || groups[0].Kinds["missing_report"] != 1 || groups[0].MaxDelta != 4 {
		t.Fatalf("group wrong: %+v", groups)
	}
}

func TestRules_Priority_Explainable(t *testing.T) {
	groups := GroupEntries([]model.Entry{{Key: model.Key{DeptCode: "0301", IndicatorCode: "X", Period: "2026-01"}, Delta: ptr(3), AnomalyKind: "single_deviation"}})
	p := PrioritySort(groups, map[string]int{"0301|X": 2})
	if len(p) != 1 || !strings.Contains(p[0].Reason, "0301|X|2026-01") {
		t.Fatalf("priority reason must trace to entry: %+v", p)
	}
}
