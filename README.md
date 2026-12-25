# fleet-audit


**Audit every agent claim the way the memory bus records it.**

[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://go.dev/)
[![CI](https://github.com/shaoyanji/fleet-audit/actions/workflows/ci.yml/badge.svg)](https://github.com/shaoyanji/fleet-audit/actions/workflows/ci.yml)
[![Pages](https://github.com/shaoyanji/fleet-audit/actions/workflows/pages.yml/badge.svg)](https://github.com/shaoyanji/fleet-audit/actions/workflows/pages.yml)
[![demo](https://img.shields.io/badge/demo-GitHub%20Pages-58a6ff)](https://shaoyanji.github.io/fleet-audit/)
[![spec](https://img.shields.io/badge/spec-SPEC.md-blue)](SPEC.md)

Audit fleet agent turns, claims and notes against inventory with Bagua posture output

## Quick start

```bash
go build -o fleet-audit .
./fleet-audit run --events events.ndjson --notes notes.json \
    --inventory inventory.toml --repo . [--json] [--html report.html]
./fleet-audit explain [bagua-name]
go vet ./... && go test ./... -count=1
```

All inputs are optional. Exit code is 0 when there is no `tension` and no
`schema_error`, 1 otherwise, 2 on usage errors. Findings: `missing_evidence`
(kan, li->kan downgrade), `stale_claim` (kan, forces dui), `tension` (xun),
`schema_error` (kan), `ungrounded` (kun, advisory, does not change the overall
posture). Overall posture uses fan-in precedence; with nothing to inspect it is
kan. Note: the oracle byte follows the formula, so a holding `li` is
5 + 64 + 128 = 197, not the `5` shown in the SPEC example JSON.

See [`docs/`](docs/) for endpoints and architecture, [`SPEC.md`](SPEC.md) for the
reviewed build spec, and the [live demo](https://shaoyanji.github.io/fleet-audit/).

## Bagua epistemics

Every record/report this project emits can carry the canonical tag
`[bagua:<trigram>:<bits>:<code>:<meaning>:<act>]` and JSON `bagua` object.
The oracle byte follows nixconfig `flake/bagua.nix`:
`byte = code + evidence_rank*8 + pareto_parity*64 + holds*128`.
See [`docs/TAGS.md`](docs/TAGS.md) or `bagua-grep legend` in the fleet.

| Glyph | Name | Bits | Meaning | Act |
| --- | --- | --- | --- | --- |
| ☰ | qian | 111 | full-triad-oracle | synthesize |
| ☱ | dui | 110 | structural-policy | validate |
| ☲ | li | 101 | evidenced-policy | ground |
| ☳ | zhen | 100 | policy-boundary | act |
| ☴ | xun | 011 | typed-claim | tension |
| ☵ | kan | 010 | ontology-only | uncertainty |
| ☶ | gen | 001 | epistemic-only | halt |
| ☷ | kun | 000 | ungrounded-prose | eof |

## License

MIT
