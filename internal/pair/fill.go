package pair

import (
	"errors"
	"fmt"
)

// ErrFillValueMissing 是填充值缺失配置错误码。
var ErrFillValueMissing = errors.New("fill_value_missing")

// FilledValue 表示本期未取到的填充值，只作标记，不参与差值。
type FilledValue struct {
	Value        float64 `json:"value"`
	IsFilled     bool    `json:"is_filled"`
	FilledReason string  `json:"filled_reason,omitempty"`
}

// ApplyFill 按 FillValues 对未命中侧填充；填充值只表示「本期未取到」。
func ApplyFill(spec PairingSpec, side string, reason string) (FilledValue, error) {
	v, ok := spec.FillValues[side]
	if !ok {
		return FilledValue{}, ErrFillValueMissing
	}
	return FilledValue{Value: v, IsFilled: true, FilledReason: fmt.Sprintf("本期未取到（%s）；填充值不参与差值", reason)}, nil
}

// DeltaWithFill 对未命中侧永不产生差值。
func DeltaWithFill(filing, system FilledValue) *float64 {
	if filing.IsFilled || system.IsFilled {
		return nil
	}
	delta := filing.Value - system.Value
	return &delta
}
