package pair

import (
	"errors"
	"fmt"
	"sort"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// CardinalityResult 记录一对两侧的命中数与候选键。
type CardinalityResult struct {
	Kind          string   `json:"kind"`
	FilingHits    int      `json:"filing_hits"`
	SystemHits    int      `json:"system_hits"`
	CandidateKeys []string `json:"candidate_keys"`
	Reason        string   `json:"reason"`
}

// ErrCardinalityRejected 是基数冲突拒绝错误码。
var ErrCardinalityRejected = errors.New("cardinality_conflict_rejected")

// DetectCardinality 检测四类基数。仅一对一允许继续求差。
func DetectCardinality(k model.EntityKey, filingVersions, systemVersions []string) (CardinalityResult, error) {
	candidates := append([]string{}, filingVersions...)
	candidates = append(candidates, systemVersions...)
	sort.Strings(candidates)
	res := CardinalityResult{
		Kind: CardOneToOne, FilingHits: len(filingVersions), SystemHits: len(systemVersions),
		CandidateKeys: candidates,
	}
	switch {
	case len(filingVersions) > 1 && len(systemVersions) > 1:
		res.Kind = CardManyToMany
	case len(filingVersions) > 1:
		res.Kind = CardManyToOne
	case len(systemVersions) > 1:
		res.Kind = CardOneToMany
	}
	if res.Kind != CardOneToOne {
		res.Reason = fmt.Sprintf("%s 基数冲突（报送侧 %d 命中、系统侧 %d 命中），拒绝配对，不取首条也不取最近一条；候选版本 %v",
			res.Kind, res.FilingHits, res.SystemHits, candidates)
		return res, ErrCardinalityRejected
	}
	return res, nil
}
