package ledger

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config 是质控台账正式出站配置。
type Config struct {
	BaseURL string
	Token   string
	Timeout time.Duration
}

// ConfigFromEnv 只从环境变量读取；缺项明确报错，不切本地替身。
func ConfigFromEnv() (Config, error) {
	c := Config{BaseURL: strings.TrimSpace(os.Getenv("QC_BASE_URL")), Token: strings.TrimSpace(os.Getenv("QC_API_TOKEN"))}
	if c.BaseURL == "" || c.Token == "" {
		missing := []string{}
		if c.BaseURL == "" {
			missing = append(missing, "QC_BASE_URL")
		}
		if c.Token == "" {
			missing = append(missing, "QC_API_TOKEN")
		}
		return c, fmt.Errorf("质控台账配置缺失: %s", strings.Join(missing, ", "))
	}
	return c, nil
}
