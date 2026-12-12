package attribution

import "github.com/chaosforge/disease-qc-metric-diff/internal/model"

// AuditMeta 返回可审计调用元数据；请求哈希只覆盖已脱敏入参。
func AuditMeta(result Result) model.ModelMeta {
	return result.Meta
}
