# AGENTS.md — command-crafter

Go CLI (`crafter`) built with Cobra. Stores commands in local SQLite (`~/.crafter/crafter.db` on Linux/macOS, `%APPDATA%/crafter/crafter.db` on Windows); scripts and templates live under the same config dir.

## Commands
- Test: `go test ./...`
- Build: `go build -o crafter .`
- Install: `make install`

## Layout
- `main.go` -> `cmd.Execute()`
- `cmd/` — Cobra commands (`root.go`, `create.go`, `delete.go`, `list.go`, `run.go`, `templates.go`)
- `internal/domain/` — `Command`, `CommandType`, domain errors
- `internal/storage/` — `Storage` interface and `SQLiteStorage` (`modernc.org/sqlite`)
- `internal/service/` — `CommandService` business logic
- `internal/executor/` — `ShellExecutor` (`shell`, `script`, `sequence`)
- `internal/logger/` — file + stderr logger

## Code Rules
- No comments inside functions, `const`, or `var` blocks. Doc comments only on exported types/functions when needed.
- Stdlib first; minimal dependencies and smallest working diff.
- Keep `Storage` interface clean; never type-assert concrete storage in `service`.

## Execution & Token Efficiency
- Read only files you plan to edit; use `offset`/`limit` on large files.
- Batch independent `read` or `edit` calls in one turn.
- Run `go test ./... && go build -o crafter .` once after edits instead of per-file.
- Use available skills (`asd-ste100` for machine-parsed prompts/errors) rather than reinventing rules.
