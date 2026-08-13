# ZSB-B30 receipt - External URL and domain index

- **Issue:** <https://github.com/wcyws/xui/issues/370> . **Task:** `ZSB-B30` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
A Markdown-aware extractor scans `docs/**/*.md` from the frozen source base for
external `http(s)://` URLs in inline link destinations, angle-bracket autolinks
and bare prose URLs. Fenced code and inline code spans are skipped. Each URL
records source file/line/column, kind, raw URL, scheme and host; ``domains.json``
aggregates occurrences and files per host. No network, DNS, security or
compliance checks are performed.

## Counts
- scanned markdown files: 138
- external URLs: 259
- distinct hosts: 4
- by kind: {'bare': 6, 'link': 253}
- by scheme: {'https': 259}
- top hosts: [('github.com', 254), ('pkg.go.dev', 3), ('www.sqlite.org', 1), ('xtls.github.io', 1)]
- scanned-md-list sha256: `32e89938822b2bd25bbcd0455ab31ab1076db22f16c5826957fa82e78a49e630`

## Fixture self-test
`tools/ZSB-B30/fixtures/cases.md` proves link/autolink/bare extraction, domain
aggregation, fenced+inline-code skipping, mailto/ftp exclusion and trailing-
punctuation stripping.
- self-test pass: **True**

## Artifacts
| urls.json | `0796a751c717d4adc692d19de08177e9c39f9284ecbd2b26b6fb35837fd60640` |
| urls.tsv | `ef2d161ffd990f77730f6f1fc32918037e834fb031cbf2172709268e8cb179fd` |
| domains.json | `97d1f726d7707255018382618c5d3c6b86e2b50a3bf14b6dc50fd77b70b491bb` |
| summary.json | `ab8d4c0b328f3503e91be48f3d372b49e95cadaa0191d8a37ddf1c68e1fb8780` |

## Minimum proof
- Two runs byte-identical (deterministic; no timestamps / absolute paths / env data).
- No network liveness / security / compliance checks (host via urlsplit only).
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=370 branch=zcode/ZSB-B30-external-url-domain-index pr=<pending> head=<pending> blocked_by=none
```
