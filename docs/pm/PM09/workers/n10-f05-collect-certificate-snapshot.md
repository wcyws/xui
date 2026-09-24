# N10-F05 CollectCertificateSnapshot

## Route and frozen task

[PM README](../README.md) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [Function #1375](https://github.com/wcyws/xui/issues/1375).

Follow assigned cwd docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/current → fresh Role/Git/GitHub/catalog/actual code. Read DELIVERY and GITHUB fully. Use only App assigned cwd; never /work/xui or a replacement worktree. Current Linux user uses their own HOME/CODEX_HOME/config/auth/gh and sudo; full access/never. Worker model and reasoning follow the current [DELIVERY matrix](../../../core/DELIVERY.md#role-模型与-session-生命周期). Worker does not read/manage/wait for Zcode.

PM09 N10-F05 CollectCertificateSnapshot; tracking #805; Supervisor #1371 / #1372.

Provide the local metrics consumer of the delivered PM12 N09-F07 reader. NewCertificateSnapshotCollector(provider CertificateSnapshotProvider) returns a collector whose CollectCertificateSnapshot() ([]cert.CertificateSnapshot,error) calls provider.GetCertificateSnapshot() exactly once and returns the same slice and error. PM12 permanently owns CertificateSnapshot/CertificateSnapshotError/InstallationResult. Caller injects NewCertificateSnapshotReader(meta) from the same production Node DB. Preserve nonnil empty success, typed real causes and actual persisted result/current PEM facts. No copy, wrapping, suppression, scan, guessed Meta key, private-key reads, new store/schema, caching or retry.

Worker allowlist: internal/node/metrics/certificate_snapshot.go, internal/node/metrics/certificate_snapshot_test.go, docs/pm/PM09/workers/n10-f05-collect-certificate-snapshot.md. PM additionally owns docs/pm/PM09/README.md and only N10-F05 signature/input/output/state/error fields in docs/catalog/FUNCTION_CONTRACTS.md and active_function_ownership.csv; 534 entries and existing callers/calls unchanged.

Evidence: real generated candidate PEM/key -> production F05 installation -> same migrated Node SQLite/Meta -> F07 -> collector; actual fields, empty, real file/DB cause, reopen/read-only. Minimal separate delegation identity/call-count evidence. No mock-only completion or full repository tests/lint.

Sources: docs/pm/PM12/workers/N09-F07.md; https://github.com/wcyws/xui/issues/1030#issuecomment-5750283006 ; https://github.com/wcyws/xui/pull/1374#issuecomment-5750256702 ; https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665 . Existing traffic_snapshot.go/slot_snapshot.go determine the thin adapter style. Fixed acme.sh 181425b3c8373ca23c0664948b97edf5ed84e9c5 and lego 30c97b159cd7c595b01fdddecec41507cc8f75e3 sources establish current PEM facts vs installation result, no scan/renewal-time inference.

Out of scope: F06, PM12 products/docs, shared DTOs, dependencies/migrations/repository, IPC/SSH/Agent/composition/polling/readiness/traffic ledger, issuance/renewal/Core-loaded/ready. No CA/DNS or production installation. No business deletion. Authorized incomplete debt: none.

PM actual Session 01a0bf22-54f6-70a3-82c1-92b26b18c1c7, assigned efbb, Astra/medium, danger-full-access/never, capi self-owned HOME/CODEX_HOME/gh and sudo. Base 3b74fa3f121a4db971761783cbc1a8c06fd3ff6f. PM owns one formal Worker and original PR acceptance/repair/merge/natural closeout. Preserve c002/lock, six refs/pm17-preserve, old branches and old-stack.bundle; no broad prune. No duplicate Function Issue/PR/branch found at intake.

## Reference and documentation responsibility

PM actually read pinned acme.sh acme.sh:6239-6259,7027-7160 and lego cmd/cmd_certificates_list.go:102-143 plus cmd/internal/storage/storage_certificates_reader.go. Adopt explicit installed path, factual DNSNames/NotAfter and separation from last persisted operation; reject renewal schedule as expiry, directory/profile guessing, SDK replacement, reload/cron/retry/cache. Worker independently reads those same fixed sources and existing XUI traffic/running-config collector calls; record commit/files/adoption/rejection. No broad Reference investigation needed.

PM owns README/current route/index/history and tracking/catalog integration. Worker maintains only this task document, code and Function Issue/PR evidence. Preserve effective F01/F02/F03/F04 limits, F06/transport/Agent gaps and center B watermark/old cumulative boundary. No needless history file; cross-owner residuals report exact path/fact/impact Worker → PM → Supervisor. Ordinary Go details follow real source and minimum design, no user decision needed.

One branch codex/pm09-n10-f05-certificate-snapshot and one PR linked to #1375/#805. Worker returns exact committed head, paths, tests and limitations, naturally completes and detaches its clean checkout to release branch. Do not merge or self-archive. PM independently accepts exact head and handles original-PR repair/merge, natural completion/error verification, archive readback and targeted branch/worktree cleanup. PM lifecycle belongs to Supervisor.

## Execution evidence

### Startup and source evidence

- Fresh assigned cwd: `/home/capi/.codex/worktrees/9c4e/xui`; Linux user `capi`, uid `1002`, own `HOME=/home/capi` and `CODEX_HOME=/home/capi/.codex`; `gh` is authenticated as `wcyws`. `sudo -n id` returned uid 0, `sudo -n -l` showed `(ALL) NOPASSWD: ALL`, and `sudo -n true` passed. PM independently verified the actual Worker rollout as `gpt-5.6-luna/max`, `danger-full-access/never`. No shared `/work/xui` or replacement worktree was used, and Worker did not read/manage/wait for Zcode.
- The target branch was fetched and switched from detached `3b74fa3f121a4db971761783cbc1a8c06fd3ff6f` to the frozen Worker branch `codex/pm09-n10-f05-certificate-snapshot` at clean `3e8d758ba88d612fb5497f23f77e55c942fc112b`. No duplicate PR existed at implementation intake; the unique Function Issue is [#1375](https://github.com/wcyws/xui/issues/1375) and PM tracking is [#805](https://github.com/wcyws/xui/issues/805).
- Read the pinned References in ignored assigned `reference_projects/`: acme.sh `181425b3c8373ca23c0664948b97edf5ed84e9c5`, `acme.sh:6239-6259,7027-7160`, and lego `30c97b159cd7c595b01fdddecec41507cc8f75e3`, `cmd/cmd_certificates_list.go:102-143` plus `cmd/internal/storage/storage_certificates_reader.go`. Adopted explicit installed paths and factual PEM DNSNames/NotAfter. Rejected renewal scheduling as expiry, profile/directory guessing, scans, SDK/storage replacement, private-key reads, retry/cache/fallback and reload/cron machinery.
- Read the PM12 F07 task and the designated [#1030 evidence](https://github.com/wcyws/xui/issues/1030#issuecomment-5750283006), [#1374 acceptance](https://github.com/wcyws/xui/pull/1374#issuecomment-5750256702), and [#1363 review](https://github.com/wcyws/xui/issues/1363#issuecomment-5749962665). The actual caller contract is PM12's `cert.NewCertificateSnapshotReader(meta)` over the same Node DB; PM12 permanently owns `CertificateSnapshot`, `CertificateSnapshotError`, and `InstallationResult`.

### Implementation and verification

- Added only `internal/node/metrics/certificate_snapshot.go` and `internal/node/metrics/certificate_snapshot_test.go`. The collector defines `CertificateSnapshotProvider` with `GetCertificateSnapshot() ([]cert.CertificateSnapshot, error)`, binds it in `NewCertificateSnapshotCollector`, and directly returns `provider.GetCertificateSnapshot()` exactly once. It does not copy, wrap, suppress, scan, read keys, cache, retry, or add a Meta/schema/composition path.
- The delegation test proves one provider call, exact slice backing identity, and exact error identity. The real test generates a local PEM/key, runs production `OpenStateDB` plus `MigrateStateDB`, calls production F05 `NewCertificateInstaller(meta).InstallCertificateFiles`, then calls the same-DB production F07 reader through the collector. It verifies the actual profile/path/DNSNames/NotAfter, persisted successful `InstallationResult` and time, candidate bytes installed at the target, nonnil empty state before installation, `PRAGMA query_only` read-only collection with unchanged Meta/file bytes, close/reopen equivalence, a real missing-file `CertificateSnapshotError` preserving `os.ErrNotExist`, and a real dropped-`node_meta` SQLite cause through `errors.As`.
- Verification: `PATH=/usr/local/go/bin:$PATH go test -count=1 -timeout=60s ./internal/node/metrics` — PASS; targeted `PATH=/usr/local/go/bin:$PATH go test -count=1 -timeout=60s -v ./internal/node/metrics -run '^TestCertificateSnapshotCollector'` — PASS (two tests, `0.016s`, no skips); PM independently reran the fixed head with `PATH=/usr/local/go/bin:$PATH go test -mod=readonly -count=1 -timeout=30s -v ./internal/node/metrics -run '^TestCertificateSnapshotCollector'` — PASS (two tests, `0.018s`, no skips); `git diff --check` — PASS. No full repository test matrix, full lint, external CA/DNS, production certificate operation, or F06/Agent/IPC/composition verification was run.

### PR and limits

- Original implementation [PR #1376](https://github.com/wcyws/xui/pull/1376) uses `codex/pm09-n10-f05-certificate-snapshot` with `Closes #1375` and `Refs #805`; implementation commit is `4aba2b8cc59cebc1094445626c5879910483dfbe` and the task-evidence update is on the same PR branch. Repair, if needed, remains on this branch and PR only. Fixed-point review from `3e8d758ba88d612fb5497f23f77e55c942fc112b` found no Standards violation, no missing/incorrect Spec behavior, and no scope creep. Worker did not change catalog/PM README/shared dependencies/migrations/IPC/SSH/composition. PM documentation integration is recorded below.
- This proves the local PM09 collector can call the real PM12 F07 provider and preserve its DTO/error. It does not claim F06, transport, Agent production assembly, polling, complete ACME issuance/renewal, Core-loaded state, readiness, or end-to-end Node snapshot completion. No authorized incomplete debt.

## PM independent acceptance and lifecycle

[Public independent acceptance](https://github.com/wcyws/xui/pull/1376#issuecomment-5750347263) accepts exact implementation `4aba2b8cc59cebc1094445626c5879910483dfbe`; Worker final `442a8f42c2a866d8da9d5d5dc9c6ed41b3f5ae38` changes only task evidence. Both metrics trees are `fde95b6a8a7667bde6fddd2f02b6a5ccaeb6cf69`.

PM independently read the new production/test files, provider/producer/DTO and existing collector calls, then ran in assigned efbb:

```sh
/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=30s -v ./internal/node/metrics -run '^TestCertificateSnapshotCollector'
```

Two tests PASS 0.018s, no SKIP; real installation/SQLite/F07/collector data flow and original typed file/SQLite causes meet the frozen contract. No required product repair. gofmt/diff checks pass. This consumer proof does not repeat the producer matrix or assert unimplemented outer integration.

PM integrated README/current/route links plus only N10-F05 name/input/output/state/error fields in FUNCTION_CONTRACTS and active_function_ownership. 534 rows, other fields/Functions and existing calls/callers remain unchanged. Final union allowlist: two metrics files, PM09 README/task, two catalogs. The old F02-current and missing-certificate-producer statements are corrected while all effective F01/F02/F03/F04 capabilities and limitations, F06/transport/Agent gaps, center B watermark and cumulative boundaries remain. No new history file was needed. Cross-owner STATUS refresh was handed to Supervisor #1371/#1372.

Worker latest turn `01a0bf24-91c2-7561-ac36-bdcacaf119a6` naturally completed/error=null with final package; clean/detached at final, archived through App with archived-list readback. No active Worker or pending repair. PM owns original PR merge and exact branch/worktree cleanup; final GitHub/merge/tree and cleanup facts live in [tracking #805](https://github.com/wcyws/xui/issues/805). PM lifecycle belongs to Supervisor.

Zcode: none (#287 no new accepted manifest ID; #288 this is not a newly accepted Dashboard/Nodes/Task DTO independent corpus; #289 no PM16 brief; #292 no formatter/version; required mainline collector ineligible). Relevant Reserve conditions were fresh-read at intake and closeout; no manufactured work. All designated preservation resources remain unchanged. Authorized incomplete debt: none.
