package ledger

import (
	"bufio"
	"encoding/json"
	"os"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// AppendBatch 批量入账：一次打开文件、一次 Sync，避免逐条 fsync 拖慢规模批跑。
func (s *Store) AppendBatch(items []model.Discrepancy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.logPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, d := range items {
		id := IdempotencyKey(d.Key)
		if _, exists := s.records[id]; exists {
			continue
		}
		if d.Status == "" {
			d.Status = model.StatusDetected
		}
		rec := &Record{ID: id, Discrepancy: d, Status: d.Status}
		line, err := json.Marshal(rec)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := w.Write(append(line, '\n')); err != nil {
			f.Close()
			return err
		}
		s.records[id] = rec
		s.order = append(s.order, id)
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
