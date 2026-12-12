package pair

import (
	"errors"
	"fmt"
	"sort"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// MinimalPair 是最窄主干配对：先按三元键（科室/指标/期间）汇聚两侧，
// 再按四元键（含口径版本）一对一匹配；两侧版本不一致拒绝出差值。
func MinimalPair(filings []model.FilingRow, systems []model.SystemRow) ([]model.Entry, error) {
	type side struct {
		filing []model.FilingRow
		system []model.SystemRow
	}
	groups := map[model.Key]*side{}
	for _, r := range filings {
		k := r.Key
		if groups[k] == nil {
			groups[k] = &side{}
		}
		groups[k].filing = append(groups[k].filing, r)
	}
	for _, r := range systems {
		k := r.Key
		if groups[k] == nil {
			groups[k] = &side{}
		}
		groups[k].system = append(groups[k].system, r)
	}
	keys := make([]model.Key, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })

	out := []model.Entry{}
	for _, k := range keys {
		g := groups[k]
		if len(g.filing) > 1 || len(g.system) > 1 {
			return nil, fmt.Errorf("实体键 %s 同键多匹配（报送 %d / 系统 %d），拒绝配对", k, len(g.filing), len(g.system))
		}
		entry := model.Entry{Key: k, Status: model.StatusDetected, Basis: []model.Basis{}}
		switch {
		case len(g.filing) == 0:
			entry.CaliberVersion = g.system[0].CaliberVersion
			entry.Verdict = model.VerdictMissingReport
			entry.AnomalyKind = model.AnomalyMissingReport
			entry.Reason = Explain("missing_report", []string{k.String()}, "")
		case len(g.system) == 0:
			entry.CaliberVersion = g.filing[0].CaliberVersion
			entry.Verdict = model.VerdictSourceMissing
			entry.AnomalyKind = model.AnomalySourceUnavailable
			entry.Reason = Explain("source_unavailable", []string{k.String()}, "")
		default:
			f, s := g.filing[0], g.system[0]
			entry.CaliberVersion = f.CaliberVersion
			if f.CaliberVersion != s.CaliberVersion {
				entry.Verdict = model.VerdictCaliberVersionMismatch
				entry.AnomalyKind = model.AnomalyCaliberMismatch
				entry.Reason = Explain("caliber_mismatch", []string{f.CaliberVersion, s.CaliberVersion}, "")
				out = append(out, entry)
				continue
			}
			if f.Denominator == 0 || s.Denominator == 0 {
				entry.Verdict = model.VerdictDenominatorZero
				entry.Reason = "分母为 0，拒绝出差值"
				out = append(out, entry)
				continue
			}
			fv, sv := float64(f.Numerator)/float64(f.Denominator)*100, float64(s.Numerator)/float64(s.Denominator)*100
			d := fv - sv
			entry.Verdict = model.VerdictOK
			entry.FilingValue, entry.SystemValue, entry.Delta = &fv, &sv, &d
		}
		out = append(out, entry)
	}
	return out, nil
}

// ErrDuplicateMatch 是同键多匹配错误码。
var ErrDuplicateMatch = errors.New("duplicate_match_rejected")
