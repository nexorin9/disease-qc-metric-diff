#!/usr/bin/env python3
"""把一次真实的命令行运行渲染成终端会话截图（docs/screenshots/）。

用途：本项目形态族是 `cli`（纯命令行，无图形界面），没有界面稿可截，
「实测证据」只能来自**真实跑出来的终端会话画面**。本脚本不伪造任何输出：
它真的执行命令、真的捕获 stdout/stderr，再把捕获到的原始字节渲染成一张 PNG。

同时把原始捕获落成同名 `.txt`，方便机器核对「PNG 里的每一行都在原始捕获里」。

用法：

    python3 scripts/capture_terminal.py \
        --out docs/screenshots/01-run.png \
        --title "qcdiff run · 跑一轮" \
        --cmd "./qcdiff run --inbox fixtures/inbox --system fixtures/system/system_counts.json --out out/discrepancies.json"

    # 可以在命令前拼一段真实文件内容（例如导出的台账片段）
    python3 scripts/capture_terminal.py \
        --out docs/screenshots/02-ledger.png \
        --title "导出的质控差异台账片段" \
        --pre out/discrepancies.md --pre-label "cat out/discrepancies.md" \
        --cmd "./qcdiff export --in out/discrepancies.json --format md --out out/discrepancies.md"

依赖：Pillow（本机 `python3 -c "import PIL"` 可用即可）、macOS 系统字体
（Menlo.ttc 作等宽 ASCII，Hiragino Sans GB.ttc 作中文字形）。
"""
from __future__ import annotations

import argparse
import pathlib
import re
import subprocess
import sys
import unicodedata

from PIL import Image, ImageDraw, ImageFont

PROJECT = pathlib.Path(__file__).resolve().parent.parent

import platform
import shutil

if platform.system() == "Windows":
    MENLO = r"C:\Windows\Fonts\consola.ttf"
    CJK = r"C:\Windows\Fonts\msyh.ttc"
else:
    MENLO = "/System/Library/Fonts/Menlo.ttc"
    CJK = "/System/Library/Fonts/Hiragino Sans GB.ttc"

BG = (26, 28, 34)
TITLEBAR = (42, 45, 53)
TITLE_FG = (150, 155, 165)
FG = (222, 226, 233)
PROMPT_FG = (126, 211, 135)
DIM_FG = (140, 146, 158)

ANSI_16 = {
    30: (70, 74, 84), 31: (233, 105, 105), 32: (126, 211, 135), 33: (222, 180, 98),
    34: (108, 160, 245), 35: (198, 140, 235), 36: (95, 195, 200), 37: (222, 226, 233),
    90: (110, 116, 128), 91: (255, 130, 130), 92: (150, 226, 160), 93: (238, 205, 130),
    94: (135, 175, 250), 95: (215, 165, 245), 96: (120, 210, 215), 97: (245, 248, 252),
}

SGR_RE = re.compile(r"\x1b\[([0-9;]*)m")
OTHER_ESC_RE = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07]*\x07|\r")


def cell_width(ch: str) -> int:
    """终端里一个字符占几列（东亚宽字符占 2 列）。"""
    if unicodedata.east_asian_width(ch) in ("W", "F"):
        return 2
    if unicodedata.combining(ch):
        return 0
    return 1


class Cell:
    """一个待绘制字符：字形 + 颜色 + 粗细。"""

    __slots__ = ("ch", "fg", "bold")

    def __init__(self, ch: str, fg: tuple[int, int, int], bold: bool) -> None:
        self.ch = ch
        self.fg = fg
        self.bold = bold


def parse_ansi(text: str) -> list[list[Cell]]:
    """把带 SGR 的文本解析成「行 → 字符单元格」。"""
    lines: list[list[Cell]] = []
    cur: list[Cell] = []
    fg = FG
    bold = False
    for raw_line in text.split("\n"):
        cur = []
        pos = 0
        for m in SGR_RE.finditer(raw_line):
            for ch in raw_line[pos:m.start()]:
                cur.append(Cell(ch, fg, bold))
            pos = m.end()
            codes = [int(c) for c in m.group(1).split(";") if c != ""] or [0]
            i = 0
            while i < len(codes):
                c = codes[i]
                if c == 0:
                    fg, bold = FG, False
                elif c == 1:
                    bold = True
                elif c == 22:
                    bold = False
                elif c in ANSI_16:
                    fg = ANSI_16[c]
                elif c == 39:
                    fg = FG
                elif c == 38 and i + 2 < len(codes) and codes[i + 1] == 2:
                    fg = (codes[i + 2], codes[i + 3], codes[i + 4]) if i + 4 < len(codes) else FG
                    i += 4
                elif c == 38 and i + 1 < len(codes) and codes[i + 1] == 5:
                    fg = xterm256(codes[i + 2]) if i + 2 < len(codes) else FG
                    i += 2
                i += 1
        for ch in raw_line[pos:]:
            cur.append(Cell(ch, fg, bold))
        lines.append(cur)
    return lines


def xterm256(n: int) -> tuple[int, int, int]:
    if n < 16:
        return ANSI_16.get(n + (30 if n < 8 else 82), FG)
    if n < 232:
        n -= 16
        r, g, b = n // 36, (n // 6) % 6, n % 6
        conv = [0, 95, 135, 175, 215, 255]
        return (conv[r], conv[g], conv[b])
    v = 8 + (n - 232) * 10
    return (v, v, v)


