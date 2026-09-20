# C22-F03 Versioned NodeObservation parser

[PM README](../README.md) · [Function #1390](https://github.com/wcyws/xui/issues/1390) · [PR #1391](https://github.com/wcyws/xui/pull/1391) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [coordination #1387](https://github.com/wcyws/xui/issues/1387).

## Ownership and delivery

PM09 owns C22-F03 and the N02-F08 producer. This delivery adds C22-F03 (2 points) and only the necessary F08 data version, without recounting F08. Adopted [Review 5751060864](https://github.com/wcyws/xui/issues/1387#issuecomment-5751060864); [prior final 5750940270](https://github.com/wcyws/xui/issues/1383#issuecomment-5750940270) is fixed history. [F08](n02-f08-handle-snapshot.md) / #1386 delivered the five-segment wire without a data version; [F07](n10-f07-get-node-snapshot.md) remains the real service provider. Prior Roles and their manual-stop instruction are not current work.

Recovery starts from actual assigned cwd/docs/README.md and its unique Role chain, then this task and live #1390/#1391/#805. No alternate workspace or old Role restoration. PM alone integrates catalog/README; Worker implementation is complete, independently accepted and naturally archived. Merge and exact resource-reclamation facts are recorded in #805/#1391.

## Actual API and contract

```go
const SnapshotSchemaVersion = "snapshot.xui/v1"
func ParseNodeSnapshot(raw []byte) (NodeObservation, error)
```

Linux `internal/controller/telemetry` accepts one complete actual CommandResponse JSON/NDJSON raw. The caller handles transport error/ExitCode before parsing; parser performs no CLI/SSH, collection, DB or file access. It checks response type, explicit ok and nonempty request_id. For ok=false, `*NodeSnapshotCommandError` preserves Raw, RequestID and existing `command.CommandError` code/message/context; no observation is fabricated. It does not rebuild a Go cause chain.

For ok=true, only the actual `data.schema_version="snapshot.xui/v1"` is supported. Missing/unknown versions and missing/invalid five sections or required section fields fail. Request `command.xui/v1` cannot supply the response version. F08 now emits this data field; common command envelope/CLI remain unchanged, with no default, fallback, registry or negotiation.

`NodeObservation` carries SchemaVersion, RequestID, complete original Raw and five `NodeObservationSection[T]` fields, each retaining Value, int64 DurationNS and nullable *string Error:

| Section | Existing source type |
|---|---|
| System | metrics.SystemMetrics |
| Xray | metrics.XrayMetrics |
| RunningConfig | *stateslots.RunningConfigState |
| Traffic | traffic.TrafficContributionSnapshot (PM10) |
| Certificates | []cert.CertificateSnapshot (PM12) |

Direct type references preserve units, JSON fields, internal Unavailable and PM12 InstallationResult.Time. No copied/moved DTO or cross-platform expansion. Required duration_ns cannot be null. RunningConfig and Certificates retain legitimate null values; System/Xray/Traffic struct values cannot silently turn null into zero observations. error:null and error:"" differ. Normal empty, value with error and independent successes survive. Only required outer fields are checked, not an invented nested validation matrix.

Raw is copied verbatim, including whitespace/newline. RequestID is association/debug data, not a claim of matching the originating request. No debug-download endpoint. The parser does not synthesize node_id, observed_at, readiness, applied or confirmed-zero. Duration is call elapsed time, not observation time. Old/unbound traffic cumulative values and each row's UpdatedAt remain; 90-second readiness cannot discard unaccounted contributions. Current PEM and latest persisted installation result remain non-atomic observations.

## Exact scope

Product: `internal/node/ipc/telemetry/snapshot_handler.go` and `snapshot_handler_test.go` (data version and necessary proof only); new `internal/controller/telemetry/parse_node_snapshot.go` and `parse_node_snapshot_test.go`.

Worker additionally changed only this task. PM changed README/index, F08 current wire while retaining #1386 fixed history, and only F07 line 9 to distinguish permanent PM09 ownership from its historical session integrator. Authorized catalog edits are N02-F08/C22-F03 implementation/version fields and C22-F04 observation/readiness clarification in FUNCTION_CONTRACTS.md/active_function_ownership.csv, plus snapshot row and adjacent wire-version text in API_COMMANDS.md. All 534 IDs, owners, points and original calls/edges are unchanged; no module-map/manifest change.

Readiness snapshot.go, metrics sources, PM01 command/common/CLI, PM10/PM12 products, repository/migration and go.mod/sum are untouched. C22-F04 persistence, production Agent/scheduler/config writer, SSH/polling, PM10 B accounting and PM07 applied confirmation remain independent. No business deletion or authorized incomplete debt.

## Actual Reference decisions

- MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`: internal/web/controller/server.go:43–112, internal/web/service/server.go:67–130,258–275,462–535. Adopt named thin observation adaptation and typed values; reject LastStatus/cache/background refresh, log-only zero errors and the panel envelope.
- CNI v1.3.0 `a28faab92684aed3af64d5085733c34550ce9877`: pkg/types/100/types.go (Result.CNIVersion/NewResult and MarshalJSON), pkg/types/create/create.go (DecodeVersion/CreateFromBytes), pkg/version/conf.go. Adopt actual result carrying a version and typed decoder checking that value. Reject missing-version 0.1.0 default, multi-version/converter registry and map[string]interface{} re-encoding. No CNI dependency or new manifest ID.

Actual pinned source was read from targeted remote downloads; absence of a cache did not bypass Reference. Existing XUI command/registry and original F08 test/provider chain supplied local conventions.

## Fixed implementation and independent acceptance

PM session `01a0bfa4-3987-7552-af4e-bf296656aa75`, assigned ef3f: rollout gpt-6-astra/medium, danger-full-access/never. Worker `01a0bfa6-7aca-7e91-94b4-61074a91e5c2`, assigned 12f3: rollout gpt-5.6-luna/max, danger-full-access/never. Both used capi's own HOME=/home/capi, CODEX_HOME=/home/capi/.codex, gh=wcyws, sudo uid0; no fallback/replacement. Source main bf1ca3e0; sole branch codex/pm09-c22-f03-parse-node-snapshot and setup 1b3a7e75.

Worker fixed/final `db00b718a72bd3279e6cff9d1073fffe61934c22`, PM integrated fixed `e31f08e8e2556ea707ce3ea6b08e2a3415a17b24`. Both Controller telemetry trees `9fc88a89ee8d2ff2f9ba906e78568621f2a8afe7`, Node IPC telemetry trees `798c88467da7ec4fc1c76c26f3b05ed8a3a31ce1`. [PM independent acceptance](https://github.com/wcyws/xui/pull/1391#issuecomment-5751158115) records full product review and this fresh command in assigned ef3f:

```text
/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/telemetry ./internal/node/ipc/telemetry
3 parser + 4 handler top-level PASS; 0 SKIP; 0.450s / 0.657s
```

Real production migration/Meta node.id, running service/repository, CounterRepo/traffic snapshotter and actual local PEM/key installation→reader feed five real F07 collectors→versioned F08→registry.HandleCommand/net.Pipe→production parser. Empty/populated, four-scope cumulative/cycle/original row times, old/unbound clients, exact 9007199254740993, current PEM/full LastResult.Time, raw and request association are checked. Actual PEM removal and dropped node_meta yield readable errors while successful running/traffic values stay unchanged. Internal system/Core observations or Unavailable remain. Existing F08 query_only/readback proof stays intact. Controlled duration/error text/CommandError plus 11 compact invalid-contract subcases complete this adapter proof. No upstream/full-repository matrix or lint.

Early draft review corrected null-to-zero duration/struct handling, simplified JSON decode, removed three trivial test wrappers and completed assertions within the existing real case. All changes preceded the fixed Worker commit; no post-fixed product repair. gofmt/diff and document/catalog checks passed.

Before acceptance, the PM fetched and merged PM01 #1389 main `a789d0c9e3c3031a72a0d649b43eac99fb9fa5ea`. [PM01 evidence](https://github.com/wcyws/xui/pull/1389#issuecomment-5751106541) and fresh merged cmd/xnode/snapshot.go show forwardSnapshot returns original response bytes, the CLI envelope contains no data field, and writeSnapshotResponse writes those bytes. This proves the added data version is not decoded/re-encoded/filtered by CLI; no PM01 test rerun or new CLI change. Test assembly is not production polling/Agent, actual systemd or CA deployment.

Worker latest turn `01a0bfa6-7ca1-70a1-b212-b880cfdbc322` naturally completed/error=null and returned its final fixed package, then native archival was read back. Exact clean-worktree reclamation and final branch state are recorded in #805 after product merge; no new Function. PM lifecycle is managed by Supervisor. c002/lock, six refs/pm17-preserve, old PM17 branches and old-stack.bundle remain preserved; no broad prune or old-stack merge/rebase/delete.

Zcode: none — schema/provider and mainline consumer are ineligible; #287 no accepted new manifest ID, #288 no independent stable Dashboard/Nodes/Task corpus need, #289 no PM16 brief, #292 no formatter/version trigger. Natural public-return/Reserve checks belong to PM/Supervisor, not Worker; no manufactured work or external notification claim.
