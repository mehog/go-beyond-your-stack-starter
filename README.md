# Go beyond your stack

**Learning-path service (Go)** — Proxify Agentic Engineering hackathon submission.

Stack: **Go** (medium distance from a PHP home stack). Interface: **server-rendered web UI** (HTML forms, no SPA).

## Run locally

Requirements: Go 1.22+

```bash
cp .env.example .env   # optional; configure advisor mode
go run ./cmd/server
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080).

| Variable | Default | Purpose |
|---|---|---|
| `ADDR` | `:8080` | Listen address |
| `DATABASE_PATH` | `data/app.db` | SQLite file (created automatically) |
| `ADVISOR_MODE` | `static` | `static`, `http`, or `demo_fail` |
| `LLM_BASE_URL` | OpenAI v1 URL | OpenAI-compatible base URL |
| `LLM_MODEL` | `gpt-4o-mini` | Chat model name |
| `LLM_API_KEY` | (env only) | Never commit |

**Demo flows**

- Default `static` advisor: tailored PHP→Go proposal without an API key.
- `ADVISOR_MODE=http` with `LLM_API_KEY`: live LLM advice.
- `ADVISOR_MODE=demo_fail`: exercises real HTTP client against local `POST /v1/chat/completions` returning **503** for the failure story in the demo video.

```bash
ADVISOR_MODE=demo_fail go run ./cmd/server
```

## Five capabilities (where to click)

1. **Skill profile** — top card; seeded PHP/Laravel/MySQL skills and project goal; edit and save.
2. **Gap analysis** — missing skills vs goal; waive Docker or add Playwright from the graph.
3. **Learning path** — ordered steps with time estimates (20‑minute daily budget).
4. **Progress check** — “Mark done” on the next step; path changes panel shows added/dropped/moved/retained.
5. **Agent advisor** — “Request advice”, review rationale, accept/reject; use `demo_fail` to show error + unchanged path.

**Extension (tie-breaker):** [http://127.0.0.1:8080/export.md](http://127.0.0.1:8080/export.md) exports the path as Markdown.

## Architecture

- `internal/learning` — loads embedded `skills.json`, explicit prerequisite edges, pure planner (gap/path/diff).
- `internal/store` — SQLite persistence and demo seed.
- `internal/advisor` — OpenAI-compatible JSON advisor with strict validation.
- `internal/web` — handlers, CSRF, embedded templates/CSS.
- `cmd/server` — wiring and graceful shutdown.

Decisions are logged in [.worklog/README.md](.worklog/README.md).

## Tests

```bash
go test ./...
go test -race ./...
```

## Starter kit files

- `skills.json` — Proxify skill taxonomy (`parent_id` is category, not prerequisite).
- `STACK_TIERS.md` — stack distance table.
- `.worklog/README.md` — decision log template.

## Submission checklist

Public repo, demo video (≤3 min, all five capabilities on screen), stack **Go**, decision log, `AGENTS.md`, unsquashed git history. No secrets or client data in repo, database, or video.

Deadline: **Wed 9 Dec 2026, 09:00 CET** via the Proxify Hackathons app.