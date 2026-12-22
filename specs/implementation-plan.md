# Implementation plan: pingtext (skill-first)

## Model

The agent is the author. The skill (`skills/pingtext/`) supplies the judgment: what to include, what to leave out, and how to structure `pingtext.md` so a Pingback support chatbot answers well. No binaries, no API keys, no network calls from the skill itself.

## Install flow

1. The user pastes the repo into any agent that can read a project.
2. The agent clones `https://github.com/shellhaki/pingtext`, links `skills/pingtext/` into its skills directory, and loads it into the current session.
3. The agent writes `pingtext.md` in the project root using the skill.
4. The user uploads `pingtext.md` to Pingback, or pastes its content.

## Skill layout

```
skills/pingtext/
  SKILL.md                    frontmatter (name pingtext, activation description), workflow, section contract, never-include list, update mode
  references/self-check.md    secret patterns, placeholder rules, internal-leak checks, structure and accuracy checks (with grep snippets)
  references/examples.md      good and bad task, plans, troubleshooting, and developer-tool sections
```

## Authoring rules (the "very well" part)

- Inventory from code, not docs: pages, commands, tasks, exact labels, plans, limits, error strings, contact routes.
- One `##` per user question, each section self-contained; steps numbered with expected results; plans as tables; troubleshooting as symptom → cause → fix; no cross-section repetition.
- Never include secrets, PII, admin/internal paths, source paths, unreleased features. Name variables, never their values.
- Self-check before writing (secret scan + placeholders + structure + length + accuracy). Unconfirmed items reported in chat, never in the file.
- At most 40 sections and 30,000 characters — the same numbers that lived in the Go config, now stated in the skill. Pingback's docs (2026-12-22) confirm Starter is 5 sources / 50 passages. Pingback's chunker (confirmed 2026-12-23) splits a document along its headings into passages of up to ~600 characters: short sibling sections can pack into one passage, and a section over ~600 characters splits into several. "One section ≈ one passage" only holds while every section stays under ~500 characters — the skill and self-check now say that explicitly instead of leaving it to the agent's judgment. The self-check estimates passages per-section from length, not just a heading count, and still defers the exact number to Pingback's upload preview.

## Update flow

Regenerate from scratch (never reuse the old file), re-run the inventory and self-check, replace the file, summarize the diff for the user. When the product changes, the user deletes the old Pingback source and repeats the steps.

## Superseded

- `npx pingtext` / `go install` CLI (Cobra + Bubble Tea) — implemented in releases v0.1.0–v0.1.3; source remains in git history. Its check rules were ported into the skill as prose + grep patterns.
- The plan below (first draft, TypeScript) is kept only as history.

## History

- First draft: TypeScript/Node (March, abandoned before code).
- Second draft: Go CLI with Bubble Tea (v0.1.0–v0.1.3).
- Current: agent skill.
