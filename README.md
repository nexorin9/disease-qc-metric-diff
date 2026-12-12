# 单病种 / 病案质控指标差异分析系统

> 质控办把各科室报送的单病种质控表放进投递目录，程序按「科室 × 指标 × 期间 × 口径版本」逐格与 HIS 系统数对账，产出可追责、可发科室的差异条目——**口径对不上的格子不出差值，只出带官方原文依据的拒绝理由**；条目经人工确认后回写台账、发定向通知，全程留审计链。

同一条指标，科室按一套分母口径填、病案室按另一套口径统计，直接相减得出的结论是错的。本系统把「并排抄两列数、心算差值、翻口径表、逐条通知」这条链路接过来：口径版本不一致时拒绝出差值并指到官方文件的文号与原文；只有口径确认一致的格子才做差。

交付形态是一条 Go 命令行主路径，加一个**只监听本机的 Web 核查工作台**（浏览器打开 `127.0.0.1:8765`）。不做图形界面客户端、不做系统托盘；工作台左侧导航的角标计数承担待核对条数的提醒。

## 适用场景 / 目标岗位

| 岗位 | 什么时候用 | 得到什么 |
|------|------------|----------|
| 质控办数据专员 | 月度上报前 3 个工作日汇总各科室报送表 | 逐格配对后的差异条目，标明口径拒绝还是真偏离；每条拒绝带官方原文出处 |
| 质控办核查人员 | 差异条目人工复核时 | 本地工作台按待核对 / 持续偏离 / 口径变更 / 通知状态分视图，展开详情后确认或忽略 |
| 科室单病种管理员 | 收到退回的差异条目后 | 指向具体指标、期间、口径版本与两侧数值的说明，不落到个人 |
| 病案室编码员 / 质控主管 | 月度分析会、等级评审前复核口径 | 口径目录、差异台账与只增不改的审计链，可回溯哪一期按哪版口径 |
| 信息科运维 | 交接系统或排查同步异常 | HIS 不可达、缺报、脏行、回写失败按条列出（文件、行号、列名、错误码），不当成 0 |

## 能力要点

- **口径版本对不上就不出数**：两侧版本不一致、分母口径与官方口径不符、公式因子不全时，拒绝计算差值并写明依据。
- **一次配对定位到哪一格**：科室 × 指标 × 期间三键逐格匹配，报告直接指出哪一格差了多少。
- **区分「差了一次」和「一直差」**：连续命中达到配置期数才算持续偏离，单期只做观察。
- **坏行进报告、好行继续解析**：非整数、空必填列、脏编码逐行给行号与列名，不整表丢弃。
- **不把「没取到」当成 0**：系统侧未取到标 `source_unavailable`，`delta` 为 `null`，不进计算。
- **台账可靠**：追加式 JSONL + 检查点 + 崩溃恢复，幂等键防重复入账；出站写失败留 `pending_writeback` 可重放。
- **归因有边界**：单一 OpenAI-compatible 网关，只写归因草稿不改业务状态；不可用时降级为「归因未生成」。
- **审计可追**：检出、回写、确认、通知每次迁移记一条带内容哈希的只增审计事件。

## 快速开始

### 依赖

Go ≥ 1.26；标准库 + 少量第三方依赖，不需要 CGO 与系统图形库。真实对账需院内 HIS 统计接口、质控差异台账与消息接口；只跑演示时可完全用仓库内脱敏夹具，不联网。

### 安装

```bash
git clone <本仓库地址> && cd disease-qc-metric-diff
go build -o qcdiff ./cmd/qcdiff
./qcdiff --help
```

### 配置

凭据与路径只从环境变量读，不硬编码、不入库。复制 `.env.example` 为 `.env` 后填写，或在进程管理器中导出同名变量；`.env` 已被忽略规则排除。

```bash
cp .env.example .env
# 编辑 .env，填入院内地址与令牌
set -a && . ./.env && set +a
```

### 构建与验证

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...
go run ./cmd/qcdiff doctor
go run ./cmd/qcdiff gold --dir fixtures/gold
```

### 主命令速查

```bash
qcdiff run --source sample --out out/sample-discrepancies.json
qcdiff run --inbox fixtures/inbox --system fixtures/system/system_counts.json \
          --period 2026-08 --out out/discrepancies.json
