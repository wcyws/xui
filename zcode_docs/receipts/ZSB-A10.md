# ZSB-A10 receipt — Index direct-dependency NOTICE evidence

- **Issue:** <https://github.com/wcyws/xui/issues/283> · **Task:** `ZSB-A10` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Inputs (frozen source base)
- `go.mod` `57017f61a88feaaab8d08b1880d0cf35f55fb06cf42f208e2a6ec64171c3eeaf`
- `go.sum` `774c268ff622c6dcc469c7c019a54061c2c04de766d2634b6762c4fa4b551076`
- `web/package.json` `fac1c7757558dac1dad4ef7d8f92db27820e154b08b71d9693d40f751dc28ef6`
- `web/package-lock.json` `c1d4c4fdc89c7e93fc29e41eed6e89eca4a9888a7a954ac07d7e45d61ab12c88`

## License-evidence collection (per-field tuples, exact locked versions)
- Go module zips fetched from `proxy.golang.org` at the pinned version and
  verified against the frozen `go.sum` `h1:` dirhash before reading any file.
- Web tarballs fetched at the lockfile `resolved` URL and verified against the
  lockfile `integrity` (sha512) before reading any file.
- License file selected mechanically (alphabetically first license/copying/
  copyright/notice/patents file at the archive root). No legal or
  license-classification inference; on failure each field of
  {license_file_path, license_sha256, evidence_url} is the literal `unknown`.
- Full tuples: **5** of 5 rows;
  explicit-unknown rows: **0**.

## Direct dependencies
- Go (non-indirect requires): **2** — all locked in `go.sum`: **True**.
  - `golang.org/x/crypto v0.53.0` go_sum_locked=True
    license_file_path=LICENSE license_sha256=911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad evidence_url=https://proxy.golang.org/golang.org/x/crypto/@v/v0.53.0.zip
    fetch_status=ok verification={"computed": "h1:QZ4Muo8THX6CizN2vPPd5fBGHyogrdK9fG4wLPFUsto=", "expected": "h1:QZ4Muo8THX6CizN2vPPd5fBGHyogrdK9fG4wLPFUsto=", "match": true, "method": "go.sum h1 dirhash (golang.org/x/mod sumdb/dirhash Hash1)"}
  - `modernc.org/sqlite v1.54.0` go_sum_locked=True
    license_file_path=LICENSE license_sha256=c6fe05491a60ae13bcd223088d2705e36dede24e5587226231d2459ada5c4822 evidence_url=https://proxy.golang.org/modernc.org/sqlite/@v/v1.54.0.zip
    fetch_status=ok verification={"computed": "h1:JCxR4qwkJvOaqAoYcgDoO25Nc+ROg6EJ2LfBVzdrgog=", "expected": "h1:JCxR4qwkJvOaqAoYcgDoO25Nc+ROg6EJ2LfBVzdrgog=", "match": true, "method": "go.sum h1 dirhash (golang.org/x/mod sumdb/dirhash Hash1)"}
- Web (package.json dependencies): **3** — all resolved in lock: **True**.
  - `react` lock `18.3.1` (range `^18.3.1`)
    license_file_path=LICENSE license_sha256=52412d7bc7ce4157ea628bbaacb8829e0a9cb3c58f57f99176126bc8cf2bfc85 evidence_url=https://registry.npmjs.org/react/-/react-18.3.1.tgz
    fetch_status=ok verification={"computed": "sha512-wS+hAgJShR0KhEvPJArfuPVN1+Hz1t0Y6n5jLrGQbkb4urgPE/0Rve+1kMB1v/oWgHgm4WIcV+i7F2pTVj+2iQ==", "expected": "sha512-wS+hAgJShR0KhEvPJArfuPVN1+Hz1t0Y6n5jLrGQbkb4urgPE/0Rve+1kMB1v/oWgHgm4WIcV+i7F2pTVj+2iQ==", "match": true, "method": "package-lock.json integrity (sha512)"} lockfile_license_metadata=MIT
  - `react-dom` lock `18.3.1` (range `^18.3.1`)
    license_file_path=LICENSE license_sha256=52412d7bc7ce4157ea628bbaacb8829e0a9cb3c58f57f99176126bc8cf2bfc85 evidence_url=https://registry.npmjs.org/react-dom/-/react-dom-18.3.1.tgz
    fetch_status=ok verification={"computed": "sha512-5m4nQKp+rZRb09LNH59GM4BxTh9251/ylbKIbpe7TpGxfJ+9kv6BLkLBXIjjspbgbnIBNqlI23tRnTWT0snUIw==", "expected": "sha512-5m4nQKp+rZRb09LNH59GM4BxTh9251/ylbKIbpe7TpGxfJ+9kv6BLkLBXIjjspbgbnIBNqlI23tRnTWT0snUIw==", "match": true, "method": "package-lock.json integrity (sha512)"} lockfile_license_metadata=MIT
  - `react-router-dom` lock `6.30.4` (range `^6.28.0`)
    license_file_path=LICENSE.md license_sha256=77c9ee6a9c5d5782fb0c50b50d101189116314c14f7df0a1b0d385fc96a7ba49 evidence_url=https://registry.npmjs.org/react-router-dom/-/react-router-dom-6.30.4.tgz
    fetch_status=ok verification={"computed": "sha512-q4HvNl+mmDdkS0g+MqiBZNteQJCuimWoOyHMy4T/RQLAn9Z29+E91QXRaxOujeMl2HTzRSS0KFPd7lxX3PjV0Q==", "expected": "sha512-q4HvNl+mmDdkS0g+MqiBZNteQJCuimWoOyHMy4T/RQLAn9Z29+E91QXRaxOujeMl2HTzRSS0KFPd7lxX3PjV0Q==", "match": true, "method": "package-lock.json integrity (sha512)"} lockfile_license_metadata=MIT

## Artifacts
| go_direct_deps.json | `1465797771249863a3810072ea7417d84d4e7d5def3124fa363952c9b95fb1f9` |
| web_direct_deps.json | `463fa22c7ed1b6648beed105dcb9592fad4d27df7efe7dcea03d4dcd2eee92c0` |
| summary.json | `a526b3aa3a24dd7c41833622f794821788839f89e7eabc6a6adaf33d4a0f062a` |

## Minimum proof
- Direct dependencies only; versions read from / verified against lock files.
- Every row carries a license-evidence tuple; each field is real fetched
  evidence at the exact locked version or the literal `unknown` (per-field,
  never one generic unknown). No legal inference; no audit/upgrade/production
  NOTICE.
- `collect` runs once (networked) and commits raw evidence + manifest under
  `zcode_docs/artifacts/ZSB-A10/license_evidence/`; `build` is offline and
  deterministic. Repeated `build` does not alter source (frozen inputs only)
  and byte-identically regenerates artifacts.

```
ZCODE_STATUS state=codex-review issue=283 branch=zcode/ZSB-A10-dep-notice-evidence pr=332 head=<pending> blocked_by=none
```
