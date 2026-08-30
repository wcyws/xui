# C22-F01 real dependency and NodeSnapshot seam review

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

- Reviewer Session: `019ff017-4b1d-73f3-aad7-b6253e00f0ab`
- GitHub: [Issue #176](https://github.com/wcyws/xui/issues/176)
- Baseline: `main == origin/main == d8d6506e6724f118e9292c538289303f55a51d3a`
- Branch: `codex/reviewer-c22-f01-dependency-seams`

## 检查范围

- C01-F10、C01-F35、C05-F04、C22-F01..F04、N10-F06、N10-F07、N02-F08 的 active contracts/edges；
- `internal/controller/nodes`、`internal/controller/store/nodes`、`internal/controller/app` 与当前 `internal/node`/`cmd/xnode` 的直接相关真实代码；
- immutable planning 中上述 Function 的原始 contract，仅用于判断 durable requirements 是否足以冻结 NodeSnapshot，不修改。

未读取 Reference；仓库事实已足以确认缺口，而外部项目不能替 XUI 发明产品 schema。

## 真实证据

- 当前代码只有 Node entity、nodes migration 与 C01-F06 Create；C01-F10 `NodeRepo.List` 不存在。C22-F01 因此没有 production node source。
- `internal/controller/sshtransport` 不存在；C05-F04 `Run` 不存在，并且它还直接依赖未实现的 C05-F02。
- `internal/controller/telemetry`、`internal/controller/store/snapshots`、`migrations/controller/snapshots`、`internal/node/metrics` 与 `internal/node/ipc/telemetry` 均不存在；C01-F35、C22-F02..F04、N10-F06、N10-F07、N02-F08 都未实现。
- active graph 已有 C22-F01→C22-F02、C22-F02→C05-F04/C22-F03/C22-F04、C22-F04→C01-F35、N02-F08→N10-F07→N10-F06；但遗漏 C22-F01 使用 C01-F10 枚举节点的 production edge。本 review 增加该 active edge，active edge count 646→647。
- durable contracts 只明确：C22-F03 校验契约版本并保留 raw JSON 供 debug；N10-F06 组合各采集段且每段有 duration/error；C22-F02 poll failure 标记 offline 且不影响节点；C22-F04 更新 latest/可选历史并在状态转换时生成 event。它们没有列出 concrete fields、JSON key/type、version encoding、unknown-version policy 的表示形式，或 parsed/raw persistence shape。

## 结论

### 1. C22-F01 仍不可真实实现

C22-F01 不是当前第一 product slice。它必须同时拿到真实 node enumeration 与真实 C22-F02；后者必须通过真实 SSH command 获取 node-produced snapshot，并完成 parse/store。任何 production no-op node source、fake PollNode、固定 JSON、空 parser/store 或只在测试中存在的 producer 都不能解除 C00-F05 blocker。

### 2. 最小 truthful dependency DAG

```text
PM02 C01-F10 NodeRepo.List (unfiltered/all-node path)
  └─> PM09 C22-F01 node source

PM03 C05-F01 -> C05-F02 -> C05-F04
  └─> PM09 C22-F02 transport

PM09 NodeSnapshot concrete contract gate
  ├─> real N10 collectors -> N10-F06 -> N10-F07 -> N02-F08
  ├─> C22-F03 parser
  └─> C01-F35 -> C22-F04 store

C05-F04 + node producer + C22-F03 + C22-F04
  └─> C22-F02

C01-F10 + C22-F02
  └─> C22-F01 fixed 30-second scheduler
      └─> PM00 C00-F05
```

Branches in this DAG may proceed independently only when their owned paths and concrete contracts do not overlap. The arrows are readiness dependencies, not permission to group multiple Functions into one Worker.

### 3. Ownership and minimal seams

- PM02 owns C01-F10 and Node persistence. C22-F01 consumes it as the production node source; PM09 must not duplicate node storage or invent an in-memory registry.
- PM03 owns C05-F01/C05-F02/C05-F04 and returns real command stdout/stderr/exit information. PM09 must not implement SSH or bypass C05-F04.
- PM09 uniquely owns the shared NodeSnapshot contract plus producer N10-F06/N10-F07/N02-F08, controller parser C22-F03, persistence C01-F35/C22-F04, PollNode C22-F02, and scheduler C22-F01. One PM must keep wire, parsed, stored, error and offline semantics coherent; Controller and Node must not define competing snapshot types.
- PM00 owns only the existing `NodePollingScheduler.ScheduleNodePolling(context.Context) error` consumer seam and later C00-F05 lifecycle integration.

No new registry, plugin, generic scheduler framework, retry framework, event bus or production fallback is required.

### 4. NodeSnapshot freeze decision

The concrete NodeSnapshot contract **cannot be frozen now from durable requirements without inventing fields**. This review freezes only the following semantic constraints:

- there is one PM09-owned versioned wire contract shared by node producer, controller parser and snapshot storage;
- raw JSON remains retrievable for debug and must not be silently reconstructed from the parsed value;
- every real collector section reports its own duration/error semantics;
- unsupported/invalid wire data is a parse failure, never silently accepted as a zero snapshot;
- a command/parse poll failure follows C22-F02 offline behavior without stopping other nodes; a Controller persistence failure remains observable and must not be misreported as proof that the remote node is offline;
- production code cannot substitute missing collectors, transport, parser, repository or store with fake/no-op behavior.

Before implementing N10-F06/C22-F03/C01-F35, PM09 needs a concrete contract decision covering exact fields/types, JSON keys, version representation/evolution, raw/parsed persistence shape, and the offline observation representation. Reference may inform a precisely documented question, but cannot choose these XUI requirements.

## Exact first PM/Function slice

**PM02 / C01-F10 `NodeRepo.List(ctx, filter)`**, restricted to the scheduler-required unfiltered/all-node repository path. This is the smallest existing leaf that advances C22-F01 without depending on the unresolved NodeSnapshot schema or SSH chain. The broader filter vocabulary remains PM02-owned and must not be invented in this slice.

Focused proof:

- migrated temporary SQLite with multiple real Node rows, close/reopen, then the unfiltered path returns every persisted Node exactly once in deterministic order;
- empty database returns a non-nil empty result;
- context cancellation and closed-DB/query failures preserve the repository's stable `NODE_REPO_LIST` diagnostic/cause;
- read-only proof: no transaction, migration, DB lifecycle, credential lookup, telemetry or polling side effect.

This slice does not claim C22-F01 readiness. After it, Supervisor chooses another leaf from the DAG; C22-F01 starts only after all direct providers are concrete.

## Adopted / rejected decisions

Adopted:

- add active C22-F01→C01-F10 and record 647 active edges;
- keep current Function ownership; PM09 owns the end-to-end snapshot contract, PM02 owns nodes, PM03 owns SSH, PM00 owns the consumer seam;
- preserve C00-F05 as blocked until real C22-F01;
- start with PM02 C01-F10's unfiltered/all-node path.

Rejected:

- starting C22-F01 before C22-F02/node source exist;
- production fake/no-op polling, fixed JSON, empty parser/store, or test-only provider composition;
- inventing NodeSnapshot fields/version/storage DTO from generic names in the planning catalog;
- moving SSH, Node repository, or C00-F05 lifecycle work into PM09;
- using Reference to decide unspecified XUI product fields;
- broad telemetry/dashboard/SSH/cmd/config/static-SPA, adjacent CRUD, security/coverage/governance, or Dependabot work.

## Catalog and immutable planning audit

- active functions: 541;
- active points: 1598;
- active edges: 647 after the single new production dependency;
- Function IDs, points and ownership unchanged;
- immutable source planning files and hashes unchanged.

## Ready handoff

- Review result: Ready for Supervisor gate; docs/catalog only, no product implementation.
- Next implementation: PM02 C01-F10 restricted slice above.
- Blockers retained: concrete NodeSnapshot contract, real node producer chain, PM03 transport chain, C01-F35/C22-F03/C22-F04/C22-F02, then C22-F01; C00-F05 remains blocked.
- Supervisor owns merge, Issue #176 closure, branch/worktree cleanup and Reviewer Session archival.
