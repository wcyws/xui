# N01-F02 — LoadAgentConfig()

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task and ownership

- PM: PM01; Function: N01-F02 (3 points); Issue: #684; tracking: #21.
- Branch: `codex/pm01-n01-f02-load-agent-config`; baseline:
  `3ce06d858bd9230ddcad10d63f9bb38917d86d65`.
- Provider: `internal/node/agent.LoadAgentConfig`; direct consumer is future N01-F01 `RunAgent` and is not implemented here.
- This same delivery corrects the existing health DTO/provider/handler chain to core-neutral naming; it is not another Function.

## Exact contract

`LoadAgentConfig` reads the required `/etc/xui/agent/config.json` as one strict JSON object. The root accepts only:

- `traffic_interval`: Go duration string; omitted means `5s`; an explicit value must be positive.
- `state_db_path`: string; omitted means `/var/lib/xui/state.db`; an explicit value must be non-empty.
- `ipc_socket_path`: string; omitted means `/run/xui/agent.sock`; an explicit value must be non-empty.
- `core`: required object accepting only `type` and `api_address`.
  - `type` is required and P0 accepts exactly `xray`.
  - `api_address` is required and must be an explicit loopback `host:port`; there is no default port.

The file is required. Missing/unreadable, malformed/trailing JSON, unknown fields, invalid duration/path/core/API values all
fail. There is no environment, CLI, alternate-file, format, or value fallback. Loading is read-only.

Stable failure contract: code `node.agent_config_load_failed`, event `NODE_AGENT_CONFIG_FAILED`, op
`agent.LoadAgentConfig`; context includes `phase`, config `path`, and `field` when applicable, preserves the underlying cause,
and never includes configuration contents. Successful load emits `NODE_AGENT_CONFIG_LOADED` without configuration values.

The shared `command.AgentHealth` JSON changes from `xray_healthy` to `core_type` and `core_healthy`. N01 health uses a
narrow `CoreHealthProbe`; its P0 systemd implementation remains Xray-specific internally and runs
`systemctl is-active --quiet xray.service`. N02 health JSON propagation follows the shared DTO.

## Allowed paths

- `cmd/xnode-agent/**`
- `internal/contracts/command/**`
- `internal/node/agent/**`
- `internal/node/ipc/common/**`
- this task document only

The Worker must not edit PM01 README, tracking #21, global/core/catalog/source/archive docs, other PM paths, `go.mod`, or
any path outside this list. Conflicts or required cross-path changes return to PM01; PM01 escalates to Supervisor.

## Verification

- Unit tests and at least one real-file/call-boundary integration test.
- Prove 5-second default, explicit duration, default and explicit paths, explicit loopback API address, strict unknown-field
  rejection, invalid/missing config stable errors and context, no leaked config content, and read-only behavior.
- Prove core-neutral health DTO JSON and N01 → N02 propagation while the concrete P0 adapter still checks xray.service.
- Run focused tests, focused race, affected `go vet`, `gofmt`, `git diff --check`, strict changed-path audit, and full
  `go test ./... -count=1` before handback.

## Forbidden scope

Do not implement N01-F01/F03/F05/F06, N02-F03, framing/serve loop, scheduler, CLI/user-reachable IPC, Bundle/compiler/runtime,
sing-box, a broad unified adapter, configuration fallback/retry/multi-format support, new schema/API/DB ownership, or unrelated
defensive machinery. Do not delete existing business/fallback behavior; report any perceived need first.

## Documentation and handback

This file is the Worker-owned current/evidence record. Keep it concise and update it with exact session/worktree, commits,
PR, changed paths, tests, review corrections, limitations, and clean/dirty state. Apply archive relevance rules; if an index or
cross-owned document needs a change, give PM01 the exact location rather than editing it. Return Function, candidate/accepted
head, PR, paths, reproducible evidence, provider/consumer boundary, deviations, and remaining unimplemented scope.

