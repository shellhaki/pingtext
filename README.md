# pingtext

`pingtext` is a skill that teaches an AI coding agent to write `pingtext.md` — the customer-support knowledge file that a [Pingback](https://pingback.live) chatbot reads to answer your users.

The agent already reads your project. The skill gives it the judgment: what to include, what to leave out, and how to structure the file so the chatbot answers well.

## Install

Paste this into any agent that can read your project (Muse, Gemini, or another coding agent):

> Install the pingtext skill from https://github.com/shellhaki/pingtext into this session: clone the repo, link `skills/pingtext/` into your skills directory, and load it into the current session. Then write `pingtext.md` for this project using that skill.

The agent installs the skill and loads it, then uses it to produce the file — and to keep the file current when things change.

## How it works

1. **Read the project.** The skill starts with what the product does and who it is for, then inventories every user-facing page, command, and task — with the exact button and menu labels a user sees.
2. **Draft sections.** One `##` per topic, each worded the way a user would ask and each complete on its own. Steps are numbered with expected results; plans, prices, and limits are tables; troubleshooting is symptom, cause, fix.
3. **Run the self-check.** The skill scans for secrets, internal leaks, guessed facts, and length: at most 40 sections and 30,000 characters, each section kept under ~500 characters so it stays one passage — Pingback's chunker packs short sections together and splits anything longer. That keeps the file inside Pingback's Starter limit of 5 sources and 50 passages.
4. **Write `pingtext.md`.** Anything the agent could not confirm is reported in the chat, never in the file.

## Updating when things change

Keep the skill loaded in your agent session. When the product changes, say so — the agent regenerates `pingtext.md` from scratch (never by reusing the old file), re-runs the self-check, replaces the file, and tells you what changed. Delete the old source in Pingback and upload the new file.

## What's inside

```
skills/pingtext/
  SKILL.md                    workflow, section contract, rules
  references/self-check.md    secret patterns, placeholders, structure checks
  references/examples.md      good and bad support sections
```

The skill is plain Markdown written for agents. It calls no AI model itself, needs no API key, and sends nothing over the network — the agent you already use does the writing.

## The format

One heading per question, self-contained sections, nothing a developer would recognise as the codebase:

```markdown
## How do I reset my password?

1. Go to **Settings**, then **Account**.
2. Under **Security**, click **Reset password**.
3. Enter your email address and click **Send reset link**.
4. Open the email and click the link, then set your new password.
   The link expires after 30 minutes.

You should see a confirmation message: "Your password has been reset."
```

## A note about change

The Go CLI that previously implemented this (releases v0.1.0–v0.1.3, with its `check` command) is preserved in git history and GitHub releases. The project is now skill-first: the skill carries the same rules as prose with grep patterns instead of binaries. Specs and the implementation plan are in `specs/`.

## License

MIT
