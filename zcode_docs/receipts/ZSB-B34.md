# ZSB-B34 receipt — Worker and handoff document manifest

- **Issue:** <https://github.com/wcyws/xui/issues/374> · **Task:** `ZSB-B34` · **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Approach
Each `docs/pm/**/workers/*.md` brief is parsed mechanically for Function IDs,
GitHub issue/pull URLs, commit URLs, bare 40-hex SHAs, short SHA candidates
(UUIDs masked) and bare `#<n>` references. Full text is scanned because briefs
reference commits inside command examples. Kind is never inferred for bare
`#<n>`; lifecycle/completion is never inferred; missing fields stay empty.

## Fixture self-test
`tools/ZSB-B34/fixtures/cases.md` + self-test prove the rules.
- match (extracted == expected): **True**
- uuid_not_sha (UUID segment not indexed as SHA): **True**

## Counts
- worker docs: 52
- distinct function IDs indexed: 89
- aggregate mentions: {'function_ids': 217, 'issues': 81, 'pulls': 41, 'commits': 182, 'short_shas': 84, 'bare_hash_refs': 159}

## Artifacts
| manifest.json | `33ab9c62824fdb9cf1f331c08170f2e4f6f57a2938fa1aea5be9fcc082b5778f` |
| by_function.json | `23856231115dfc5838368e13a9ea7f6c807d80dea16873c0b9abf42596cf4839` |
| summary.json | `074e0f3c1819acbeee2583ff38e45885fab9338e6373431b7003cdfb7a56fd4f` |
| manifest.tsv | `5b7a3b15c0086974aa3d7c16d4033097ced543b9b7ac9dfbe0cd912215e19eca` |

## Minimum proof
- Two runs byte-identical.
- Fixture proves FID/issue/pull/commit/short-sha/bare-hash extraction and UUID masking.
- No docs files modified (read-only extraction from the source base).

```
ZCODE_STATUS state=codex-review issue=374 branch=zcode/ZSB-B34-worker-handoff-manifest pr=<pending> head=<pending> blocked_by=none
```
