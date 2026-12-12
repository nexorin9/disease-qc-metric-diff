package pair

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Fixture 是最小配对夹具的 JSON 形态。
type Fixture struct {
	Filings []model.FilingRow `json:"filings"`
	Systems []model.SystemRow `json:"systems"`
}

// LoadFixture 读取最小脱敏夹具（只读测试数据层）。
func LoadFixture(path string) (Fixture, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Fixture{}, fmt.Errorf("读取配对夹具 %s: %w", path, err)
	}
	var f Fixture
	if err := json.Unmarshal(raw, &f); err != nil {
		return Fixture{}, fmt.Errorf("解析配对夹具 %s: %w", path, err)
	}
	return f, nil
}
