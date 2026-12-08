# Work log

Record the decisions that shaped your solution, and why you made them. Pick real choices you had to weigh, not every small step. Judges and reviewers read this alongside your code, demo and agent files.

Keep it short: a few lines per field is enough. Don't put your name or other personal details in this file.

## Linking decisions to your git history

Every decision must be traceable in your commits.

1. **Give each decision an ID:** `D1`, `D2`, `D3`, and so on, in the order you make them.
2. **Log it when you make it.** Add the entry in the same commit as the first code that carries the decision out, or in an earlier commit. Don't write the log only at the end.
3. **Tag every commit that carries the decision out** with a trailer on the last line of the commit message, for example:

   ```
   Expose JSON API and Angular monorepo

   Decision: D7
   ```

   A commit that carries out more than one decision gets one trailer line per decision.

Don't squash, rebase or force-push your history, because that removes the link between this log and your code.

Before you submit, check your links:

```bash
git log --oneline -- .worklog/README.md
git log -1 --format='%B' <hash> | rg '^Decision:'
```

`git log --grep="Decision: D4"` can also match `Decision: D14` (substring). Prefer inspecting commit bodies with the second command above.

## About your build

| | |
|---|---|
| Stack you built in | Go (`net/http`, JSON API, SQLite) + Angular 19 (`apps/web`) |
| Interface (API, CLI, UI, other) | JSON API + Angular SPA |
| Coding agent(s) and model(s) | Cursor Agent (Composer); Claude Code (Claude Opus) from D20 |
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
- **Looking back:** Role, project, and new_stack templates in `internal/learning/goal_templates.go`; welcome finish applies the chosen template once (`applyGoalTemplate`); Profile saves later only change labels. Free-text editing gated on `aiGoalEnabled` (D11). **D14:** `EffectiveTargets` merges template requirements with user additions; per-key additions **override** template levels for gap/planner inputs. LLM text→requirements mapping still deferred when `aiGoalEnabled`.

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
- **Looking back:** Snapshot diff unchanged. **D14:** capped `plan_change_events` feed human-readable `planHistory` on dashboard/Progress alongside structural diff (added/dropped/moved).

### D6. Constrained LLM advisor and 503 demo failure

- **When:** day 1
- **Area:** agent feature
- **Context:** Score includes successful agent use and real failure handling.
- **Options considered:** fake in-memory failure only; full HTTP client + local 503 route.
- **Choice:** OpenAI-compatible client with JSON validation; `ADVISOR_MODE=demo_fail` hits local `/v1/chat/completions` → 503.
- **Why:** Shows production adapter behavior without depending on an outage.
- **Agent's role:** `internal/advisor` + handler tests.
- **Commits:** `7e452e0`
- **Looking back:** Reorder proposals constrained to legal moves with preview and stale-path guard (D12). SPA can trigger the same HTTP 503 path via `simulateFailure` without changing `ADVISOR_MODE` (D15). Could add retry backoff for normal request errors in UI.

### D7. Pivot from SSR to Angular + JSON API

- **When:** post-hackathon iteration
- **Area:** architecture / UI
- **Context:** Polishing the server-rendered UI (templates, steppers, layout) cost disproportionate time relative to product value; Angular allows faster iteration on layout and UX for the five capabilities.
- **Options considered:** HTMX on existing SSR; keep refining Go templates/CSS; SPA + JSON API in a monorepo.
- **Choice:** Remove `html/template` UI; expose `/api/v1` JSON from `internal/api`; add `apps/web` Angular app (dev: separate processes + proxy; prod: reverse proxy or CORS).
- **Why:** Clear separation of concerns; Go remains the scored stack (planner, persistence, advisor); API is demo- and client-friendly; UI velocity in Angular.
- **Agent's role:** Extracted `internal/app` use-cases, ported handler tests to `internal/api`, scaffolded Angular with Gap section wired first.
- **Commits:** `bd54495`
- **Looking back:** Angular 19 used where CLI 22 required a newer Node; upgrade Node to use latest Angular CLI when convenient.

### D8. Angular Material for SPA UI

