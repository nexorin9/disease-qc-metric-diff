package ledger

import (
	"context"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// ReplayResult 是重放窗口结果。
type ReplayResult struct {
	Attempted int `json:"attempted"`
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
}

// ReplayPending 重放 pending_writeback 条目；复用原幂等键，不产生第二条记录。
func ReplayPending(ctx context.Context, store *Store, delegate Writer, since time.Time, window time.Duration) ReplayResult {
	result := ReplayResult{}
	for _, rec := range store.PendingWriteback() {
		if !since.IsZero() && rec.Discrepancy.Key.Period < since.Format("2006-01") {
			continue
		}
		if window > 0 && time.Since(since) > window {
			continue
		}
		result.Attempted++
		if err := delegate.Write(ctx, rec.Discrepancy); err != nil {
			result.Failed++
			continue
		}
		if err := store.Transition(rec.ID, model.StatusPendingReview); err == nil {
			result.Succeeded++
		}
	}
	return result
}