qcdiff now                              # 立即跑一轮（调度共用的执行路径）
qcdiff web --in out/discrepancies.json  # 本地核查工作台，默认 127.0.0.1:8765
qcdiff daemon --lock data/qcdiff.lock   # 常驻：单实例锁 + 工作台
qcdiff export --in out/discrepancies.json --format md --out out/discrepancies.md
qcdiff replay --ledger data/ledger --window 24h
qcdiff regress --out reports/attribution_regression.md
qcdiff catalog --format csv --out out/catalog.csv
```

## 命令 / API / 配置说明

### 关键配置项

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `HIS_BASE_URL` / `HIS_API_TOKEN` | 空 | HIS 统计接口基地址与 Bearer 令牌；走真实出站读时必填 |
| `QC_INBOX_DIR` / `QC_SYSTEM_FILE` | 空 | `now` 使用的投递目录与系统侧导出文件；空时回落到仓库夹具 |
| `CALIBER_PATH` / `RULE_TABLE_PATH` | 字典与阈值表默认路径 | 口径字典、院内阈值表；两者分开维护 |
| `QC_BASE_URL` / `QC_API_TOKEN` | 空 | 台账出站写与人工确认；未配置时条目只落本地台账 |
| `NOTIFY_BASE_URL` / `NOTIFY_API_TOKEN` | 空 | 定向通知接口；确认成功后才入队 |
| `MODEL_BASE_URL` / `MODEL_API_KEY` | 空 | 归因网关；缺任一项即明确报错，不静默切替身 |
| `MODEL_NAME` / `MODEL_TIMEOUT_SECONDS` | 空 / `30` | 模型名与单次调用超时秒数 |

### CLI 子命令

| 命令 | 用途 | 关键参数 |
|------|------|----------|
| `run` | 读两侧 → 逐格配对 → 口径判定 → 差异条目，打印七项摘要 | `--inbox`、`--system`、`--source inbox\|sample`、`--period`、`--dept`、`--caliber`、`--rule-table`、`--out`、`--format`、`--quiet` |
| `now` | 立即跑一轮，与调度共用执行路径 | 环境变量 `QC_INBOX_DIR` / `QC_SYSTEM_FILE` |
| `web` / `daemon` | 本地核查工作台 / 常驻模式（单实例锁） | `--addr`、`--in`、`--lock` |
| `export` | 把 `run` 产物转为 md / csv / json 台账 | `--in`、`--format`、`--out` |
| `replay` | 重放 `pending_writeback` 条目，复用原幂等键 | `--ledger`、`--since`、`--window` |
| `regress` | 跑归因回归对照集，输出命中率报告 | `--out` |
| `doctor` | 逐项配置自检，缺哪项写哪项 | `--inbox`、`--caliber`、`--rule-table`、`--excerpt` |
| `catalog` | 由口径字典导出指标目录 | `--caliber`、`--format`、`--out` |
| `gold` | 金标准夹具对拍（101 例 / 71 负样本） | `--dir`、`--json`、`--verbose` |
| `gen-samples` | 由字典生成脱敏样例（固定种子可重跑） | `--out-dir`、`--depts`、`--periods`、`--seed` |

### 本地工作台接口

| 路径 | 方法 | 行为 |
|------|------|------|
| `/` | GET | 工作台页面（HTML + 内嵌 CSS / JS，不依赖 CDN） |
| `/api/state` | GET | 条目、摘要与通知四项计数 |
| `/api/export` | GET | 与页面筛选条件共用同一套参数，下载筛选后的 JSON |
| `/api/confirm` | POST | 台账确认状态核对；缺凭据或未经正式台账确认时 `confirmed: false`，不假装发送通知 |
| `/api/run` | POST | 触发「立即跑一轮」，与 `now` 共用执行钩子 |

出站协议：`GET {HIS_BASE_URL}/api/v1/quality-statistics`（Bearer + 查询参数 period / dept_code / indicator_code）；`POST {QC_BASE_URL}/api/v1/metric-discrepancies`（Bearer + `Idempotency-Key`）；`POST {QC_BASE_URL}/api/v1/metric-discrepancies/{id}/confirm`；`POST {NOTIFY_BASE_URL}/api/v1/messages`。协议替身只在测试数据层，生产代码走真实客户端。

### 错误与降级

| 场景 | 表现 | 处理方式 |
|------|------|----------|
| 必填配置缺失 | 退出码 `2` + 缺失清单 | 不降级本地替身；`doctor` 给出修复命令 |
| HIS 5xx / 超时 | 退避重试 ≤ 3 次，仍失败退出码 `3` | 本轮不出条目，不写半截台账 |
| 全部条目回写失败 | 退出码 `4` | 逐条留 `pending_writeback`，用 `replay` 重放 |
| 台账 5xx / 网络抖动 | 条目状态停在 `pending_writeback` | 复用原幂等键重放，不产生第二条记录 |
| 归因端点不可达 / 超时 | `status: skipped`，草稿写「归因未生成」 | 不阻断条目产出，不改变业务状态 |
| 分子大于分母 / 分母为 0 | 该格报错，不参与差值 | `delta: null`；分母为 0 不用相对差除零 |
| 同一配对键多行 | 判「基数冲突」，不出差值 | 附两侧行数 |
| 系统侧未取到 / 科室缺报 | 分别标 `source_unavailable` / `missing_report` | 不当 0，不与口径拒绝混为一谈 |
| 未知投递文件 / 脏行 | 进行级错误报告 | 好行继续解析 |

### 对接现有系统

系统侧读有「导出文件」和「HIS 接口」两种形态，共用 `internal/ingest` 适配层；台账写、确认与通知走 `internal/ledger` / `internal/notify` 的真实 HTTP 客户端，凭据从环境变量注入。院内接口未就绪时，仅可在测试数据层用协议替身校验路径、请求头与请求体；发布代码不含替身开关。月度触发点默认为每月 3 日 08:30，错过后 24 小时内补跑一次；投递目录变更去抖 300ms、并发触发串行化，单实例锁用锁文件 + PID 校验。

## 典型场景

### 场景 1：月度上报前对账

质控办把报送表放进 `qc-inbox/<科室码>/<期间>/indicator.xlsx`，跑一轮并导出台账：

```bash
qcdiff run --inbox qc-inbox --system "$HIS_BASE_URL" --period 2026-08 --out out/discrepancies.json
qcdiff export --in out/discrepancies.json --format md --out out/discrepancies.md
```

### 场景 2：工作台逐条核查与确认

启动工作台后按「待核对」视图逐条展开详情：两侧数值、口径版本与出处、归因草稿、审计时间线一屏可见。确认按钮先弹二次确认，再核对台账凭据；只有正式台账确认成功才入通知队列。

```bash
qcdiff web --in out/discrepancies.json --addr 127.0.0.1:8765
# 浏览器打开 http://127.0.0.1:8765
```

### 场景 3：口径切换与回写失败重放

某指标分母从「同期出院患者病历总数」切到「同期出院手术患者病历总数」，两侧不一致时条目只给拒绝依据；科室按期望口径重报后再跑即可求差。台账暂时 5xx 的条目留 `pending_writeback`，窗口内重放不会重复入账：

```bash
qcdiff replay --ledger data/ledger --since 2026-08 --window 24h
```

## 输出样例

### 差异条目（run 产物 JSON 片段）

```json
{ "dept_code": "0301", "indicator_code": "MER-TQ-05", "period": "2026-08",
  "caliber_version": "2021.1", "filing_value": null, "system_value": null, "delta": null,
  "verdict": "caliber_scope_violation", "anomaly_kind": "caliber_refused", "status": "detected",
  "reason": "填报侧声明的分母口径与官方口径不一致，拒绝出差值",
  "basis": [{ "doc_no": "国卫办医函〔2021〕28号附件", "page": 9,
              "excerpt": "同期出院手术患者病历总数" }] }
