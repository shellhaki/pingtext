# pingtext self-check

Run every check below against the finished `pingtext.md` before saying it is done. Fix anything that fails. A checklist you did not run is a checklist you did not pass.

## The file must not contain a secret

Scan for these patterns. Any match (except the placeholders in the next section) means the file is not finished:

- Private key blocks: `-----BEGIN ... PRIVATE KEY-----`
- AWS keys: `AKIA` followed by 16 characters
- GitHub tokens: `ghp_`, `gho_`, `ghu_`, `ghs_`, `ghr_` with a token-length body, `github_pat_...`
- Stripe secrets: `sk_live_...`, `sk_test_...`, `rk_live_...`, `rk_test_...`
- Slack tokens: `xoxp-...`, `xoxb-...`, `xoxa-...`, `xoxr-...`, `xoxs-...`
- OpenAI-style keys: `sk-` followed by a long run of characters
- Google API keys: `AIza` followed by 35 characters
- JWTs: three base64url parts starting with `eyJ`, separated by dots
- Connection strings with a password: `postgres://`, `mysql://`, `mongodb://` (and `mongodb+srv://`), `redis://` / `rediss://` with `:password@` inside
- Assignments with a literal value to names containing `SECRET`, `TOKEN`, `PASSWORD`, or `API_KEY`

Suggested grep (adjust to your tools):

```sh
rg -n 'BEGIN [A-Z ]*PRIVATE KEY|AKIA[0-9A-Z]{16}|eyJ[A-Za-z0-9_-]+\.eyJ' pingtext.md
rg -ni 'SECRET\s*[:=]\s*\S|TOKEN\s*[:=]\s*\S|PASSWORD\s*[:=]\s*\S|API_KEY\s*[:=]\s*\S' pingtext.md
rg -n '://[^/\s@]+:[^@\s]+@' pingtext.md
```

## Placeholders pass; literals do not

These values are documentation, not secrets:

- `<your-token>`, `<API_KEY>` — anything in angle brackets
- `YOUR_API_KEY`, `YOUR_...`, `xxxx`, `...`
- `$VAR`, `${VAR}`, `process.env.HOME`
- A bare variable name with no value (`API_TOKEN`, `SECRET`) — it names something, it does not hold it

Every other assigned value counts as a literal. If in doubt, remove the value and name the variable instead.

## Nothing internal leaks

- No `localhost`, `.local`, or `.internal` hosts, and no private IP addresses (`10.x`, `172.16–31.x`, `192.168.x`, `127.x`).
- No `/admin` or `/internal` paths.
- No source file paths (`src/...` or similar).

## Structure checks

- Every `##` heading is a question a user would ask.
- Each section can be read alone — no "as mentioned above", no section that only works next to another.
- Steps are numbered and end with the expected result ("you should see ...").
- Plans, prices, and limits are tables, not prose.
- No information appears twice in different sections.
- At most 40 sections and 30,000 characters. Count them; do not estimate.

## Passage budget (Starter plan)

Pingback's Starter plan allows 5 knowledge sources and 50 passages. `pingtext.md` is one file, so it is one source — passages are the binding limit.

Pingback chunks a document into passages of up to ~600 characters, splitting along headings: short sibling sections can pack into one passage together, and any section over ~600 characters splits into more than one, each copy repeating the heading as context. "Very long" has a concrete threshold — it's not a judgment call.

- For each `##` section, check its length including the heading line. Under ~500 characters: counts as (at most) one passage. Over ~600 characters: count `ceil(length / 520)` passages for it (520 leaves room for the ~80-character overlap between split pieces).
- Several adjacent short sections may collapse into fewer passages than their heading count — a reasonable estimate, not a guaranteed floor.
- Target at most about 40 passages total across the file, which fits the 50-passage cap with margin.
- If the estimate approaches 50, split any section over ~500 characters into separate user questions, or cut the least important topics.
- The preview at upload time shows the real passage count. Tell the user to check it there, and to use Test retrieval in Pingback to confirm the answers match the sections.

## Accuracy check

- Every fact traces to something you read in the project. Delete anything you cannot point at.
- Everything you guessed or could not confirm goes in your reply to the user, never in the file.