- **When:** post-D7 iteration
- **Area:** UI
- **Context:** Custom CSS did not scale for six dashboard sections; need consistent layout, forms, and feedback.
- **Options considered:** continue custom SCSS; Tailwind; Angular Material.
- **Choice:** Angular Material 19 (azure-blue prebuilt theme), standalone component imports, shared `DashboardService` for `/api/v1/dashboard`.
- **Why:** Faster delivery of nav, cards, lists, forms, snackbars, and responsive sidenav for all hackathon capabilities in the SPA.
- **Agent's role:** Shell refactor + six routed section components wired to existing JSON API.
- **Commits:** `628877b`
- **Looking back:** **D13** replaced azure-blue prebuilt with custom `apps/web/src/theme.scss` + global workspace SCSS while keeping Material components. Initial bundle ~856kB (budget warning); lazy animations chunk unchanged.

### D9. Minimal email gate and quiz onboarding

- **When:** post-D8 iteration
- **Area:** UI + API
- **Context:** Dashboard should not appear until the user completes a short onboarding; need a lightweight register/login story without real auth.
- **Options considered:** full JWT/sessions; skip backend and local-only emails; email registry + localStorage profile only.
- **Choice:** Quiz-style `/welcome` (one question per screen, BetterMe-like interaction pattern using Material theme). `gbys.account` in localStorage holds profile fields + email. Backend `accounts` table + `POST /api/v1/auth/register` (409 on duplicate) and `POST /api/v1/auth/login` (404 if unknown). Route guards; log out clears localStorage. Shared demo SQLite profile unchanged per user.
- **Why:** Clear first-run UX and illusion of accounts without session complexity; skills/gap/path still use single demo data.
- **Agent's role:** `internal/store/accounts.go`, handlers, Angular welcome/login/guards, shell logout.
- **Commits:** `f7b3964`, `f815764`
- **Looking back:** Login cannot restore profile fields from server—by design. `demo@demo.com` shortcut (`POST /api/v1/auth/demo`) on welcome/login; current graph skills editable via `PUT/DELETE /api/v1/profile/skills`. `f815764` added goal templates, profile skill edits, and gap/path UI polish (no separate `Decision:` trailer). Later: demo login writes full localStorage defaults (`project`, seeded goal text) so merge always matches the richest SQLite demo; onboarding locks goal type to Project when AI is off (extends D11).

### D10. Honor accepted advisor path order

- **When:** post-D9 iteration
- **Area:** planner / progress / agent feature
- **Context:** Accepting an advisor proposal saved skip/reorder mutations, then immediately replanned with default topological order and overwrote `path_snapshots`. The dashboard path ignored saved order; Progress added/dropped/moved stayed empty after Accept.
- **Options considered:** return diff only from accept endpoint; teach `Plan` to infer reorder without persisting; persist accepted key order once and use it when valid against prerequisites.
- **Choice:** Apply waivers then reorder; save final keys with explicit pre-accept baseline (`previous_json` on `path_snapshots`). Planner `orderPath` honors valid `PathOrderKeys` from snapshot; `diffPath` compares current path to baseline (extends D5). Mark proposal accepted only after mutations succeed.
- **Why:** Advisor accept must change Learning path order and surface Moved/Dropped on Progress when the user accepts structured proposals.
- **Agent's role:** `AcceptAdvisor`, store snapshot helpers, planner ordering tests, accept integration test.
- **Commits:** `c9f2f88`
- **Looking back:** Progress diff is meaningful right after accept because baseline is frozen; later gap edits promote prior snapshot to baseline when order changes. Reorder offers validated at request and accept time (D12).

### D11. Gate free-text goals on live advisor configuration

- **When:** post-D10 iteration
- **Area:** data / UI / agent feature
- **Context:** Goal text was editable but gap/path still followed deterministic templates (`goalType` + `applyGoalTemplate`). Free text could mislead users and the LLM (e.g. “Learn Rust”) without mapping text → requirements. The client must not read `LLM_API_KEY`.
- **Options considered:** always editable text; hide text entirely in static mode; gate editability on a server flag and force canned copy when off.
- **Choice:** `AIGoalEnabled()` true only when `ADVISOR_MODE=http` and `LLM_API_KEY` is set. Expose `aiGoalEnabled` and per–goal-type `defaultGoalText` on `GET /api/v1/meta`. When AI is off, `UpdateProfile` replaces `goalText` with the template sentence; welcome/profile disable the field and show fixed-template hint. LLM-derived requirements from free text deferred.
- **Why:** Honest UX: templates drive the plan offline; live mode unlocks the field for a future mapping step without exposing secrets.
- **Agent's role:** `env.go`, `meta.go`, `mutations.go`, `GoalTemplateText`, Angular welcome/profile + `api.ts`.
- **Commits:** `89ddbc7`
- **Looking back:** Extends D3; path/gap still template-driven until a follow-up maps text → `goal_requirements` when `aiGoalEnabled`. When `aiGoalEnabled` is false, welcome onboarding and Profile lock **goal type** to `project` (canonical “Build a production-ready Go HTTP API”) so users stay on the fullest demo template.

