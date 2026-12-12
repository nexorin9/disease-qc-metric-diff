# 金标准夹具（fixtures/gold）

这份夹具是本产品的判定质量门禁：**101 例**，其中 **71 例是负样本**（应判不出 / 应拒绝 / 应报错）。

## 标签与探针的分工（不要混写）

| 部分 | 是什么 | 来自哪里 |
|---|---|---|
| **期望结论**（标签） | 这一例应该判成什么、不该判什么 | **官方原文**：各指标的定义与分母口径逐条对应到 `domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf`（国卫办医函〔2021〕28号附件，27 项指标）；口径版本的沿用依据取自该附件对病案首页四项指标「说明」中引述的 卫医政发〔2011〕84号 / 国卫办医发〔2016〕24号 |
| **探针载荷** | 分子分母的数值、填报侧声明的口径、版本号字符串 | **构造值**：只用于触发某条判定分支，本身不构成判定依据 |

每例都写明 `source.file`（语料文件）、`source.doc_no`（文号）、`source.locator`（页码 + 指标序号）与 `source.excerpt`（原文摘录）。

## 绝不自己造数据当金标准

- 夹具**不得**用被测代码生成：生成脚本 `scripts/build_gold_fixtures.py` 只做三件事——读口径字典、**逐条回语料底稿核对原文**、拼装探针；它不调用任何判定代码。
- 生成脚本在写夹具前先核对：每条指标的定义、分子口径、分母口径、原文摘录都必须能在 `data/source/mrq_control_2021_extract.txt`（语料 PDF 文字层底稿）里逐句查到，核对不过直接报错退出。
- 期望结论由官方口径规则**直接写出**，不是跑一遍产品再把结果抄成期望值。

## 判定路径

对拍走的是**生产同一条路径**（`internal/pipeline.Execute`）：取数适配层 → 逐格配对 → 口径判定 → 规则。
每个用例的探针会被写成真实文件（CSV 报送表 + JSON 系统数）再喂进去，不存在只给测试用的旁路。

## 怎么跑

```bash
# Go 内置门禁（逐例断言，失败时给出用例编号 + 差异字段）
go test ./internal/gold/...

# CLI 对拍（人读报告）
go run ./cmd/qcdiff gold --dir fixtures/gold --verbose

# Python 侧独立复核（逐例核对期望 vs 实际）
python3 tests/test_gold.py
```

## 用例族

| 族 | 例数 | 期望结论 |
|---|---|---|
| `caliber_match_delta` | 24 | 口径与版本一致 → 允许求差（负差值在阈值内） |
| `caliber_scope_violation` | 24 | 填报侧声明了**同一份文件里另一项指标**的官方分母口径 → 拒不出差值 |
| `caliber_version_mismatch` | 4 | 两侧口径版本不一致（2021.1 vs 2011.1）→ 拒不出差值 |
| `caliber_version_unregistered` | 6 | 版本号未在版本登记表内 → 拒不出差值 |
| `caliber_version_malformed` | 3 | 版本号格式非法 → 拒不出差值 |
| `indicator_unknown` | 6 | 指标编号不在 27 项内 → 拒不出差值 |
| `formula_input_incomplete` | 3 | 人均负担类官方公式含第三个因子，两列表承载不了 → 拒绝 |
| `denominator_zero` | 3 | 分母为 0 → 报错 |
| `numerator_exceeds_denominator` | 3 | 分子大于分母，与官方公式矛盾 → 报错 |
| `required_field_missing` | 5 | 缺必填列 → 该行报错，好行继续解析 |
| `cardinality_conflict` | 3 | 同一配对键多行 → 无法一一配对，拒绝 |
| `missing_report` | 3 | 系统侧有数、科室没报 → 检出缺报 |
| `source_missing` | 2 | 科室报了、系统侧没取到 → 标未取到，不当作 0 |
| `caliber_scope_undeclared` | 3 | 填报侧没声明可识别的分母口径 → 拒绝 |
| `dirty_row_reported` | 3 | 分子不是整数 → 该行进错误报告，好行照常配对 |
| `continuous_deviation` | 3 | 连续三期超阈值 → 持续偏离 |
| `single_deviation` | 3 | 只差一期 → 单期偏离（观察） |

## 缺口与后续

- 本轮语料里**没有**院内真实的科室报送数值与系统数导出件（`domain/` 只有政策原文与指标定义，没有院内运行数据）。
  因此本夹具的**判定依据**全部来自官方原文，**数值载荷**为构造值——这一点在每例的 `source.note` 里都写明了。
- 待人工标注的缺口：真实院内报送表的**脏数据形态**（同表多 sheet、空行尾行、合并单元格、GBK 导出、跨期补报）尚无官方样本，
  现有 `dirty_row_reported` 只覆盖了「分子非整数」一种形态。拿到院内真实导出件后，应在 `domain/cases/` 增补样本再扩本夹具。
