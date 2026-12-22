GOAL: Ship a Go + Bubble Tea CLI that gives agents instructions to write pingtext.md and scans it for secrets, per specs/PRD.md.

CRITERIA:
  1. `pingtext` (TTY) opens a Bubble Tea TUI copying the instructions; non-TTY prints instructions to stdout + note on stderr, exit 0.
  2. `pingtext --print --exclude "billing, admin,,billing"` prints instructions with exactly two appended lines (`- billing`, `- admin`), piped clean.
  3. `pingtext check` exits 1 on any error rule, 0 on warnings only/clean, 2 on missing file; findings show line, rule, masked excerpt; no full secret printed.
  4. `check` warns (exit 0) on localhost/.local/.internal/private IPs, /admin or /internal paths, src/... paths, >30,000 chars, >40 sections.
  5. Placeholders (`<your-token>`, `YOUR_API_KEY`, `xxxx`, `...`) and value-less names produce no errors.
  6. Tests cover every error and warning rule with a passing and failing case each; `go vet`, `gofmt`, `go test -race ./...` pass.
  7. GitHub repo created (shellhaki/pingtext) with description/topics, tagged v0.1.0 release with binaries, README install command works as written.
IMPLIED:
  - errors: bad flags → short error + usage on stderr, exit 2, no usage wall on runtime errors; missing/unreadable file → exit 2.
  - states: interactive TUI vs non-TTY pipe vs --print; clipboard failure → stdout fallback.
  - access: no auth, no network, no AI calls (PRD scope kept).
  - callers: none (new binary); distribution via GitHub release + `go install`.
  - limits: 30,000 chars / 40 sections in one config file.
  - concurrency: none.
ASSUMPTIONS:
  - SAFE: Go 1.24; cobra; bubbletea v1.3.11 + bubbles viewport; lipgloss; atotto/clipboard; version via `-ldflags -X main.version=`.
  - SAFE: `gh` CLI is authenticated for shellhaki (checked before repo create).
  - RISKY: TUI wording/layout (user-visible, restyle later — no separate ask: reversible).
UNKNOWNS → QUESTIONS: none.
OUT OF SCOPE: Calling AI models (any subscription/API-key generation), uploading to Pingback, accounts, web UI, auto-updates.