### D12. Advisor reorders limited to legal moves, with preview and accept guards

- **When:** post-D10 iteration
- **Area:** agent feature / planner / UI
- **Context:** HTTP advisor could propose reorders that violated hard prerequisites; Accept returned 400 (`skill 233 must come before 52`) while the UI still offered Accept and showed generic HTTP errors.
- **Options considered:** loosen graph edges; accept-only validation; compute legal reorders server-side, constrain the model, preview simulated path, revalidate on accept.
- **Choice:** `LegalReorderMoves` enumerates prerequisite-safe moves. If none, pending proposal has no actions and bridge text *Your current order already respects the prerequisites.* Otherwise the model picks one listed move; server simulates, stores `title`, `before`, `after`, `pathKeys`; UI shows preview and hides Accept when empty. Accept checks `pathKeys` fingerprint and maps `OrderViolationError` to skill names; client unwraps JSON error bodies for 4xx.
- **Why:** Advisor suggestions must be applicable before Accept; extends D6 (constrained agent) and D10 (honored order) without weakening D4 prerequisites.
- **Agent's role:** `reorder_moves.go`, `advisor_finalize.go`, `service.go` / `http.go`, `AcceptAdvisor`, `api-client.service.ts`, advisor page.
- **Commits:** `89ddbc7`, `904f6a4`
- **Looking back:** Waive proposals still supported (e.g. static demo). One reorder per request in HTTP mode; illegal model output is dropped at finalize. `904f6a4` treats prerequisite-OK results as ephemeral info only (no persist, dismiss via OK or leaving the route); that commit has no `Decision: D12` trailer—link is via this log only.

### D13. BeyondStack visual redesign and shell UX

- **When:** post-D12 iteration
- **Area:** UI
- **Context:** Hackathon SPA needed a cohesive product skin (reference BeyondStack layout), readable dark rail, workspace cards on all sections, and stable shell routing after a blank-app regression.
- **Options considered:** tweak azure-blue Material only; Tailwind rewrite; custom SCSS tokens on top of Material 19.
- **Choice:** Custom theme (`theme.scss`, Inter), shared `workspace-card` patterns in `styles.scss`, redesigned Overview/Gap/Path/Progress/Advisor/Profile pages. Shell: dark sidenav, breadcrumb header with path pill and account menu (icons); **Skill profile** link in account menu rather than main rail; demo reset confirmation dialog; lifecycle-safe breadcrumb titles (`NavigationEnd` + optional child snapshot). Retain responsive `over` sidenav on handset.
- **Why:** Match demo narrative and information architecture without abandoning Material forms, dialogs, and lists.
- **Agent's role:** Angular layout/pages/styles; `shell.component.spec.ts` for route title and breakpoint drawer behavior.
- **Commits:** `ba576f6`
- **Looking back:** Shell padding and nav label contrast tuned after first pass. Rendering outage was eager route-title lookup before child snapshot existed—not an API failure. Logout and demo reset removed from sidenav footer (account menu only); Advisor hosts simulate-failure demo control (D15).

### D14. Dashboard and gap API parity for the redesign

- **When:** post-D12 iteration
- **Area:** data / API / UI
- **Context:** Redesigned UI expected richer dashboard payload (at-target vs gap skills, waived list, plan timeline, per-step tasks) and gap actions aligned with store mutations.
- **Options considered:** compute extras only in Angular; extend `/api/v1/dashboard` and gap endpoints; LLM-generated step copy.
- **Choice:** `learning.EffectiveTargets` for planner/gap; upsert user requirement rows with optional `targetLevel`; waive/restore by `skillKey` and `DELETE /api/v1/gap/waivers`. Dashboard adds `atTarget`, `waivedSkills`, `planHistory`, and `task` on path steps from embedded `skill_tasks.json`. `plan_change_events` table (cap 50) with messages appended on mutations via `plan_log.go`. Profile custom skills: store upsert/delete by key.
- **Why:** Deterministic, demo-safe data for all redesigned surfaces without new LLM dependencies.
- **Agent's role:** Go store/migrations/app/api + Angular `api.ts` / section components.
- **Commits:** `ba576f6`
- **Looking back:** Extends D3 and D5. Existing DBs may need demo reset after migrations; duplicate custom vs graph skill rows in UI is a known hardening follow-up.