The Worker starts through `docs/README.md` unique chain, then reads `USER_REQUIREMENTS`, `USER_DIALOGUE`, archive index,
`routes/PM_INDEX.md`, this task file, PM01 README, `DELIVERY`, `PRODUCT`, `STATUS`, Issue #684/tracking #21, and fresh
Session/Git/GitHub/code facts. Expand only the two 2026-08-23 Agent-config/Core archive records named by PM when needed.

## Worker handback evidence (2026-08-23)

- Session: `01a02e88-6bc3-7172-abc9-d739b8490114`; model `gpt-5.6-luna / max`; user `capi`; HOME `/home/capi`.
- Actual cwd/worktree: `/home/capi/.codex/worktrees/506e/xui`; filesystem fully accessible; branch
  `codex/pm01-n01-f02-load-agent-config`; baseline and initial HEAD
  `3e60c430d304b35aca542ace2dbe35af26689000`; `main`/`origin/main` baseline
  `3ce06d858bd9230ddcad10d63f9bb38917d86d65`.
- Candidate implementation head: `beffaf4` (`feat(node): load strict agent config`); Worker evidence commit:
  `3c6932e` (`docs(pm01): record N01-F02 worker evidence`). Unique draft product PR: [#686](https://github.com/wcyws/xui/pull/686),
  with `Closes #684` and `Refs #21`.
- Changed implementation/test paths: `internal/contracts/command/health.go`, `internal/node/agent/config.go`,
  `internal/node/agent/config_test.go`, `internal/node/agent/health.go`, `internal/node/agent/health_test.go`,
  `internal/node/agent/health_boundary_test.go`, `internal/node/ipc/common/agent_health_handler_test.go`.
  No `cmd/xnode-agent` package existed on the baseline, so no lifecycle/CLI shell was added.
- Evidence: `go test ./internal/node/agent ./internal/node/ipc/common -count=1`; focused race for both packages with
  `-count=10`; affected `go vet`; `gofmt`; `git diff --check`; and `go test ./... -count=1` all passed. The config tests
  read actual temporary files, verify defaults/explicit values, strict root/core fields, trailing JSON, invalid/missing/
  unreadable input, stable context/cause, no value leakage, and unchanged file bytes/mode. The public
  `LoadAgentConfig()` remains fixed-path only; the test-only internal path helper exists solely to exercise a real file
  without introducing an alternate-file production API. Health boundary tests prove core-neutral DTO JSON and N01→N02
  propagation; the concrete P0 probe still asserts `systemctl is-active --quiet xray.service`.
- Review: Standards and Spec found no implementation, behavior, or scope finding. The only review note was the required
  current-task evidence, recorded here. The review source had no `docs/agents/issue-tracker.md`; no out-of-scope setup
  change was made.
- Limitations/remaining scope: no N01-F01/F03/F05/F06, N02-F03, scheduler, serve loop, CLI, user-reachable IPC,
  Bundle/compiler/runtime, sing-box adapter, env/CLI/fallback/retry, or broad Core interface was implemented. The final
  local worktree is clean after the PR push; PM handback is ready.

## PM acceptance and closeout (2026-08-23)

- First fixed-head review at `c481127aa21408ef5db056b0a2d0fb232e71cc1a`: Spec 0 findings; Standards found one
  PM-owned stale current statement and no product-code or smell finding. PM corrected only `docs/pm/PM01/README.md`.
- Accepted head `819bd84d4e533d88962ea899038d3ab51a5042ea`: Standards 0 findings; Spec 0 findings. PM fresh
  focused tests, focused race, affected vet, full `go test ./... -count=1`, gofmt, diff-check and strict nine-path allowlist
  all passed.
- Product PR #686 merged as `53370ec3c92ff9c7f2bf1349fa233c26cbf9697e`; Issue #684 closed automatically.
- PM01 lifecycle/documentation closeout is published through PR #687.
- Worker Session `01a02e88-6bc3-7172-abc9-d739b8490114` was archived after clean merged handback. Worker worktree
  `/home/capi/.codex/worktrees/506e/xui`, local product branch and auto-deleted remote product branch were all precisely
  removed. Active Worker is none; no next Function was started.
