# ZSB-A10 receipt — Index direct-dependency NOTICE evidence

- **Issue:** <https://github.com/wcyws/xui/issues/283> · **Task:** `ZSB-A10` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Inputs (frozen source base)
- `go.mod` `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf`
- `go.sum` `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076`
- `web/package.json` `fac1c7757558dac1dad4ef7d8f92db27820e154b08b71d9693d40f751dc28ef6`
- `web/package-lock.json` `c1d4c4fdc89c7e93fc29e41eed6e89eca4a9888a7a954ac07d7e45d61ab12c88`

## Direct dependencies
- Go (non-indirect requires): **2** — all locked in `go.sum`: **True**.
  - `golang.org/x/crypto v0.53.0` go_sum_locked=True license_evidence=unknown
  - `modernc.org/sqlite v1.54.0` go_sum_locked=True license_evidence=unknown
- Web (package.json dependencies): **3** — all resolved in lock: **True**.
  - `react` range `^18.3.1` -> lock `18.3.1`; license_metadata=MIT
  - `react-dom` range `^18.3.1` -> lock `18.3.1`; license_metadata=MIT
  - `react-router-dom` range `^6.28.0` -> lock `6.30.4`; license_metadata=MIT

## Artifacts
| go_direct_deps.json | `fa182499235c85c0eb737bac63ca89ef462918261f694b78ea686d8c7030583f` |
| web_direct_deps.json | `0611624285216fa41003e789d62fb7694049f9d15104973da9223880094ece3f` |
| summary.json | `e04977a2a7c22a7400704a6f845b483eda68e144a1b0255354c6be5baac6db15` |

## Minimum proof
- Direct dependencies only; versions read from / verified against lock files.
- License is raw metadata or `unknown` (never inferred); no audit/upgrade/production NOTICE.
- Repeated run does not alter source. Deterministic (all inputs frozen).

```
ZCODE_STATUS state=codex-review issue=283 branch=zcode/ZSB-A10-dep-notice-evidence pr=<pending> head=<pending> blocked_by=none
```
