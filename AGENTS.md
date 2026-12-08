# AGENTS.md — command-crafter

Go CLI (`crafter`) built with Cobra. Stores commands in local SQLite (`~/.crafter/crafter.db` on Linux/macOS, `%APPDATA%/crafter/crafter.db` on Windows); scripts and templates live under the same config dir.

## Commands
- Test: `go test ./...`
- Build: `go build -o crafter .`
- Install: `make install`

## Layout
- `main.go` -> `cmd.Execute()`
- `cmd/` — Cobra commands. `app.go` wires deps, `root.go` builds the tree, `register.go` adds dynamic commands, one file per verb
- `internal/domain/` — `Command`, `CommandType`, validation, domain errors
- `internal/paths/` — config dir, scripts, templates, bin paths
- `internal/storage/` — `CommandStore`/`ScriptStore`/`TemplateStore` interfaces, `SQLiteStorage` (DB in `storage.go`, files in `files.go`)
- `internal/service/` — `CommandService` business logic over narrow store interfaces
- `internal/executor/` — `ShellExecutor` (`shell`, `script`, `sequence`) + placeholder substitution
- `internal/tui/` — Bubble Tea program runner, theme, shared key handling, list rendering
- `internal/prompt/` — confirm model and create wizard (state / update / view split)
- `internal/editor/` — editor lookup, file opening, step parsing
- `internal/logger/` — file + stderr logger

## Code Rules
- No comments inside functions, `const`, or `var` blocks. No doc comments on obvious code.
- Stdlib first; minimal dependencies and smallest working diff.
- Keep `Storage` interface clean; never type-assert concrete storage in `service`.
- New UI code goes through `internal/tui` (runner, theme, keys); do not call `tea.NewProgram` or `lipgloss.NewStyle` outside it.

## Execution & Token Efficiency
- Read only files you plan to edit; use `offset`/`limit` on large files.
- Batch independent `read` or `edit` calls in one turn.
- Run `go test ./... && go build -o crafter .` once after edits instead of per-file.
- Use available skills (`asd-ste100` for machine-parsed prompts/errors) rather than reinventing rules.
