# ZSB-B19 — Go module dependency graph

- **Task:** `ZSB-B19` (Issue #359)
- **Read-only source base:** `f6f51dc66ed19dd08b32d64231741a7752e895d3`

## Root module

- module: `github.com/wcyws/xui`
- go directive: `1.25.0`
- go.mod blob sha1: `76cdcbd3e4c3633ccb6d10cd93fea1f218666169`

## go.sum anchor

- blob sha1: `0aacdab14534f51600c6d4619ff12883706a9a44`
- lines: 53
- distinct module@version entries: 53

## Direct dependencies (2, from go.mod)

| path | version |
|---|---|
| `golang.org/x/crypto` | `v0.53.0` |
| `modernc.org/sqlite` | `v1.54.0` |

## Indirect dependencies declared in go.mod (9)

| path | version |
|---|---|
| `github.com/dustin/go-humanize` | `v1.0.1` |
| `github.com/google/uuid` | `v1.6.0` |
| `github.com/mattn/go-isatty` | `v0.0.20` |
| `github.com/ncruces/go-strftime` | `v1.0.0` |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` |
| `golang.org/x/sys` | `v0.46.0` |
| `modernc.org/libc` | `v1.74.1` |
| `modernc.org/mathutil` | `v1.7.1` |
| `modernc.org/memory` | `v1.11.0` |

## Replace directives

(none)

## Exclude directives

(none)

## Full resolved module graph (30, `go list -m -json all`)

Only environment-independent fields are recorded (Path, Version, Time, Indirect, Main, GoVersion, Sum). `Dir`/`GoMod`/`GoModSum` cache paths are deliberately excluded for determinism.

| path | version | main | indirect | go | sum |
|---|---|---|---|---|---|
| `github.com/dustin/go-humanize` | `v1.0.1` |   | yes | `1.16` | `h1:GzkhY7T5VNhEkwH0…` |
| `github.com/google/pprof` | `v0.0.0-20250317173921-a4b03ec1a45e` |   | yes | `1.23` | `h1:ijClszYn+mADRFY1…` |
| `github.com/google/uuid` | `v1.6.0` |   | yes | `` | `h1:NIvaJDMOsjHA8n1j…` |
| `github.com/hashicorp/golang-lru/v2` | `v2.0.7` |   | yes | `1.18` | `h1:a+bsQ5rvGLjzHuww…` |
| `github.com/mattn/go-isatty` | `v0.0.20` |   | yes | `1.15` | `h1:xfD0iDuEKnDkl03q…` |
| `github.com/ncruces/go-strftime` | `v1.0.0` |   | yes | `1.17` | `h1:HMFp8mLCTPp341M/…` |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` |   | yes | `1.12` | `h1:W09IVJc94icq4NjY…` |
| `github.com/wcyws/xui` | `` | yes |   | `1.25.0` | `` |
| `golang.org/x/crypto` | `v0.53.0` |   |   | `1.25.0` | `h1:QZ4Muo8THX6CizN2…` |
| `golang.org/x/mod` | `v0.37.0` |   | yes | `1.25.0` | `h1:vF1DjpVEshcIqoEa…` |
| `golang.org/x/net` | `v0.55.0` |   | yes | `` | `` |
| `golang.org/x/sync` | `v0.21.0` |   | yes | `1.25.0` | `h1:HLII4xRRTtCRkxYp…` |
| `golang.org/x/sys` | `v0.46.0` |   | yes | `1.25.0` | `h1:noSf2Fq6F8DBgS+L…` |
| `golang.org/x/term` | `v0.44.0` |   | yes | `` | `` |
| `golang.org/x/text` | `v0.38.0` |   | yes | `` | `` |
| `golang.org/x/tools` | `v0.47.0` |   | yes | `1.25.0` | `h1:7Kn5x/d1svx/Pzry…` |
| `modernc.org/cc/v4` | `v4.29.0` |   | yes | `1.25` | `h1:CXgwL8cvxmyzBQZz…` |
| `modernc.org/ccgo/v4` | `v4.34.6` |   | yes | `1.25.0` | `h1:sBgfIwyN0TQ9C5hw…` |
| `modernc.org/fileutil` | `v1.4.0` |   | yes | `1.24` | `h1:j6ZzNTftVS054gi2…` |
| `modernc.org/gc/v2` | `v2.6.5` |   | yes | `1.21` | `h1:nyqdV8q46KvTpZls…` |
| `modernc.org/gc/v3` | `v3.1.4` |   | yes | `1.23.0` | `h1:2g65LGVSmFQrXeIT…` |
| `modernc.org/goabi0` | `v0.2.0` |   | yes | `1.23.0` | `h1:HvEowk7LxcPd0eq6…` |
| `modernc.org/libc` | `v1.74.1` |   | yes | `1.25.0` | `h1:bdR4VTKFMC4966QS…` |
| `modernc.org/mathutil` | `v1.7.1` |   | yes | `1.21` | `h1:GCZVGXdaN8gTqB1M…` |
| `modernc.org/memory` | `v1.11.0` |   | yes | `1.23.0` | `h1:o4QC8aMQzmcwCK3t…` |
| `modernc.org/opt` | `v0.2.0` |   | yes | `1.21` | `h1:tGyef5ApycA7FSEO…` |
| `modernc.org/sortutil` | `v1.2.1` |   | yes | `1.21` | `h1:+xyoGf15mM3NMlPD…` |
| `modernc.org/sqlite` | `v1.54.0` |   |   | `1.25.0` | `h1:JCxR4qwkJvOaqAoY…` |
| `modernc.org/strutil` | `v1.2.1` |   | yes | `1.21` | `h1:UneZBkQA+DX2Rp35…` |
| `modernc.org/token` | `v1.1.0` |   | yes | `` | `h1:Xl7Ap9dKaEs5kLoO…` |

## Verification (go.mod vs `go list -m -json all`)

- root path match: yes
- go version match: yes
- direct set match: yes
- go.mod indirect covered by resolved graph: yes
- go.mod direct count: 2 · resolved direct count: 2
- go.mod indirect count: 9 · resolved indirect count: 27

## Environment (point-in-time)

- `go version go1.25.0 linux/amd64`
- `go1.25.0`
- command: `/usr/local/bin/go list -m -json all  (cwd: <src>; GOFLAGS=-mod=readonly; GOMODCACHE/GOCACHE=temp)`
- run with `-mod=readonly` so go.mod/go.sum are never modified; caches kept in temp dirs outside the repo.

## Determinism

Direct/indirect/replace/version classification and the recorded `go list` fields are pinned by go.mod/go.sum, so reruns produce byte-identical artifacts. Environment-specific cache paths are excluded.
