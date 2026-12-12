#!/usr/bin/env python3
"""金标准夹具逐例断言（tests/test_gold.py）。

跑法（任选其一）：

    python3 tests/test_gold.py          # 直接运行
    python3 -m pytest tests/test_gold.py -q

本文件**不重写判定逻辑**：结论由 Go 主路径（`qcdiff gold`）产出，
本文件负责逐例核对「期望结论 vs 实际结论」，失败时给出用例编号与差异字段。

金标准纪律：
  * 夹具的期望结论来自官方原文（domain/corpus/records/mrq_control_2021_
    病案管理质量控制指标2021年版.pdf，国卫办医函〔2021〕28号附件）；
  * 探针载荷是构造值，只用于触发判定分支；
  * 夹具不得用被测代码生成期望值（生成脚本 scripts/build_gold_fixtures.py
    只做语料核对与夹具拼装，不调用判定代码）。
"""
from __future__ import annotations

import json
import os
import pathlib
import subprocess
import sys
import tempfile

PROJECT = pathlib.Path(__file__).resolve().parent.parent
GOLD_DIR = PROJECT / "fixtures" / "gold"
MANIFEST = GOLD_DIR / "manifest.json"

CORPUS_FILE = "domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf"
CORPUS_DOC_NO = "国卫办医函〔2021〕28号附件"

MIN_CASES = 50
MIN_NEGATIVE = 20


def run_gold_report() -> dict:
    """跑 Go 主路径的对拍，拿到逐例结论报告。"""
    with tempfile.TemporaryDirectory() as tmp:
        report_path = pathlib.Path(tmp) / "gold-report.json"
        cmd = [
            "go", "run", "./cmd/qcdiff", "gold",
            "--dir", str(GOLD_DIR),
            "--caliber", str(PROJECT / "data" / "caliber_dictionary.yaml"),
            "--rule-table", str(PROJECT / "data" / "rule_table.yaml"),
            "--json", str(report_path),
        ]
        proc = subprocess.run(cmd, cwd=PROJECT, capture_output=True, text=True)
        if not report_path.exists():
            raise AssertionError(
                f"对拍没产出报告（退出码 {proc.returncode}）\nstdout:\n{proc.stdout}\nstderr:\n{proc.stderr}"
            )
        return json.loads(report_path.read_text(encoding="utf-8"))


def compare(expected: dict, actual: dict) -> list[str]:
    """独立核对期望与实际，返回差异字段列表。"""
    diffs: list[str] = []
    for field in ("cell_verdict", "entry_anomaly", "cite_indicator"):
        want = expected.get(field) or ""
        got = actual.get(field) or ""
        if want and want != got:
            diffs.append(f"{field}: 期望 {want}，实际 {got or '（无）'}")
    # 行级错误码在报告里是一个列表（一次运行可能报多处坏行）。
    want_code = expected.get("row_error_code") or ""
    if want_code:
        got_codes = actual.get("row_error_codes") or []
        if want_code not in got_codes:
            diffs.append(f"row_error_code: 期望 {want_code}，实际 {'/'.join(got_codes) or '（无）'}")
    want_delta = expected.get("delta")
    got_delta = actual.get("delta")
    if want_delta is not None:
        if got_delta is None:
            diffs.append(f"delta: 期望 {want_delta}，实际（无）")
        elif abs(float(want_delta) - float(got_delta)) > 1e-9:
            diffs.append(f"delta: 期望 {want_delta}，实际 {got_delta}")
    return diffs


def test_gold_cases_match_expectations() -> None:
    """逐例断言：主路径的实际结论必须与夹具的期望结论一致。"""
    report = run_gold_report()
    results = report["results"]
    assert results, "对拍报告里没有用例"

    failures: list[str] = []
    for r in results:
        diffs = compare(r["expected"], r["actual"])
        if diffs:
            failures.append(f"用例 {r['case_id']}（{r['family']}）：" + "；".join(diffs))
        if not r["passed"]:
            failures.append(f"用例 {r['case_id']}（{r['family']}）：Go 侧判定未通过，差异字段 "
                            + "；".join(r.get("failed_fields") or ["（未给出）"]))
    assert not failures, "金标准对拍未通过：\n" + "\n".join(failures)


def test_gold_fixture_scale() -> None:
    """夹具规模与负样本数量达标。"""
    report = run_gold_report()
    summary = report["summary"]
    assert summary["cases"] >= MIN_CASES, f"用例数 {summary['cases']} < {MIN_CASES}"
    assert summary["negative"] >= MIN_NEGATIVE, f"负样本 {summary['negative']} < {MIN_NEGATIVE}"
    assert summary["failed"] == 0, f"未通过用例 {summary['failed']} 例"


def test_gold_cases_trace_to_corpus() -> None:
    """每例都标注了 domain/ 语料来源文件与文号。"""
    manifest = json.loads(MANIFEST.read_text(encoding="utf-8"))
    entries = manifest["cases"]
    assert len(entries) == manifest["counts"]["cases"]
    for entry in entries:
        assert entry["source_file"] == CORPUS_FILE, f"{entry['case_id']} 来源文件不是语料 PDF"
        assert entry["doc_no"] == CORPUS_DOC_NO, f"{entry['case_id']} 文号不符"
        assert entry["label"] in ("positive", "negative"), f"{entry['case_id']} 标签非法"
        case_path = GOLD_DIR / entry["file"]
        assert case_path.exists(), f"用例文件缺失: {entry['file']}"
        case = json.loads(case_path.read_text(encoding="utf-8"))
        assert case["source"]["excerpt"], f"{entry['case_id']} 缺原文摘录"
        assert case["source"]["locator"], f"{entry['case_id']} 缺原文定位"
        assert case["intent"], f"{entry['case_id']} 缺用例意图说明"


def main() -> int:
    tests = [
        test_gold_cases_match_expectations,
        test_gold_fixture_scale,
        test_gold_cases_trace_to_corpus,
    ]
    failed = 0
    for fn in tests:
        try:
            fn()
        except AssertionError as exc:
            failed += 1
            print(f"[未通过] {fn.__name__}")
            print(str(exc))
        else:
            print(f"[通过] {fn.__name__}")
    if failed:
        print(f"\n{failed} 个检查未通过")
        return 1
    print("\n金标准对拍全部通过")
    return 0


if __name__ == "__main__":
    sys.exit(main())
