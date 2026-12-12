package notify

import (
	"context"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Queue 是定向通知队列。
type Queue struct {
	Capacity int
	Client   *Client
	Items    []Message `json:"items"`
	Metrics  Metrics   `json:"metrics"`
}

// Enqueue 只接受 confirmed 条目；队列满则丢弃并计 dropped。
func (q *Queue) Enqueue(d model.Discrepancy, msg Message) bool {
	if d.Status != model.StatusConfirmed {
		return false
	}
	if q.Capacity > 0 && len(q.Items) >= q.Capacity {
		q.Metrics.DroppedTotal++
		return false
	}
	q.Items = append(q.Items, msg)
	return true
}

// Flush 发送队列中的消息；失败计 errors 并保留重试。
func (q *Queue) Flush(ctx context.Context) error {
	remaining := []Message{}
	for _, msg := range q.Items {
		if err := q.Client.Send(ctx, msg); err != nil {
			q.Metrics.ErrorsTotal++
			remaining = append(remaining, msg)
			continue
		}
		q.Metrics.SentTotal++
	}
	q.Items = remaining
	return nil
}
