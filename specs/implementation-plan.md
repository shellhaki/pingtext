# Implementation plan: pingtext

## Layout

```
go.mod                module pingtext, Go 1.24+
main.go               version stamp (-ldflags -X main.version), maps ExitError to exit codes
cmd/
  root.go             cobra root: default view/print/copy, --print, --exclude; ExitError type
  check.go            check [file]: scan, print findings, exit 1/2/0
  cmd_test.go         CLI exit-code tests (fresh command tree per test)
internal/
  config/config.go            limits: MaxChars=30000, MaxSections=40
  instructions/               instructions.txt (verbatim, PRD §5) + builder (//go:embed)
  check/check.go     line-based scanner: error + warning rules, masked excerpts
  clipboard/clipboard.go      atotto/clipboard wrapper
  tui/tui.go         Bubble Tea view: viewport of instructions, c copies, q quits
specs/                PRD + this plan
README.md             user flow, commands, known-patterns-only note
```

## CLI behavior

- `pingtext` — TTY: Bubble Tea view (title, scrollable instructions, `c` copy, `q` quit, status line). Non-TTY: copy to clipboard and print `Copied to clipboard. Paste it into your coding agent.`; if the clipboard fails, print instructions to stdout and explain on stderr.
- `pingtext --print` — instructions to stdout only, pipe-safe, no clipboard, no extra lines.
- `pingtext --exclude "<list>"` — split on `,`, trim, drop empties, dedupe (case-sensitive, first wins), append `- <item>` at the end of "Never include". Example: `"billing, admin,,billing"` → exactly two lines.
- `pingtext --help` / `--version` — standard text, exit 0. Unknown flags → usage on stderr, exit 2. Runtime errors print one `error:` line, no usage wall.
- `pingtext check [file]` — default `pingtext.md`. Missing/unreadable → stderr, exit 2. Errors present → findings on stdout, exit 1. Warnings only / clean → exit 0.

stdout/stderr discipline: program data on stdout, diagnostics on stderr. Every finding is `line N: severity [rule] excerpt` with excerpt = first 4 chars + `****`. No code writes a full secret anywhere.

## Check rules

Error rules (exit 1): `private-key`, `aws-access-key` (AKIA+16), `github-token`, `stripe-secret-key`, `slack-token`, `openai-api-key`, `google-api-key`, `jwt`, `connection-string` (password + `@` required; `+srv`/`rediss` covered), `secret-assignment` (name containing SECRET/TOKEN/PASSWORD/API_KEY, any case, with `=`/`:` and a literal value).

Warning rules (exit 0): `localhost`, `local-host`, `internal-host`, `private-ip` (10/8, 172.16/12, 192.168/16, 127/8 — host part bounded to 64 chars so long lines stay fast), `admin-path`, `internal-path`, `source-path`, `file-too-long` (>30,000), `too-many-sections` (>40, reported at line 1 with counts).

Placeholder suppression (before any error is reported): `<...>` values, `YOUR_API_KEY`, `xxxx`, `...`, empty/`null`/`undefined`, `$VAR`/`${VAR}`, `process.env.*`. Variable names without `=`/`:` never match.

## Config

`internal/config/config.go` exports `MaxChars` and `MaxSections`. Single file per PRD §8; constants, not env vars, so behavior is stable for support docs.

## Tests (stdlib `testing` + `-race`)

- `internal/instructions`: verbatim text, `ParseExclude("billing, admin,,billing")` → two items, exactly two appended lines in order, empty exclude returns template.
- `internal/check`: one passing + one failing case per error and warning rule; placeholders produce no errors; every formatted finding excludes the full secret; line numbers correct; at-limit file passes both size warnings.
- `cmd`: `--help`, `--version`, `--print` output, `--print --exclude` acceptance example, `check` exit codes 1/2/0 with masked output.

## Build / release

- `go build ./...`, `go vet ./...`, `go test -race ./...`, `gofmt -l .` (empty).
- Version: `go build -ldflags "-X main.version=1.2.3" .` (default `0.1.0`).
- Release: cross-compiled `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64` binaries attached to the GitHub release; `go install github.com/shellhaki/pingtext@latest` for Go users.

## Decisions where the PRD is silent

1. Stack is Go + Cobra + Bubble Tea (user choice), superseding PRD §3's TypeScript note. Distribution is GitHub release + `go install`, not npm.
2. Clipboard via `atotto/clipboard` (pbcopy/wl-copy/xclip/xsel/OSC) — no shell-out strings built from input.
3. `--exclude` dedupe is case-sensitive, first occurrence wins, order preserved.
4. Size warnings report at line 1 with counts in the excerpt.
5. Non-TTY without `--print`: clipboard first, fallback to printing the instructions.
