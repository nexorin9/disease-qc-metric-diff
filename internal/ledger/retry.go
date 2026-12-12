package ledger

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Writer 是出站写接口，业务层不感知具体协议。
type Writer interface {
	Write(ctx context.Context, d model.Discrepancy) error
}

// RetryWriter 对 5xx 与超时做指数退避重试，4xx 不重试。
type RetryWriter struct {
	Delegate    Writer
	Store       *Store
	MaxAttempts int
	BaseDelay   time.Duration
}

// WriteWithRetry 写入并在耗尽后置 pending_writeback。
func (r *RetryWriter) WriteWithRetry(ctx context.Context, id string, d model.Discrepancy) error {
	attempts := r.MaxAttempts
	if attempts <= 0 {
		attempts = 3
	}
	base := r.BaseDelay
	if base <= 0 {
		base = time.Millisecond
	}
	var last error
	for i := 0; i < attempts; i++ {
		last = r.Delegate.Write(ctx, d)
		if last == nil {
			if r.Store != nil {
				_ = r.Store.Update(id, func(rec *Record) { rec.Attempts = i + 1; rec.LastError = "" })
			}
			return nil
		}
		if !retryable(last) {
			break
		}
		if r.Store != nil {
			_ = r.Store.Update(id, func(rec *Record) { rec.Attempts = i + 1; rec.LastError = last.Error() })
		}
		if i == attempts-1 {
			break
		}
		time.Sleep(growth(base, i))
	}
	if r.Store != nil {
		_ = r.Store.Update(id, func(rec *Record) { rec.LastError = last.Error() })
		// 允许从 detected 或 pending_writeback 进入失败态。
		rec, err := r.Store.Get(id)
		if err == nil && rec.Status == model.StatusDetected {
			_ = r.Store.Transition(id, model.StatusPendingWriteback)
		}
	}
	return fmt.Errorf("台账出站写失败（%d 次）: %w", attempts, last)
}

func retryable(err error) bool {
	text := strings.ToLower(err.Error())
	if strings.Contains(text, "http 4") {
		return false
	}
	return strings.Contains(text, "http 5") || strings.Contains(text, "timeout") || strings.Contains(text, "client") || strings.Contains(text, "dial")
}

func growth(base time.Duration, attempt int) time.Duration {
	d := base
	for i := 0; i < attempt && d < time.Second; i++ {
		d *= 2
	}
	if d > time.Second {
		return time.Second
	}
	return d
}
