// Package audit 是只增不改的生命周期审计链与 run 摘要。
package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Event 是一条审计事件。
type Event struct {
	Seq                int    `json:"seq"`
	TS                 string `json:"ts"`
	Actor              string `json:"actor"`
	Action             string `json:"action"`
	EntityKey          string `json:"entity_key"`
	FromStatus         string `json:"from_status"`
	ToStatus           string `json:"to_status"`
	AttributionChanged bool   `json:"attribution_changed"`
	DetailHash         string `json:"detail_hash"`
}

// Chain 是只增不改审计链。
type Chain struct {
	Dir    string
	mu     sync.Mutex
	events []Event
}

// Open 打开审计目录并恢复事件。
func Open(dir string) (*Chain, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	c := &Chain{Dir: dir}
	raw, err := os.ReadFile(c.path())
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return nil, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var e Event
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue // 半截行视为未提交
		}
		c.events = append(c.events, e)
	}
	return c, nil
}

func (c *Chain) path() string { return filepath.Join(c.Dir, "audit.jsonl") }

// Append 追加事件；同一 seq 已存在时报错，已写入记录不可改。
func (c *Chain) Append(e Event) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, old := range c.events {
		if old.Seq == e.Seq {
			return fmt.Errorf("审计序号 %d 已存在，禁止改写", e.Seq)
		}
	}
	if e.TS == "" {
		e.TS = time.Now().Format(time.RFC3339)
	}
	if e.DetailHash == "" {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s", e.Actor, e.Action, e.EntityKey, e.ToStatus)))
		e.DetailHash = hex.EncodeToString(sum[:])
	}
	c.events = append(c.events, e)
	f, err := os.OpenFile(c.path(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(e)
	if err != nil {
		f.Close()
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	f.Close()
	return err
}

// All 返回按 seq 排序的事件副本。
func (c *Chain) All() []Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := append([]Event{}, c.events...)
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}
