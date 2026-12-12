package ledger

import (
	"context"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// ConfirmRequest 是人工确认请求。
type ConfirmRequest struct {
	ID          string `json:"id"`
	ConfirmedBy string `json:"confirmed_by"`
	Note        string `json:"note"`
}

// ConfirmAndPromote 完成确认接口调用后推进状态到 confirmed。
func (s *Store) ConfirmAndPromote(ctx context.Context, client *Client, req ConfirmRequest) error {
	if err := client.Confirm(ctx, req.ID, req.ConfirmedBy, req.Note); err != nil {
		return err
	}
	rec, err := s.Get(req.ID)
	if err != nil {
		return err
	}
	return s.Transition(rec.ID, model.StatusConfirmed)
}
