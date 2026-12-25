# Memory-bus endpoints consumed by fleet-audit

| Source | Endpoint | Shape |
| --- | --- | --- |
| xs turns (delphi) | `GET https://delphi.cloudforest-kardashev.ts.net:8449/v1/events?repo=&subject=&source=&limit=` | `{count,scanned,truncated,events[]}` |
| xs notes (delphi) | `GET .../v1/notes?note=&kind=&status=&limit=` | newest version of each note |
| committed snapshot | `lib/agent-notes/notes.json` | same fields as notes |
| local queue | `~/.local/state/agent-turns/queue.jsonl` | NDJSON events |
| xs store HTTP | `GET /` topic=`agent.turns` / `agent.notes` | NDJSON/SSE frames |

fleet-audit takes exported files (or curls them itself only when `--turns-url`
is given and reachable); it is offline-first so CI needs no secrets.
