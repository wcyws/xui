# ZSB-B06 receipt — Marker reverse index

- **Issue:** <https://github.com/wcyws/xui/issues/345> · **Task:** `ZSB-B06` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Pattern `\b(TODO|FIXME|XXX|NOTE)\b` (case-sensitive canonical markers on word
boundaries). The whole git-tracked tree at the frozen source base is scanned;
binary files (NUL-byte heuristic) are excluded. Every occurrence records
`{file, line, marker, context, context_sha256}`. Markers are never interpreted
as defects.

## Counts
- scanned text files: 348
- excluded binary files: 0
- total occurrences: 1
- by marker: {'TODO': 1, 'FIXME': 0, 'XXX': 0, 'NOTE': 0}

## Verification
- path allowlist pass: **True**
- JSON parse roundtrip pass: **True**
- fixture self-test pass: **True**

## Artifacts
| reverse_index.json | `588919779cbf92ae9da101a74fa56dde98be8f508b312521c9788e1282936e70` |
| summary.json | `7421217ebbbca49cee8cc94f2a3c8a97c6d743e70ce52a0e35bbc17f05a4a4b2` |
| binary_excluded.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| occurrences.tsv | `fb42a8e1d2202a81ea2ea6616bd96bc47cd6c421e41ea65045fc72da12b90622` |
| verification.json | `a591d80a2bbdbe433d976473d397994e4cff1e4ac6fa1b3d8dc066429a2d1012` |

## Minimum proof
- Two runs byte-identical; sorted, stable ordering.
- Binary files excluded; tokens recorded with file/line/context/raw-text hash.
- No source/docs files modified (read-only `git archive` of the source base).

```
ZCODE_STATUS state=codex-review issue=345 branch=zcode/ZSB-B06-marker-reverse-index pr=<pending> head=<pending> blocked_by=none
```
