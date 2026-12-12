package catalog

// Option 是界面下拉选项。
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ExportColumn 是导出表列定义。
type ExportColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Options 从目录派生下拉选项与导出列定义。
func Options(c Catalog) ([]Option, []ExportColumn) {
	opts := make([]Option, 0, len(c.Entries))
	for _, e := range c.Entries {
		opts = append(opts, Option{Value: e.Code, Label: e.Code + " " + e.Name})
	}
	columns := []ExportColumn{
		{"dept_code", "科室"}, {"indicator_code", "指标"}, {"period", "期间"},
		{"caliber_version", "口径版本"}, {"filing_value", "填报数"}, {"system_value", "系统数"},
		{"delta", "差值"}, {"anomaly_kind", "异常类型"}, {"status", "状态"},
	}
	return opts, columns
}
