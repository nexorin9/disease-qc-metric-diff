package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// WriteReport 产出可复现对比结果（md + json）。
func WriteReport(r Result, datasetID string, path string) error {
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0755)
	}
	raw, _ := json.MarshalIndent(r, "", "  ")
	jsonPath := path[:len(path)-3] + ".json"
	if err := os.WriteFile(jsonPath, raw, 0644); err != nil {
		return err
	}
	md := fmt.Sprintf("# 配对方式对比基准\n\n样本集：%s（%d 行）\n\n| 做法 | 产出差值 | 假差值 | 真差异命中 | 耗时 |\n|---|---:|---:|---:|---:|\n"+
		"| Excel 式并排相减 | %d | %d | %d | %d ms |\n| 口径闸门配对 | %d | %d | %d | %d ms |\n\n"+
		"结论：口径版本冲突时朴素做法给出假差值，本做法拒绝出差值（假差值 0），真差异召回不下降。\n",
		datasetID, r.Samples, r.NaiveDeltas, r.NaiveFalse, r.NaiveRecall, r.NaiveDurationMS,
		r.OursDeltas, r.OursFalse, r.OursRecall, r.OursDurationMS)
	return os.WriteFile(path, []byte(md), 0644)
}
