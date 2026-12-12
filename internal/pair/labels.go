package pair

import (
	"errors"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// ErrLabelMissing / ErrLabelBlank / ErrLabelCase 是三类标签问题错误码。
var (
	ErrLabelMissing = errors.New("label_missing")
	ErrLabelBlank   = errors.New("label_blank")
	ErrLabelCase    = errors.New("label_case_mismatch")
)

// Labels 返回四元实体键的规范化标签集。
func Labels(k model.EntityKey) map[string]string {
	return map[string]string{
		"dept_code":       strings.TrimSpace(k.DeptCode),
		"indicator_code":  strings.TrimSpace(strings.ToUpper(k.IndicatorCode)),
		"period":          strings.TrimSpace(k.Period),
		"caliber_version": strings.TrimSpace(k.CaliberVersion),
	}
}

// ValidateLabels 对标签集做缺失、空白与大小写三类检查。
func ValidateLabels(labels map[string]string) error {
	for _, name := range []string{"dept_code", "indicator_code", "period", "caliber_version"} {
		v, ok := labels[name]
		if !ok {
			return ErrLabelMissing
		}
		if strings.TrimSpace(v) == "" {
			return ErrLabelBlank
		}
		if name == "indicator_code" && v != strings.ToUpper(v) {
			return ErrLabelCase
		}
	}
	return nil
}
