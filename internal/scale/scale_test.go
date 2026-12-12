// Package scale 是 10,368 样本真实规模批跑验收。
package scale

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
	"github.com/chaosforge/disease-qc-metric-diff/internal/catalog"
	"github.com/chaosforge/disease-qc-metric-diff/internal/ledger"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/pair"
	"github.com/chaosforge/disease-qc-metric-diff/internal/rules"
)

// expectedEntries 独立按业务规则计算预期条目数（不调用被测配对/规则函数）。
func expectedEntries(rows []catalog.CorpusRow) int {
	count := 0
	for _, r := range rows {
		if r.ValueKind == "workload" {
			count++
			continue
		}
		if r.Numerator > r.Denominator || r.Denominator == 0 || r.Conflict {
			count++
			continue
		}
		filing := float64(r.Numerator) / float64(r.Denominator) * 100
		system := float64(r.SystemNumerator) / float64(r.SystemDenominator) * 100
		if math.Abs(filing-system) >= 1 {
			count++
		}
	}
	return count
}

func TestScale(t *testing.T) {
	d, err := caliber.Load("../../data/caliber_dictionary.yaml")
	if err != nil {
		t.Fatal(err)
	}
	table, err := rules.Load("../../data/rule_table.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := catalog.GenerateCorpus(d, catalog.CorpusOptions{Depts: 12, Indicators: 24, Periods: 36, Seed: 20260101})
	if err != nil || len(rows) != 10368 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	expected := expectedEntries(rows)
	filings := make([]model.FilingRow, 0, len(rows))
	systems := make([]model.SystemRow, 0, len(rows))
	for _, r := range rows {
		key := model.Key{DeptCode: r.DeptCode, IndicatorCode: r.IndicatorCode, Period: r.Period}
		filings = append(filings, model.FilingRow{Key: key, CaliberVersion: r.CaliberVersion, Numerator: r.Numerator,
			Denominator: r.Denominator, CaliberNote: r.CaliberNote})
		systems = append(systems, model.SystemRow{Key: key, CaliberVersion: r.SystemVersion, Numerator: r.SystemNumerator,
			Denominator: r.SystemDenominator})
	}
	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)
	start := time.Now()
	cells := pair.Judge(filings, systems, d)
	entries := rules.Evaluate(cells, table, d)
	pairRulesMS := time.Since(start).Milliseconds()

	start = time.Now()
	store, err := ledger.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	items := make([]model.Discrepancy, 0, len(entries))
	for _, e := range entries {
		key, err := (model.EntityKey{DeptCode: e.DeptCode, IndicatorCode: e.IndicatorCode, Period: e.Period, CaliberVersion: e.CaliberVersion}).Normalize()
		if err != nil {
			continue
		}
		items = append(items, model.Discrepancy{Key: key, FilingValue: e.FilingValue, SystemValue: e.SystemValue,
			Delta: e.Delta, CaliberVersion: e.CaliberVersion, AnomalyKind: e.AnomalyKind, Status: model.StatusDetected})
	}
	if err := store.AppendBatch(items); err != nil {
		t.Fatal(err)
	}
	ledgerMS := time.Since(start).Milliseconds()
	runtime.ReadMemStats(&memAfter)
	peakMB := float64(memAfter.Sys-memBefore.Sys) / 1024 / 1024

	unique := map[string]bool{}
	for _, rec := range store.All() {
		unique[rec.ID] = true
	}
	if len(unique) != len(store.All()) {
		t.Fatal("duplicate entries after idempotency")
	}
	if len(items) != expected || len(store.All()) != expected {
		t.Fatalf("entries=%d expected=%d ledger=%d", len(items), expected, len(store.All()))
	}
	if pairRulesMS >= 5000 || ledgerMS >= 2000 || peakMB >= 512 {
		t.Fatalf("thresholds exceeded: pair+rules=%dms ledger=%dms mem=%.1fMB", pairRulesMS, ledgerMS, peakMB)
	}
	report := map[string]interface{}{
		"samples": len(rows), "cells": len(cells), "entries": len(items), "expected": expected,
		"pair_rules_ms": pairRulesMS, "ledger_ms": ledgerMS, "peak_memory_mb": peakMB,
	}
	path := filepath.Join("..", "..", "reports", "scale_run.json")
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	raw, _ := json.MarshalIndent(report, "", "  ")
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}
}
