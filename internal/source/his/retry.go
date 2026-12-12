package his

import "time"

// backoff 指数退避：base * 2^n，封顶 1 秒。
func backoff(base time.Duration, attempt int) time.Duration {
	d := base
	for i := 0; i < attempt && d < time.Second; i++ {
		d *= 2
	}
	if d > time.Second {
		return time.Second
	}
	return d
}
