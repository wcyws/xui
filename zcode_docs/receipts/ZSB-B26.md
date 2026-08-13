# ZSB-B26 receipt -- npm dependency tree

- **Issue:** <https://github.com/wcyws/xui/issues/367> . **Task:** `ZSB-B26` . **Batch:** #339
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` -> `zcode/docs-mirror`

## Approach
Reads only `web/package-lock.json` (lockfileVersion 3). Nodes come
from the `packages` map (path, name, version, dev/optional, resolved, integrity).
Edges come from each package's `dependencies`/`devDependencies`/
`optionalDependencies`/`peerDependencies` maps and are resolved by a fixed
node_modules walk-up rule. No install, network, audit, licensing or
vulnerability work.

## Counts
- lockfileVersion: 3
- nodes: 121
- edges: 176 (resolved 169, unresolved 7)
- edges by type: {'dependencies': 101, 'devDependencies': 6, 'optionalDependencies': 51, 'peerDependencies': 18}
- nodes by depth: {0: 1, 1: 120}
- direct dependencies: 3; direct devDependencies: 6

## Input hashes
| web/package-lock.json | `c1d4c4fdc89c7e93fc29e41eed6e89eca4a9888a7a954ac07d7e45d61ab12c88` |

## Artifacts
| nodes.json | `bcc7779ace76972497a379bdf9fa23da82b69a244fbd92b1012a5678a06398f1` |
| edges.json | `5d8c544a6fe2f989a201b71d72a57cefc3635e182d5be2b48fa54a431fdc505d` |
| nodes.tsv | `b8dfb6f730972063874c7915bd488e9a2ed695325226d2bbf92a69a6bbbae783` |
| edges.tsv | `52deee1d03fa068a4def3bab61fe284f7ed0191d604513dc2e86a6f12a3e3764` |
| summary.json | `c8a7dbf296f422cf39bd971f99fa401046b46723e20e1976123fc146db7fd58a` |

## Minimum proof
- Records lockfile version, nodes, edges, resolved paths and versions.
- Unresolved edges recorded explicitly (resolved_path null).
- Source unchanged (read-only `git archive`); two runs byte-identical.

```
ZCODE_STATUS state=codex-review issue=367 branch=zcode/ZSB-B26-npm-dependency-tree pr=<pending> head=<pending> blocked_by=none
```
