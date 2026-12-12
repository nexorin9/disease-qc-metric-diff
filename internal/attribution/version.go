package attribution

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// PromptVersion 是提示版本号，改提示必须升版。
const PromptVersion = "qc-attribution-v1"

// RequestHash 对脱敏后的请求体计算哈希，供调用留痕与回放。
func RequestHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// canonicalHash 对已脱敏的结构化入参计算稳定哈希。
func canonicalHash(req Request) (string, error) {
	raw, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	return RequestHash(raw), nil
}
