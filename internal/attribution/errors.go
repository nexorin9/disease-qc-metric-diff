package attribution

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// 错误码分级枚举。
const (
	ErrTimeout        = "timeout"
	ErrConnection     = "connection"
	ErrRateLimited    = "rate_limited"
	ErrServer         = "server_error"
	ErrInvalidStatus  = "invalid_status"
	ErrUnparseable    = "unparseable"
	ErrSchemaMismatch = "schema_mismatch"
	ErrRedactBlocked  = "redact_blocked"
	ErrBoundary       = "boundary_violation"
)

// Error 是分级错误。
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

// Retryable 仅 429 / 5xx / 超时重试，4xx 与结构/边界错误不重试。
func Retryable(err error) bool {
	switch ErrorCode(err) {
	case ErrRateLimited, ErrServer, ErrTimeout, ErrConnection:
		return true
	}
	return false
}

func growth(base time.Duration, attempt int) time.Duration {
	if base <= 0 {
		base = time.Millisecond
	}
	d := base
	for i := 0; i < attempt && d < time.Second; i++ {
		d *= 2
	}
	return d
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
	if os.IsTimeout(err) {
		return &Error{Code: ErrTimeout, Err: err}
	}
	return &Error{Code: ErrConnection, Err: err}
}
