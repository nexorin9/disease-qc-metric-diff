package ingest

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ScanEntry 是批量扫描清单的一条记录。
type ScanEntry struct {
	Path     string `json:"path"`
	DeptCode string `json:"dept_code"`
	Period   string `json:"period"`
	SheetOK  bool   `json:"sheet_ok"`
	Error    string `json:"error,omitempty"`
}

// ScanInbox 按 qc-inbox/<dept_code>/<period>/indicator.xlsx 约定扫描投递目录。
// 单个文件读失败只记入清单，不中断整批。
func ScanInbox(root string) []ScanEntry {
	out := []ScanEntry{}
	if root == "" {
		return out
	}
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			out = append(out, ScanEntry{Path: path, Error: err.Error()})
			return nil
		}
		if info.IsDir() || strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		entry := ScanEntry{Path: path, SheetOK: strings.EqualFold(filepath.Base(path), "indicator.xlsx")}
		if len(parts) >= 3 {
			entry.DeptCode, entry.Period = parts[0], parts[1]
		}
		if _, _, err := ReadFiling(path); err != nil {
			entry.Error = err.Error()
		}
		out = append(out, entry)
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}