### D15. In-app advisor failure simulation and recovery UX

- **When:** post-D13 iteration
- **Area:** agent feature / UI / API
- **Context:** D6’s `ADVISOR_MODE=demo_fail` proves 503 handling but requires restarting the server. Judges need a one-click failure from the Advisor page while keeping the normal advisor mode for success paths. Failures must not persist partial proposals.
- **Options considered:** client-only fake error; env-only `demo_fail`; server flag on `POST /advisor/request` that calls the real HTTP client against the local `/v1` 503 stub.
- **Choice:** Optional `simulateFailure` on `POST /api/v1/advisor/request`; `AdvisorSimulateV1Base` points at the process-local OpenAI-compatible root. On simulate, run `HTTPAdvisor.Advise` and return **503** with `AdvisorErrMessage` (path unchanged, no `advisor_proposals` row). Angular “Demo controls” button calls `requestAdvisor(true)` and shows a dedicated unavailable state with retry and link to Path. Integration test `TestAdvisorRequestSimulateFailure503`.
- **Why:** Demonstrates real adapter failure and safe degradation from the product UI, not only from env docs.
- **Agent's role:** `service.go`, `handlers.go`, `json.go`, `cmd/server/main.go`, `api_test.go`, advisor component + `api-client.service.ts`.
- **Commits:** `fdc2c7e`
- **Looking back:** Extends D6; normal “Request advice” errors still snackbar-only—only simulate drives the full unavailable card. Could unify later.

### D16. One profile row per email (client-sent profile id)

- **When:** post-D15 iteration
- **Area:** data / API / UI
- **Context:** D9 registered emails but every user still read and mutated the same demo SQLite profile via a process-wide `API.ProfileID`. Multi-user demos and real accounts needed isolated skills, gap, path, and proposals without adding JWT or login cookies.
- **Options considered:** server session mapping email → profile; profile switcher UI; client sends `X-Profile-Id` with existing CSRF cookie.
- **Choice:** `accounts.profile_id` FK; register creates a starter profile + link; demo account links to seeded profile. Auth returns `{ email, profileId }`; Angular stores both in `gbys.account` and sends `X-Profile-Id` on profile-scoped routes. Handlers resolve id from header (400 if missing/unknown). Removed global `API.ProfileID`. Demo account row uses `profile_id NULL` until seed/backfill so `EnsureDemoProfile` stays rich.
- **Why:** Schema already keyed learning data by `profile_id`; minimal auth change keeps email gate + CSRF only.
- **Agent's role:** `accounts_profiles.go`, `profileid.go`, auth/dashboard handlers, Angular interceptor + guards, isolation API tests.
- **Commits:** `e9f21ca`
- **Looking back:** `localStorage` no longer overlays profile fields on the dashboard—server profile for that id is source of truth. After demo reset, client must adopt new `profileId` from the response.

### D17. `profiles.is_demo` gates demo-only UI and reset

- **When:** post-D16 iteration
- **Area:** data / API / UI
- **Context:** `meta.demoResetEnabled` (env `DEMO_RESET`) showed “Reset demo data” for every logged-in user, including personal accounts on D16 profiles.
- **Options considered:** gate on `demo@demo.com` email in the client; per-profile flag; remove reset from UI entirely.
- **Choice:** `profiles.is_demo` (JSON `profile.isDemo`), set on seed/reset, backfilled for demo account’s profile. UI uses `showDemoFeatures(meta, profile)` = env flag **and** `isDemo`. `POST /demo/reset` requires demo profile id (403 otherwise). Removed `demoResetEnabled` from dashboard JSON (stays on meta). Skill profile shows “Demo profile” tag; Advisor demo controls use the same gate.
- **Why:** Demo wipe is profile-scoped intent, not “anyone while server allows reset.”
- **Agent's role:** store migration/backfill, `ProfileIsDemo`, dashboard DTO, shell/profile/advisor Angular, API tests.
- **Commits:** `e9f21ca`
- **Looking back:** Env kill switch unchanged. Non-demo users never see reset even when `DEMO_RESET` is on.

### D18. Advisor actionable proposal card via normalized view model

