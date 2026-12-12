# RUNBOOK · 单病种 / 病案质控指标差异分析系统

> 这是本项目的**唯一入口说明**：怎么装、怎么配、怎么跑、产物在哪、字段怎么核对。
> 产品说明见 [README.md](../README.md)，口径依据见 [fixtures/gold/README.md](../fixtures/gold/README.md)。

形态：**一个 Go 二进制 + 一个只监听本机的 Web 核查工作台**。批跑与排障走 `qcdiff` 子命令；人工核查用 `qcdiff web` 后浏览器打开 `127.0.0.1:8765`。没有桌面客户端与系统托盘，左侧导航角标承担待核对条数提醒。

---

## 1. 装

```bash
cd disease-qc-metric-diff
go build -o qcdiff ./cmd/qcdiff      # Go ≥ 1.26，无 CGO 依赖
./qcdiff --help
```

依赖只有标准库 + `gopkg.in/yaml.v3`（口径字典）+ `github.com/xuri/excelize/v2`（读 xlsx 报送表）+ `golang.org/x/text`（GBK 导出件解码）。

---

## 2. 跑一次（主入口）

```bash
./qcdiff run \
  --inbox fixtures/inbox \
  --system fixtures/system/system_counts.json \
  --out out/discrepancies.json
```

这条命令做的事：**读两侧 → 按「科室 × 指标 × 期间」逐格配对 → 先判口径能不能相减 → 出差异条目**。
口径对不上的格子**只出条目、不出差值**，条目里带官方原文依据（文号 + 页码 + 原文摘录）。

### 2.1 `run` 参数

| 参数 | 默认值 | 说明 |
|---|---|---|
| `--inbox` | 空（必填其一） | 科室报送表投递目录（递归扫描）或单个文件；只读，程序不改 |
| `--system` | 空（必填其一） | 系统侧系统数来源：文件路径（.json / .csv）或 `http(s)://…` 接口地址 |
| `--period` | 空（全部期间） | 只跑某一期间，格式 `yyyy-mm` |
| `--dept` | 空（全部科室） | 只跑某一个科室代码 |
| `--caliber` | `data/caliber_dictionary.yaml` | 口径字典路径 |
| `--rule-table` | `data/rule_table.yaml` | 阈值表路径 |
| `--out` | `out/discrepancies[-<期间>].<格式>` | 产物文件路径 |
| `--format` | `json` | 产物格式：`json` / `md` / `csv` |
| `--quiet` | 关 | 只打印产物路径，不打印运行摘要 |

### 2.2 输入样例

**科室报送表**（投递目录约定 `<科室码>/<期间>/indicator.xlsx`；支持 `.xlsx` / `.csv` / `.json`）
工作表优先取「指标填报」；表头认中文列头与英文列名（`指标编号/indicator_code` 等）。

| 列名（中文 / 英文） | 必填 | 说明 |
|---|---|---|
| 指标编号 / `indicator_code` | ✅ | 官方指标编号，如 `MER-TQ-04`；不在 27 项内 → 该格拒不出差值 |
| 科室代码 / `dept_code` | ✅ | 如 `0301` |
| 期间 / `period` | ✅ | `yyyy-mm` |
| 口径版本 / `caliber_version` | ✅ | 如 `2021.1`；未登记或格式非法 → 拒不出差值 |
| 分子 / `numerator` | ✅ | 整数 |
| 分母 / `denominator` | ✅ | 整数，不能为 0 |
| 口径说明 / `caliber_note` | — | **填报侧声明的分母口径**，例如 `分母口径：同期出院患者病历总数`；声明不出来 → 拒不出差值 |

**系统侧系统数**（`--system`）
文件形态是 JSON，顶层接受对象数组或 `{"items":[…]}`；接口形态走 `GET {HIS_BASE_URL}/api/v1/quality-statistics`，请求头带 `Authorization: Bearer $HIS_API_TOKEN`。

```json
{
  "items": [
    {
      "dept_code": "0301",
      "indicator_code": "MER-TQ-04",
      "period": "2026-10",
      "numerator": 400,
      "denominator": 400,
      "caliber_version": "2021.1",
      "caliber_note": "分母口径：同期出院患者病历总数",
      "case_codes": { "S72.001": 8 },
      "stats_window": { "from": "2026-10-01", "to": "2026-10-28" }
    }
  ]
}
```

