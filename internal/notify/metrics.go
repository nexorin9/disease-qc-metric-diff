package notify

// Metrics 是 sent/dropped/errors/queue_length 四项计数。
type Metrics struct {
	SentTotal    int `json:"sent_total"`
	DroppedTotal int `json:"dropped_total"`
	ErrorsTotal  int `json:"errors_total"`
	QueueLength  int `json:"queue_length"`
}

// Snapshot 返回四项计数快照（queue_length 取当前待发数）。
func (q *Queue) Snapshot() Metrics {
	m := q.Metrics
	m.QueueLength = len(q.Items)
	return m
}
