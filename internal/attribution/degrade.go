package attribution

import (
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// DegradeAction 是降级矩阵的一条处置。
type DegradeAction struct {
	ErrorCode   string `json:"error_code"`
	Skip        bool   `json:"skip_attribution"`
	Retryhint   string `json:"retry_hint"`
	HumanPrompt string `json:"human_prompt"`
}

// DegradeMatrix 七类错误码 → 处置动作。统一动作是只出条目不出归因。
var DegradeMatrix = []DegradeAction{
	{ErrTimeout, true, "可重试", "模型响应超时，归因未生成，请人工核对"},
	{ErrConnection, true, "可重试", "模型端点不可达，归因未生成，请人工核对"},
	{ErrRateLimited, true, "退避后重试", "模型限流，归因未生成，请人工核对"},
	{ErrServer, true, "退避后重试", "模型服务端错误，归因未生成，请人工核对"},
	{ErrUnparseable, true, "不重试", "模型输出不可解析，归因未生成，请人工核对"},
	{ErrSchemaMismatch, true, "不重试", "模型输出结构不符，归因未生成，请人工核对"},
	{ErrRedactBlocked, true, "不重试", "入参含患者标识，已阻止外发，请检查科室口径说明"},
}

// ApplyDegrade 把错误码映射为 skipped 归因；绝不修改业务条目 status。
func ApplyDegrade(d *model.Discrepancy, code string) {
	d.Attribution.Status = "skipped"
	d.Attribution.ErrorCode = code
}