```

### 两侧口径一致时求差

```json
{ "dept_code": "0303", "indicator_code": "MER-TQ-05", "period": "2026-08",
  "filing_value": 99.50, "system_value": 99.00, "delta": 0.50,
  "anomaly_kind": "single_deviation", "status": "detected", "consecutive_periods": 1 }
```

### 台账导出（markdown 片段）

| 科室 | 指标 | 期间 | 口径版本 | 填报值% | 系统值% | 差值(百分点) | 异常类型 | 状态 |
|---|---|---|---|---|---|---|---|---|
| 0301 | MER-TQ-05 | 2026-08 | 2021.1 | — | — | — | 口径拒绝 | detected |
| 0303 | MER-TQ-05 | 2026-08 | 2021.1 | 99.50 | 99.00 | 0.50 | 单期偏离 | detected |
| 0303 | MER-TQ-09 | 2026-08 | — | — | — | — | 科室缺报 | detected |

其余产物：指标口径目录（`catalog`）、归因回归报告（`regress`）、金标准对拍报告（`gold`），均落在 `out/` 或 `reports/`。

## 概念 / 实测对照

### 视觉目标

[`docs/concepts/visual-goal.md`](docs/concepts/visual-goal.md) 是结构化视觉目标卡，描述**终端会话**的起始态 / 首个可用瞬间 / 成形态三态、配色、字体族、信息层级与留白密度。它不是设计稿，也没有配示意图。

### 实测证据

[`docs/screenshots/`](docs/screenshots/) 内每张 PNG 都来自真实运行：终端图由 `scripts/capture_terminal.py` 真跑命令后渲染，同名 `.txt` 是未改写的原始回显；工作台图由本地服务真实页面渲染。

![qcdiff run · 竖切主路径](docs/screenshots/01-run-vertical-slice.png)
![qcdiff export · 台账导出](docs/screenshots/02-export-ledger.png)
![qcdiff gold · 金标准对拍](docs/screenshots/03-gold-audit.png)
![qcdiff doctor · 配置自检](docs/screenshots/04-doctor.png)
![核查工作台 · 待核对视图](docs/screenshots/05-workbench-pending.png)
![核查工作台 · 条目详情展开区](docs/screenshots/06-detail-expanded.png)
![核查工作台 · 1024 视口](docs/screenshots/07-viewport-1024.png)
![核查工作台 · 768 视口](docs/screenshots/08-viewport-768.png)
![核查工作台 · 390 视口](docs/screenshots/09-viewport-390.png)
![核查工作台 · 空态](docs/screenshots/10-empty-state.png)
![核查工作台 · 错误态](docs/screenshots/11-error-state.png)
![核查工作台 · 加载态](docs/screenshots/12-loading-state.png)
![终端 · export 真实输出](docs/screenshots/13-cli-export.png)
![终端 · 差异条目 JSON 原文片段](docs/screenshots/14-json-entry.png)

> **诚实标注**：视觉目标一侧写的是**终端会话的信息层级与密度**，实测一侧既有终端真实回显，也有浏览器工作台真实渲染。工作台把信息层级落成了网页导航、表格与详情卡，并多了侧栏角标；程序自身不输出 ANSI 颜色、不画窗口边框，截图渲染器的窗口装饰不属于产品输出。两者不追求像素级一致，也不声称完全一致；`docs/concepts/` 只放结构化目标卡，不含任何 PNG。

## 架构与数据流

```
  报送表（xlsx / csv / json）        HIS 系统数（文件或接口 · Bearer）
            │                                  │
            ▼                                  ▼
      internal/ingest（入站适配 + 脏行报告）──────┘
            │
            ▼
      internal/caliber（27 项指标口径字典 + 版本登记）
            │
            ▼
      internal/pair（逐格配对 → 口径闸门 → 基数校验）
            │  版本不符 / 口径不符 / 公式因子不全 → 拒绝出差值（带官方依据）
            ▼
      internal/rules（绝对差 / 相对差 / 持续期数 → 差异条目）
            │
            ▼
      internal/pipeline（主路径编排）──── internal/ledger（幂等入账 + 崩溃恢复）
            │                                   │
            │                       出站写失败 → pending_writeback → replay
            │                                   │
            │                        人工确认 → internal/notify（定向通知）
            │                                   │
            ▼                                   ▼
      out/discrepancies.json          internal/audit（只增审计链 + 内容哈希）
            │
            ▼
      internal/ui（本地 Web 工作台：四视图 / 详情 / 三态 / 筛选导出）
