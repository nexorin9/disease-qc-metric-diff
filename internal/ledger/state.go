package ledger

import (
	"fmt"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// CanTransition 委托领域状态机，供台账与外部调用方共用。
func CanTransition(from, to string) bool { return model.CanTransition(from, to) }

// AssertTransition 非法迁移时返回带错误码的错误。
func AssertTransition(from, to string) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s -> %s", model.ErrIllegalTransition, from, to)
	}
	return nil
}
