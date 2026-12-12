#!/usr/bin/env python3
"""从 domain/ 语料生成金标准夹具（fixtures/gold/）。

标签与探针的分工（本脚本的纪律，勿混写）：

  * **标签（期望结论）** 全部由官方原文决定。口径字典里的分母口径、指标编号、
    版本号都逐条对应到
    domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf
    （国卫办医函〔2021〕28号附件），本脚本在写夹具前**逐条核对原文摘录确实出现在
    data/source/mrq_control_2021_extract.txt 里**，核对不过就直接报错退出。
  * **探针载荷**（分子分母的数值、填报侧的口径声明、版本号字符串）是构造值，
    只用来触发某条判定分支，不构成判定依据。

绝不调用被测代码生成期望值：期望值由上面的官方口径规则直接写出，
对拍由 `qcdiff gold` 与 `tests/test_gold.py` 独立执行。

用法:
    python3 scripts/build_gold_fixtures.py
"""
from __future__ import annotations

import json
import pathlib
import re
import sys

try:
    import yaml
except ImportError:  # pragma: no cover
    print("需要 PyYAML: pip install pyyaml", file=sys.stderr)
    raise SystemExit(2)

HERE = pathlib.Path(__file__).resolve().parent
PROJECT = HERE.parent
DICT_PATH = PROJECT / "data" / "caliber_dictionary.yaml"
EXCERPT_PATH = PROJECT / "data" / "source" / "mrq_control_2021_extract.txt"
OUT_DIR = PROJECT / "fixtures" / "gold"
CASES_DIR = OUT_DIR / "cases"

CORPUS_FILE = "domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf"
NOTICE_FILE = "domain/corpus/records/mrq_control_notice_印发病案管理质量控制指标2021年版通知.txt"
DOC_NO = "国卫办医函〔2021〕28号附件"
NOTICE_DOC_NO = "国卫办医函〔2021〕28号"

CURRENT_VERSION = "2021.1"
LEGACY_VERSION = "2011.1"

DEPT = "0301"
PERIOD = "2026-10"

# 探针用的规整数值：分母 400 时百分比都可精确表示，差值无浮点尾差。
DEN = "400"
NUM_MATCH = "399"        # 99.75%
NUM_SYSTEM = "400"        # 100%
NUM_DEVIATED = "360"      # 90%
NUM_UNKNOWN = "380"


def norm(text: str) -> str:
    """去掉页码标记与全部空白，用于跨行 / 跨页比对 PDF 文字层。"""
    text = re.sub(r"<<<PAGE \d+>>>", "", text)
    text = text.replace("[", "〔").replace("]", "〕").replace("【", "〔").replace("】", "〕")
    return re.sub(r"\s+", "", text)