---

## 3. 其余子命令

| 命令 | 用途 | 关键参数 |
|---|---|---|
| `qcdiff doctor` | 配置自检：逐项列出结论与修复提示；必填项缺失退出码 `2` | `--inbox`、`--caliber`、`--rule-table`、`--excerpt` |
| `qcdiff export` | 把 `run` 产出的 JSON 结果转成台账 | `--in`（必填）、`--format md\|csv\|json`、`--out` |
| `qcdiff catalog` | 由口径字典导出指标目录（含官方口径、出处、原文摘录） | `--caliber`、`--format csv\|json\|md`、`--out` |
| `qcdiff gold` | 跑金标准夹具对拍，逐例核对期望结论 | `--dir`（默认 `fixtures/gold`）、`--json`、`--verbose` |
| `qcdiff gen-samples` | 由口径字典生成脱敏样例（固定种子，可重跑） | `--out-dir`、`--depts`、`--periods`、`--seed` |
| `qcdiff now` | 立即跑一轮，与月度调度共用执行路径 | 环境变量 `QC_INBOX_DIR` / `QC_SYSTEM_FILE` |
| `qcdiff web` | 启动本地核查工作台（只监听 `127.0.0.1`） | `--addr`、`--in`（run 产物）、`--lock` |
| `qcdiff daemon` | 常驻：工作台 + 单实例锁 + 月度调度触发点提示 | 同 `web` |
| `qcdiff replay` | 重放 `pending_writeback` 条目，复用原幂等键 | `--ledger`、`--since`、`--window` |
| `qcdiff regress` | 跑归因回归对照集并产出命中率报告 | `--out`（需 `MODEL_*` 配置） |

---

## 4. 产物

| 产物 | 由谁生成 | 内容 |
|---|---|---|
| `out/discrepancies.json` | `run` | 本轮完整结果：`run`（口径版本、阈值）、`summary`（计数）、`sources`（读到的文件）、`entries`（差异条目）、`cells`（逐格判定）、`row_errors`（行级错误） |
| `out/discrepancies.md` | `export --format md` | 可直接交质控办的台账表 |
| `out/discrepancies.csv` | `export --format csv` | 同上，CSV 版 |
| `out/catalog.csv` | `catalog` | 27 项指标口径目录（含来源文件、文号、页码、原文摘录） |
| `out/gold-report.json` | `gold --json` | 逐例对拍结果（期望 / 实际 / 差异字段） |

`out/` 是运行产物目录，每次 `run` 覆盖写入；发布前清理任务会清掉它，源码与样例不受影响。

---

## 5. 字段怎么核对

### 5.1 一条差异条目长什么样

以下是 `out/discrepancies.json` 里**真实的第一条**（口径被拒，差值为 `null`）：

```json
{
  "dept_code": "0301",
  "indicator_code": "MER-TQ-05",
  "period": "2026-08",
  "caliber_version": "2021.1",
  "filing_value": null,
  "system_value": null,
  "delta": null,
  "verdict": "caliber_scope_violation",
  "anomaly_kind": "caliber_refused",
  "status": "detected",
  "reason": "填报侧声明的分母口径「同期出院患者病历总数」与官方口径「同期出院手术患者病历总数」不一致，拒绝出差值",
  "basis": [
    {
      "indicator_code": "MER-TQ-05",
      "field": "denominator_scope",
      "doc_no": "国卫办医函〔2021〕28号附件",
      "file": "domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf",
      "page": 9,
      "excerpt": "同期出院手术患者病历总数"
    },
    {
      "indicator_code": "MER-TL-03",
      "field": "denominator_scope",
      "doc_no": "国卫办医函〔2021〕28号附件",
      "file": "domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf",
      "page": 2,
      "excerpt": "出院记录24小时内完成率（MER-TL-03）官方分母口径：同期出院患者病历总数"
    }
  ]
}
```

