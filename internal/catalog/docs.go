package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
)

// GenerateDocs 从口径字典生成指标口径声明 markdown。
func GenerateDocs(d *caliber.Dictionary) string {
	var b strings.Builder
	b.WriteString("# 指标口径说明\n\n")
	b.WriteString(fmt.Sprintf("依据：%s %s（%s）\n\n", d.Meta.DocNo, d.Meta.Title, d.Meta.Issuer))
	for _, ind := range d.Indicators {
		fmt.Fprintf(&b, "## `%s` 口径\n\n", ind.Code)
		fmt.Fprintf(&b, "%s。分子口径：%s；分母口径：%s；计算公式：%s。\n\n", ind.Name, ind.NumeratorScope, ind.DenominatorScope, ind.Formula)
		fmt.Fprintf(&b, "出处：%s %s（第 %d 页）\n\n", ind.Source.DocNo, ind.Source.File, ind.Source.Page)
	}
	return b.String()
}

// WriteDocs 生成并落盘 docs/指标口径说明.md。
func WriteDocs(d *caliber.Dictionary, path string) error {
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0755)
	}
	return os.WriteFile(path, []byte(GenerateDocs(d)), 0644)
}
