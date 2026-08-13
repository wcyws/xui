# ZSB-A08 receipt — Snapshot Reference remote commits

- **Issue:** <https://github.com/wcyws/xui/issues/281> · **Task:** `ZSB-A08` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Method
Read-only GitHub REST API queries (``gh api``) per Reference: default branch,
resolved default-branch HEAD commit + committer date. Query time: `2026-08-13T13:58:46Z`.

## Rows (7/7 complete, 0 unknown)
| repository | default_branch | resolved_commit | commit_date |
|---|---|---|---|
| XTLS/Xray-core | main | `7d214f8b094f75322fa3990f8aadad1c912f24f5` | 2026-08-12T08:38:01Z |
| MHSanaei/3x-ui | main | `0a30a03cb754c89a1b5af381abc2975939286634` | 2026-08-13T10:46:00Z |
| remnawave/panel | main | `a39e153c663cccd9b11357fd171016f778429cb9` | 2026-08-10T21:06:49Z |
| xeefei/X-Panel | main | `2448d1bcbe2056e3014a6fef38ad095755fd1dd2` | 2026-06-18T15:15:13Z |
| XTLS/Xray-install | main | `e741a4f56d368afbb9e5be3361b40c4552d3710d` | 2026-01-18T22:07:49Z |
| go-acme/lego | main | `2a58c3522708e4c7393a67be691bd0c3a16d8441` | 2026-08-03T10:16:16Z |
| bin456789/reinstall | main | `73fa468c42b4482ec3faa2f7a6483f4f83c39a72` | 2026-08-06T14:13:07Z |

## Artifacts
| file | sha-256 |
|---|---|
| remote_snapshot.json | `da550e427649b93c274cf861921083d698e9b14206320e2d8b9bfab0e312c28a` |

## Minimum proof
- 7/7 rows carry API commit evidence; any network failure is an explicit ``unknown``.
- No pin recommendation; no reference checkout mutation. Point-in-time snapshot.

```
ZCODE_STATUS state=codex-review issue=281 branch=zcode/ZSB-A08-ref-remote-snapshot pr=<pending> head=<pending> blocked_by=none
```
