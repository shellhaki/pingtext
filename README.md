# pingtext

`pingtext` is a CLI that gives an AI coding agent the instructions to write `pingtext.md`, a customer-support knowledge file for a [Pingback](https://pingback.live) chatbot. You then upload `pingtext.md` (or paste its content) into Pingback.

`pingtext` calls no AI model, needs no API key, and sends nothing over the network.

## Install

```sh
go install github.com/shellhaki/pingtext@latest
```

Prebuilt binaries for macOS and Linux (amd64/arm64) are attached to each GitHub release.

## User flow

1. Run `pingtext` in your project. On a terminal, an interactive view opens with the instructions — press `c` to copy them to the clipboard.
2. Paste them into an agent that can read the project — Claude, Gemini, or any other coding agent.
3. The agent reads the project and writes `pingtext.md` in the project root.
4. Run `pingtext check` to scan `pingtext.md` for secrets and other things that should not be uploaded.
5. Upload `pingtext.md` to Pingback, or paste its content.

When the product changes, delete the old source in Pingback and repeat these steps. `pingtext` never updates your Pingback source automatically.

## Commands

### `pingtext`

On a terminal: interactive view with the instructions. Press `c` to copy, `q` to quit. When piped or when output is not a terminal, it copies to the clipboard and prints one line; if the clipboard is unavailable, it prints the instructions to stdout and explains on stderr.

| Flag | Behavior |
|---|---|
| `--print` | Print instructions to stdout only, so you can pipe them, e.g. `pingtext --print \| my-agent` |
| `--exclude <list>` | Comma-separated topics to leave out, e.g. `pingtext --exclude "billing,admin"`. Each item becomes a `- <topic>` line at the end of the "Never include" list. Spaces are trimmed, empty items and duplicates ignored |
| `--help` | Show help |
| `--version` | Show version |

Without `--print`, each excluded topic is appended when `--exclude` is given. With `--print`, output is the instructions only, safe to pipe.

### `pingtext check [file]`

Scans a file — `pingtext.md` by default — for secrets and other dangerous content. No network access, no AI calls.

```sh
pingtext check            # checks ./pingtext.md
pingtext check docs.md    # checks a specific file
```

Exit codes:

| Code | Meaning |
|---|---|
| `0` | Clean, or warnings only |
| `1` | Errors found — do not upload |
| `2` | File missing or unreadable |

Each finding is reported with a line number, rule name, and masked excerpt (first 4 characters, then `****`). Full secrets are never printed.

**Errors** (exit `1`):

- Private key blocks (`-----BEGIN ... PRIVATE KEY-----`)
- AWS access key IDs (`AKIA` + 16 characters)
- GitHub tokens, Stripe secret keys (`sk_live_…`, `sk_test_…`), Slack tokens (`xox…`), OpenAI-style keys (`sk-…`), and Google API keys (`AIza…`)
- JSON Web Tokens
- Connection strings containing a password (`postgres://`, `mysql://`, `mongodb://`, `redis://`, including `+srv` and `rediss` forms)
- Assignments to names containing `SECRET`, `TOKEN`, `PASSWORD`, or `API_KEY` with a literal value

**Warnings** (exit `0`):

- `localhost`, `.local`, `.internal`, and private IP addresses
- Paths containing `/admin` or `/internal`
- Source file paths such as `src/...`
- Files longer than 30,000 characters, or with more than 40 `##` sections

Placeholders such as `<your-token>`, `YOUR_API_KEY`, `xxxx`, and `...` are not errors. Bare variable names without a value are not errors either.

### A note about `check`

`check` catches **known patterns only**. It cannot judge whether the content is accurate, which facts the agent guessed, or whether a secret was obfuscated in a form the patterns do not recognise. Someone should still read the file before uploading it to Pingback.

## Development

Requirements: Go 1.24 or later.

```sh
go build ./...             # build
go test -race ./...        # tests
go vet ./...               # vet
gofmt -l .                 # formatting (empty output means clean)
```

Version is stamped at build time:

```sh
go build -ldflags "-X main.version=1.2.3" .
```

The limits of 40 sections and 30,000 characters live in `internal/config/config.go`. They are starting guesses — Pingback's way of splitting passages is not confirmed, so update them there when you learn more.

Specs and the implementation plan are in `specs/`.

## License

MIT