```

### 关键不变量

- **口径不一致不出数**：被拒、报错、缺报、未取到的格子 `delta` 一律为 `null`。
- **分子是分母的子集**：比率类指标分子大于分母直接报错；分母为 0 不做相对差。
- **坏行不拖垮好行**：行级错误只落该行，未知文件也进错误报告。
- **失败不静默改数据**：未取到 ≠ 0；凭据缺失、上游故障、回写全失败用不同退出码。
- **模型不改状态**：归因只写草稿和置信度，失败降级不影响业务状态与条目产出。
- **未确认不发通知**：确认按钮先走台账正式接口，`confirmed: false` 时页面明确报错。
- **重放不重复入账**：出站写与重放复用同一幂等键。

## 取数适配层

| 形态 | 适配器 | 失败路径 | 契约测试 |
|---|---|---|---|
| 报送表 CSV / XLSX / JSON | `internal/ingest` 三适配器 | UTF-8 / GBK 判别；缺必填列 → 文件级报错 | 三形态同数据同结果、中文列头映射 |
| 系统侧文件 | `internal/ingest` 文件适配器 | 文件不可读 → 本轮中止（退出码 2） | 文件适配器用例 |
| 系统侧接口 | `internal/source/his` + HTTP 适配器 | 5xx / 超时退避重试 ≤3 次；4xx 不重试 | 本地协议替身，仅测试数据层 |

## 依据与口径来源

| 内容 | 依据 |
|---|---|
| 27 项指标编号、名称、定义、分子分母口径与公式 | 国卫办医函〔2021〕28号附件《病案管理质量控制指标（2021年版）》 |
| 可回查文字层 | `data/source/mrq_control_2021_extract.txt`；口径字典的定义与口径由 `internal/caliber` 溯源测试逐句核验 |
| 口径版本沿用 | 卫医政发〔2011〕84号 / 国卫办医发〔2016〕24号（字典中登记为历史版本） |
| 阈值 | 院内口径，官方文件不规定；见 `data/rule_table.yaml` |
| 金标准夹具 | `fixtures/gold/`，101 例（71 负样本），判定依据来自官方原文，载荷为构造值 |

## 安全与合规边界

- 只做口径与数值层面的核对，不输出诊断或治疗建议，不自动签名或代签。
- 出站只携带科室级计数与诊断编码分布，不携带患者姓名、住院号、证件号与手机号；提示词构造前做字段脱敏。
- 落盘与导出内容均脱敏，不含患者可识别字段；确认、忽略与重放等动作需二次确认。
- 口径依据与判定理由全程留痕（文号 + 页码 + 原文摘录），满足质控与迎评复核要求。

## 验收与自检

| 验收项 | 命令 | 期望结果 |
|--------|------|----------|
| 编译、静态检查与格式 | `go build ./...`、`go vet ./...`、`gofmt -l .` | 构建成功；vet 与格式检查无输出 |
| 全量测试 | `go test ./...` | 全部包通过，含端到端主路径与三条失败路径 |
| 端到端 | `go test ./internal/e2e -v` | 检出 → 回写 → 确认 → 通知状态链与审计一致 |
| 配置自检 | `go run ./cmd/qcdiff doctor` | 缺 HIS 凭据时退出码 2 并列出缺失项 |
| 跑一轮 | `go run ./cmd/qcdiff run --source sample` | 打印样本 / 配对 / 条目 / 回写 / 通知 / 模型调用 / 错误七项摘要 |
| 导出台账 | `go run ./cmd/qcdiff export --in out/discrepancies.json --format md --out out/discrepancies.md` | 生成可交质控办的台账 |
| 金标准 | `go run ./cmd/qcdiff gold --dir fixtures/gold` | 通过 101、未通过 0 |
| 工作台 | `go run ./cmd/qcdiff web --in out/discrepancies.json` | 浏览器打开 `http://127.0.0.1:8765` 可见四视图 |

