CRITERIA → TESTS:
  1 → manual checks (TTY + pipe) + instruction-builder tests
  2 → instructions tests (exact appended lines) + CLI --print test
  3 → check tests: failing+passing case per error rule; CLI exit-code tests
  4 → check tests: failing+passing case per warning rule
  5 → check placeholder tests
  6 → `go vet ./...`, `gofmt -l .`, `go test -race ./...`
  7 → `gh repo create` + `gh release create` outputs; install command run from README verbatim
STEPS:
  1. module + config + instructions (embed + exclude) — files: go.mod, internal/config, internal/instructions — check: unit tests
  2. check scanner — files: internal/check — check: unit tests
  3. clipboard + cobra commands + main version stamp — files: internal/clipboard, cmd, main.go — check: --help, check exit codes
  4. Bubble Tea TUI (TTY only) — files: internal/tui — check: manual launch
  5. README + revise specs/implementation-plan.md (Go) + .gitignore — check: install command verbatim
  6. `gh repo create shellhaki/pingtext` (public, description, topics, push) — check: `gh repo view`
  7. tag v0.1.0, cross-build 4 binaries, `gh release create` — check: `gh release view v0.1.0`
  8. full gate + EVIDENCE.md — check: counts
RISKS:
  - Bubble Tea API drift: `go doc` pinned version before TUI code.
  - Regex backtracking on long lines: bound `\w-` runs; long-line case in tests.
  - Secret leak via error strings: only masked excerpts printed anywhere.
ROLLBACK: greenfield — delete files / `gh repo delete` before release.
DONE COMMANDS: `go build ./...`, `go vet ./...`, `go test -race ./...`, `gofmt -l .`
