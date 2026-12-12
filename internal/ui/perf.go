package ui

import "github.com/chaosforge/disease-qc-metric-diff/internal/model"

// Paginate 返回当前页切片与总页数；10,000 条下只渲染一页。
func Paginate(entries []model.Entry, page, size int) ([]model.Entry, int) {
	if size <= 0 {
		size = 50
	}
	if page < 1 {
		page = 1
	}
	start := (page - 1) * size
	if start >= len(entries) {
		return []model.Entry{}, (len(entries) + size - 1) / size
	}
	end := start + size
	if end > len(entries) {
		end = len(entries)
	}
	return entries[start:end], (len(entries) + size - 1) / size
}
