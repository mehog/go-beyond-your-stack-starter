# Agent configuration

This project was built with Cursor Agent (Composer) using this repository’s instructions and the Proxify starter kit.

## Conventions for agents

- Stack: Go 1.22+, `net/http`, `html/template`, SQLite (`modernc.org/sqlite`, no CGO).
- Keep deterministic learning logic in `internal/learning`; LLM calls stay in `internal/advisor`.
- Never commit secrets, `.env`, or `data/*.db`.
- Tag commits that implement work-log decisions with `Decision: Dn` trailers.
- Run `gofmt`, `go vet ./...`, and `go test ./...` before finishing a task.

## Useful commands

```bash
go run ./cmd/server
ADVISOR_MODE=demo_fail go run ./cmd/server   # demo LLM failure (503)
ADVISOR_MODE=http LLM_API_KEY=... go run ./cmd/server
```