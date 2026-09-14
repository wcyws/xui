# C07-F06 — InitializeNodeState

## Goal and ownership

- PM03 owns C07-F06 `InitializeNodeState`.
- Issue: [#992](https://github.com/wcyws/xui/issues/992); PM tracking:
  [#269](https://github.com/wcyws/xui/issues/269).
- Exact source base: `b7a9a6a669f3c136b9dda14729c4113624b00fdf`.
- PR [#993](https://github.com/wcyws/xui/pull/993) merged as `bd38741193b50b8db0cf256977eab9f15d87f8a5`; Issue #992 is closed.
- Implement one Controller-side call to the existing production provider and
  return PM01 `install.InitResult`. Do not create a shared `BootstrapPlan` or a
  competing output DTO.

## Current leaf interface and target gap

The implemented local plan `InitializeNodeStatePlan` contains only:

- exact Controller-owned `NodeID`;
- exact path of the Node-local, verified agent artifact (`AgentBinary`). This is an upstream prerequisite; the current leaf neither downloads nor verifies the artifact.

`InitializeNodeState(ctx, plan, sink)` must call the caller-owned C05-F05
`RunStream` exactly once with the exact context, NodeID and sink. The remote
command is exactly the following semantic command, with each dynamic value
shell-quoted safely while preserving its bytes:

```text
/usr/local/bin/xnode init --node-id <exact NodeID> --agent-binary <exact Node-local verified artifact path> --json
```

Do not trim, generate, replace, normalize or derive NodeID from hostname,
Bundle or another source. Do not transform the Node-local artifact path. Forward typed
stdout/stderr chunks unchanged to the caller sink. After successful command
completion, decode only the complete returned stdout as the existing
`internal/node/install/types.go` 中的 `install.InitResult`; then require returned `NodeID` to exactly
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
and Node-local agent binary and returns PM01 `install.InitResult`. PRODUCT requires both the invoked xnode and the agent artifact to be downloaded and verified on the Node before use; the download/verification orchestration is still missing. The current two-field plan carries a path, not verification evidence, and must not be reported as enforcing that prerequisite.

The existing PM01 N00-F01 provider performs detect, layout creation, state DB
migrations and exact `node.id` metadata persistence, agent binary installation,
and agent unit write plus daemon-reload. C07-F06 must truthfully consume those
existing effects but must not change `cmd/xnode` or `internal/node`, claim
C07-F05 complete, or describe this Function as full Bootstrap orchestration.
The current Agent unit is already config-only (`ExecStart={{AgentBinary}}`, no CLI/environment config). The remaining target gap is explicit Core type/API metadata from the same frozen center input: C07-F06 does not carry it, and PM01 `InitNodeConfig`/`InitNode` do not receive it or write `/etc/xui/agent/config.json`. The existing reader and unit do not substitute for that writer. No default address may be invented; see [PM README](../README.md#当前状态).

Current call/data flow:

```text
C07-F06 -> C05-F05 RunStream -> C05-F02 pooled SSH
  -> remote xnode init -> N00-F01 -> state DB/meta node.id + agent/unit effects
  -> stdout JSON InitResult -> C07-F06 exact NodeID verification -> caller
```

The pool obtains persisted Node/Auth/HostKey and authenticated Dial on a miss. Planned upper calls are C02-F15/C26-F06 -> C07-F09 -> C07-F06; they are not production composition yet.

C07-F02 and C07-F04 are already delivered. These three remote-operation leaves are available; C07-F09 and its downstream consumers remain
unfinished.

## Required proof

- exact command/value quoting; exact NodeID, Node-local path, context and sink;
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

## Original delivery evidence

- Implementation commit: `5c5d0291f0551ee1dba6d1dc8760a87d672f2786`.
- Changed paths: `internal/controller/bootstrap/node_state.go`,
  `internal/controller/bootstrap/node_state_test.go`, and this task file only.
- Verification passed: `go test -count=1 ./internal/controller/bootstrap
  ./internal/controller/sshtransport ./internal/node/install`; `go test -race
  -count=1 ./internal/controller/bootstrap`; `gofmt -l` on both touched Go
  files; `git diff --check`.
- Original integration evidence traversed C07-F06 → C05-F05 `RunStream` →
  C05-F02 persisted Node/Auth/HostKey pool → remote xnode init response →
  `install.InitResult` decoding. The production PM01 effects and still-planned
  C07-F09 upper caller are distinguished above.
- Existing side-effect boundary: C07-F06 only consumes the existing xnode
  provider's detect, layout, state DB migration/`node.id`, agent install, and
  unit write/daemon-reload effects; it does not change PM01 or claim later
  Functions complete.
- The original two-field leaf was accepted and merged; Core/API transmission, canonical config writing and complete Bootstrap remain missing as described above.

验证仅对应所列原交付版本；本轮为文档修复，未重跑产品测试。当前状态与入口见 [PM README](../README.md)。
