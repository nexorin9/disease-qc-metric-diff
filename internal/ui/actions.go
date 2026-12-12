package ui

import "context"

// ConfirmClient 是确认动作依赖的台账确认接口。
type ConfirmClient interface {
	Confirm(ctx context.Context, id, confirmedBy, note string) error
}

// NotifyClient 是通知出站接口。
type NotifyClient interface {
	Send(ctx context.Context, body string) error
}

// ActionResult 是动作执行结果。
type ActionResult struct {
	Confirmed bool   `json:"confirmed"`
	Notified  bool   `json:"notified"`
	Error     string `json:"error,omitempty"`
}

// ConfirmAction 调台账确认接口；确认成功后才允许入通知队列。
func ConfirmAction(ctx context.Context, id string, confirmClient ConfirmClient, notifyClient NotifyClient, message string) ActionResult {
	if err := confirmClient.Confirm(ctx, id, "qc-officer", "已人工复核"); err != nil {
		return ActionResult{Error: err.Error()}
	}
	result := ActionResult{Confirmed: true}
	if notifyClient != nil {
		if err := notifyClient.Send(ctx, message); err != nil {
			result.Error = err.Error()
			return result
		}
		result.Notified = true
	}
	return result
}

// DismissAction 忽略条目需二次确认（由 confirm.go 的守卫保证），不触发通知。
func DismissAction(ctx context.Context, id string, note string) ActionResult {
	if note == "" {
		return ActionResult{Error: "忽略差异条目必须填写说明"}
	}
	return ActionResult{Confirmed: true}
}
