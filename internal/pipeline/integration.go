package pipeline

import (
	"context"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/ledger"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// LedgerStore 是集成层需要的台账能力。
type LedgerStore interface {
	Append(d model.Discrepancy) (string, error)
	Transition(id, to string) error
	Update(id string, mutate func(*ledger.Record)) error
}

// RunResult 是集成运行结果。
type RunResult struct {
	Detected int `json:"detected"`
	Promoted int `json:"promoted"`
	Failed   int `json:"failed"`
}

// ExecuteWithLedger 跑一轮：配对 → 规则 → 条目落库 → 出站写 → 状态推进。
func ExecuteWithLedger(ctx context.Context, opts Options, store LedgerStore, writer Writer) (RunResult, error) {
	result, err := Execute(opts)
	if err != nil {
		return RunResult{}, err
	}
	runID := "run-" + time.Now().UTC().Format("20060102T150405")
	out := RunResult{Detected: len(result.Entries)}
	for _, e := range result.Entries {
		d := ToDiscrepancy(e, runID)
		id, err := store.Append(d)
		if err != nil {
			out.Failed++
			continue
		}
		if err := PromoteAfterWriteback(id, writer.Write(ctx, d), func(id string) error {
			return store.Transition(id, model.StatusPendingReview)
		}); err != nil {
			out.Failed++
			if updater, ok := store.(interface {
				Update(string, func(*ledger.Record)) error
			}); ok {
				_ = updater.Update(id, func(rec *ledger.Record) { rec.LastError = err.Error() })
			}
			continue
		}
		out.Promoted++
	}
	return out, nil
}
