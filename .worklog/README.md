# Work log

## About your build

| | |
|---|---|
| Stack you built in | Go (`net/http`, `html/template`, SQLite) |
| Interface (API, CLI, UI, other) | Server-rendered web UI |
| Coding agent(s) and model(s) | Cursor Agent (Composer) |
| LLM used in the agent feature | OpenAI-compatible chat API (`LLM_*` env); static advisor for offline demo |
| Extensions built, if any | Markdown export at `/export.md` |

## Decisions

### D1. Fresh repository after kick-off

- **When:** day 1
- **Area:** compliance
- **Context:** Starter clone history predated kick-off; rules require a new repo whose first commit is after kick-off.
- **Options considered:** keep imported starter history; re-init git and copy only the four kit files.
- **Choice:** Re-initialize git locally and preserve only post-kick-off commits.
- **Why:** Lower disqualification risk while keeping decision-linked history going forward.
- **Agent's role:** Agent removed `.git`, implemented the app, and will tag decision trailers per commit.
- **Commits:** *(fill on push)*
- **Looking back:** Same choice; confirm with organizers if the GitHub remote name should change.

### D2. Server-rendered Go plus SQLite

- **When:** day 1
- **Area:** architecture
- **Context:** Need idiomatic Go, fast local demo, persistence across restarts.
- **Options considered:** SPA + JSON API; CLI-only; server-rendered forms.
- **Choice:** Single binary, embedded templates, `modernc.org/sqlite` (no CGO).
- **Why:** Fastest path to a polished 3-minute demo and straightforward judge setup.
- **Agent's role:** Scaffolded packages and CI checks.
- **Commits:** *(fill on push)*
- **Looking back:** Same; might add HTMX later for smaller diffs.

### D3. Explicit goal requirements

- **When:** day 1
- **Area:** data
- **Context:** Free-text goals do not deterministically produce gaps without an LLM.
- **Options considered:** LLM-generated goals; fixed templates with graph skill IDs.
- **Choice:** Typed goals with stored `goal_requirements` rows (demo: Go HTTP API skills).
- **Why:** Core capabilities must work with the model off.
- **Agent's role:** Implemented schema, seed data, and planner inputs.
- **Commits:** *(fill on push)*
- **Looking back:** Same; could add more templates with time.

### D4. Taxonomy vs prerequisite graph

- **When:** day 1
- **Area:** domain
- **Context:** `parent_id` in `skills.json` is category, not learning order.
- **Options considered:** treat parents as prerequisites; separate edge list.
- **Choice:** Small explicit prerequisite edges (e.g. API → REST API).
- **Why:** Matches kit spec and keeps ordering testable.
- **Agent's role:** Built `DefaultPrerequisites` and validation.
- **Commits:** *(fill on push)*
- **Looking back:** Same; edges could move to data file.

### D5. Path-change diff semantics

- **When:** day 1
- **Area:** progress
- **Context:** Judges need visible added/dropped/moved steps and retained completions.
- **Options considered:** overwrite path silently; event log only; snapshot diff.
- **Choice:** Store previous path keys; diff categories on each recalculation.
- **Why:** Clear “progress check” story in the UI.
- **Agent's role:** Planner diff + snapshot persistence.
- **Commits:** *(fill on push)*
- **Looking back:** Same.

### D6. Constrained LLM advisor and 503 demo failure

- **When:** day 1
- **Area:** agent feature
- **Context:** Score includes successful agent use and real failure handling.
- **Options considered:** fake in-memory failure only; full HTTP client + local 503 route.
- **Choice:** OpenAI-compatible client with JSON validation; `ADVISOR_MODE=demo_fail` hits local `/v1/chat/completions` → 503.
- **Why:** Shows production adapter behavior without depending on an outage.
- **Agent's role:** `internal/advisor` + handler tests.
- **Commits:** *(fill on push)*
- **Looking back:** Same; could add retry backoff in UI.

## Anything else

Known limitation: single demo profile in the UI (schema supports more). Planner time estimates use fixed hours per level step, documented in `internal/learning/level.go`.