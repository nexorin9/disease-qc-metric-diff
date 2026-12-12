package pair

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

func TestPair_Minimal_Delta(t *testing.T) {
	f, err := LoadFixture("../../data/samples/pair_sample.json")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := MinimalPair(f.Filings, f.Systems)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	found := false
	for _, e := range entries {
		if e.DeptCode == "0301" && e.Period == "2026-08" && e.Delta != nil {
			if math.Abs(*e.Delta+10) > 0.0001 {
				t.Fatalf("expected delta -10, got %f", *e.Delta)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("normal delta entry missing")
	}
}

func TestPair_CaliberMismatch_NoDelta(t *testing.T) {
	entries, err := MinimalPair(
		[]model.FilingRow{{Key: model.Key{DeptCode: "1", IndicatorCode: "MER-TQ-05", Period: "2026-01"}, CaliberVersion: "2011.1", Numerator: 9, Denominator: 10}},
		[]model.SystemRow{{Key: model.Key{DeptCode: "1", IndicatorCode: "MER-TQ-05", Period: "2026-01"}, CaliberVersion: "2021.1", Numerator: 8, Denominator: 10}},
	)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries=%d err=%v", len(entries), err)
	}
	if entries[0].Delta != nil || entries[0].AnomalyKind != model.AnomalyCaliberMismatch {
		t.Fatalf("mismatch must not yield delta: %+v", entries[0])
	}
}

func TestPair_MissingSide_Report(t *testing.T) {
	entries, _ := MinimalPair(nil, []model.SystemRow{{Key: model.Key{DeptCode: "1", IndicatorCode: "X", Period: "2026-01"}, CaliberVersion: "2021.1"}})
	if len(entries) != 1 || entries[0].AnomalyKind != model.AnomalyMissingReport {
		t.Fatalf("missing report not produced: %+v", entries)
	}
}

func TestPair_Ambiguous(t *testing.T) {
	k := model.EntityKey{DeptCode: "1", IndicatorCode: "MER-TQ-05", Period: "2026-01", CaliberVersion: "2021.1"}
	res, err := DetectCardinality(k, []string{"2021.1", "2011.1"}, []string{"2021.1"})
	if !errors.Is(err, ErrCardinalityRejected) || res.Kind != CardManyToOne {
		t.Fatalf("ambiguous not detected: %+v %v", res, err)
	}
}

func TestPair_CardinalityConflict_Rejected(t *testing.T) {
	k := model.EntityKey{DeptCode: "1", IndicatorCode: "MER-TQ-05", Period: "2026-01", CaliberVersion: "2021.1"}
	if _, err := DetectCardinality(k, []string{"2021.1", "2021.1"}, []string{"2021.1", "2011.1"}); err == nil {
		t.Fatal("many-to-many must be rejected")
	}
}

func TestPair_FillValue_NoDelta(t *testing.T) {
	spec := DefaultSpec()
	spec.FillValues["system"] = 0
	filled, err := ApplyFill(spec, "system", "HIS 不可达")
	if err != nil || !filled.IsFilled || DeltaWithFill(FilledValue{Value: 90}, filled) != nil {
		t.Fatalf("fill value must not enter delta: %+v %v", filled, err)
	}
	if _, err := ApplyFill(DefaultSpec(), "system", "HIS 不可达"); !errors.Is(err, ErrFillValueMissing) {
		t.Fatalf("missing fill config should fail: %v", err)
	}
}

func TestPair_Cardinality_AllFour(t *testing.T) {
	k := model.EntityKey{DeptCode: "1", IndicatorCode: "X", Period: "2026-01", CaliberVersion: "2021.1"}
	cases := []struct {
		f, s []string
		want string
	}{
		{[]string{"2021.1"}, []string{"2021.1"}, CardOneToOne},
		{[]string{"2021.1"}, []string{"2021.1", "2011.1"}, CardOneToMany},
		{[]string{"2021.1", "2011.1"}, []string{"2021.1"}, CardManyToOne},
		{[]string{"2021.1", "2011.1"}, []string{"2021.1", "2011.1"}, CardManyToMany},
	}
	for _, tc := range cases {
		res, err := DetectCardinality(k, tc.f, tc.s)
		if res.Kind != tc.want || (tc.want == CardOneToOne) != (err == nil) {
			t.Fatalf("want %s got %s (%v)", tc.want, res.Kind, err)
		}
		if err != nil && !strings.Contains(res.Reason, "命中") {
			t.Fatalf("reason must include hit counts: %s", res.Reason)
		}
	}
}

func TestPair_FillValue_Marked_NotCounted(t *testing.T) {
	spec := DefaultSpec()
	spec.FillValues["filing"] = 0
	filled, _ := ApplyFill(spec, "filing", "缺报")
	if !filled.IsFilled || !strings.Contains(filled.FilledReason, "不参与差值") {
		t.Fatalf("fill marker missing: %+v", filled)
	}
}

func TestPair_Include_CarriesSource(t *testing.T) {
	spec := DefaultSpec()
	spec.Include = []string{"source_ref", "stats_window"}
	got := Include(spec, []ExtraLabel{{Name: "source_ref", Value: "国卫办医函〔2021〕28号"}, {Name: "other", Value: "x"}})
	if len(got) != 1 || got[0].Name != "source_ref" {
		t.Fatalf("include failed: %+v", got)
	}
}

func TestPair_Ambiguous_ExplainsVersions(t *testing.T) {
	text := Explain("ambiguous", []string{"2021.1", "2011.1"}, "")
	if !strings.Contains(text, "2021.1") || !strings.Contains(text, "2011.1") || !strings.Contains(text, "候选") {
		t.Fatalf("explanation missing versions: %s", text)
	}
	if !strings.Contains(Explain("caliber_mismatch", nil, "同期出院手术患者病历总数"), "期望口径") {
		t.Fatal("caliber explanation must include expected scope")
	}
}

func TestPair_Diagnostics_Recorded(t *testing.T) {
	d := Diagnose("k", []string{"a", "b"}, "ambiguous")
	if d.HitCount != 2 || d.RejectReason != "ambiguous" {
		t.Fatalf("diagnostics wrong: %+v", d)
	}
	if ok := Diagnose("ok", []string{"a"}, ""); ok.RejectReason != "" {
		t.Fatal("normal pairing should have empty reject reason")
	}
}

func TestPairingSpec_Validate(t *testing.T) {
	if err := DefaultSpec().Validate(); err != nil {
		t.Fatal(err)
	}
	bad := DefaultSpec()
	bad.On = []string{"dept_code"}
	if err := bad.Validate(); err == nil {
		t.Fatal("on with matching_labels must be rejected")
	}
}
