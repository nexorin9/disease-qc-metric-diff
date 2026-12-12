package ledger

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// IdempotencyKey 生成幂等键：sha256(dept|indicator|period|caliber_version)。
func IdempotencyKey(key model.EntityKey) string {
	raw := key.DeptCode + "|" + key.IndicatorCode + "|" + key.Period + "|" + key.CaliberVersion
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
