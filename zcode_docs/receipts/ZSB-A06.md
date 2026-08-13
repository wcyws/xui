# ZSB-A06 receipt — Markdown relative-link inventory

- **Issue:** <https://github.com/wcyws/xui/issues/279> · **Task:** `ZSB-A06` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
A Markdown-aware extractor scans `docs/**/*.md` from the frozen source base.
Fenced code blocks and inline code spans are skipped; escaped parentheses are
honoured, so none of them produce false links. Each result records source
file/line/column, raw target, resolved target and a classification.

## Fixture self-test
`tools/ZSB-A06/fixtures/cases.md` + self-test prove the rules.
- present_match (extracted == expected): **True**
- forbidden_clean (no fenced/inline false links): **True**
- escaped-paren destination resolved to literal `foo(bar).md`: **True**

## Counts
- scanned markdown files: 132
- total links: 275
- by kind: {'external': 211, 'relative': 64}
- missing relative targets: 1

## Artifacts
| links.json | `f5e18a1dda4a9f4a7aea91a1fcddee19d7c69adb98fa87f2d24a1f487f5c4acf` |
| links.tsv | `4176977c404c966e7e7fcdf74a56b291d423360e2cd830d035e0f0d77f54e2b2` |
| summary.json | `49c469099ac2ad1a4f1d99554a9e33d2ed6db55a8fe50498a79cb514d431fce9` |
| missing_relative.json | `212c6f53ebdda69f8453b26184b0afac5f0a6aaf1835461e133b115e9ffcc4ec` |

## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code and escaped parentheses are not false links.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=279 branch=zcode/ZSB-A06-md-link-inventory pr=<pending> head=<pending> blocked_by=none
```