class Generator:
    def __init__(self) -> None:
        self.dict = yaml.safe_load(DICT_PATH.read_text(encoding="utf-8"))
        self.excerpt_raw = EXCERPT_PATH.read_text(encoding="utf-8")
        self.excerpt_norm = norm(self.excerpt_raw)
        self.indicators = self.dict["indicators"]
        self.ratio = [i for i in self.indicators if i["value_kind"] == "ratio"]
        self.workload = [i for i in self.indicators if i["value_kind"] == "workload"]
        self.legacy = [
            i for i in self.indicators
            if i["code"] in {"MER-TQ-03", "MER-TQ-04", "MER-TQ-05", "MER-TQ-06"}
        ]
        self.cases: list[dict] = []
        self._verify_sources()

    # ---------- 语料核对 ----------

    def _verify_sources(self) -> None:
        """每条指标的定义、分子口径、分母口径都必须能在语料底稿里查到。"""
        problems: list[str] = []
        for ind in self.indicators:
            src = ind["source"]
            if src["file"] != CORPUS_FILE:
                problems.append(f"{ind['code']} 来源文件不是语料 PDF: {src['file']}")
            if src["doc_no"] != DOC_NO:
                problems.append(f"{ind['code']} 文号不符: {src['doc_no']}")
            checks = [("excerpt", src["excerpt"]), ("definition", ind["definition"]),
                      ("numerator_scope", ind["numerator_scope"])]
            for part in ind["denominator_scope"].split(" / "):
                checks.append(("denominator_scope", part))
            for field, text in checks:
                if norm(text) not in self.excerpt_norm:
                    problems.append(f"{ind['code']} 的 {field} 在语料底稿里查不到: {text}")
        if problems:
            print("语料核对未通过：", file=sys.stderr)
            for p in problems:
                print("  - " + p, file=sys.stderr)
            raise SystemExit(1)
        print(f"语料核对通过：{len(self.indicators)} 项指标的定义与口径均可在语料底稿中查到")

    # ---------- 用例登记 ----------

    def add(self, case: dict) -> None:
        self.cases.append(case)

    def source_of(self, ind: dict, locator_suffix: str = "") -> dict:
        src = ind["source"]
        locator = f"第 {src['page']} 页 {ind['ordinal']}"
        if locator_suffix:
            locator += " · " + locator_suffix
        return {
            "file": src["file"],
            "doc_no": src["doc_no"],
            "locator": locator,
            "excerpt": src["excerpt"],
            "note": "判定依据为官方原文；探针载荷（数值 / 填报侧口径声明 / 版本号）为构造值",
        }

    def filing(self, ind: dict, *, period: str = PERIOD, numerator: str = NUM_MATCH,
               denominator: str = DEN, version: str = CURRENT_VERSION, note: str | None = None,
               dept: str = DEPT) -> dict:
        return {
            "indicator_code": ind["code"],
            "dept_code": dept,
            "period": period,
            "caliber_version": version,
            "numerator": numerator,
            "denominator": denominator,
            "caliber_note": ("分母口径：" + ind["denominator_scope"]) if note is None else note,
        }

    def system(self, ind: dict, *, period: str = PERIOD, numerator: str = NUM_SYSTEM,
               denominator: str = DEN, version: str = CURRENT_VERSION, note: str | None = None,
               dept: str = DEPT) -> dict:
        return {
            "indicator_code": ind["code"],
            "dept_code": dept,
            "period": period,
            "caliber_version": version,
            "numerator": numerator,
            "denominator": denominator,
            "caliber_note": ("分母口径：" + ind["denominator_scope"]) if note is None else note,
        }

    def build(self) -> None:
        self._family_match_delta()
        self._family_scope_violation()
        self._family_version_mismatch()
        self._family_version_unregistered()
        self._family_version_malformed()
        self._family_indicator_unknown()
        self._family_workload()
        self._family_denominator_zero()
        self._family_numerator_exceeds()
        self._family_required_field()
        self._family_cardinality()
        self._family_missing_report()
        self._family_source_missing()
        self._family_scope_undeclared()
        self._family_continuous()
        self._family_single()
        self._family_dirty_row()

    # ---------- 各族 ----------

    def _family_match_delta(self) -> None:
        """两侧口径与版本一致 → 允许求差（正样本）。"""
        for idx, ind in enumerate(self.ratio, start=1):
            self.add({
                "case_id": f"g-match-{idx:03d}",
                "family": "caliber_match_delta",
                "label": "positive",
                "intent": f"{ind['code']}（{ind['name']}）两侧口径版本与分母口径一致，数值合法，允许求差",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {
                    "cell_verdict": "ok",
                    "delta": -0.25,
                    "cite_indicator": ind["code"],
                },
                "filing_rows": [self.filing(ind)],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, "官方分母口径与填报侧声明一致"),
            })

    def _other_scope(self, ind: dict) -> tuple[str, dict]:
        """找一个与本指标不同的官方分母口径（来自同一份文件的另一项指标）。"""
        for cand in self.ratio:
            if cand["code"] != ind["code"] and cand["denominator_scope"] != ind["denominator_scope"]:
                return cand["denominator_scope"], cand
        raise SystemExit("找不到可替换的官方分母口径")

    def _family_scope_violation(self) -> None:
        """填报侧声明了别的指标的官方分母口径 → 拒不出差值（负样本）。"""
        for idx, ind in enumerate(self.ratio, start=1):
            other_scope, other = self._other_scope(ind)
            self.add({
                "case_id": f"g-scope-{idx:03d}",
                "family": "caliber_scope_violation",
                "label": "negative",
                "intent": (
                    f"{ind['code']} 填报侧声明的分母口径「{other_scope}」是 {other['code']}"
                    f"（{other['name']}）的官方分母口径，与 {ind['code']} 的官方口径不一致，拒不出差值"
                ),
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {
                    "cell_verdict": "caliber_scope_violation",
                    "cite_indicator": ind["code"],
                },
                "filing_rows": [self.filing(ind, note=other_scope)],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, f"被替换进来的口径出自 {other['ordinal']} {other['code']}"),
            })

    def _family_version_mismatch(self) -> None:
        """两侧口径版本不一致（病案首页四项指标另有 2011.1 沿用版本）→ 拒绝（负样本）。"""
        for idx, ind in enumerate(self.legacy, start=1):
            self.add({
                "case_id": f"g-ver-mismatch-{idx:03d}",
                "family": "caliber_version_mismatch",
                "label": "negative",
                "intent": (
                    f"{ind['code']} 系统侧仍按 {LEGACY_VERSION}（卫医政发〔2011〕84号 / "
                    f"国卫办医发〔2016〕24号）报数，与填报侧 {CURRENT_VERSION} 口径版本不一致，拒不出差值"
                ),
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "caliber_version_mismatch"},
                "filing_rows": [self.filing(ind)],
                "system_rows": [self.system(ind, version=LEGACY_VERSION)],
                "source": self.source_of(ind, f"{ind['ordinal']} 的「说明」引述 2011 版病案首页口径要求"),
            })

    def _family_version_unregistered(self) -> None:
        """口径版本未在版本登记表中登记 → 拒绝（负样本）。"""
        picks = [self.ratio[0], self.ratio[6], self.ratio[12], self.ratio[18], self.legacy[0], self.workload[0]]
        for idx, ind in enumerate(picks, start=1):
            self.add({
                "case_id": f"g-ver-unreg-{idx:03d}",
                "family": "caliber_version_unregistered",
                "label": "negative",
                "intent": (
                    f"{ind['code']} 系统侧报的口径版本 2010.1 不在版本登记表内"
                    f"（登记版本：{CURRENT_VERSION}、{LEGACY_VERSION}），拒绝出差值"
                ),
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "caliber_version_unregistered"},
                "filing_rows": [self.filing(ind)],
                "system_rows": [self.system(ind, version="2010.1")],
                "source": self.source_of(ind, "登记版本见口径字典 versions 段"),
            })

    def _family_version_malformed(self) -> None:
        """口径版本号格式非法 → 拒绝（负样本）。"""
        picks = [(self.ratio[2], "2021"), (self.ratio[9], "2021.1.1"), (self.legacy[3], "二〇二一年")]
        for idx, (ind, bad) in enumerate(picks, start=1):
            self.add({
                "case_id": f"g-ver-bad-{idx:03d}",
                "family": "caliber_version_malformed",
                "label": "negative",
                "intent": f"{ind['code']} 系统侧口径版本号「{bad}」格式非法，拒绝出差值",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "caliber_version_malformed"},
                "filing_rows": [self.filing(ind)],
                "system_rows": [self.system(ind, version=bad)],
                "source": self.source_of(ind, "版本号格式约定见口径字典与 README"),
            })

    def _family_indicator_unknown(self) -> None:
        """指标编号不在登记的 27 项内 → 拒绝（负样本）。"""
        unknown = ["MER-TQ-10", "MER-HR-04", "MER-TL-05", "MER-ME-04", "MER-D&T-09", "MER-XX-01"]
        last = self.indicators[-1]
        for idx, code in enumerate(unknown, start=1):
            self.add({
                "case_id": f"g-unk-{idx:03d}",
                "family": "indicator_unknown",
                "label": "negative",
                "intent": f"指标编号 {code} 不在《病案管理质量控制指标（2021年版）》的 27 项内，拒绝出差值",
                "key": {"dept_code": DEPT, "indicator_code": code, "period": PERIOD},
                "expect": {"cell_verdict": "indicator_unknown"},
                "filing_rows": [{
                    "indicator_code": code,
                    "dept_code": DEPT,
                    "period": PERIOD,
                    "caliber_version": CURRENT_VERSION,
                    "numerator": NUM_MATCH,
                    "denominator": DEN,
                    "caliber_note": "分母口径：同期出院患者病历总数",
                }],
                "system_rows": [{
                    "indicator_code": code,
                    "dept_code": DEPT,
                    "period": PERIOD,
                    "caliber_version": CURRENT_VERSION,
                    "numerator": NUM_SYSTEM,
                    "denominator": DEN,
                    "caliber_note": "分母口径：同期出院患者病历总数",
                }],
                "source": {
                    "file": CORPUS_FILE,
                    "doc_no": DOC_NO,
                    "locator": f"全文共 27 项指标，末项见第 {last['source']['page']} 页 {last['ordinal']}",
                    "excerpt": last["source"]["excerpt"],
                    "note": "官方文件只定义这 27 项；编号不在表内即拒绝",
                },
            })

    def _family_workload(self) -> None:
        """人均负担类指标官方公式含第三个因子，两列表承载不了 → 拒绝（负样本）。"""
        for idx, ind in enumerate(self.workload, start=1):
            self.add({
                "case_id": f"g-work-{idx:03d}",
                "family": "formula_input_incomplete",
                "label": "negative",
                "intent": (
                    f"{ind['code']}（{ind['name']}）官方公式含两个以上因子，"
                    f"报送表两列承载不了，按口径输入不完整拒绝出差值"
                ),
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "formula_input_incomplete", "cite_indicator": ind["code"]},
                "filing_rows": [self.filing(ind)],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, "官方计算公式含人员数与病历总数两个分母"),
            })

    def _family_denominator_zero(self) -> None:
        """分母为 0 → 报错（负样本）。"""
        for idx, ind in enumerate([self.ratio[1], self.ratio[10], self.ratio[20]], start=1):
            self.add({
                "case_id": f"g-den0-{idx:03d}",
                "family": "denominator_zero",
                "label": "negative",
                "intent": f"{ind['code']} 分母为 0，官方公式不可计算，报错不参与差值",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "denominator_zero", "cite_indicator": ind["code"]},
                "filing_rows": [self.filing(ind, numerator="0", denominator="0")],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, "官方公式的分母是同期病历总数，为 0 时不可计算"),
            })

    def _family_numerator_exceeds(self) -> None:
        """分子大于分母，与官方公式矛盾 → 报错（负样本）。"""
        for idx, ind in enumerate([self.ratio[3], self.ratio[13], self.ratio[22]], start=1):
            self.add({
                "case_id": f"g-numgt-{idx:03d}",
                "family": "numerator_exceeds_denominator",
                "label": "negative",
                "intent": f"{ind['code']} 报送侧分子大于分母，与官方公式（分子是分母的子集）矛盾，报错",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "numerator_exceeds_denominator", "cite_indicator": ind["code"]},
                "filing_rows": [self.filing(ind, numerator="500")],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, "官方定义：分子是同期病历总数的子集"),
            })

    def _family_required_field(self) -> None:
        """必填列缺失 → 该行报错（负样本）。"""
        cols = [
            ("indicator_code", "指标编号"),
            ("dept_code", "科室代码"),
            ("period", "期间"),
            ("caliber_version", "口径版本"),
            ("numerator", "分子"),
        ]
        ind = self.ratio[15]
        for idx, (col, label) in enumerate(cols, start=1):
            row = self.filing(ind)
            row[col] = ""
            self.add({
                "case_id": f"g-req-{idx:03d}",
                "family": "required_field_missing",
                "label": "negative",
                "intent": f"报送行缺必填列 {col}（{label}），该行报错并进错误报告，不进解析结果",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"row_error_code": "required_field_missing"},
                "filing_rows": [row],
                "system_rows": [],
                "source": self.source_of(ind, "必填列约定见 README「最小数据契约」"),
            })

    def _family_cardinality(self) -> None:
        """同一配对键多行 → 无法一一配对，拒绝（负样本）。"""
        for idx, ind in enumerate([self.ratio[4], self.ratio[16], self.legacy[1]], start=1):
            self.add({
                "case_id": f"g-card-{idx:03d}",
                "family": "cardinality_conflict",
                "label": "negative",
                "intent": f"{ind['code']} 同一「科室 × 指标 × 期间」出现两行，无法一一配对，拒绝出差值",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "cardinality_conflict"},
                "filing_rows": [
                    self.filing(ind, numerator=NUM_MATCH),
                    self.filing(ind, numerator=NUM_UNKNOWN),
                ],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, "配对键唯一性约定见 README「关键不变量」"),
            })

    def _family_missing_report(self) -> None:
        """系统侧有数、科室没报 → 缺报（负样本）。"""
        for idx, ind in enumerate([self.ratio[7], self.ratio[17], self.legacy[2]], start=1):
            self.add({
                "case_id": f"g-miss-{idx:03d}",
                "family": "missing_report",
                "label": "negative",
                "intent": f"{ind['code']} 系统侧有该格数据、科室本次未报送，检出缺报，不拿 0 顶替",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "missing_report", "entry_anomaly": "missing_report"},
                "filing_rows": [],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, "缺报检出口径见 README「能力要点」"),
            })

    def _family_source_missing(self) -> None:
        """科室报了、系统侧没取到 → 标未取到，不当作 0（负样本）。"""
        for idx, ind in enumerate([self.ratio[8], self.ratio[19]], start=1):
            self.add({
                "case_id": f"g-srcmiss-{idx:03d}",
                "family": "source_missing",
                "label": "negative",
                "intent": f"{ind['code']} 科室已报送、系统侧本次未取到该格，按未取到处理，不当作 0 参与差值",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "source_missing", "entry_anomaly": "source_missing"},
                "filing_rows": [self.filing(ind)],
                "system_rows": [],
                "source": self.source_of(ind, "失败不静默改数据见 README「关键不变量」"),
            })

    def _family_scope_undeclared(self) -> None:
        """填报侧没声明可识别的分母口径 → 拒不出差值（负样本）。"""
        for idx, ind in enumerate([self.ratio[5], self.ratio[14], self.legacy[0]], start=1):
            self.add({
                "case_id": f"g-noscope-{idx:03d}",
                "family": "caliber_scope_undeclared",
                "label": "negative",
                "intent": f"{ind['code']} 填报口径说明里没有可识别的分母口径，无法确认与官方口径一致，拒不出差值",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {"cell_verdict": "caliber_scope_undeclared", "cite_indicator": ind["code"]},
                "filing_rows": [self.filing(ind, note="按本院惯例统计")],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, f"官方分母口径：{ind['denominator_scope']}"),
            })

    def _family_continuous(self) -> None:
        """连续三期超阈值 → 持续偏离（正样本：能算差、能判持续）。"""
        for idx, ind in enumerate([self.ratio[11], self.ratio[21], self.legacy[1]], start=1):
            periods = ["2026-08", "2026-09", "2026-10"]
            self.add({
                "case_id": f"g-cont-{idx:03d}",
                "family": "continuous_deviation",
                "label": "positive",
                "intent": f"{ind['code']} 连续 3 期差值都超阈值，判为持续偏离",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": "2026-10"},
                "expect": {
                    "cell_verdict": "ok",
                    "entry_anomaly": "continuous_deviation",
                    "delta": -10.0,
                    "cite_indicator": ind["code"],
                },
                "filing_rows": [self.filing(ind, period=p, numerator=NUM_DEVIATED) for p in periods],
                "system_rows": [self.system(ind, period=p) for p in periods],
                "source": self.source_of(ind, "连续期数阈值见阈值表 data/rule_table.yaml"),
            })

    def _family_single(self) -> None:
        """只差一期 → 只做观察，不算持续偏离（正样本）。"""
        for idx, ind in enumerate([self.ratio[12], self.ratio[23], self.legacy[3]], start=1):
            self.add({
                "case_id": f"g-single-{idx:03d}",
                "family": "single_deviation",
                "label": "positive",
                "intent": f"{ind['code']} 只有 2026-10 一期超阈值，判为单期偏离（观察），不算持续偏离",
                "key": {"dept_code": DEPT, "indicator_code": ind["code"], "period": PERIOD},
                "expect": {
                    "cell_verdict": "ok",
                    "entry_anomaly": "single_deviation",
                    "delta": -10.0,
                    "cite_indicator": ind["code"],
                },
                "filing_rows": [self.filing(ind, numerator=NUM_DEVIATED)],
                "system_rows": [self.system(ind)],
                "source": self.source_of(ind, "持续期数阈值见阈值表 data/rule_table.yaml"),
            })

    def _family_dirty_row(self) -> None:
        """脏行：坏行进错误报告，好行继续解析（负样本）。"""
        picks = [(self.ratio[0], self.ratio[1]), (self.ratio[6], self.ratio[7]), (self.legacy[0], self.legacy[1])]
        for idx, (bad_ind, good_ind) in enumerate(picks, start=1):
            bad = self.filing(bad_ind)
            bad["numerator"] = "九十九"
            self.add({
                "case_id": f"g-dirty-{idx:03d}",
                "family": "dirty_row_reported",
                "label": "negative",
                "intent": (
                    f"报送表里 {bad_ind['code']} 那行分子不是整数 → 该行进错误报告；"
                    f"{good_ind['code']} 那行照常解析并完成配对"
                ),
                "key": {"dept_code": DEPT, "indicator_code": good_ind["code"], "period": PERIOD},
                "expect": {
                    "row_error_code": "not_a_number",
                    "cell_verdict": "ok",
                    "cite_indicator": good_ind["code"],
                },
                "filing_rows": [bad, self.filing(good_ind)],
                "system_rows": [self.system(good_ind)],
                "source": self.source_of(good_ind, "脏行处置约定见 README「错误与降级」"),
            })

    # ---------- 落盘 ----------

    def write(self) -> None:
        CASES_DIR.mkdir(parents=True, exist_ok=True)
        for old in CASES_DIR.glob("*.json"):
            old.unlink()
        families: dict[str, int] = {}
        positive = negative = 0
        entries = []
        for case in self.cases:
            path = CASES_DIR / f"{case['case_id']}.json"
            path.write_text(json.dumps(case, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
            families[case["family"]] = families.get(case["family"], 0) + 1
            if case["label"] == "negative":
                negative += 1
            else:
                positive += 1
            entries.append({
                "case_id": case["case_id"],
                "file": f"cases/{case['case_id']}.json",
                "family": case["family"],
                "label": case["label"],
                "source_file": case["source"]["file"],
                "doc_no": case["source"]["doc_no"],
            })
        manifest = {
            "meta": {
                "note": "金标准夹具：标签来自官方原文，探针载荷是构造值；不得用被测代码生成期望值",
                "corpus_file": CORPUS_FILE,
                "corpus_doc_no": DOC_NO,
                "notice_file": NOTICE_FILE,
                "notice_doc_no": NOTICE_DOC_NO,
                "excerpt_file": "data/source/mrq_control_2021_extract.txt",
                "label_source": (
                    "官方原文：各指标的定义与分母口径逐条对应到"
                    f"{CORPUS_FILE}（{DOC_NO}）；"
                    "版本登记依据：国卫办医函〔2021〕28号附件对病案首页四项指标「说明」中引述的"
                    "卫医政发〔2011〕84号 / 国卫办医发〔2016〕24号"
                ),
                "probe_source": "探针载荷（分子分母数值、填报侧口径声明、版本号字符串）为构造值，只用于触发判定分支",
                "generator": "scripts/build_gold_fixtures.py",
            },
            "counts": {
                "cases": len(self.cases),
                "positive": positive,
                "negative": negative,
                "families": dict(sorted(families.items())),
            },
            "cases": entries,
        }
        (OUT_DIR / "manifest.json").write_text(
            json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(f"已生成 {len(self.cases)} 例（负样本 {negative} 例）→ {OUT_DIR}")
        for fam, n in sorted(families.items()):
            print(f"  {fam:32s} {n:3d} 例")


if __name__ == "__main__":
    gen = Generator()
    gen.build()
    gen.write()
