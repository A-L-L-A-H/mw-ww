---
contract: "DOCUMENTATION_CONTRACT.md"
id: "AGENTS"
version: "1.0.0"
owner: "ww-team"
status: "implemented"
last_verified: "2026-12-07"
---
# AGENTS.md

mw-ww — Sovereign Disk Sweeper.

## Exec

| Key | Value |
|---|---|
| Mode | Autonomous. Zero micro-confirmations on safe tasks. |
| Repo | `A-L-L-A-H/mw-ww` · branch `main` |
| Stack | Go/Wails |
| Profile | ops |
| Loop | `DISCOVER → PLAN → AUDIT → IMPLEMENT → VERIFY → DOCUMENT → PUSH → EVOLVE` |

## Language Standards

- **gofmt**: `gofmt -w .`
- **go-vet**: `go vet ./...`
- **Dependency auditing**: `go mod tidy` + vulnerability scanning

## Commands

- `go run ./cmd/ww` — start the disk sweeper
- `go test ./...` — run all tests
- `go build ./...` — build the binary

## Documentation

- See `README.md` for service overview
- See `docs/` for deployment and operations guides

## Forbidden Patterns

- Root-level `frontend/` directory
- Root-level `backend/` directory
- Tests outside `tests/` directory
- Documentation outside `docs/` directory
