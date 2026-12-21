# PRD: Code submissions (`recreate submit`)

| | |
| --- | --- |
| Area | Pro / CLI / Learning site |
| Command | `recreate submit` |
| Pages | Project page → Your submissions; `/submission?id=…` |
| Status | Shipped (4308485) |
| Related | [Pro plans and billing](13-pro-plans-and-billing.md), [Progress sync](10-progress-sync.md) |

## Summary

Pro learners can save a snapshot of their project's code to their account, tagged with the
highest stage that project has passed. They can read it back on the site from any computer.

## Goals

- Keep a record of your solution at each milestone, without needing your own Git hosting.
- Send only the learner's own source files. Never build output, secrets in ignored files, or re:Create's internal files.
- The stage label must be trustworthy: it comes from synced progress, not from the client.

## Non-goals

- Public sharing or reviews of submissions (they're private to the owner).
- Re-running tests on the server.

## User stories

- As a Pro learner, I want to run one command to save my code for the stage I've passed.
- As a learner, I want to browse my past submissions on the project page and read the files.
- As a learner whose Pro ended, I still want to read what I submitted.

## Experience

```
$ recreate submit
Skipped assets/logo.png (not a text file)
Submitted stage 7: Expiry (4 files, including uncommitted changes).
  https://<site>/submission?id=Xy3…
```

- Not logged in: "submitting saves your code to your account. Run `recreate login` first".
- Free plan: "submitting your code is part of Pro. Get Pro at <site>/#pricing".
- Project never tested or synced: "Run `recreate test` first".

**Submission page**: a "Back to the project" link, "Stage 7 · Python", "Submitted <date> · 4 files ·
commit abc1234 plus uncommitted changes", then one expandable panel per file (the first one open)
showing the code.

**Project page**: a "Your submissions" box with up to 10 newest submissions.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| SUB-1 | Only Pro learners can submit, and the server decides. Free learners get a link to pricing | |
| SUB-2 | Before submitting, send any runs still waiting, so the server knows the latest passes | |
| SUB-3 | The stage recorded is the highest stage this project has passed on the server. If none, refuse with "Pass a stage with `recreate test` first, then submit it." | |
| SUB-4 | Files sent: those Git tracks plus new files Git doesn't ignore, excluding `recreate.toml` and `.recreate/` | It needs a Git repo, and says how to make one |
| SUB-5 | Skip, and list, files over 512 KB and files that aren't text | |
| SUB-6 | Limits: 500 files and 2 MB in total. Over the size limit, show the 5 biggest files | |
| SUB-7 | Record the current commit and whether there are uncommitted changes (ignoring `recreate.toml`, which changes on every pass) | |
| SUB-8 | At most 20 submissions per learner per hour | |
| SUB-9 | Submissions are private to their owner, both in the list and when read | |
| SUB-10 | Submissions stay readable after Pro ends | |
| SUB-11 | File paths must be relative and safe: no `..`, no leading `/`, at most 300 characters | |
| SUB-12 | Deleting the account deletes all submissions and their stored files | |
| SUB-13 | Code is shown as plain text, never run or rendered as HTML | |

## Edge cases

- The learner deleted a file but didn't commit it: it's left out without an error.
- Very large repos: the error suggests checking `.gitignore`.
- A slow network: submitting allows up to 2 minutes.

## Metrics

- Submissions per Pro learner, and submissions per stage.
