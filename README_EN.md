# Single-Disease / Medical-Record QC Metric Difference Analyzer

A Go CLI plus a localhost-only web workbench for reconciling department-submitted quality-control figures against HIS system counts, cell by cell (`department × indicator × period × caliber version`). When calibers do not match, the tool refuses to produce a difference and writes an evidence-backed rejection reason instead. Accepted discrepancies move through a local ledger, human confirmation, targeted notification, and an append-only audit chain.

## Quick start

```bash
go build -o qcdiff ./cmd/qcdiff
go test ./...
go run ./cmd/qcdiff doctor
go run ./cmd/qcdiff run --source sample --out out/sample-discrepancies.json
go run ./cmd/qcdiff web --in out/discrepancies.json
```

Open `http://127.0.0.1:8765` for the workbench (pending review / continuous deviation / caliber change / notification status). For a real run:

```bash
go run ./cmd/qcdiff run --inbox qc-inbox --system "$HIS_BASE_URL" \
  --period 2026-08 --out out/discrepancies.json
go run ./cmd/qcdiff export --in out/discrepancies.json --format md --out out/discrepancies.md
```

## Commands

| Command | Purpose |
|---|---|
| `run` | Read both sides, pair by cell, apply caliber gate and thresholds, emit discrepancy JSON |
| `now` | Immediate run on the same path as the scheduler |
| `web` / `daemon` | Local workbench / resident mode with a single-instance lock |
| `export` | Export markdown / CSV / JSON ledger from a run artifact |
| `replay` | Replay `pending_writeback` records with the original idempotency key |
| `doctor` | Check dictionary, thresholds, inbox, and outbound credentials |
| `catalog` / `gold` / `gen-samples` / `regress` | Indicator catalog, golden fixtures, sample generation, attribution regression |

## Configuration

Copy `.env.example` to `.env` or export the same variables. `HIS_BASE_URL` / `HIS_API_TOKEN` are required for real outbound reads; `QC_*` for ledger writes and confirmations; `NOTIFY_*` for notifications; `MODEL_*` for the single OpenAI-compatible attribution gateway. Missing required credentials exit with code `2` — no local stub is substituted in production code.

## Invariants

- Mismatched caliber versions or denominator scopes never yield a numeric delta.
- Unavailable system cells are `source_unavailable`, never zero.
- Row-level errors do not discard good rows.
- Attribution only drafts explanations; it never changes business status.
- Notifications are queued only after a successful ledger confirmation.
- Replays reuse the original idempotency key.

## Evidence and docs

Chinese documentation is the canonical version: [README.md](README.md), [docs/RUNBOOK.md](docs/RUNBOOK.md), [visual goal](docs/concepts/visual-goal.md), and [real screenshots](docs/screenshots/). The visual goal card describes a terminal-session information hierarchy; the evidence set contains both real terminal captures and real browser workbench renders, with no claim of pixel-level identity.

## License

MIT. See [LICENSE](LICENSE).

---

## Follow Us

Scan the QR code to follow our official account for updates and community access:

![Follow Us](qrcode.jpg)