- **When:** post-D16 iteration
- **Area:** UI
- **Context:** D12 stored `title`, `before`, `after`, and bridge notes on pending proposals, but the Advisor card often rendered only “Proposed change” and buttons—`profileSkills: null` could break the template via `experienceSummary`, and brittle `@if` chains hid preview content.
- **Options considered:** fix CSS only; camelCase API rename; normalize payload at dashboard ingest + dedicated proposal view model in the component.
- **Choice:** `normalizeDashboard()` coerces `profileSkills` to `[]` and pending proposal aliases; `buildProposalView()` drives workspace-card header, `advisor-notice` bridge text, before/after columns, and rationale lines. Go dashboard emits `profileSkills: []` not `null`.
- **Why:** Reliable D12 preview in the UI regardless of empty skills or snake_case payload fields.
- **Agent's role:** `advisor-proposal.ts`, advisor template/SCSS, `dashboard.go` + component specs.
- **Commits:** `e9f21ca`
- **Looking back:** Extends D12/D13 workspace patterns; accept/dismiss unchanged.

### D19. Flag-gated AI per-profile skill graph

- **When:** post-D18 iteration
- **Area:** data / agent feature / UI
- **Context:** Hackathon demo must stay on embedded `skills.json` and `DefaultPrerequisites`; product direction needs LLM-generated goal graphs, trusted self-reported skills, and prerequisites stored per profile.
- **Options considered:** remap AI skills onto global graph ids; synthetic graph ids inside the planner; custom `c:` keys with optional `CustomPrereqs` on `PlanInput`.
- **Choice:** `AI_POWERED_GRAPH` env (default off) exposes `aiPoweredGraph` on meta. When on, welcome adds a skills step (LLM suggest chips + free-text level/years). `POST /graph/suggest` and `/graph/commit` persist `custom_skills`, `goal_requirements`, `skill_prerequisites`, and `profile_skills` claims; `profiles.use_ai_graph` selects `CustomPrereqs` in the planner. No verification of claimed levels. Demo account and flag-off path unchanged.
- **Why:** Isolates dynamic graphs from the seeded Go HTTP demo; API keys stay server-side; failures do not apply partial graphs.
- **Agent's role:** store migration, advisor graph client, planner `CustomPrereqs`, Angular welcome/profile/gap adjustments.
- **Commits:** `350d601`
- **Looking back:** Advisor reorders remain graph-id-only (AI paths use informational “order already respects prerequisites”). Could extend waive/reorder to custom keys later.

### D20. Validate free-text goals with OpenAI Decisions (AI graph mode)

- **When:** post-D19 iteration
- **Area:** agent feature / data / UI
- **Context:** With `AI_POWERED_GRAPH` on, "Describe your goal" fed straight into graph generation, so gibberish or off-topic text (outside role / project / new stack) produced a nonsense skill graph.
- **Options considered:** chat-completion classifier with JSON output; Jev (`jevai.net`, decision-optimised model); OpenAI Decisions API (typed predicate / choice / score answers).
- **Choice:** Cheap rule checks first (length, letters, real words, no URLs/code), then one OpenAI Decisions request: predicate `is_learning_goal`, choice `goal_type` (role / project / new_stack / other), score `specificity`. Fixed thresholds map answers to ok / vague / rejected / mismatch with server-written messages. Behind an `advisor.Decider` interface (`DECISIONS_PROVIDER`). Results cached in `goal_validations` by hash of goal type + normalised text. `POST /api/v1/goal/validate`; `/graph/suggest` and AI-graph profile goal edits enforce it server-side (422). Backend errors fail closed (503).
- **Why:** Typed answers with probabilities are cheaper and easier to threshold than parsing free-form LLM output. Jev's API, data-retention terms and operator were undocumented at decision time.
- **Agent's role:** Claude Code: `internal/advisor/decide.go`, `internal/app/goal_validate.go`, store table, handlers, welcome step UI, tests with a fake decider.
- **Commits:** `d20dbe8`
- **Looking back:** Thresholds are starting values to tune on labelled examples. Decisions has no explanation field, so messages are fixed per outcome. A `JevDecider` can slot in once Jev publishes API docs and data terms. Welcome now commits the AI graph before saving the profile, so the validated goal text is stored instead of being replaced by the template sentence. The Decisions API requires `instructions` on every question, score included.

### D21. AI-generated lessons per path step

