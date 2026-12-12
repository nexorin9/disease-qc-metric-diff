package his

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

// 错误码枚举。
const (
	ErrOK            = "ok"
	ErrInvalidStatus = "invalid_status"
	ErrRateLimited   = "rate_limited"
	ErrServer        = "server_error"
	ErrTimeout       = "timeout"
	ErrConnection    = "connection_failed"
)

// Error 是分级后的统一错误。
type Error struct {
	Code string
	Err  error
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %v", e.Code, e.Err) }
func (e *Error) Unwrap() error { return e.Err }

// ErrorCode 取错误码。
func ErrorCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ErrConnection
}

// shouldRetry 只对 5xx、超时、连接失败重试；4xx 不重试。
func shouldRetry(err error) bool {
	switch ErrorCode(err) {
	case ErrServer, ErrTimeout, ErrConnection:
		return true
	}
	return false
}

func classifyStatus(code int, body string) error {
	detail := strings.TrimSpace(body)
	if len(detail) > 120 {
		detail = detail[:120]
	}
	switch {
	case code == 429:
		return &Error{Code: ErrRateLimited, Err: fmt.Errorf("HTTP 429 %s", detail)}
	case code >= 500:
		return &Error{Code: ErrServer, Err: fmt.Errorf("HTTP %d %s", code, detail)}
	default:
		return &Error{Code: ErrInvalidStatus, Err: fmt.Errorf("HTTP %d %s", code, detail)}
	}
}

func classifyTransport(err error) error {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &Error{Code: ErrTimeout, Err: err}
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Timeout() {
		return &Error{Code: ErrTimeout, Err: err}
	}
	if os.IsTimeout(err) {
		return &Error{Code: ErrTimeout, Err: err}
	}
	return &Error{Code: ErrConnection, Err: err}
}
