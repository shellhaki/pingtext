# pingtext examples

## Good: a task section

```markdown
## How do I reset my password?

1. Go to **Settings**, then **Account**.
2. Under **Security**, click **Reset password**.
3. Enter your email address and click **Send reset link**.
4. Open the email and click the link, then set your new password.
   The link expires after 30 minutes.

You should see a confirmation message: "Your password has been reset."
If you do not receive the email within 10 minutes, check your spam folder.
If it still does not arrive, contact support (see "How do I contact a human?").
```

Note the exact labels, one task per section, an expected result, and a recovery branch.

## Bad: the same content

```markdown
## Password Stuff

You can change your password in settings. Maybe also check security options.
Reset links work through your email. Contact us if it does not work.
```

Note vague navigation, missing labels, no expected result, no expiry detail, and a dead-end recovery.

## Good: a plans section

```markdown
## What are the plans and their limits?

| Plan | Price | Workspaces | Storage | Support |
|---|---|---|---|---|
| Free | $0 | 1 | 1 GB | Community |
| Pro | $10/month | 10 | 100 GB | Email, 1 business day |
| Team | $30/month/user | Unlimited | 1 TB | Priority |

The Free plan cannot add a second workspace (see "Can I add another workspace?").
```

## Good: a troubleshooting section

```markdown
## Why do I see "Workspace not found"?

This appears when the workspace was deleted, or when you are signed into a different account than the one that owns it.

1. Go to **Settings** and check the email under **Account**.
2. If it is not the workspace owner's email, click **Sign out** and sign in with the correct account.
3. If it is the correct account, the workspace was deleted — only an owner of a deleted workspace can restore it, within 30 days.

Do not create a new workspace: you will lose access to the old files.
```

## Good: a command used by a developer tool

```markdown
## How do I check my file before uploading?

Run `pingtext check` from the project root. It checks `pingtext.md` by default.
Use `pingtext check path/to/file.md` for a different file.

- Exit code 0: the file is clean, or has warnings only.
- Exit code 1: errors were found. Do not upload yet — fix them first.
- Exit code 2: the file is missing or unreadable.

Each error is printed as `line N: error [rule] XXXX****` — the secret is masked, so the full value never appears in the output.
```

Note the variable name is given, the value is not.
