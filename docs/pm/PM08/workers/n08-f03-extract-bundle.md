# PM08 Worker current: N08-F03 `ExtractBundle(path, staging)`

## Task identity

- Role: unique formal PM08 Worker; Function ID: N08-F03; points: 3.
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41).
- Function Issue: [#786](https://github.com/wcyws/xui/issues/786).
- Branch: `pm08/n08-f03-extract-bundle-786`.
- Baseline: `91b52992d9da09790afeeda124f9488912b75854` (`origin/main`).
- Product PR: created from this setup branch before implementation; Worker must keep the same branch/PR and make it Ready only after evidence is complete.

## Goal and public seam

Implement only:

```go
type ExtractReport struct {
	CoreConfigPath    string
	TrafficPolicyPath string
}

func ExtractBundle(path, staging string) (ExtractReport, error)
```

The pre-agreed TDD seams are the exported `ExtractBundle` API and one N02-F09-shaped caller helper in tests that calls
`ExtractBundle`, observes the report/files, and removes successful staging. Tests observe public filesystem results and errors;
they do not assert private helpers or internal call counts.

## Canonical behavior

- Consume the real PM07 `bundle.Bundle` JSON wire. Fully read/decode it before creating staging; do not call or alter N08-F01.
- `staging` must not exist before the call. An existing file, empty directory, non-empty directory or symlink is a conflict and
  remains completely unchanged.
- After successful decode, create the new staging directory; this invocation owns it until success. Any later failure removes
  the whole staging directory. If cleanup itself fails, retain the primary failure and make cleanup failure observable without
  retry or fallback.
- Return only PM08-local `ExtractReport{CoreConfigPath, TrafficPolicyPath}`. No count, bytes, digest, timestamps, status or
  generic component registry.
- Component `Name` is diagnostic/display only and never selects a path. Fixed Kind mapping:
  - `bundle.KindCoreConfig` -> `<staging>/core/config.json`;
  - `bundle.KindTrafficPolicy` -> `<staging>/policy/traffic-policy.json`;
  - unknown Kind -> not materialized and absent from report.
- Preserve each known component's decoded opaque `json.RawMessage` bytes when writing. A missing known component leaves the
  corresponding report field empty. Do not interpret Core or Traffic fields.
- On success ownership transfers to the sole caller N02-F09; the N02-F09-shaped test caller performs outer cleanup. Do not
  implement N02-F09.

## Paths and ownership

- Allowed product/tests: `internal/node/deploy/**`.
- Allowed docs: this file and `docs/pm/PM08/README.md`. Suggest any archive-index change to PM; do not modify global route,
  canonical/catalog, PM07 contract/code, other PM code/current, or unrelated PM08 functions.
- Current canonical: active N08-F03 row merged by Reviewer PR #784 at
  `533d29f67a514d7494fb5574761e538a243385fe`.
- Read-only dependencies/history: `internal/contracts/bundle/**`, N08-F01 `InspectBundle`, N08-F02 target validation,
  `docs/pm/PM08/workers/n08-f01-inspect-bundle.md`, and PM07 Bundle current/contract history only as needed.

## Minimal errors and cleanup

Follow the existing `internal/node/deploy` DomainError style with a stable N08-F03 diagnostic/op, phase, bundle path and
staging path, retaining OS/JSON causes for `errors.Is`/`errors.As`. Keep categories limited to behavior callers distinguish:
invalid path/staging input, staging conflict, Bundle read/decode, staging create/materialize, and cleanup failure. Do not expose
component Name as a filesystem path or add request/task/Node context unavailable at this Function seam.

## TDD and proof

Use vertical red -> green slices at the two pre-agreed public seams. Record the first RED and final GREEN evidence here.
Minimum proof:

- fixed known paths and exact opaque JSON bytes;
- missing known component and unknown Kind behavior;
- hostile/different Names cannot alter paths;
- pre-existing file/empty/non-empty directory/symlink remains byte-for-byte unchanged;
- invalid wire fails before staging creation;
- a real or minimally injected post-create materialization failure removes all staging created by this invocation;
- success leaves staging for the N02-F09-shaped caller, which then cleans it;
- no inbox, Slot, DB or systemd state is touched.

Run focused test repeatedly, package race, package vet, gofmt/diff check, and one final full `go test ./...` / `go vet ./...`.
Do not turn baseline-unrelated failures into this Function's scope.

## Not in this task

N02-F09, N08-F04/F05..F08, Slot write/switch, Controller deployment, tar/zip, directory atomic replacement, PM07 wire or
contract changes, generalized extractors/registries, retries, multi-layer error recovery, unrelated validation/security work,
or Zcode.

## Role, environment, and conflicts

Start from `docs/README.md` and its unique chain, then this Worker current and the explicitly listed dependency/history.
Use only the Codex-created task's assigned cwd/worktree. Remain on the current Linux user's own `HOME=/root`,
`CODEX_HOME=/root/.codex`, configuration, authentication and token; full access/root capability is required, but do not use
another user as fallback. Stage current/evidence updates as work progresses, keep this file independently recoverable, and
archive only relevant superseded material with the matching index update. Report ownership, Bundle format, staging lifecycle,
failure cleanup or current conflicts immediately Worker -> PM08 -> Supervisor; do not invent a product contract.
