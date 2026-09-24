# N01-F01 snapshot CLI forwarding slice

[PM01 README](../README.md) · [Function #1388](https://github.com/wcyws/xui/issues/1388) · [PR #1389](https://github.com/wcyws/xui/pull/1389) · [tracking #21](https://github.com/wcyws/xui/issues/21) · [coordination #1387](https://github.com/wcyws/xui/issues/1387).

## Route, ownership and current

Start in actual App assigned cwd: docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this Worker route/current → fresh Role/Git/GitHub/catalog/necessary code. Read DELIVERY/GITHUB completely. Use current Linux user's own HOME/CODEX_HOME/config/gh/token/sudo, danger-full-access/never. Do not replace assigned cwd or edit /work/xui. Worker model and reasoning follow the current [DELIVERY matrix](../../../core/DELIVERY.md#role-模型与-session-生命周期). Worker does not read/manage/wait for Zcode.

PM01 is permanent domain owner; this slice's integrating PM is 01a0bf99-78de-77b1-9eb5-2d31bf8bab2f, assigned /home/capi/.codex/worktrees/87d9/xui, actual Astra/medium with danger-full-access/never and capi's own environment. Fetched source base bf1ca3e0a2f2476730d646ee1934722df8429b4e. F08 #1386 merged 1be5af57505f8386102abbde511ce5859f3932cf; do not reimplement F08/F07 or restore prior Roles.

The slice used one Function Issue and product PR on PM-owned `codex/pm01-n01-f01-snapshot-cli`. Worker delivered detached from setup `e1485ddfeb0866f79979659a6bc005fd192750e3`; PM integrated the fixed commit on that original branch. PM owns review, merge, complete README/tracking and natural Worker archival/readback and clean resource reclamation; final Git lifecycle is recorded in #21.

Worker allowed files, exactly: `cmd/xnode/version.go`, new `cmd/xnode/snapshot.go`, new `cmd/xnode/snapshot_test.go`, this task. PM additionally owns `docs/pm/PM01/README.md`. Do not modify catalog/DTO/common/agent/metrics/PM10/PM12/SSH/controller/go.mod/go.sum or other paths. No new Function, points or call edges. Business deletion requires escalation before action.

## Frozen behavior

Implement only `xnode snapshot --json`, with no business arguments. Use existing `agent.LoadAgentConfig().IPCSocketPath` and real Unix connection. Send existing `command.CommandRequest` with schema_version=`command.xui/v1`, nonempty request_id, command=`snapshot`, payload=`{}`, newline terminated. Only supported JSON mode is needed; ordinary private command/function decomposition follows existing CLI style and is Worker/PM's technical choice.

Keep the complete received CommandResponse NDJSON bytes on stdout, including envelope and original data; never decode five sources through map/float64 or re-encode them. Parse only necessary envelope state/type/request correlation. ok=true retains internal Unavailable, normal empty values, section error and all independent successes; it is not readiness. ok=false or genuine configuration/connection/read/write/protocol failure returns error so existing main exits nonzero with stderr diagnostic. No empty success on failure. Existing version/bootstrap compatibility behavior stays.

No --socket/env/config fallback, guessed Core address, config writer, CLI DB opening/collection, substitute daemon, retries/cache/background, new DTO or protocol. Required config absent/invalid fails through the existing reader. Parent N01-F01 DB/registration/scheduler/lifecycle remains incomplete; this slice does not earn its full 5 points. Production RunAgent and scheduler/limits/renewal, canonical config writer, central parser version/mapping, SSH/polling/store/B ledger are separate.

PM10 exclusively owns TrafficContributionSnapshot/B ledger; preserve old/unbound lifetime totals and per-row UpdatedAt without 90-second readiness filtering. PM12 exclusively owns CertificateSnapshot/InstallationResult including Time; current PEM and last persisted result are separate. Five sources and PEM/DB are non-atomic; do not infer ready, confirmed zero or applied status.

## Necessary sources and Reference

Read full [Review](https://github.com/wcyws/xui/issues/1383#issuecomment-5750899691) and [final handoff](https://github.com/wcyws/xui/issues/1383#issuecomment-5750940270), [ServeCommands task](n01-f01-serve-agent-ipc.md), [LoadAgentConfig task](n01-f02-load-agent-config.md), and PM09 [F08 task](../../PM09/workers/n02-f08-handle-snapshot.md). These are evidence, not old stop/Role instructions. Read real command DTO/HandleCommand/ServeCommands/registry/config and F08/F07/provider fixtures needed for the proof, without rerunning upstream matrices.

PM actually fetched these pinned sources; Worker must also read actual sources, directed raw/API fetch if uncached:

- MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`: internal/web/controller/server.go:43–55,98–112; internal/web/service/server.go:258–275,462–487. Adopt thin status adapter responsibility; reject LastStatus/cache/background and log-only zero failures.
- Tailscale v1.88.3 `9961c097b1781891e3c6b96e5e1194355ff06a6d`: cmd/tailscale/cli/status.go:49–100; client/local/local.go:100–145,700–720. Adopt CLI → existing local service and explicit connection failure. Reject HTTP LocalAPI/TCP fallback, peer filtering and new DTO; XUI has its own unary NDJSON/Unix contract. No manifest addition.

## Minimum proof

Use real Unix socket → production ServeCommands/registry → delivered F08/F07. Assemble five real collectors with the same migrated Node DB, actual Meta node.id readback, running repository/service, CounterRepo/traffic snapshotter and actual generated local PEM/key → production certificate installation → reader → collector. Follow existing F08 fixture as needed, using only test-local helpers in the new test file. Prove full original stdout, partial source failure retains independent data, and real connection failure cannot succeed. A small exact-byte reply with integers beyond float64 precision can prove byte preservation; smallest necessary envelope/protocol/config proof only. No upstream full matrix, repo-wide tests/lint or security work.

Canonical config wiring must be checked with real file input in an isolated test process/environment; do not overwrite a user's host config or add product config injection/fallback. Ordinary fixture/environment choices belong to PM/Worker. The test service composition is not production RunAgent. Do not claim real systemd/CA/full ACME/Core-loaded deployment.

Run `/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=90s -v ./cmd/xnode`, gofmt and git diff --check. PM independently inspects exact returned code and runs the smallest relevant proof before original PR merge. Approved incomplete debt: none.

## Implementation and verification evidence (2026-09-21)

- `cmd/xnode/version.go` now dispatches and documents `snapshot --json`; `cmd/xnode/snapshot.go` loads only `agent.LoadAgentConfig().IPCSocketPath`, dials the real Unix socket, sends the existing `command.CommandRequest` with `command.xui/v1`, a generated request ID, `snapshot`, `{}`, and a terminating newline, then preserves the received response bytes on stdout. It validates only the response frame/type/request correlation/`ok`; `ok=false` is printed as the received failure frame and returned as a nonzero diagnostic. No socket/config/env fallback, DB/provider access, retry, cache, or new wire type was added.
- `cmd/xnode/snapshot_test.go` proves: exact response bytes including integers beyond float64 precision; request fields and Unix framing through production `ServeCommands`/registry; real F08/F07 five-collector composition over the same migrated Node DB with Meta node.id, running repository, counter repository, generated and installed PEM/key, reader, retained independent data on certificate failure; connection failure; isolated real CLI config success; missing/invalid canonical config; daemon `ok=false`; malformed response protocol; and stdout/stderr/exit behavior.
- Reference evidence read at the frozen pins: MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` (`internal/web/controller/server.go`, `internal/web/service/server.go`) and Tailscale `9961c097b1781891e3c6b96e5e1194355ff06a6d` (`cmd/tailscale/cli/status.go`, `client/local/local.go`). Adopted the thin CLI-to-existing-local-service boundary and explicit failures; rejected cache/background/HTTP/TCP fallback and new DTO behavior.
- Verification passed in assigned cwd `649a`: `/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=90s -v ./cmd/xnode` (all tests pass), `gofmt`, and `git diff --check`. The isolated process uses a temporary static binary/chroot and temporary config only; host `/etc/xui` was not created or modified. Parent N01-F01 Agent lifecycle/RunAgent/scheduler/config-writer and all separate PM ownership remain incomplete.

## Documentation and preservation

PM independent acceptance: Worker fixed/final `7543bea702596d8ed1dd4afb49d9950bb3a59f8e` integrated as `b4cd491e84e8be6a5556a5a2201d6eea616b09ec`; both cmd/xnode trees `ef8fe68bf0d13db31ab373fdcb3f34e166ddc3d8`. PM read all three changed CLI files, the task, command/config/serve and real source chain, and independently ran the frozen cmd/xnode command in assigned 87d9 with Go1.25.0: 16 top-level PASS, 0 SKIP, 3.581s. Exactly five total allowed paths; gofmt/diff-check and local document target checks pass. No product change after fixed head. During implementation PM removed an unnecessary new generic write loop and narrowed test-only data decoding to the five named observations, so opaque additional data fields are not constrained by the CLI test.

Worker `01a0bf9c-74f7-7d91-846b-5965b97877ac` actual Luna/max, danger-full-access/never, capi own HOME/CODEX_HOME/gh and sudo -n id verified; assigned 649a. Latest turn `01a0bf9c-774a-7060-b6d1-3afbfe4c6173` naturally completed/error=null, final commit and clean detached state checked, then native archived and archived-list read back. PM owns exact clean worktree/branch reclamation after merge; Supervisor owns this PM's lifecycle.

Zcode: none (#287 no new accepted manifest ID; #288 no independent Dashboard/Nodes/Task corpus value created by this CLI; #289 no PM16 brief; #292 no formatter/version change; this is a mainline-required consumer). No external dependency or wait. Subsequent PM09 data version/parser work is independent and requires no CLI/common changes; this slice retains opaque data bytes.

Worker maintains only this task's current/API/Reference/implementation/verification evidence and returns exact commit, paths and actual session/environment. PM maintains README current/index and tracking, removes stale #1311 dispatch wording while retaining real evidence, and includes the complete final domain README in the same product PR before merge. No post-merge README debt. Cross-owner conflict or required expansion: give PM exact path/fact/impact; PM escalates genuine scope/product conflicts to Supervisor. Do not ask user to design ordinary Go fields.

Preserve c002 directory/lock, all six refs/pm17-preserve, old PM17 branches and /tmp/xui-pm17-f21-preservation/old-stack.bundle. No broad prune or old-stack merge/rebase/delete. No next Function.
