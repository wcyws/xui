# ZSB-A05 receipt — Cwd-independent source checksum runner

- **Issue:** <https://github.com/wcyws/xui/issues/278> · **Task:** `ZSB-A05` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Deliverable
`tools/ZSB-A05/checksum_runner.py` — verifies `docs/catalog/source_planning_v2.0.sha256` against
`docs/source/planning_v2.0/<name>` at the frozen source-base commit via `git show`. It reads
the working tree nowhere and writes nothing, so the manifest remains unchanged.

## Cwd-independence proof
- From repo root (`/work/xui`, repo auto-detected): exit 0 → `23/23 PASS (source-base eb893340322b, repo /work/xui)`.
- From a random temp cwd outside the repo (`--repo` explicit): exit 0 → `23/23 PASS (source-base eb893340322b, repo /work/xui)`.

Both runs report **23/23 PASS** against source base `eb893340322b`.

## Artifacts
| file | sha-256 |
|---|---|
| run_report.json | `bfb991d2e442e1b127e7ed519b046761ee3ada7c2887bb396319f92e3d56ab23` |

## Minimum proof
- **23/23 PASS** from both repo root and a random temporary cwd with the exact source base.
- Manifest only read, never modified.

```
ZCODE_STATUS state=codex-review issue=278 branch=zcode/ZSB-A05-checksum-runner pr=<pending> head=<pending> blocked_by=none
```
