# Contributing

Every change to this repository names whoever wrote it, whether a person or an AI tool. The owner can then credit, question or discount each contribution, and tell an independent review apart from the owner's own edits.

## The rule

- Changes reach `main` only through a pull request.
- Every commit message ends with a `Contributed-by:` line.
- Every pull request description has a `Contributed by:` line.
- A review arrives as its own file before any of it is folded into the design.

The **attribution** check fails a pull request that is missing either line. It confirms that a name is there, not that the name is true. Whoever opens the pull request vouches for it.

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

## Reviews

Save each review as `reviews/REVIEW-rev<N>-<name>.md` and start it with this header:

```text
Reviewer: <name>
Date: <YYYY-MM-DD>
Basis: <commit or revision reviewed>
```

Proposals from a review are folded into the design afterwards, in a pull request that also names the reviewer.

## Names and privacy

This repository is public, so anyone can read every name and address in it. A pseudonym is fine, and the owner keeps what it stands for in private records. Keep private details out entirely: no hostnames, addresses, credentials, raw logs or evidence locations.

## Earlier revisions

Commits made before this guide may not name their contributor. They are not rewritten. The owner's private records hold their attribution.