| 字段 | 含义 | 怎么核对 |
|---|---|---|
| `verdict` | 该格的判定结论 | `ok` = 允许求差；其余都是拒绝 / 报错 / 缺报，**一律没有差值** |
| `delta` | 差值（百分点） | `verdict=ok` 时非空；其余为 `null`（没有差值不等于差值是 0） |
| `anomaly_kind` | 条目分类 | `continuous_deviation`（连续 ≥3 期）/ `single_deviation`（只差一期）/ `caliber_refused`（口径被拒）/ `missing_report`（科室缺报）/ `source_missing`（系统未取到） |
| `status` | 条目状态 | 本轮只产出 `detected`（程序检出，等人工核对） |
| `basis` | 判定依据 | 每条都带 `doc_no` + `file` + `page` + `excerpt`，可直接回原文核对 |
| `row_errors` | 取数行级错误 | 每条带 `code` / `file` / `row` / `column`；坏行进报告，好行继续解析 |

### 5.2 几条常用核对命令

```bash
# 看这一轮各判定结论的分布
python3 -c "import json,collections;d=json.load(open('out/discrepancies.json'));print(collections.Counter(e['verdict'] for e in d['entries']))"

# 抽一条带依据的拒绝条目，回原文核对
python3 -c "import json;d=json.load(open('out/discrepancies.json'));e=[x for x in d['entries'] if x['verdict']!='ok'][0];print(e['reason']);print(e['basis'])"

# 核对某条依据的原文摘录确实在语料底稿里
grep -c "同期出院手术患者病历总数" data/source/mrq_control_2021_extract.txt

# 核对口径字典的 27 项指标都能在语料底稿里查到（Go 门禁）
go test ./internal/caliber/... -run Provenance -v

# 核对台账行数与条目数一致
wc -l out/discrepancies.csv
```

---

## 6. 退出码

| 退出码 | 含义 |
|---|---|
| `0` | 正常完成 |
| `1` | 金标准对拍未通过（有用例结论与期望不一致） |
| `2` | 配置缺失（口径字典 / 阈值表 / 投递目录 / 必填环境变量） |
| `3` | 上游不可达（HIS 接口 5xx / 超时重试耗尽） |
| `4` | 产物写入失败 |

---

## 7. 一次真实运行（完整回显）

以下是在本项目根目录（`disease-qc-metric-diff/`）**真实跑出来**的命令与**未经改写**的完整回显，可直接复制重跑。
产物落在 `out/`，由 `out/` 下的运行结果渲染而来（`out/` 是运行时目录，已被 `.gitignore` 排除，发布前清理会删掉它；源码与样例不受影响）。

```console
$ go build -o qcdiff ./cmd/qcdiff

$ ./qcdiff run --inbox fixtures/inbox --system fixtures/system/system_counts.json --out out/discrepancies.json
qcdiff run · 单病种 / 病案质控指标差异分析
  口径字典    data/caliber_dictionary.yaml（27 项指标，口径版本 2021.1）
  阈值表      data/rule_table.yaml（绝对差 ≥ 1 个百分点 或 相对差 ≥ 2，连续 3 期算持续偏离）
  来源        [filing/xlsx] fixtures/inbox/0301/2026-08/indicator.xlsx（24 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0301/2026-09/indicator.xlsx（24 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0301/2026-10/indicator.xlsx（24 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0302/2026-08/indicator.xlsx（24 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0302/2026-09/indicator.xlsx（24 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0302/2026-10/indicator.xlsx（24 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0303/2026-08/indicator.xlsx（23 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0303/2026-09/indicator.xlsx（23 行，行级错误 0）
  来源        [filing/xlsx] fixtures/inbox/0303/2026-10/indicator.xlsx（23 行，行级错误 0）
  来源        [system/system_file] fixtures/system/system_counts.json（216 行，行级错误 0）
  配对格子    216（口径一致可求差 207 · 口径被拒 9）
  差异条目    13（持续偏离 1 · 单期偏离 3 · 缺报 3 · 未取到 0）
  行级错误    0
  产物        out/discrepancies.json

$ ./qcdiff export --in out/discrepancies.json --format md --out out/discrepancies.md
已导出 13 条差异条目 → out/discrepancies.md

$ ./qcdiff export --in out/discrepancies.json --format csv --out out/discrepancies.csv
已导出 13 条差异条目 → out/discrepancies.csv

$ ./qcdiff gold --dir fixtures/gold
qcdiff gold · 金标准对拍
  夹具目录  fixtures/gold
  用例      101 例（负样本 71 例）
    caliber_match_delta          24 例
    caliber_scope_undeclared     3 例
    caliber_scope_violation      24 例
    caliber_version_malformed    3 例
    caliber_version_mismatch     4 例
    caliber_version_unregistered 6 例
    cardinality_conflict         3 例
    continuous_deviation         3 例
    denominator_zero             3 例
    dirty_row_reported           3 例
    formula_input_incomplete     3 例
    indicator_unknown            6 例
    missing_report               3 例
    numerator_exceeds_denominator 3 例
    required_field_missing       5 例
    single_deviation             3 例
    source_missing               2 例
  结果      通过 101 · 未通过 0

$ go test ./... -count=1
?   	github.com/chaosforge/disease-qc-metric-diff/cmd/qcdiff	[no test files]
ok  	github.com/chaosforge/disease-qc-metric-diff/internal/caliber	0.218s
ok  	github.com/chaosforge/disease-qc-metric-diff/internal/gold	0.716s
ok  	github.com/chaosforge/disease-qc-metric-diff/internal/ingest	0.707s
?   	github.com/chaosforge/disease-qc-metric-diff/internal/model	[no test files]
ok  	github.com/chaosforge/disease-qc-metric-diff/internal/pair	0.315s
ok  	github.com/chaosforge/disease-qc-metric-diff/internal/pipeline	1.186s
ok  	github.com/chaosforge/disease-qc-metric-diff/internal/rules	1.330s

$ python3 tests/test_gold.py
[通过] test_gold_cases_match_expectations
[通过] test_gold_fixture_scale
[通过] test_gold_cases_trace_to_corpus

金标准对拍全部通过
```

