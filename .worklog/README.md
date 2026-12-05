# Work log

## About your build

| | |
|---|---|
| Stack you built in | Go (`net/http`, JSON API, SQLite) + Angular 19 (`apps/web`) |
| Interface (API, CLI, UI, other) | JSON API + Angular SPA |
| Coding agent(s) and model(s) | Cursor Agent (Composer) |
| LLM used in the agent feature | OpenAI-compatible chat API (`LLM_*` env); static advisor for offline demo |
| Extensions built, if any | Markdown export at `GET /api/v1/export/markdown` |

## Decisions

### D1. Fresh repository after kick-off

- **When:** day 1
- **Area:** compliance
- **Context:** Starter clone history predated kick-off; rules require a new repo whose first commit is after kick-off.
- **Options considered:** keep imported starter history; re-init git and copy only the four kit files.
- **Choice:** Re-initialize git locally and preserve only post-kick-off commits.
- **Why:** Lower disqualification risk while keeping decision-linked history going forward.
- **Agent's role:** Agent removed `.git`, implemented the app, and will tag decision trailers per commit.
- **Commits:** `7e452e0`
- **Looking back:** Same choice; confirm with organizers if the GitHub remote name should change.

### D2. Server-rendered Go plus SQLite

- **When:** day 1
- **Area:** architecture
- **Context:** Need idiomatic Go, fast local demo, persistence across restarts.
- **Options considered:** SPA + JSON API; CLI-only; server-rendered forms.
- **Choice:** Single binary, embedded templates, `modernc.org/sqlite` (no CGO).
- **Why:** Fastest path to a polished 3-minute demo and straightforward judge setup.
- **Agent's role:** Scaffolded packages and CI checks.
- **Commits:** `7e452e0`
- **Looking back:** UI superseded by D7 (JSON API + Angular); SQLite and planner packages unchanged.

### D3. Explicit goal requirements

- **When:** day 1
- **Area:** data
- **Context:** Free-text goals do not deterministically produce gaps without an LLM.
- **Options considered:** LLM-generated goals; fixed templates with graph skill IDs.
- **Choice:** Typed goals with stored `goal_requirements` rows (demo: Go HTTP API skills).
- **Why:** Core capabilities must work with the model off.
- **Agent's role:** Implemented schema, seed data, and planner inputs.
- **Commits:** `7e452e0`
- **Looking back:** Role, project, and new_stack templates in `internal/learning/goal_templates.go`; welcome finish applies the chosen template once (`applyGoalTemplate`); Profile saves later only change labels.

### D4. Taxonomy vs prerequisite graph

- **When:** day 1
- **Area:** domain
- **Context:** `parent_id` in `skills.json` is category, not learning order.
- **Options considered:** treat parents as prerequisites; separate edge list.
- **Choice:** Small explicit prerequisite edges (e.g. API → REST API).
- **Why:** Matches kit spec and keeps ordering testable.
- **Agent's role:** Built `DefaultPrerequisites` and validation.
- **Commits:** `7e452e0`
- **Looking back:** Same; edges could move to data file.

### D5. Path-change diff semantics

- **When:** day 1
- **Area:** progress
- **Context:** Judges need visible added/dropped/moved steps and retained completions.
- **Options considered:** overwrite path silently; event log only; snapshot diff.
- **Choice:** Store previous path keys; diff categories on each recalculation.
- **Why:** Clear “progress check” story in the UI.
- **Agent's role:** Planner diff + snapshot persistence.
- **Commits:** `7e452e0`
- **Looking back:** Same.

### D6. Constrained LLM advisor and 503 demo failure

- **When:** day 1
- **Area:** agent feature
- **Context:** Score includes successful agent use and real failure handling.
- **Options considered:** fake in-memory failure only; full HTTP client + local 503 route.
- **Choice:** OpenAI-compatible client with JSON validation; `ADVISOR_MODE=demo_fail` hits local `/v1/chat/completions` → 503.
- **Why:** Shows production adapter behavior without depending on an outage.
- **Agent's role:** `internal/advisor` + handler tests.
- **Commits:** `7e452e0`
- **Looking back:** Same; could add retry backoff in UI.

### D7. Pivot from SSR to Angular + JSON API

