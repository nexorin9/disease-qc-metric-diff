package ingest

import (
	"fmt"
	"os"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// ReadFiling 按目录约定读取单个报送文件，返回行与逐行错误。
// 文件级错误单独返回，调用方应继续处理下一文件，不中断整批。
func ReadFiling(path string) ([]model.FilingRow, []RowReport, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, nil, fmt.Errorf("报送文件不可读 %s: %w", path, err)
	}
	adapter, err := DetectFiling(path)
	if err != nil {
		return nil, nil, err
	}
	rows, errs, err := adapter.Read(path)
	if err != nil {
		return nil, nil, err
	}
	out := make([]RowReport, 0, len(errs))
	for _, e := range errs {
		out = append(out, RowReport{RowError: e})
	}
	return rows, out, nil
}