产物 `out/discrepancies.json` 的这轮结论分布：

```
口径一致可求差 207 格 · 口径被拒 9 格（口径不符 3 · 口径版本不一致 3 · 科室缺报 3）
差异条目 13 条：持续偏离 1 · 单期偏离 3 · 口径被拒 6 · 缺报 3
```

第一条条目（口径被拒，**不出差值**、只出官方原文依据；这是 `out/discrepancies.json` 里 `entries[0]` 的真实内容）：

```json
{
  "dept_code": "0301",
  "indicator_code": "MER-TQ-05",
  "period": "2026-08",
  "caliber_version": "2021.1",
  "filing_value": null,
  "system_value": null,
  "delta": null,
  "verdict": "caliber_scope_violation",
  "anomaly_kind": "caliber_refused",
  "status": "detected",
  "reason": "填报侧声明的分母口径「同期出院患者病历总数」与官方口径「同期出院手术患者病历总数」不一致，拒绝出差值",
  "basis": [
    {
      "indicator_code": "MER-TQ-05",
      "field": "denominator_scope",
      "doc_no": "国卫办医函〔2021〕28号附件",
      "file": "domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf",
      "page": 9,
      "excerpt": "同期出院手术患者病历总数"
    },
    {
      "indicator_code": "MER-TL-03",
      "field": "denominator_scope",
      "doc_no": "国卫办医函〔2021〕28号附件",
      "file": "domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf",
      "page": 2,
      "excerpt": "出院记录24小时内完成率（MER-TL-03）官方分母口径：同期出院患者病历总数"
    }
  ]
}
```

---

## 8. 实测截图（真实终端 + 真实工作台画面）

`docs/screenshots/` 里的终端图由 `scripts/capture_terminal.py` **真实执行**命令后渲染、工作台图由本地服务真实页面渲染；
终端图每张 PNG 都配一份同名 `.txt`——那是未经改写的原始捕获，可逐行核对：

