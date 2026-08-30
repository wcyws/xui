# C07-F06 — InitializeNodeState

Status: frozen for the unique PM03 Worker. This file is the Worker's only Role
current; closed-task instructions elsewhere are historical evidence only.

## Goal and ownership

- PM03 owns C07-F06 `InitializeNodeState` and the complete Worker lifecycle.
- Issue: [#992](https://github.com/wcyws/xui/issues/992); PM tracking:
  [#269](https://github.com/wcyws/xui/issues/269).
- Exact source base: `b7a9a6a669f3c136b9dda14729c4113624b00fdf`.
- Branch: `pm03/c07-f06-initialize-node-state`; PR target: `main`.
- Implement one Controller-side call to the existing production provider and
  return PM01 `install.InitResult`. Do not create a shared `BootstrapPlan` or a
  competing output DTO.

## Frozen contract

Create the private minimal plan `InitializeNodeStatePlan` with only:

- exact Controller-owned `NodeID`;
- exact path of the already-uploaded agent binary on the Node.

`InitializeNodeState(ctx, plan, sink)` must call the caller-owned C05-F05
`RunStream` exactly once with the exact context, NodeID and sink. The remote
command is exactly the following semantic command, with each dynamic value
shell-quoted safely while preserving its bytes:

```text
/usr/local/bin/xnode init --node-id <exact NodeID> --agent-binary <exact uploaded path> --json
```

Do not trim, generate, replace, normalize or derive NodeID from hostname,
Bundle or another source. Do not transform the uploaded path. Forward typed
stdout/stderr chunks unchanged to the caller sink. After successful command
completion, decode only the complete returned stdout as the existing
`internal/node/install.InitResult`; then require returned `NodeID` to exactly
equal the requested NodeID.

Use event `BOOTSTRAP_NODE_STATE` and stable phases `input`, `dependencies`,
`run`, `decode`, `verify`. Input/dependency failure, remote non-zero/provider or
sink failure, invalid JSON and NodeID mismatch must remain distinguishable.
Preserve cancellation and the underlying cause. Error/log diagnostics contain
only event, phase and node_id: never stdout/stderr, the complete command, agent
path, credentials or config.

No retry, backoff, fallback, output limit, health/keepalive, coalescing or other
unrequested mechanism.

## Real provider and side-effect boundary

The direct transport is C05-F05 `RunStream`. The production Node command is
`/usr/local/bin/xnode init --json`, which consumes the Controller-owned NodeID
and already-uploaded binary and returns PM01 `install.InitResult`.

The existing PM01 N00-F01 provider performs detect, layout creation, state DB
migrations and exact `node.id` metadata persistence, agent binary installation,
and agent unit write plus daemon-reload. C07-F06 must truthfully consume those
existing effects but must not change `cmd/xnode` or `internal/node`, claim
C07-F05 complete, or describe this Function as full Bootstrap orchestration.
The existing agent-unit behavior versus PRODUCT's config-only agent boundary
remains a separate complete-Bootstrap blocker in the PM01 owning chain.

Root chain:

```text
persisted Node/Auth/HostKey -> C05-F02 pool -> C05-F05 RunStream -> C07-F06
-> xnode init -> N00-F01 InitNode -> state DB migrations/meta node.id
-> JSON InitResult -> future C07-F09 -> C02-F15/C26-F06
```

C07-F02 and C07-F04 are already delivered. This Function removes C07-F09's
third real provider gap only; C07-F09 and its downstream consumers remain
unfinished.

## Allowed paths

- `internal/controller/bootstrap/node_state.go`
- `internal/controller/bootstrap/node_state_test.go`
- `docs/pm/PM03/workers/C07-F06-INITIALIZE-NODE-STATE.md`

PM03 alone may update `docs/pm/PM03/README.md`, tracking #269, the Function
Issue and PR for closeout.

## Forbidden scope

- `internal/node/**`, `cmd/**`, `internal/controller/sshtransport/**`;
- C07-F01/F03/F05/F07/F08/F09, HTTP/app/task runtime;
- systemd/unit/service-user behavior, agent config, slots, artifact/architecture
  matrices, migrations, catalog, core PRODUCT/STATUS, `go.mod`, `go.sum`;
- C13/C15, C16-F04, #17 and #298;
- deleting business, fallback or compatibility code.

## Required proof

- exact command/value quoting; exact NodeID, uploaded path, context and sink;
  exactly one `RunStream` call;
- real `InitResult` JSON decode;
- invalid JSON, NodeID mismatch, remote non-zero, sink/provider failure,
  cancellation and nil dependency;
- replaying the same plan reaches the existing idempotent provider;
- at least one real in-process SSH integration proving persisted
  Node/Auth/HostKey -> pool -> RunStream -> C07-F06;
- focused bootstrap/sshtransport/install tests, target race, touched-Go
  `gofmt -l`, and `git diff --check`.

Tests must also prove diagnostics do not expose stdout/stderr, full command,
agent path, credentials or config. Keep the proof minimal and tied to this
Function.

## Worker handoff and document responsibility

Worker records the final implementation head, exact changed paths, focused
commands/results, provider/consumer chain, side-effect boundary and remaining
blocker here. Keep this document concise; remove stale lifecycle text instead
of appending contradictory state. Fully obsolete material is deleted; only
implemented evidence that remains necessary is retained.

Follow `docs/README.md`'s unique startup chain, but as Worker use this file as
the Role route/current. Historical lookup: none unless current/code conflict,
then report the exact conflict to PM03 before reading one named historical
object. Document conflict: none at freeze. If one appears, report path, facts
and impact to PM03 and do not invent product behavior. Worker does not read,
manage or wait for Zcode; report any candidate to PM03 only.

The Worker must fresh verify its task/session ID, assigned `gpt-5.6-luna/max`,
uid/USER/HOME/CODEX_HOME, unrestricted filesystem/disabled approval, independent
cwd/worktree, exact branch/baseline/upstream, sudo/root ability and GitHub
`wcyws` authentication before editing. Work only in the assigned worktree.
