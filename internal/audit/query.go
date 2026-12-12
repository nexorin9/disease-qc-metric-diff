package audit

// QueryByEntityKey 按条目反查完整事件序列。
func (c *Chain) QueryByEntityKey(key string) []Event {
	out := []Event{}
	for _, e := range c.All() {
		if e.EntityKey == key {
			out = append(out, e)
		}
	}
	return out
}
