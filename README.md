# Go beyond your stack

**Learning-path service (Go)** — Proxify Agentic Engineering hackathon submission.

**Built stack:** **Go** (`net/http`, SQLite, deterministic planner + LLM advisor).  
**Interface:** JSON **REST API** (`/api/v1`) + **Angular** SPA in [`apps/web`](apps/web) (presentation layer).

Core capabilities (profile, gap, path, progress, advisor) live in Go; the UI consumes the API.

## Run locally

Requirements: **Go 1.22+**, **Node.js 20+** (for Angular)

### API

```bash
cp .env.example .env   # optional; set ADVISOR_MODE=http and LLM_API_KEY for live advisor
npm run dev:api        # loads `.env` when present, then starts the API
# or: go run ./cmd/server   # also reads `.env` from the repo root if unset in the shell
```

API base: [http://127.0.0.1:8080/api/v1](http://127.0.0.1:8080/api/v1)  
Health: `GET /api/v1/health` · Session (CSRF): `GET /api/v1/session`

### Angular UI (dev)

In a second terminal:

```bash
cd apps/web && npm install   # first time only
npm run dev:web
# or from repo root: npm run dev:web
```

Open [http://localhost:4200](http://localhost:4200) — the dev server **proxies** `/api` to `:8080` (see [`apps/web/proxy.conf.json`](apps/web/proxy.conf.json)). First visit goes to **`/welcome`** (quiz onboarding); returning users use **`/login`** (email only). Profile fields from onboarding live in **localStorage** (`gbys.account`); the API only stores email addresses for register/login checks.

| Variable | Default | Purpose |
|---|---|---|
| `ADDR` | `:8080` | API listen address |
| `DATABASE_PATH` | `data/app.db` | SQLite file (created automatically) |
| `CORS_ORIGINS` | `http://localhost:4200,http://127.0.0.1:4200` | Allowed browser origins when not using the proxy |
| `ADVISOR_MODE` | `static` | `static`, `http`, or `demo_fail` |
| `LLM_BASE_URL` | OpenAI v1 URL | OpenAI-compatible base URL |
| `LLM_MODEL` | `gpt-4o-mini` | Chat model name |
| `LLM_API_KEY` | (env only) | Never commit |
| `DEMO_RESET` | on | Set `0` to disable `POST /api/v1/demo/reset` |
| `AI_POWERED_GRAPH` | off | Per-profile AI skill graph in onboarding |
| `DECISIONS_PROVIDER` | `openai` | Goal-text check when `AI_POWERED_GRAPH` is on: `openai` (Decisions API) or `off` (rule checks only) |
| `DECISIONS_MODEL` | `gpt-6-luna` | Decisions model; `DECISIONS_BASE_URL`, `DECISIONS_API_KEY` (falls back to `LLM_API_KEY`) |

**Advisor demos**

```bash
ADVISOR_MODE=demo_fail go run ./cmd/server
```

Uses local `POST /v1/chat/completions` → **503** for the failure story in the demo video.

**Mutating API calls** need a session cookie (`gsid`) from `GET /api/v1/session` and header `X-CSRF-Token` with the returned token.

**Minimal “auth” (demo illusion):** `POST /api/v1/auth/register` (email → 201 or **409** if taken), `POST /api/v1/auth/login` (email → 200 or **404**). No passwords, JWT, or server-side user profile—only an `accounts` table in SQLite. `POST /api/v1/demo/reset` clears `accounts` as well as demo learning data.

## Five capabilities (API + UI)

| Capability | API | Angular route |
|---|---|---|
| Skill profile | `GET /api/v1/dashboard`, `PUT /api/v1/profile` | `/profile` (Material form + skills list) |
| Gap analysis | dashboard + gap POSTs | `/gap` (add skills, skip requirements) |
| Learning path | dashboard, `POST /api/v1/path/complete` | `/path` (steps + mark done) |
| Progress check | dashboard (`diff`, `nextStep`) | `/progress` |
| Agent advisor | `POST /api/v1/advisor/*` | `/advisor` |
| Overview | dashboard summary | `/` |

UI uses **Angular Material** (azure-blue theme): sidenav shell, cards, lists, forms, snackbars, progress bar in the toolbar.

**Extension:** `GET /api/v1/export/markdown` — path as Markdown.

**AI lessons (`AI_POWERED_GRAPH=1`, AI-graph profiles only):** "Start learning" on each Learning path step opens `/path/:skillKey/learn`. `GET /api/v1/learn/{skillKey}` returns the step and stored lessons; `POST /api/v1/learn/{skillKey}/lessons/generate[?replace=1]` writes 2–8 lessons with the `LLM_*` model (409 while one is running or when lessons exist without `replace`). Lessons are stored in `lesson_sets` / `lessons`.

**Knowledge checks (same gate):** "Check your knowledge" on a lesson generates a quiz or flashcards as one self-contained HTML page (`POST /api/v1/lessons/{id}/checks` with `{"kind":"quiz"|"flashcards"}`; `GET` lists them, `GET /api/v1/checks/{id}` returns the HTML). The server rejects HTML with URLs, external resources, network/storage APIs or parent/top access, retries once, and injects a strict CSP plus a `gbysReport(score, total)` helper. The SPA shows it in `<iframe sandbox="allow-scripts" srcdoc>` (no same-origin), accepts score messages only from that iframe, and stores them via `POST /api/v1/checks/{id}/attempts`. Tables: `knowledge_checks`, `knowledge_check_attempts`.

**Stuck demo:** `POST /api/v1/demo/reset` (when enabled). Invalid gap waives are rejected before save; old bad rows in SQLite may still show a `planError` until reset.

## Production layout

Dev uses **two processes** (Angular `:4200`, Go `:8080`). Production typically puts a **reverse proxy** in front:

- UI static files → `https://app.example.com/`
- API → `https://app.example.com/api/` → Go backend  

Same-origin hosting avoids extra CORS configuration.

## Monorepo layout

```
apps/web/          # Angular 19 SPA
cmd/server/        # API entrypoint
internal/api/      # HTTP routes, CORS, CSRF, JSON envelopes
internal/app/      # use-cases / DTOs
internal/learning/ # planner, taxonomy, prerequisites
internal/store/    # SQLite
internal/advisor/  # LLM adapter
skills.json        # Proxify taxonomy (kit file)
```

Decisions: [.worklog/README.md](.worklog/README.md).

## Tests

```bash
go test ./...
go vet ./...

cd apps/web && npm run build
```

## Starter kit files

- `skills.json` — taxonomy (`parent_id` is category, not prerequisite).
- `STACK_TIERS.md` — stack distance table.

## Submission checklist

Public repo, demo video (≤3 min, all five capabilities on screen), stack **Go**, decision log, `AGENTS.md`, unsquashed git history. No secrets or client data in repo, database, or video.

Deadline: **Wed 9 Dec 2026, 09:00 CET** via the Proxify Hackathons app.