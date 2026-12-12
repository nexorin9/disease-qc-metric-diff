// Package bench 对比「Excel 式并排相减」与本产品的口径闸门做法。
package bench

import (
	"fmt"

	"github.com/chaosforge/disease-qc-metric-diff/internal/catalog"
)

// NaiveEntry 是朴素基准产出的差值。
type NaiveEntry struct {
	Key   string  `json:"key"`
	Delta float64 `json:"delta"`
}

// NaiveDiff 按 (dept, indicator, period) 并排相减，不看口径版本、不做基数检查。
func NaiveDiff(rows []catalog.CorpusRow) []NaiveEntry {
	index := map[string]catalog.CorpusRow{}
	for _, r := range rows {
		key := fmt.Sprintf("%s|%s|%s", r.DeptCode, r.IndicatorCode, r.Period)
		index[key] = r
	}
	out := []NaiveEntry{}
	for key, r := range index {
		if r.Denominator == 0 || r.SystemDenominator == 0 {
			continue
		}
		filing := float64(r.Numerator) / float64(r.Denominator) * 100
		system := float64(r.SystemNumerator) / float64(r.SystemDenominator) * 100
		out = append(out, NaiveEntry{Key: key, Delta: filing - system})
	}
	return out
}
