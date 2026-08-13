# ZSB-B25 receipt -- npm script command index

- **Issue:** <https://github.com/wcyws/xui/issues/365> . **Task:** `ZSB-B25` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Reads `web/package.json` scripts and `web/package-lock.json` bin metadata from
the frozen source base. Each script records its exact command and resolves the
first-level binaries it invokes against lockfile `packages[*].bin` (no install).
Shell operators `&&`, `||`, `;`, `|` split a command into segments; each
segment's leading token is the program. Cross-script refs (`npm run ...`) resolve
against this package.json script set; unresolvable tokens are recorded
explicitly as `unknown`.

## Counts
- scripts: 4
- program tokens: 5
- by kind: {'binary': 5}
- lockfile bins available: 14
- lockfileVersion: 3
- scripts with any unresolved token: 0

## Input hashes
| web/package.json | `fac1c7757558dac1dad4ef7d8f92db27820e154b08b71d9693d40f751dc28ef6` |
| web/package-lock.json | `c1d4c4fdc89c7e93fc29e41eed6e89eca4a9888a7a954ac07d7e45d61ab12c88` |

## Artifacts
| scripts.json | `223470c2904cba86a34d2b333a6edcb965560a78713e89f8a440a0a1cea315ed` |
| scripts.tsv | `4b38bf8e6e98c66dec0e439b6b7893cae15ee97b47eb140e8ec7fce248a6b7d3` |
| summary.json | `797a5e0ef3712bb9df9fbb17f43528fed62ada1a4478152c22411c3f89460e3e` |
| bin_index.json | `8266d44b58f1cff7b9ac6fdaf2ad66adfa598e979f0fcad85a364a0a4cb52ad4` |

## Minimum proof
- Every script records exact command and binary resolution (or explicit unknown).
- Source files unchanged (read-only extraction via `git archive`).
- Two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=365 branch=zcode/ZSB-B25-npm-script-index pr=<pending> head=<pending> blocked_by=none
```
