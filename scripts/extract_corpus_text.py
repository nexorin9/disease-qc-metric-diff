#!/usr/bin/env python3
"""从 domain/ 真实语料提取纯文本底稿，供口径字典与金标准夹具逐句回溯。

本脚本是**维护者工具**，不参与产品运行（产品运行时只有 Go 与已入库的底稿）。
它只做一件事：把语料 PDF 的文字层按页抽出来，保留页码标记与来源元信息，
使 data/caliber_dictionary.yaml 中每条指标的「定义 / 分子口径 / 分母口径」
都能在底稿里逐句查到（见 internal/caliber 的 provenance_test.go）。

用法:
    python3 scripts/extract_corpus_text.py [--corpus-root ../../../domain]

依赖: PyMuPDF (fitz)。若环境无 PyMuPDF，已入库的 data/source/*.txt 仍然可用，
只是无法重新抽取。
"""
from __future__ import annotations

import argparse
import hashlib
import pathlib
import sys

# (语料文件名, 输出底稿文件名, 文号, 标题)
TARGETS = [
    (
        "corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf",
        "mrq_control_2021_extract.txt",
        "国卫办医函〔2021〕28号附件",
        "病案管理质量控制指标（2021年版）",
    ),
]


def extract(pdf_path: pathlib.Path) -> list[str]:
    try:
        import fitz  # PyMuPDF
    except ImportError:  # pragma: no cover - 维护者环境问题
        print("需要 PyMuPDF: pip install pymupdf", file=sys.stderr)
        raise SystemExit(2)
    doc = fitz.open(pdf_path)
    pages = []
    for i in range(doc.page_count):
        pages.append(doc[i].get_text())
    doc.close()
    return pages


def main() -> None:
    ap = argparse.ArgumentParser()
    here = pathlib.Path(__file__).resolve().parent
    ap.add_argument(
        "--corpus-root",
        default=str(here.parent.parent.parent.parent / "domain"),
        help="domain/ 资产层根目录（默认: 仓库根下的 domain/）",
    )
    ap.add_argument(
        "--out-dir",
        default=str(here.parent / "data" / "source"),
        help="底稿输出目录（默认: data/source/）",
    )
    args = ap.parse_args()

    corpus_root = pathlib.Path(args.corpus_root)
    out_dir = pathlib.Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    for rel, out_name, doc_no, title in TARGETS:
        src = corpus_root / rel
        if not src.exists():
            print(f"跳过（语料缺失）: {src}", file=sys.stderr)
            continue
        raw = src.read_bytes()
        sha = hashlib.sha256(raw).hexdigest()
        pages = extract(src)
        lines = [
            "# 语料文字层底稿（自动抽取，勿手工编辑）",
            f"# 来源文件: domain/{rel}",
            f"# 文号: {doc_no}",
            f"# 标题: {title}",
            f"# sha256: {sha}",
            f"# 页数: {len(pages)}",
            "# 抽取工具: scripts/extract_corpus_text.py (PyMuPDF text layer)",
            "# 页码标记格式: <<<PAGE n>>>（PDF 每页首行的页码已去掉，跨页句子保持连续）",
            "",
        ]
        for n, text in enumerate(pages, start=1):
            lines.append(f"<<<PAGE {n}>>>")
            # PDF 每页首行是页码，去掉它：否则跨页的句子会被页码打断，
            # 逐句核对（口径定义 / 分子分母口径）就查不到原文了。
            body = text.split("\n")
            if body and body[0].strip().isdigit():
                body = body[1:]
            lines.append("\n".join(body).rstrip("\n"))
            lines.append("")
        out = out_dir / out_name
        out.write_text("\n".join(lines), encoding="utf-8")
        print(f"已写出 {out}（{len(pages)} 页，sha256={sha[:12]}）")


if __name__ == "__main__":
    main()
