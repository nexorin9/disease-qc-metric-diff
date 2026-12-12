package ledger

// RecoverFrom 从快照 + JSONL 日志尾部恢复；半截行视为未提交并重做。
func RecoverFrom(dir string) (*Store, error) {
	return Open(dir)
}
