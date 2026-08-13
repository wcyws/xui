# ZSB-A11 receipt — Inventory Reference checkout readiness

- **Issue:** <https://github.com/wcyws/xui/issues/284> · **Task:** `ZSB-A11` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Method
Read-only Git commands on existing checkouts under `/work/xui/reference_projects/`;
absent checkouts emit a copyable command that clones and detaches HEAD at the exact
recorded commit (`pinned_commit` preferred, else `verification.latest_seen_commit`) and
are never cloned by this tool. No reset/clean/checkout/delete.

## Rows (1 present, 6 absent)
| id | repository | state | head | detached | dirty | exact_pin | chosen_commit | via |
|---|---|---|---|---|---|---|---|---|
| xray-core | XTLS/Xray-core | present | `5ca6f4b7d4dc` | True | False | True | `5ca6f4b7d4dc` | pinned_commit |
| 3x-ui | MHSanaei/3x-ui | absent | `` | None | None | None | `3883882726b7` | latest_seen_commit |
| remnawave | remnawave/panel | absent | `` | None | None | None | `01ac1ca58fd2` | latest_seen_commit |
| x-panel | xeefei/X-Panel | absent | `` | None | None | None | `2448d1bcbe20` | latest_seen_commit |
| xray-install | XTLS/Xray-install | absent | `` | None | None | None | `e741a4f56d36` | latest_seen_commit |
| lego | go-acme/lego | absent | `` | None | None | None | `2a58c3522708` | latest_seen_commit |
| reinstall | bin456789/reinstall | absent | `` | None | None | None | `27dd00c0784b` | latest_seen_commit |

## Reproduction command source
`pinned_commit`: 1 ·
`latest_seen_commit`: 6 ·
`none`: 0.

## Artifacts
| file | sha-256 |
|---|---|
| checkout_readiness.json | `c53f4488f9a00c4510446e70cec486152801cb97029d9ddef7524c6308ad3b76` |

## Minimum proof
- One state row per Reference; existing checkouts inspected read-only.
- Absent checkouts emit a command that clones and detaches HEAD at the exact recorded commit
  (source recorded per row); never cloned by this tool.
- No reset/clean/delete. Deterministic given unchanged checkouts.

```
ZCODE_STATUS state=codex-review issue=284 branch=zcode/ZSB-A11-ref-checkout-readiness pr=<pending> head=<pending> blocked_by=none
```
