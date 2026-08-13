# ZSB-A09 receipt — Index Reference license evidence

- **Issue:** <https://github.com/wcyws/xui/issues/282> · **Task:** `ZSB-A09` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Method
Per Reference: resolve default-branch HEAD, list git tree, record LICENSE/COPYING/NOTICE/UNLICENSE
files with exact commit / path / git blob SHA / GitHub URL. SPDX recorded only when the
literal `SPDX-License-Identifier:` tag appears. Query time: `2026-08-13T14:00:11Z`.

## Evidence (7/7 with a license file, 0 with explicit SPDX)
| repository | exact_commit | files | explicit_spdx |
|---|---|---|---|
| XTLS/Xray-core | `7d214f8b094f` | 1 | none |
| MHSanaei/3x-ui | `0a30a03cb754` | 2 | none |
| remnawave/panel | `a39e153c663c` | 1 | none |
| xeefei/X-Panel | `2448d1bcbe20` | 1 | none |
| XTLS/Xray-install | `e741a4f56d36` | 1 | none |
| go-acme/lego | `2a58c3522708` | 1 | none |
| bin456789/reinstall | `73fa468c42b4` | 1 | none |

## Artifacts
| file | sha-256 |
|---|---|
| license_evidence.json | `42579a9d56e21e0b7ed74ce56ac151331924869af70e5a383f8c6b217b87100c` |

## Minimum proof
- Each Reference records exact commit/path/blob-hash/URL; explicit SPDX only when present.
- Unknown never inferred; no legal conclusion; manifest not edited. Point-in-time snapshot.

```
ZCODE_STATUS state=codex-review issue=282 branch=zcode/ZSB-A09-ref-license-evidence pr=<pending> head=<pending> blocked_by=none
```
