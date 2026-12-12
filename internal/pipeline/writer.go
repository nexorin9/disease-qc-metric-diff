package pipeline

import (
	"context"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Writer 是台账出站写接口：集成层只依赖接口，不耦合协议实现。
type Writer interface {
	Write(ctx context.Context, d model.Discrepancy) error
}
