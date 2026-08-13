# ZSB-B29 receipt - Markdown heading and anchor index

- **Issue:** <https://github.com/wcyws/xui/issues/369> . **Task:** `ZSB-B29` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware scanner reads every ATX heading in `docs/**/*.md` from the frozen
source base. Fenced code blocks are skipped and ATX closing `#` sequences are
stripped. Each heading records source file/line, level, raw line, the
inline-format-stripped text, and a GitHub-style anchor.

## Anchor algorithm
`github-slugger` reference: lower-case the heading text, delete the specials
character class, replace each whitespace char with one `-` (no collapsing).
Per-file numeric duplicate suffixes: first occurrence bare, then `-1`, `-2`, ...

## Fixture self-test
`tools/ZSB-B29/fixtures/cases.md` proves ASCII, CJK, punctuation removal,
inline code/link/emphasis stripping, trailing-hash stripping, fenced-code
skipping, `#NoSpace` non-heading skipping and per-file dedup (`-1`, `-2`).
- self-test pass: **True**

## Counts
- scanned markdown files: 138
- headings: 2409
- by level: {1: 331, 2: 1806, 3: 265, 4: 7}
- within-file duplicate anchors (received a numeric suffix): 397
- distinct rendered anchors total: 2026
- scanned-md-list sha256: `32e89938822b2bd25bbcd0455ab31ab1076db22f16c5826957fa82e78a49e630`

## Artifacts
| headings.json | `bc84e43427c2e524e1383deddfadca907d546aa6e394d931f1725381d4fb23b5` |
| headings.tsv | `05f4078c121be76e3fdfbec2726fe73d9e21c9750d3e440cc37d316968c301f5` |
| duplicates.json | `8705a569bac4d1df3becf41a38958955b706743a5b3cbb8fc8bd52405d7db8e5` |
| summary.json | `1b9c169a582a3e0f54b24b22b07a8d664028d1416723e4602b292f79e24678e4` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- Fixtures prove GitHub-style slug + per-file `-1,-2,...` dedup.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=369 branch=zcode/ZSB-B29-markdown-heading-anchor-index pr=<pending> head=<pending> blocked_by=none
```
