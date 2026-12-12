package bench

import (
	"math"
	"sort"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/catalog"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/pair"
)

// Result 是两法对比结果。
type Result struct {
	Samples         int   `json:"samples"`
	NaiveDeltas     int   `json:"naive_deltas"`
	OursDeltas      int   `json:"ours_deltas"`
	NaiveFalse      int   `json:"naive_false_deltas"`
	OursFalse       int   `json:"ours_false_deltas"`
	NaiveRecall     int   `json:"naive_true_hits"`
	OursRecall      int   `json:"ours_true_hits"`
	NaiveDurationMS int64 `json:"naive_duration_ms"`
	OursDurationMS  int64 `json:"ours_duration_ms"`
}

// Compare 在同一批样本上跑两种做法。
func Compare(rows []catalog.CorpusRow) (Result, error) {
	filings := make([]model.FilingRow, 0, len(rows))
	systems := make([]model.SystemRow, 0, len(rows))
	conflictKeys := map[string]bool{}
	for _, r := range rows {
		key := model.Key{DeptCode: r.DeptCode, IndicatorCode: r.IndicatorCode, Period: r.Period}
		filings = append(filings, model.FilingRow{Key: key, CaliberVersion: r.CaliberVersion,
			Numerator: r.Numerator, Denominator: r.Denominator, CaliberNote: r.CaliberNote})
		systems = append(systems, model.SystemRow{Key: key, CaliberVersion: r.SystemVersion,
			Numerator: r.SystemNumerator, Denominator: r.SystemDenominator})
		if r.Conflict {
			conflictKeys[key.String()] = true
		}
	}

	start := time.Now()
	naive := NaiveDiff(rows)
	naiveDuration := time.Since(start).Milliseconds()

	start = time.Now()
	entries, err := pair.MinimalPair(filings, systems)
	oursDuration := time.Since(start).Milliseconds()
	if err != nil {
		return Result{}, err
	}

	result := Result{Samples: len(rows), NaiveDeltas: len(naive), NaiveDurationMS: naiveDuration, OursDurationMS: oursDuration}
	for _, e := range naive {
		if conflictKeys[e.Key] && math.Abs(e.Delta) > 1e-9 {
			result.NaiveFalse++
		}
	}
	for _, e := range entries {
		if e.Delta != nil {
			result.OursDeltas++
		}
		if conflictKeys[e.Key.String()] && e.Delta != nil {
			result.OursFalse++
		}
	}
	// 真差异召回：非冲突格子且绝对差 ≥1 个百分点。
	trueKeys := map[string]bool{}
	for _, e := range naive {
		if !conflictKeys[e.Key] && math.Abs(e.Delta) >= 1 {
			trueKeys[e.Key] = true
		}
	}
	result.NaiveRecall = len(trueKeys)
	for _, e := range entries {
		if e.Delta != nil && trueKeys[e.Key.String()] {
			result.OursRecall++
		}
	}
	result.OursDeltas = len(entries)
	return result, nil
}

// SortKeys 让报告中的键顺序稳定。
func SortKeys(keys []string) []string {
	sort.Strings(keys)
	return keys
}
