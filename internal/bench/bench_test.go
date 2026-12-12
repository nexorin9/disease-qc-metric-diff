package bench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
	"github.com/chaosforge/disease-qc-metric-diff/internal/catalog"
)

func corpus(t *testing.T) []catalog.CorpusRow {
	t.Helper()
	d, err := caliber.Load("../../data/caliber_dictionary.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := catalog.GenerateCorpus(d, catalog.CorpusOptions{Depts: 4, Indicators: 6, Periods: 6, Seed: 20260101})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestBench_Naive_ProducesFalseDelta(t *testing.T) {
	rows := corpus(t)
	result, err := Compare(rows)
	if err != nil {
		t.Fatal(err)
	}
	if result.NaiveFalse <= 0 {
		t.Fatalf("naive should produce false deltas: %+v", result)
	}
}

func TestBench_Ours_NoFalseDelta(t *testing.T) {
	result, err := Compare(corpus(t))
	if err != nil || result.OursFalse != 0 {
		t.Fatalf("ours must not produce false deltas: %+v %v", result, err)
	}
}

func TestBench_RecallNotWeaker(t *testing.T) {
	result, err := Compare(corpus(t))
	if err != nil {
		t.Fatal(err)
	}
	if result.OursRecall != result.NaiveRecall {
		t.Fatalf("recall differs: naive=%d ours=%d", result.NaiveRecall, result.OursRecall)
	}
	path := filepath.Join(t.TempDir(), "reports", "pairing_benchmark.md")
	if err := WriteReport(result, "bench-fixture", path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "假差值") {
		t.Fatal("report missing comparison table")
	}
}
