// Package ledger 是追加式本地台账：JSONL 日志 + 周期快照 + 内存索引 + 崩溃恢复，
// 语义对齐参考实现的 Appender / commit / rollback / checkpoint flush。
package ledger

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Record 是台账中的一条条目记录。
type Record struct {
	ID          string            `json:"id"`
	Discrepancy model.Discrepancy `json:"discrepancy"`
	Status      string            `json:"status"`
	Attempts    int               `json:"attempts"`
	LastError   string            `json:"last_error,omitempty"`
}

// Store 是追加式台账。
type Store struct {
	Dir     string
	mu      sync.Mutex
	records map[string]*Record
	order   []string
}

// Open 打开台账目录并恢复内存索引。
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	s := &Store{Dir: dir, records: map[string]*Record{}}
	if err := s.Recover(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) logPath() string  { return filepath.Join(s.Dir, "ledger.jsonl") }
func (s *Store) snapPath() string { return filepath.Join(s.Dir, "checkpoint.json") }

// Append 追加条目；同一幂等键只保留一条。
func (s *Store) Append(d model.Discrepancy) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := IdempotencyKey(d.Key)
	if _, exists := s.records[id]; exists {
		return id, nil
	}
	if d.Status == "" {
		d.Status = model.StatusDetected
	}
	rec := &Record{ID: id, Discrepancy: d, Status: d.Status}
	line, err := json.Marshal(rec)
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(s.logPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return "", err
	}
	_, err = f.Write(append(line, '\n'))
	if err != nil {
		f.Close()
		return "", err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	s.records[id] = rec
	s.order = append(s.order, id)
	return id, nil
}

// Get 取一条记录。
func (s *Store) Get(id string) (*Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok {
		return nil, fmt.Errorf("台账记录 %s 不存在", id)
	}
	copy := *rec
	return &copy, nil
}

// All 按追加顺序返回全部记录。
func (s *Store) All() []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Record, 0, len(s.order))
	for _, id := range s.order {
		if rec, ok := s.records[id]; ok {
			out = append(out, *rec)
		}
	}
	return out
}

// PendingWriteback 返回待重放条目。
func (s *Store) PendingWriteback() []Record {
	out := []Record{}
	for _, rec := range s.All() {
		if rec.Status == model.StatusPendingWriteback {
			out = append(out, rec)
		}
	}
	return out
}

// Transition 按状态机推进条目；非法迁移返回错误码。
func (s *Store) Transition(id, to string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok {
		return fmt.Errorf("台账记录 %s 不存在", id)
	}
	if !model.CanTransition(rec.Status, to) {
		return fmt.Errorf("%w: %s -> %s", model.ErrIllegalTransition, rec.Status, to)
	}
	updated := *rec
	updated.Status = to
	line, err := json.Marshal(updated)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.logPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	f.Close()
	if err != nil {
		return err
	}
	s.records[id] = &updated
	return nil
}

// Update 更新重试上下文（不推进状态）。
func (s *Store) Update(id string, mutate func(*Record)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok {
		return fmt.Errorf("台账记录 %s 不存在", id)
	}
	copy := *rec
	mutate(&copy)
	line, err := json.Marshal(copy)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.logPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	f.Close()
	if err != nil {
		return err
	}
	s.records[id] = &copy
	return nil
}

// Checkpoint 写周期快照。
func (s *Store) Checkpoint() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tmp := s.snapPath() + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	if err := enc.Encode(s.records); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, s.snapPath())
}

// Recover 从快照 + 日志尾部恢复；截断的尾行被忽略（未提交事务重做）。
func (s *Store) Recover() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = map[string]*Record{}
	s.order = []string{}
	if raw, err := os.ReadFile(s.snapPath()); err == nil {
		var records map[string]*Record
		if json.Unmarshal(raw, &records) == nil {
			for id, rec := range records {
				s.records[id] = rec
				s.order = append(s.order, id)
			}
		}
	}
	f, err := os.Open(s.logPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var rec Record
		if json.Unmarshal(line, &rec) != nil || rec.ID == "" {
			continue // 半截行视为未提交，回滚重做
		}
		if _, exists := s.records[rec.ID]; !exists {
			s.order = append(s.order, rec.ID)
		}
		copy := rec
		s.records[rec.ID] = &copy
	}
	return scanner.Err()
}
