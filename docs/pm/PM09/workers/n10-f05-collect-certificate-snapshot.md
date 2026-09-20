# N10-F05 CollectCertificateSnapshot

## Route and frozen task

[PM README](../README.md) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [Function #1375](https://github.com/wcyws/xui/issues/1375).

Follow assigned cwd docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/current → fresh Role/Git/GitHub/catalog/actual code. Read DELIVERY and GITHUB fully. Use only App assigned cwd; never /work/xui or a replacement worktree. Current Linux user uses their own HOME/CODEX_HOME/config/auth/gh and sudo; full access/never. Worker default Luna/max; only verified unavailable permits PM to resume this same task with Terra/max. Worker does not read/manage/wait for Zcode.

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

Worker startup and actual evidence pending.
