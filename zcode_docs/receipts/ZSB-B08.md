# ZSB-B08 receipt — Main commit and PR map

- **Issue:** <https://github.com/wcyws/xui/issues/346> · **Task:** `ZSB-B08` · **Batch:** #339
- **Read-only source base / log anchor:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Input is the **frozen** first-parent git log anchored at the source-base commit
(`git log -z --first-parent ... f6f51dc66ed19dd08b32d64231741a7752e895d3`) — never the live `main` tip.
PR numbers are parsed mechanically from commit subjects only:

1. `^Merge pull request #(\d+)` -> `merge-pull-request`
2. `^Merge PR #(\d+)` -> `merge-pr`
3. trailing `(#(\d+))$` -> `squash-trailer`
4. otherwise -> `null` (explicit unknown)

Live GitHub API state is intentionally **not** consulted.

## Counts
- total commits: 220
- merge commits (>=2 parents): 153; non-merge: 67
- PR parsed: 142; PR unknown: 78
- distinct PRs: 142
- by source: {'merge-pull-request': 120, 'merge-pr': 4, 'squash-trailer': 18, 'unknown': 78}

## Verification
- path allowlist pass: **True**
- JSON parse roundtrip pass: **True**

## Artifacts
| commit_pr_map.json | `550fe2bf527ee36832ebb40f9adf695cbf559109285be829d5457bd46140f44c` |
| pr_to_commits.json | `66d8e9b2d3511ef0dfe3929fb834a7c95cb05a9a62d9c3c7d333cfc55d00b782` |
| summary.json | `18558d2d52aa58016f6943e53da800a2490757a5c5c695c5804f3ab947f859ce` |
| commit_pr_map.tsv | `6bdb72bd9a28f0464f6e158f79ee8dbacafe7cd6374cc1efdb34feb7c263a16a` |
| verification.json | `511f653eaa894600d2f3761f4edd64ba436437faf38c7b628159e82306daeee3` |

## Minimum proof
- Two runs byte-identical; frozen log anchor, stable ordering.
- PR mechanically parseable where the subject allows; otherwise explicit unknown.
- No live-state judgment; no main/docs/source modified.

```
ZCODE_STATUS state=codex-review issue=346 branch=zcode/ZSB-B08-main-commit-pr-map pr=<pending> head=<pending> blocked_by=none
```