| 截图 | 原始捕获 | 内容 |
|---|---|---|
| [`01-run-vertical-slice.png`](screenshots/01-run-vertical-slice.png) | `01-run-vertical-slice.txt` | `qcdiff run` 竖切主路径：10 个来源文件 → 216 格 → 13 条差异条目 → 产物路径 |
| [`02-export-ledger.png`](screenshots/02-export-ledger.png) | `02-export-ledger.txt` | `qcdiff export` 导出的台账本体（口径被拒的格子填 `—`，不是 0） |
| [`03-gold-audit.png`](screenshots/03-gold-audit.png) | `03-gold-audit.txt` | `qcdiff gold`：101 例（负样本 71 例）逐例对拍全过 |
| [`04-doctor.png`](screenshots/04-doctor.png) | `04-doctor.txt` | `qcdiff doctor`：必填项逐项自检 + 未设置的环境变量逐条给修复动作 |
| [`05-workbench-pending.png`](screenshots/05-workbench-pending.png) | — | 工作台「待核对」视图，侧栏角标显示待核对条数 |
| [`06-detail-expanded.png`](screenshots/06-detail-expanded.png) | — | 条目详情展开区：两侧数值、口径出处、归因草稿、时间线、确认 / 忽略 |
| [`07-viewport-1024.png`](screenshots/07-viewport-1024.png) / [`08-viewport-768.png`](screenshots/08-viewport-768.png) / [`09-viewport-390.png`](screenshots/09-viewport-390.png) | — | 1024 / 768 / 390 三档视口重排 |
| [`10-empty-state.png`](screenshots/10-empty-state.png) / [`11-error-state.png`](screenshots/11-error-state.png) / [`12-loading-state.png`](screenshots/12-loading-state.png) | — | 工作台空态 / 错误态 / 加载态 |
| [`13-cli-export.png`](screenshots/13-cli-export.png) | `13-cli-export.txt` | 终端真实执行 `qcdiff export` 的会话 |
| [`14-json-entry.png`](screenshots/14-json-entry.png) | `14-json-entry.txt` | 从 `out/discrepancies.json` 原文读出的第一条差异条目 JSON |

重新采集（会真的重跑一遍命令）：

```bash
python3 scripts/capture_terminal.py --out docs/screenshots/01-run-vertical-slice.png \
  --title "qcdiff run · 竖切主路径（真实运行）" \
  --cmd "./qcdiff run --inbox fixtures/inbox --system fixtures/system/system_counts.json --out out/discrepancies.json"
```

> **诚实标注**：终端截图的窗口边框、底色与命令行着色来自渲染器，程序自身不输出 ANSI 颜色、也不画窗口；
> 工作台截图是浏览器真实渲染，与终端视觉目标卡属于不同载体，不追求像素级一致。

---

## 9. 本地核查工作台与出站闭环

```bash
go run ./cmd/qcdiff web --in out/discrepancies.json --addr 127.0.0.1:8765
# 浏览器打开 http://127.0.0.1:8765
```

四视图：待核对 / 持续偏离 / 口径变更 / 通知状态；页头可按本期与科室筛选，工具条可组合指标、异常类型、状态筛选并下载与页面同一条件的 JSON。点击条目展开详情：两侧数值、口径版本与出处、归因草稿、审计时间线，以及「确认 / 忽略」二次确认对话框。加载 / 空 / 错误三态均有业务化文案，1024 / 768 / 390 三档视口有对应截图。

接口：`GET /`、`/api/state`、`/api/export`、`POST /api/confirm`、`POST /api/run`。`/api/confirm` 只做台账确认状态核对：未配置 `QC_BASE_URL` / `QC_API_TOKEN` 时返回 `confirmed: false`，页面明确提示且**不入通知队列**；没有正式台账确认成功就不假装发送通知。

出站闭环：`internal/ledger` 追加式入账（JSONL + 检查点 + 崩溃恢复），出站写失败留 `pending_writeback`，用 `qcdiff replay --ledger data/ledger --window 24h` 复用原幂等键重放；确认成功后 `internal/notify` 入队发送；`internal/audit` 对检出、回写、确认、通知逐次记带内容哈希的只增事件。归因走单一 OpenAI-compatible 网关，只写草稿不改状态，端点不可用时降级为「归因未生成」。

月度调度默认每月 3 日 08:30，错过 24 小时内补跑；投递目录变更去抖 300ms，触发串行化，单实例锁用锁文件 + PID 校验。`daemon` 当前提供单实例锁、工作台与下次触发点提示，工作台「立即跑一轮」与 `qcdiff now` 共用执行路径；调度判定与去抖组件由 `cmd/qcdiff/scheduler_test.go` 覆盖。
