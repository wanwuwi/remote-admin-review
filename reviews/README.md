# Reviews

Each file here is one reviewer's review of one revision. Reviews are records: once merged, a review is never edited, moved or deleted. A later review can supersede it instead. The process around them is in [CONTRIBUTING.md](../CONTRIBUTING.md#how-a-revision-is-reviewed).

## Name and header

Name the file `REVIEW-rev<N>-<name>.md`. `<N>` is the revision under review and `<name>` is the reviewer's name or pseudonym in lower case, with hyphens for spaces. Start the file with this header:

```yaml
---
reviewer: <name>
date: <YYYY-MM-DD>
basis: <commit reviewed, at least 7 characters of its hash>
verdict: <APPROVE, REVISE or REJECT>
---
```

- **reviewer** matches the name in the file name, so `reviewer: Neon` goes in `REVIEW-rev8-neon.md`.
- **basis** is the commit the reviewer actually read. A later push to the branch cannot then be mistaken for reviewed work.
- **verdict** is the reviewer's own conclusion: `APPROVE` to merge as it stands, `REVISE` to merge after corrections, `REJECT` to stop and rethink.

The attribution check fails a pull request whose review files break these rules, or that edits, moves or deletes a review already on `main`.

## What a review contains

Give each finding an ID, reusing the design's IDs where one already applies. For each, give the evidence, the consequence, the smallest correction and the tests that would prove it, and mark the ones that must be fixed before merging. Keep to the scope in the request. Decisions belong to the owner.

## Review request

The owner copies this, fills in the angle-bracket fields and sends it to each reviewer.

```text
Please review Revision <N> of the remote administration design, open as draft pull request #<PR>.

What changed: https://github.com/wanwuwi/remote-admin-review/pull/<PR>.diff
Files at the commit to review: https://github.com/wanwuwi/remote-admin-review/tree/<commit>
Review commit <commit>, even if the branch has moved on since.

In scope: <what to check>
Out of scope: <decisions already made, and anything not to reopen>

Reply with one review file named reviews/REVIEW-rev<N>-<your name>.md, starting with this header:

---
reviewer: <your name>
date: <YYYY-MM-DD>
basis: <commit>
verdict: APPROVE, REVISE or REJECT
---

Give each finding an ID, the evidence, the consequence, the smallest correction and the test IDs, and mark the must-fixes. If you commit the file yourself, add it to branch <branch> and end the commit message with "Contributed-by: <your name>". Do not merge, change other files or reopen the owner's decisions.
```
