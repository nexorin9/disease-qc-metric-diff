#!/usr/bin/env python3
"""可重跑的脏行回归集生成器（固定种子，仅测试数据层）。"""
import csv
import json
import os
import random

HERE = os.path.dirname(os.path.abspath(__file__))
HEADER = ["indicator_code", "dept_code", "period", "caliber_version", "numerator", "denominator", "caliber_note"]


def main():
    rng = random.Random(20260101)
    rows = []
    for i in range(60):
        rows.append({
            "indicator_code": "MER-TQ-05",
            "dept_code": f"{rng.randint(1, 12):04d}",
            "period": f"2026-{rng.randint(1, 12):02d}",
            "caliber_version": "2021.1",
            "numerator": rng.randint(40, 99),
            "denominator": 100,
            "caliber_note": "同期出院手术患者病历总数",
        })
    rows[0]["period"] = "2026-13"
    rows[1]["numerator"] = "1,000"
    rows[2]["denominator"] = 0
    rows[3]["indicator_code"] = "bad code!"
    rows[4]["caliber_note"] = "超长字段" * 80
    with open(os.path.join(HERE, "messy_rows.csv"), "w", newline="", encoding="utf-8-sig") as f:
        writer = csv.DictWriter(f, fieldnames=HEADER)
        writer.writeheader()
        writer.writerows(rows)
    with open(os.path.join(HERE, "messy_rows.json"), "w", encoding="utf-8") as f:
        json.dump(rows, f, ensure_ascii=False, indent=2)
    print(f"generated {len(rows)} messy rows")


if __name__ == "__main__":
    main()