## 项目结构

```
disease-qc-metric-diff/
├── cmd/qcdiff/          # 进程入口：run / now / web / daemon / export / replay /
│                        #   doctor / catalog / gold / gen-samples / regress
├── internal/model/      # 配对键、报送行、系统行、条目、状态机与禁止迁移
├── internal/caliber/    # 口径字典、版本登记、分母口径判定与溯源门禁
├── internal/ingest/     # csv / xlsx / json / file / http 取数适配与脏行报告
├── internal/pair/       # 逐格配对、基数冲突、口径闸门与最小夹具
├── internal/rules/      # 绝对差 / 相对差阈值、持续期数、异常分类
├── internal/pipeline/   # 主路径编排、条目落库、状态推进
├── internal/source/his/ # HIS HTTP 客户端、错误分类与退避重试
├── internal/attribution/# 归因网关、脱敏、置信度、降级与回归对照
├── internal/ledger/     # 追加式台账、幂等键、出站写、确认、重放与恢复
├── internal/notify/     # 通知客户端、队列与发送计数
├── internal/audit/      # 只增审计链、摘要与查询
├── internal/catalog/    # 指标目录、导出列定义、脱敏语料与基准对照
├── internal/bench/      # 朴素相减与本系统判定的同批样本对照
├── internal/scale/      # 万条规模下的台账与筛选验收
├── internal/ui/         # 本地 Web 工作台、设计 token、四视图与三态；web/ 为静态资源
├── internal/e2e/        # 端到端主路径、失败路径与产物验收
├── internal/gold/       # 金标准夹具加载与逐例对拍
├── data/                # caliber_dictionary.yaml、rule_table.yaml、source/ 底稿、samples/ 夹具
├── fixtures/            # inbox/、system/、gold/ 脱敏样例与金标准
├── docs/                # RUNBOOK.md、concepts/ 视觉目标卡、screenshots/ 真实截图
├── scripts/             # 语料抽取、夹具构建、终端截图与公开数据抓取脚本
├── tests/test_gold.py   # Python 侧独立逐例复核
├── .env.example         # 凭据位模板（无真值）
├── .gitignore           # 排除凭据、运行时数据、缓存与构建产物
├── go.mod / go.sum      # Go 模块与依赖锁定
├── README_EN.md         # 英文速览
└── README.md            # 本文
```

## License

MIT（见 `LICENSE`）。

---

## 关注我们

欢迎扫码关注公众号，获取项目更新与交流加群：

![关注我们](qrcode.jpg)