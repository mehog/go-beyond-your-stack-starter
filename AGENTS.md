# Agent configuration

This project was built with Cursor Agent (Composer) using this repository’s instructions and the Proxify starter kit. From D20 onward, Claude Code (Claude Opus) is also used.

## Conventions for agents

- **Backend:** Go 1.22+, `net/http` JSON API (`internal/api`), SQLite (`modernc.org/sqlite`, no CGO).
- **Frontend:** Angular 19 in `apps/web` (consumes `/api/v1` with session + `X-CSRF-Token`).
- Keep deterministic learning logic in `internal/learning`; LLM calls stay in `internal/advisor`.
- Use-cases and DTOs in `internal/app`; HTTP adapters in `internal/api` only.
- Never commit secrets, `.env`, or `data/*.db`.
- Tag commits that implement work-log decisions with `Decision: Dn` trailers.
- Before finishing a task: `gofmt`, `go vet ./...`, `go test ./...`; for UI changes `cd apps/web && npm run build`.

## Useful commands

```bash
go run ./cmd/server              # API on :8080; reads `.env` if present
npm run dev:api                  # sources `.env` then same (repo root)
npm run dev:web                  # Angular on :4200 (proxies /api)

ADVISOR_MODE=demo_fail go run ./cmd/server
ADVISOR_MODE=http LLM_API_KEY=... go run ./cmd/server
DEMO_RESET=0 go run ./cmd/server
```