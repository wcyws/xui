# ZSB-A11 receipt — Inventory Reference checkout readiness

- **Issue:** <https://github.com/wcyws/xui/issues/284> · **Task:** `ZSB-A11` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Method
Read-only Git commands on existing checkouts under `/work/xui/reference_projects/`;
absent checkouts emit a clone command and are never cloned. No reset/clean/checkout/delete.

## Rows (1 present, 6 absent)
| id | repository | state | head | detached | dirty | exact_pin |
|---|---|---|---|---|---|---|
| xray-core | XTLS/Xray-core | present | `5ca6f4b7d4dc` | True | False | True |
| 3x-ui | MHSanaei/3x-ui | absent | `` | None | None | None |
| remnawave | remnawave/panel | absent | `` | None | None | None |
| x-panel | xeefei/X-Panel | absent | `` | None | None | None |
| xray-install | XTLS/Xray-install | absent | `` | None | None | None |
| lego | go-acme/lego | absent | `` | None | None | None |
| reinstall | bin456789/reinstall | absent | `` | None | None | None |

## Artifacts
| file | sha-256 |
|---|---|
| checkout_readiness.json | `8a17b99862983c1f0947a47d52fd0033ac26f1128ca79ba4ef3d45dbcf46eac6` |

## Minimum proof
- One state row per Reference; existing checkouts inspected read-only; absent yields a command, not cloned.
- No reset/clean/delete. Deterministic given unchanged checkouts.

```
ZCODE_STATUS state=codex-review issue=284 branch=zcode/ZSB-A11-ref-checkout-readiness pr=<pending> head=<pending> blocked_by=none
```
