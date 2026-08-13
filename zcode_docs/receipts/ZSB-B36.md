# ZSB-B36 receipt — Structured-data shape manifest

- **Issue:** <https://github.com/wcyws/xui/issues/372> · **Task:** `ZSB-B36` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Tracked JSON/YAML/CSV files outside any `migrations/` directory are parsed
(json/csv stdlib; YAML via PyYAML, multi-document aware). For each file the
parser, sha256, byte size, top-level type and row/column or key/length counts
are recorded. Parse failures are explicit; no schema/contract validity is
claimed and contents are not dumped.

## Fixture self-test
- object/array/scalar JSON shapes: **True / True / True**
- CSV row/column counts: **True**
- YAML multi-document: **True (docs=2)**
- malformed-json error explicit: **True**

## Counts
- files: 21
- by parser: {'csv': 5, 'json': 9, 'yaml': 7}
- by top-level type: {'array': 3, 'object': 11, 'tabular': 5}
- parse failures: 2

## Artifacts
| manifest.json | `f908095b506cb66866af485d27e2bceb22778cab886960282039caa39f7ec8ce` |
| summary.json | `8e39cb788b9bca42fd9ec4f3c5143974d37cfc9c687129ed5f539ce174760df1` |
| manifest.tsv | `6f8de72fd0ce1b038ed6301afd1f43640987dde33cc153d4c26f774eee895e83` |

## Minimum proof
- Two runs byte-identical.
- Fixtures prove JSON/CSV/YAML shape extraction and explicit parse-failure handling.
- No source files modified (read-only via git cat-file).

```
ZCODE_STATUS state=codex-review issue=372 branch=zcode/ZSB-B36-structured-data-shape pr=<pending> head=<pending> blocked_by=none
```
