# N01-F02 — LoadAgentConfig()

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
