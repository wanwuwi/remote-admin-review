# Contributing

Every change to this repository names whoever wrote it, whether a person or an AI tool. The owner can then credit, question or discount each contribution, and tell an independent review apart from the owner's own edits.

## The rule

- Changes reach `main` only through a pull request.
- Every commit message ends with a `Contributed-by:` line.
- Every pull request description has a `Contributed by:` line.
- A change to the design opens as a draft pull request and is reviewed before it is merged.
- Each review is its own file in `reviews/`, added to the branch it reviews. Once merged, a review is never edited, moved or deleted.

The **attribution** check fails a pull request that is missing a name or whose review files break the rules in [reviews/README.md](reviews/README.md). It confirms that a name is there, not that the name is true. Whoever opens the pull request vouches for it.

## Commits

Put the line in the last paragraph of the commit message, after a blank line:

```text
Revision 8: fold in review proposals

Explain what changed and why.

Contributed-by: <name>
```

- Add one `Contributed-by:` line for each contributor.
- When you commit someone else's work, such as a review pasted from an AI tool, name them rather than yourself. You can also make them the commit's author with `git commit --author="<name> <address>"`.
- To credit a person on their GitHub profile as well, add `Co-authored-by: <name> <address>` with an address linked to their GitHub account. Their GitHub no-reply address keeps their real one private.
- When committing on the GitHub website, type the line into the extended description box.
- Merge commits are not checked.

## How a revision is reviewed

1. **Open a draft.** Push the revision to its own branch, such as `rev8-step1-decisions`, and open a draft pull request. GitHub will not merge a draft, so `main` keeps the last reviewed design.
2. **Send the request.** The owner sends each reviewer the request in [reviews/README.md](reviews/README.md), filled in with the pull request's diff link and the exact commit to review.
3. **Collect the reviews.** Each review is added to the same branch as `reviews/REVIEW-rev<N>-<name>.md`, starting with the header described there. A reviewer who cannot commit sends the review back, and the owner adds it unchanged, naming that reviewer in `Contributed-by:`.
4. **Decide.** The owner records a decision on each finding privately: accept with the correction, reject with a reason, or defer to a named risk owner with a review date. Accepted corrections are made on the same branch, in commits that name who wrote them.
5. **Merge.** When every finding has a decision, the owner marks the pull request ready for review and merges it.

A change that only touches process, such as this guide, needs no review round. It still goes through a normal pull request and the check.

## Names and privacy

This repository is public, so anyone can read every name and address in it. A pseudonym is fine, and the owner keeps what it stands for in private records. Keep private details out entirely: no hostnames, addresses, credentials, raw logs or evidence locations.

## Earlier revisions

Commits and reviews made before this guide may not follow it. They are not rewritten. The owner's private records hold their attribution.
