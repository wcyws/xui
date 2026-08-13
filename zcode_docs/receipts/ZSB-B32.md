# ZSB-B32 receipt - Markdown table inventory

- **Issue:** <https://github.com/wcyws/xui/issues/371> . **Task:** `ZSB-B32` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware scanner detects GFM tables in `docs/**/*.md` from the frozen
source base via the delimiter-row rule. Each table records source file,
start/end line, column count (from the delimiter), header cell texts, data-row
count, total row count and the sha256 of the verbatim table block. Fenced code
is skipped. Cell-count mismatches are recorded verbatim as parse failures
(`failures.json`); no cell padding/dropping and no interpretation of meaning.

## Counts
- scanned markdown files: 138
- tables: 808
- total data rows: 10065
- by column count: {2: 548, 3: 42, 4: 83, 5: 48, 6: 77, 7: 9, 8: 1}
- parse-failure rows (cell-count mismatch): 0
- scanned-md-list sha256: `32e89938822b2bd25bbcd0455ab31ab1076db22f16c5826957fa82e78a49e630`

## Fixture self-test
`tools/ZSB-B32/fixtures/cases.md` proves clean 2-col/3-col tables, escaped-pipe
cells, fenced pseudo-table skipping, dangling-delimiter non-detection and raw
recording of cell-count mismatches.
- self-test pass: **True**

## Artifacts
| tables.json | `9c9cc42471812a9b22b7d138a1c15b003ee776d6d384c1c72fb92b12ddafa28e` |
| tables.tsv | `2fdc14252eb82c4dee43e1d58d9bfb137f442b4cdbc91c987c6b861f1adf05d4` |
| failures.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| summary.json | `42956030ed177dfecb1f12d93574e925ae1e950d9b532ac20fae2173e47cf0b6` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- Parse failures recorded raw; no interpretation of table meaning.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=371 branch=zcode/ZSB-B32-markdown-table-inventory pr=<pending> head=<pending> blocked_by=none
```