- **When:** post-D20 iteration
- **Area:** agent feature / data / UI
- **Context:** AI-graph users had a path of skills but nothing to learn from inside the app. Generation is slow (~20–60s) and model output can be malformed.
- **Options considered:** generate lessons for the whole path at once; generate per step on demand; stream lessons one by one.
- **Choice:** On-demand per step. `lesson_sets` (one per profile + skill key, status generating / ready / failed) and `lessons`. `POST /learn/{skillKey}/lessons/generate` claims the set (409 if running or already done without `replace`; stuck runs expire after 180s), calls chat completions with JSON output, validates 2–8 lessons (title, 200–12,000 character Markdown body, no `<script>`, minutes clamped 5–60), then saves in one transaction. A failed run saves nothing and keeps earlier lessons. Gated on the flag and `profiles.use_ai_graph` (403). The handler extends its write deadline past the server's 30s `WriteTimeout`. The Angular page renders lesson Markdown with a small escape-first renderer instead of adding a dependency.
- **Why:** Per step keeps each call small and cheap, and users only pay for steps they open. Validation before an atomic save means a bad model response never leaves half a lesson set.
- **Agent's role:** Claude Code: `internal/advisor/lessons.go` (shared `chatJSON`), `internal/store/lessons.go`, `internal/app/learn.go`, `handlers_learn.go`, Angular learn page, path buttons, Markdown renderer, tests with a fake generator.
- **Commits:** `70a83b8`
- **Looking back:** Generation is synchronous; a background job with polling would survive page reloads better. Not yet rate limited (planned for Phase 4).

### D22. AI-generated HTML knowledge checks in a sandboxed iframe

- **When:** post-D21 iteration
- **Area:** agent feature / security / UI
- **Context:** Learners need a way to check a lesson. Letting the model generate the whole interactive widget (HTML + JS) gives varied quizzes and flashcards without a renderer per format, but it means running model-written code inside the app.
- **Options considered:** model returns quiz JSON and a fixed template renders it; model returns full HTML shown in a sandboxed iframe; render generated HTML directly in the page.
- **Choice:** Full HTML, never trusted. The server rejects (does not repair) output with absolute or protocol-relative URLs, external scripts, `link`/`iframe`/`form`/`object`/`base`, `@import`, non-`data:` CSS `url()`, network/storage APIs, dynamic imports and workers, `top`/`opener`/`parent` access, and navigation. It must call `gbysReport(score, total)`. One retry feeds the rejection reason back to the model. Accepted HTML gets an injected CSP (`default-src 'none'`, inline script/style only, `data:` images) and the `gbysReport` helper, then is stored in `knowledge_checks`. The SPA shows it in `<iframe sandbox="allow-scripts" [srcdoc]>` without `allow-same-origin`, so it runs in an opaque origin with no cookies, API or parent DOM access. The parent accepts `gbys-check-result` messages only when `event.source` is that iframe, validates the integers, and posts them to `/checks/{id}/attempts`.
- **Why:** The sandbox and CSP are the security boundary; the server checks are defence in depth plus a quality gate. Users get varied widgets while the app keeps control of scores and storage.
- **Agent's role:** Claude Code: `internal/advisor/checks.go`, `internal/app/checkhtml.go` and `checks.go`, store tables, handlers, Angular dialog, tests. Verified in a browser that a real generated quiz runs, its score is saved, and the parent cannot read the iframe document.
- **Commits:** (this commit)
- **Looking back:** In live runs `gpt-4o-mini` often skipped the score message until the injected `gbysReport` helper and the retry were added (then 6 of 6 passed first try). Widget quality varies: one quiz skipped answer feedback and showed a blank end screen. A Decisions-based quality check, or switching to JSON + a fixed template, are the next options. Regenerating lessons deletes their checks (cascade).

## Anything else

Decisions from D7 onward use “post-Dn iteration” in **When** because work continued after the official five-day hackathon window; the decisions and commit links are unchanged.

Known limitation: planner time estimates use fixed hours per level step, documented in `internal/learning/level.go`. Each email has its own profile row (D16); demo-only affordances require `profile.isDemo` (D17). Optional `AI_POWERED_GRAPH=1` enables per-profile LLM skill graphs and onboarding skills capture (D19); default off preserves the embedded demo graph.

Dev ergonomics: `npm run dev:api` sources `.env`; `go run ./cmd/server` loads `.env` via `cmd/server/dotenv.go` when present (see `.env.example`).

Gap UI: sections for below target, at target, skipped (waived), and goal requirements; waive/restore wired to API. Path lists steps with embedded tasks; next-step row uses background highlight only (inset accent removed). Progress shows plan history strings plus structural diff. Advisor uses redesigned workspace cards, D12 preview via D18 view model, and D15 failure recovery (demo controls when `isDemo`).

`POST /advisor/request` body may be omitted thanks to `decodeOptionalJSON`. Shell regression tests use a stub `BreakpointObserver` (headless Karma can still disconnect in some environments).