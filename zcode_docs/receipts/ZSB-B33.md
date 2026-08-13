# ZSB-B33 receipt — GitHub reference reverse index

- **Issue:** <https://github.com/wcyws/xui/issues/373> · **Task:** `ZSB-B33` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
A Markdown-aware extractor scans `docs/**/*.md` from the frozen source base for
GitHub Issue / PR / commit references. Inline link destinations, reference
definitions and plain URLs yield `repository` / `kind` / `id`; bare 40-hex commit
SHAs are recorded with `repository=null` (never inferred). Fenced code blocks and
inline code spans are skipped. A SHA inside a commit URL is not double-counted.

## Fixture self-test
`tools/ZSB-B33/fixtures/cases.md` + self-test prove the rules.
- present_match (extracted == expected): **True**
- forbidden_clean (no fenced/inline false refs): **True**
- commit_url_not_double_counted: **True**

## Counts
- scanned markdown files: 138
- total mentions: 252
- distinct references (groups): 113
- by kind: {'commit': 2, 'issue': 153, 'pull': 97}
- by form: {'bare_sha': 2, 'md_link': 249, 'plain_url': 1}

## Artifacts
| refs.json | `511ddbf5aa71e37a89db1f6f9a3b3b8c78ac7a1b08ca13ab472e7d18125c7d2b` |
| reverse_index.json | `8820e410a18ea59b8ce8c4daa4e2f492c5e5bccfd5cbaacc6a7255410003b60e` |
| summary.json | `21af98aeb6b6969970d3a37654eaa122e21520f5ddc35e6cb3430ccbcc4ea268` |
| refs.tsv | `5c16eaa7c466a6ed10ad8ebcb359c0c9fbb5fea44045cf464fbba4f14ff9dd95` |

## Minimum proof
- Two runs byte-identical.
- Fixtures prove fenced/inline code refs and commit-URL double counting are avoided.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=373 branch=zcode/ZSB-B33-github-ref-reverse-index pr=<pending> head=<pending> blocked_by=none
```
