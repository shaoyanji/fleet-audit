# Architecture

`fleet-audit` reads the append-only memory bus exported from the delphi xs
store (`agent.turns`, `agent.notes`) and compares it with the repo and
inventory. It never writes to xs and never mutates git.

Pipeline: parse -> normalize -> rules -> Bagua fan-in -> JSON/HTML report.

The Bagua byte mirrors `flake/bagua.nix`: code + evidence_rank*8 +
pareto_parity*64 + holds*128. Every finding carries a canonical tag so
`bagua-grep` can find it in reports.