def load_font(path: str, size: int, index: int = 0):
    try:
        return ImageFont.truetype(path, size, index=index)
    except OSError:
        return ImageFont.truetype(path, size, index=0)


def render(lines: list[list[Cell]], title: str, out_path: pathlib.Path,
           font_size: int = 15) -> None:
    """把解析后的行画成一张终端窗口图。"""
    ascii_font = load_font(MENLO, font_size, 0)
    ascii_bold = load_font(MENLO, font_size, 1)

    cell_w = ascii_font.getlength("M")
    # 中文字形按 1em 绘制，但终端里占 2 列；把字号调成 2 列宽，列才对得齐。
    cjk_size = max(1, int(round(cell_w * 2)))
    cjk_font = load_font(CJK, cjk_size, 0)
    cjk_bold = load_font(CJK, cjk_size, 1)
    line_h = max(int(font_size * 1.5), int(cjk_size * 1.25))

    cols = 0
    for ln in lines:
        cols = max(cols, sum(cell_width(c.ch) for c in ln))
    cols = max(cols, 40)

    pad = 18
    bar_h = 30
    width = int(cols * cell_w) + pad * 2
    height = bar_h + pad * 2 + line_h * max(len(lines), 1)

    img = Image.new("RGB", (width, height), BG)
    d = ImageDraw.Draw(img)

    # 标题栏与三个圆点
    d.rectangle([0, 0, width, bar_h], fill=TITLEBAR)
    for i, color in enumerate([(255, 95, 87), (254, 188, 46), (39, 201, 63)]):
        cx = 18 + i * 18
        d.ellipse([cx - 5, bar_h // 2 - 5, cx + 5, bar_h // 2 + 5], fill=color)
    title_font = load_font(CJK, 12, 0)
    tw = title_font.getlength(title)
    d.text(((width - tw) / 2, bar_h / 2 - 8), title, font=title_font, fill=TITLE_FG)

    y = bar_h + pad
    for ln in lines:
        x = pad
        for c in ln:
            if c.ch.strip():
                if cell_width(c.ch) == 2:
                    f = cjk_bold if c.bold else cjk_font
                else:
                    f = ascii_bold if c.bold else ascii_font
                d.text((x, y), c.ch, font=f, fill=c.fg)
            x += cell_width(c.ch) * cell_w
        y += line_h

    out_path.parent.mkdir(parents=True, exist_ok=True)
    img.save(out_path, format="PNG")


def main() -> int:
    ap = argparse.ArgumentParser(description="把一次真实命令行运行渲染成终端会话截图")
    ap.add_argument("--out", required=True, help="输出 PNG 路径（相对项目根）")
    ap.add_argument("--cmd", required=True, help="要真实执行的 shell 命令")
    ap.add_argument("--title", default="", help="终端窗口标题")
    ap.add_argument("--cwd", default=str(PROJECT), help="执行目录")
    ap.add_argument("--pre", default="", help="在命令输出前拼接的真实文件（相对项目根）")
    ap.add_argument("--pre-label", default="", help="拼接块前的一行说明文字")
    ap.add_argument("--no-echo", action="store_true", help="不画 $ 命令行")
    ap.add_argument("--fail-fast", action="store_true", help="命令非零退出即报错")
    args = ap.parse_args()

    out_path = pathlib.Path(args.out)
    if not out_path.is_absolute():
        out_path = PROJECT / out_path

    cwd = pathlib.Path(args.cwd)
    if not cwd.is_absolute():
        cwd = PROJECT / cwd

    shell = shutil.which("bash") or shutil.which("sh")
    if shell:
        # 不加载登录配置：避免机器自身的 /etc/msystem 之类的启动噪音混进实测回显。
        command = [shell, "--noprofile", "--norc", "-c", args.cmd]
    elif platform.system() == "Windows":
        command = ["cmd", "/c", args.cmd]
    else:
        command = ["/bin/sh", "-lc", args.cmd]
    proc = subprocess.run(
        command,
        cwd=str(cwd),
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
    )
    captured = proc.stdout.decode("utf-8", errors="replace")
    if args.fail_fast and proc.returncode != 0:
        sys.stderr.write(captured)
        sys.stderr.write(f"\n命令退出码 {proc.returncode}，未生成截图\n")
        return proc.returncode

    body = []
    if args.pre:
        pre_path = pathlib.Path(args.pre)
        if not pre_path.is_absolute():
            pre_path = PROJECT / pre_path
        pre_text = pre_path.read_text(encoding="utf-8", errors="replace")
        if args.pre_label:
            body.append(args.pre_label)
        body.extend(pre_text.rstrip("\n").split("\n"))
        body.append("")
    if not args.no_echo:
        body.append(f"$ {args.cmd}")
    body.append(captured.rstrip("\n"))

    text = "\n".join(body)
    lines = parse_ansi(text)

    title = args.title or (args.cmd[:60] + ("…" if len(args.cmd) > 60 else ""))
    render(lines, title, out_path)

    raw_path = out_path.with_suffix(".txt")
    raw_path.write_text(text + "\n", encoding="utf-8")
    print(f"截图已生成 → {out_path.relative_to(PROJECT)}（原始捕获 → {raw_path.relative_to(PROJECT)}）")
    return 0


if __name__ == "__main__":
    sys.exit(main())
