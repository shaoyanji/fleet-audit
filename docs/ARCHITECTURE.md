# Architecture

`fleet-audit` reads the append-only memory bus exported from the delphi xs
store (`agent.turns`, `agent.notes`) and compares it with the repo and
inventory. It never writes to xs and never mutates git.

Pipeline: parse -> normalize -> rules -> Bagua fan-in -> JSON/HTML report.

The Bagua byte mirrors `flake/bagua.nix`: code + evidence_rank*8 +
pareto_parity*64 + holds*128. Every finding carries a canonical tag so
`bagua-grep` can find it in reports.

## Implementation

Single `main` package, standard library only.

| File | Role |
| --- | --- |
| `bagua.go` | trigram table, tag/JSON annotation, oracle byte, fan-in `Fold` |
| `events.go`, `notes.go`, `inventory.go` | tolerant parsers (JSON array/NDJSON, notes shapes, `[hosts.NAME]` TOML subset) |
| `audit.go` | rules 1-6, `Run`, exit code |
| `report.go` | text, JSON, escaped HTML, `explain` |
| `main.go` | CLI (`run`, `explain`, `version`) |

Rule details:

- `done` evidence: a `commits` entry that is a 7-64 char hex hash, and a gate:
  `gate: ... PASS` or `checks:` in `gate`/`rationale`/`claims`, a non-empty
  `checks` field, or a `gate` field containing PASS.
- Claim paths: claims without spaces that contain `/` or a file extension.
  Absolute paths and paths escaping the repo count as missing. Stale checking
  runs only when `--repo` is a directory.
- Tension: the latest event per `source`+`subject` is that agent's live claim
  when `in_progress`. Two different agents conflict when paths are equal or one
  is a path-component prefix of the other.
- Inputs that are given but unreadable (or an inventory with no hosts, or a repo
  whose HEAD cannot be resolved) produce a `missing_input` finding (kan).
  Inputs that are not given are listed as `absent` and do not affect posture.
