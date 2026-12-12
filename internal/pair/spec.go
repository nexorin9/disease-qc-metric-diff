// Package pair 的完整配对语义层：标签匹配、基数约束、填充值、口径基线与诊断。
// 现有 Judge 是 CLI 主路径的确定性判定入口；本文件族提供 PairingSpec 语义基座。
package pair

import (
	"errors"
	"fmt"
)

// Cardinality 是配对基数，只有一对一允许求差。
const (
	CardOneToOne   = "one_to_one"
	CardOneToMany  = "one_to_many"
	CardManyToOne  = "many_to_one"
	CardManyToMany = "many_to_many"
)

// PairingSpec 描述标签匹配与填充语义。
type PairingSpec struct {
	MatchingLabels []string           `json:"matching_labels"`
	On             []string           `json:"on,omitempty"`
	Ignoring       []string           `json:"ignoring,omitempty"`
	Include        []string           `json:"include,omitempty"`
	FillValues     map[string]float64 `json:"fill_values,omitempty"`
	Cardinality    string             `json:"cardinality"`
}

// DefaultSpec 返回项目默认一对一规格。
func DefaultSpec() PairingSpec {
	return PairingSpec{
		MatchingLabels: []string{"dept_code", "indicator_code", "caliber_version", "period"},
		Cardinality:    CardOneToOne,
		FillValues:     map[string]float64{},
	}
}

// Validate 拒绝非法组合：On 与 MatchingLabels 不能同时指定；基数仅一对一求差。
func (s PairingSpec) Validate() error {
	if len(s.On) > 0 && len(s.MatchingLabels) > 0 {
		return errors.New("on 与 matching_labels 不能同时使用")
	}
	if len(s.On) == 0 && len(s.MatchingLabels) == 0 {
		return errors.New("必须指定 matching_labels 或 on")
	}
	for _, label := range append(append([]string{}, s.MatchingLabels...), s.On...) {
		if !knownLabel(label) {
			return fmt.Errorf("未知标签 %q", label)
		}
	}
	for _, label := range s.Ignoring {
		if !knownLabel(label) {
			return fmt.Errorf("未知忽略标签 %q", label)
		}
	}
	switch s.Cardinality {
	case CardOneToOne, CardOneToMany, CardManyToOne, CardManyToMany:
	default:
		return fmt.Errorf("非法基数 %q", s.Cardinality)
	}
	return nil
}

func knownLabel(label string) bool {
	switch label {
	case "dept_code", "indicator_code", "period", "caliber_version", "source", "scope":
		return true
	}
	return false
}
