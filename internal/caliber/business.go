package caliber

import (
	"fmt"
	"strings"
)

// ExpectedDenominator 返回官方指标的期望分母口径。
func ExpectedDenominator(code string) (string, bool) {
	switch strings.ToUpper(code) {
	case "MER-TQ-03", "MER-TQ-04":
		return "同期出院患者病历总数", true
	case "MER-TQ-05", "MER-TQ-06":
		return "同期出院手术患者病历总数", true
	default:
		return "", false
	}
}

// ValidateBusiness 执行业务层校验：分子分母公式非空，手术族分母不得混用，
// 且分母公式须带「同期出院」时间窗措辞。
func ValidateBusiness(d *Dictionary) error {
	for _, ind := range d.Indicators {
		if strings.TrimSpace(ind.NumeratorScope) == "" || strings.TrimSpace(ind.DenominatorScope) == "" {
			return fmt.Errorf("指标 %s 的分子/分母口径不得为空", ind.Code)
		}
		if !strings.Contains(ind.DenominatorScope, "同期出院") {
			return fmt.Errorf("指标 %s 分母口径 %q 缺少「同期出院」时间窗措辞", ind.Code, ind.DenominatorScope)
		}
		expected, ok := ExpectedDenominator(ind.Code)
		if ok && ind.DenominatorScope != expected {
			return fmt.Errorf("指标 %s 分母口径 %q 与官方口径 %q 不一致", ind.Code, ind.DenominatorScope, expected)
		}
	}
	return nil
}

// Gate 按指标编号给出期望分子/分母口径，供配对侧在求差前闸门比对。
func Gate(code string) (numerator string, denominator string, err error) {
	den, ok := ExpectedDenominator(code)
	if !ok {
		return "", "", fmt.Errorf("指标 %s 没有登记官方口径闸门", code)
	}
	switch strings.ToUpper(code) {
	case "MER-TQ-03", "MER-TQ-05":
		return "填写正确", den, nil
	default:
		return "编码正确", den, nil
	}
}