- **When:** post-hackathon iteration
- **Area:** architecture / UI
- **Context:** Polishing the server-rendered UI (templates, steppers, layout) cost disproportionate time relative to product value; Angular allows faster iteration on layout and UX for the five capabilities.
- **Options considered:** HTMX on existing SSR; keep refining Go templates/CSS; SPA + JSON API in a monorepo.
- **Choice:** Remove `html/template` UI; expose `/api/v1` JSON from `internal/api`; add `apps/web` Angular app (dev: separate processes + proxy; prod: reverse proxy or CORS).
- **Why:** Clear separation of concerns; Go remains the scored stack (planner, persistence, advisor); API is demo- and client-friendly; UI velocity in Angular.
- **Agent's role:** Extracted `internal/app` use-cases, ported handler tests to `internal/api`, scaffolded Angular with Gap section wired first.
- **Commits:** (tag with `Decision: D7` when committing this work)
- **Looking back:** Angular 19 used where CLI 22 required a newer Node; upgrade Node to use latest Angular CLI when convenient.

### D8. Angular Material for SPA UI

- **When:** post-D7 iteration
- **Area:** UI
- **Context:** Custom CSS did not scale for six dashboard sections; need consistent layout, forms, and feedback.
- **Options considered:** continue custom SCSS; Tailwind; Angular Material.
- **Choice:** Angular Material 19 (azure-blue prebuilt theme), standalone component imports, shared `DashboardService` for `/api/v1/dashboard`.
- **Why:** Faster delivery of nav, cards, lists, forms, snackbars, and responsive sidenav for all hackathon capabilities in the SPA.
- **Agent's role:** Shell refactor + six routed section components wired to existing JSON API.
- **Commits:** (tag with `Decision: D8` when committing)
- **Looking back:** Bundle ~770kB initial; acceptable for demo; lazy-loaded animations chunk.

### D9. Minimal email gate and quiz onboarding

- **When:** post-D8 iteration
- **Area:** UI + API
- **Context:** Dashboard should not appear until the user completes a short onboarding; need a lightweight register/login story without real auth.
- **Options considered:** full JWT/sessions; skip backend and local-only emails; email registry + localStorage profile only.
- **Choice:** Quiz-style `/welcome` (one question per screen, BetterMe-like interaction pattern using Material theme). `gbys.account` in localStorage holds profile fields + email. Backend `accounts` table + `POST /api/v1/auth/register` (409 on duplicate) and `POST /api/v1/auth/login` (404 if unknown). Route guards; log out clears localStorage. Shared demo SQLite profile unchanged per user.
- **Why:** Clear first-run UX and illusion of accounts without session complexity; skills/gap/path still use single demo data.
- **Agent's role:** `internal/store/accounts.go`, handlers, Angular welcome/login/guards, shell logout.
- **Commits:** (tag with `Decision: D9` when committing)
- **Looking back:** Login cannot restore profile fields from server—by design. `demo@demo.com` shortcut (`POST /api/v1/auth/demo`) on welcome/login; current graph skills editable via `PUT/DELETE /api/v1/profile/skills`.

### D10. Honor accepted advisor path order

- **When:** post-D9 iteration
- **Area:** planner / progress / agent feature
- **Context:** Accepting an advisor proposal saved skip/reorder mutations, then immediately replanned with default topological order and overwrote `path_snapshots`. The dashboard path ignored saved order; Progress added/dropped/moved stayed empty after Accept.
- **Options considered:** return diff only from accept endpoint; teach `Plan` to infer reorder without persisting; persist accepted key order once and use it when valid against prerequisites.
- **Choice:** Apply waivers then reorder; save final keys with explicit pre-accept baseline (`previous_json` on `path_snapshots`). Planner `orderPath` honors valid `PathOrderKeys` from snapshot; `diffPath` compares current path to baseline (extends D5). Mark proposal accepted only after mutations succeed.
- **Why:** Advisor accept must change Learning path order and surface Moved/Dropped on Progress when the user accepts structured proposals.
- **Agent's role:** `AcceptAdvisor`, store snapshot helpers, planner ordering tests, accept integration test.
- **Commits:** `c9f2f88`
- **Looking back:** Progress diff is meaningful right after accept because baseline is frozen; later gap edits promote prior snapshot to baseline when order changes.

## Anything else

Known limitation: single demo profile in the UI (schema supports more). Planner time estimates use fixed hours per level step, documented in `internal/learning/level.go`.

Dev ergonomics: `npm run dev:api` sources `.env`; `go run ./cmd/server` loads `.env` via `cmd/server/dotenv.go` when present (see `.env.example`).

Gap section polish: filterable add-skill chips, autocomplete and custom skills API, prerequisite **Skip** (waived) with dependents locked in UI; advisor proposal rationale shown without list truncation.