package ingest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

func testRow(dept, period, version string, num, den int) model.FilingRow {
	return model.FilingRow{Key: model.Key{DeptCode: dept, IndicatorCode: "MER-TQ-05", Period: period},
		CaliberVersion: version, Numerator: num, Denominator: den, CaliberNote: "同期出院手术患者病历总数"}
}

func TestIngest_DirtyRow_ReportAndContinue(t *testing.T) {
	b := &ReportBuilder{}
	b.Add(model.ErrMalformedPeriod, "a.xlsx", "period", "期间格式错", "2026-13", 2)
	b.Add(model.ErrRequiredFieldMissing, "a.xlsx", "numerator", "分子为空", "", 3)
	issues := ValidateThreeLayers(testRow("0301", "2026-08", "2021.1", 70, 0), nil)
	foundZero := false
	for _, issue := range issues {
		if issue.Code == "zero_denominator" {
			foundZero = true
		}
	}
	if !foundZero {
		t.Fatalf("expected zero denominator issue, got %+v", issues)
	}
	good := ValidateThreeLayers(testRow("0301", "2026-08", "2021.1", 70, 100), nil)
	if len(good) != 0 {
		t.Fatalf("good row must pass: %+v", good)
	}
	if len(b.Rows()) != 2 {
		t.Fatal("dirty rows must be reported")
	}
}

func TestIngest_DuplicateKey_Conflict(t *testing.T) {
	a := testRow("0301", "2026-08", "2021.1", 70, 100)
	a.SourceFile = "a.xlsx"
	b := a
	b.SourceFile = "b.xlsx"
	c := testRow("0301", "2026-08", "2021.1", 80, 100)
	c.SourceFile = "c.xlsx"
	res := Dedupe([]model.FilingRow{a, b, c})
	if res.Duplicates != 1 || len(res.Rows) != 1 || len(res.Conflicts) != 1 {
		t.Fatalf("dedupe result wrong: %+v", res)
	}
	if !strings.Contains(res.Conflicts[0].Decision, "conflict") {
		t.Fatal("conflict must be explicit")
	}
}

func TestIngest_MessyEncoding_Handled(t *testing.T) {
	gbk := []byte{0xC4, 0xCF, 0xB1, 0xEA, 0xB4, 0xED} // 中文错
	text, downgraded := DecodeCell(gbk)
	if !downgraded || !strings.Contains(text, "错") {
		t.Fatalf("gbk decode failed: %q %v", text, downgraded)
	}
	utf8Text, downgraded := DecodeCell([]byte("中文正常"))
	if downgraded || utf8Text != "中文正常" {
		t.Fatal("utf8 should not downgrade")
	}
	normalized, truncated := NormalizeMessy(" １,０００  ", 10)
	if normalized != "1000" || truncated {
		t.Fatalf("normalize failed: %q %v", normalized, truncated)
	}
	_, truncated = NormalizeMessy(strings.Repeat("长", 30), 5)
	if !truncated {
		t.Fatal("long text should be marked truncated")
	}
	if _, _, err := ReadText(bytes.NewReader(gbk)); err != nil {
		t.Fatal(err)
	}
}

func TestIngest_BatchContinueOnFileError(t *testing.T) {
	dir := t.TempDir()
	deptDir := filepath.Join(dir, "0301", "2026-08")
	if err := os.MkdirAll(deptDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deptDir, "indicator.xlsx"), []byte("not-xlsx"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.csv"), []byte("a,b\n1,2"), 0644); err != nil {
		t.Fatal(err)
	}
	entries := ScanInbox(dir)
	if len(entries) != 2 {
		t.Fatalf("scan should include both files: %+v", entries)
	}
	bad := 0
	for _, e := range entries {
		if e.Error != "" {
			bad++
		}
	}
	if bad == 0 {
		t.Fatal("bad file should be reported in scan list")
	}
	if missing := ValidateColumns([]string{"指标编号", "科室代码", "期间", "口径版本", "分子", "分母"}); len(missing) != 0 {
		t.Fatalf("column aliases failed: %v", missing)
	}
}
