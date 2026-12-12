#!/usr/bin/env bash
# 可选公开数据集获取脚本：网络不可用时打印说明并回退到本地脱敏生成器。
set -u
OUT="${1:-data/external}"
mkdir -p "$OUT"
if command -v curl >/dev/null 2>&1 && curl -fsSL --max-time 5 https://example.invalid/health -o /dev/null; then
  echo "网络可用：请按数据集许可证自行下载公开数据到 $OUT"
  exit 0
fi
echo "网络不可用：回退到本地 gen-samples 生成器（只读口径字典，断网可用）"
if [ -x ./qcdiff ]; then
  ./qcdiff gen-samples --depts 12 --indicators 24 --periods 36 --seed 20260101 --out data/generated
else
  go run ./cmd/qcdiff gen-samples --depts 12 --indicators 24 --periods 36 --seed 20260101 --out data/generated
fi
