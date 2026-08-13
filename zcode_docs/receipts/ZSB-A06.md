# ZSB-A06 receipt — Markdown relative-link inventory

- **Issue:** <https://github.com/wcyws/xui/issues/279> · **Task:** `ZSB-A06` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
A Markdown-aware extractor scans `docs/**/*.md` from the frozen source base.
Headings (ATX + Setext) are slugged GitHub-style with duplicate de-duplication
(`dup`, `dup-1`, ...). Inline `[text](dest)`, image, and reference-style links
(`[text][ref]`, `[text][]`, `[text]`) are resolved against `[ref]: dest`
definitions. Relative/pure anchors are validated against each target file's
heading set. Fenced code, inline code and escaped parentheses never produce
false links. Each result records source file/line/column, raw target, resolved
target and a classification, plus a `status` (ok/missing/ambiguous/external).

## Fixture self-test
`tools/ZSB-A06/fixtures/cases.md` + self-test prove the rules.
- present_match (inline+ref dests == expected): **True**
- forbidden_clean (no fenced/inline false links): **True**
- escaped_paren destination resolved to literal `foo(bar).md`: **True**
- slugs_match (headings incl. duplicate dedup): **True**
- dup_dedup_ok (`dup-heading` + `dup-heading-1`): **True**
- anchor_resolves (`#some-section` -> heading): **True**
- dangling_refs reported: **1** · ambiguous_refs reported: **1**

## Counts
- scanned markdown files: 132
- anchor headings indexed: 2376
- total links: 275
- by kind: {'external': 211, 'relative': 64}
- by style: {'inline': 275}
- by status: {'external': 211, 'missing': 1, 'ok': 63}
- missing targets: 1
- ambiguous targets: 0

## Artifacts
| links.json | `2d12d9e43b996e7f5d06cb6faefaa5b03286b22fa4ff8ab397ba870d2f8104b3` |
| links.tsv | `d4a81a3e4ba454ffd4b8e2043e7a355ec33352a6047dcf1689e6a806c342c7b8` |
| summary.json | `e66786f8c9bdc0f1c3b9808d803c8ea26cca4754aac818852c0614f53ba7ba94` |
| missing.json | `24c0edb6322b6481ee8613d52bd7ad4f675320f71c13e14491069cd70b99418d` |
| ambiguous.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |

## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code and escaped parentheses are not false links.
- Headings/anchors resolved GitHub-style with duplicate de-duplication.
- Reference-style links included; missing/ambiguous targets reported mechanically.
- Generated TSV passes `git diff --check` (no trailing whitespace).
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=279 branch=zcode/ZSB-A06-md-link-inventory pr=<pending> head=<pending> blocked_by=none
```
