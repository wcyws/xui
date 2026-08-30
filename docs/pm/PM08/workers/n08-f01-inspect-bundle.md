# PM08 Worker handoff: N08-F01 `InspectBundle(path)`

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task identity

- Role: unique formal PM08 Worker; Function ID: N08-F01; points: 3.
- PM tracking issue: [#41](https://github.com/wcyws/xui/issues/41).
- Worker issue: [#72](https://github.com/wcyws/xui/issues/72).
- PR: [#73](https://github.com/wcyws/xui/pull/73), OPEN/Ready/CLEAN/未合并; PM two-axis acceptance completed at reviewed head `70a5e48805828036834d3ec1d970d506926c1507`.
- Baseline: `8151a1eacb01ad56791bc6fd3663b1da4084c9db` (`main`).
- Branch: `pm08/n08-f01-inspect-bundle-72`.
- Frozen contract: `docs/core/REVIEW_2026-08-09_WAVE2_STAGE_N08_F01.md`.

## Exact contract and boundary

Implemented only:

```go
func InspectBundle(path string) (bundle.Manifest, error)
```

The function rejects empty/all-whitespace paths while passing a valid path
byte-for-byte to one `os.ReadFile` call. It decodes the complete file with the
public `bundle.Bundle` JSON unmarshaler, rejects malformed/truncated/wrong-type
wire values and a second JSON value, permits trailing whitespace, and returns
`decoded.Manifest()`.

Stable diagnostics are `NODE_BUNDLE_INSPECT` / `deploy.InspectBundle`:

- `node.bundle_inspect_path_invalid`, phase `path`;
- `node.bundle_inspect_read_failed`, phase `read`;
- `node.bundle_inspect_decode_failed`, phase `decode`.

Every error context contains only `event`, `phase`, and `path`. Read and JSON
causes remain wrapped for `errors.Is`/`errors.As`. The implementation does not
validate schema, Node ID, or Slot; does not inspect or transform opaque
`json.RawMessage` payloads; and does not open state DB, read metadata, invoke
N08-F02, stage/apply/switch, touch Slot/Xray/systemd, or mutate the Bundle
file. The returned descriptor slice follows the shared `Manifest()` shallow
copy semantics; no payload deep-copy guarantee was added.

## TDD and verification record

RED was observed before the production file existed:

```text
$ go test -count=1 ./internal/node/deploy/...
FAIL ... [build failed]
undefined: InspectBundle
undefined: CodeBundleInspectPathInvalid
undefined: CodeBundleInspectReadFailed
undefined: CodeBundleInspectDecodeFailed
undefined: BundleInspectError
```

The tests cover public `bundle.NewBundle`/`AddComponent`/`json.Marshal` wire
round-trip, exact manifest and opaque payload descriptors, valid paths with
spaces, trailing whitespace, blank/missing/directory paths, empty and
malformed/truncated JSON, wrong wire types, trailing second values, stable
codes/phases/context and cause retention, target-field deferral to N08-F02,
and production `install.NewBootstrapper().InitNode` with temp Root,
`/bin/true` executable source, `DryRun=true`, reopened state DB, real
`MetaRepository`, exact/different target validation, and unchanged metadata and
Bundle bytes/stat metadata.

GREEN evidence at code commit `134622a`:

```text
$ go test -count=1 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -count=100 ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go test -race ./internal/node/deploy/...
ok   github.com/wcyws/xui/internal/node/deploy
$ go vet ./...
pass
$ go test -count=1 ./...
pass (all packages)
$ test -z "$(gofmt -l internal/node/deploy/inspect_bundle.go internal/node/deploy/inspect_bundle_test.go)"
pass
$ git diff --check
pass
```

Repository audits also pass at this handoff: `audit_spec.py` 22/22, source
planning SHA-256 manifest 23/23 `OK`, active ownership 541 rows/541 unique
Function IDs/1598 points, and active edges 645 rows/645 unique endpoints.

## PM final review and closure

PM initial fixed-head review at `9b466f572cb75f8b07e1cfd831260d4454e198b6`
recorded Standards 0 hard findings and one Spec finding: the PM08 README and
this note still described PR creation as pending. The same branch corrected
both documents to the actual PR #73 OPEN/Ready/CLEAN/unmerged state in commit
`70a5e48805828036834d3ec1d970d506926c1507`. The inline thread was replied to
and resolved. PM re-review at correction head `70a5e48805828036834d3ec1d970d506926c1507`
is Standards 0 / Spec 0, with PM acceptance complete and no blocker.

PM fresh verification passed focused `-count=100`, focused race, gofmt/diff/
allowed-path checks, source audit 22/22, source hash 23/23, catalog
541/1598/645, `go vet ./...`, and `go test -count=1 ./...`. The Worker stops
here; no adjacent Function is started.

## Scope and follow-up

Changed product paths are only `internal/node/deploy/inspect_bundle.go` and
`internal/node/deploy/inspect_bundle_test.go`, plus this note and the minimal
PM08 README status handoff. No shared Bundle contract, catalog, Function/
points/edges, Slot/migration, N08-F03..F08, N02-F09, IPC, PM01 product code,
`go.mod`, or `go.sum` changed. No Reference checkout was needed.

N02-F09, N08-F03..F08, Slot lifecycle, staging, IPC, and complete deployment
Apply remain unfinished. PR #73 is OPEN/Ready/CLEAN and unmerged; this Worker
stops after PM acceptance and does not start any adjacent Function.
