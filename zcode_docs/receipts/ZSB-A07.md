# ZSB-A07 receipt — Function-ID mention reverse index

- **Issue:** <https://github.com/wcyws/xui/issues/280> · **Task:** `ZSB-A07` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Token shape `(?<![A-Za-z0-9])([A-Z][0-9]{2}-F[0-9]{2})(?![A-Za-z0-9])`. Scanned docs/** text files + Go source comments
(`//`, `/* */`) from the frozen source base. Valid IDs (catalog membership) are
indexed with `{file,line,origin}`; shape-matching tokens not in the catalog are
listed separately as unknown. All 541 IDs are represented even when empty.

## Counts
- valid IDs: 541 (represented: 541, unmentioned: 0)
- unknown ID-shaped tokens: 0
- total mentions: 17852

## Artifacts
| reverse_index.json | `95389475b7c5cf39a36cbad7f446d138020cd26111da64a9c88397d1a73d4069` |
| unknown_tokens.json | `ca3d163bab055381827226140568f3bef7eaac187cebd76878e0b63e9e442356` |
| summary.json | `a2dfee72d4a6c22fb75d442e1437dd31a9f29702f4224662f44454652c6812e9` |
| reverse_index.tsv | `40870a3192a82189f410397186a014c51f1cc1f3f47b7e0039051c614e263ab1` |

## Minimum proof
- Two runs byte-identical; stable path/line ordering.
- All 541 IDs represented (even when empty); unknown tokens separate.
- Absence not interpreted as incompleteness.

```
ZCODE_STATUS state=codex-review issue=280 branch=zcode/ZSB-A07-fid-reverse-index pr=<pending> head=<pending> blocked_by=none
```
