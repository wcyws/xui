# N03-F23 / N03-F24 — Current Node TrafficPolicy

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：在一个 PM10-owned deep module 内实现 shared typed TrafficPolicy contract、Node-local singleton current-policy 原子替换与 typed mode reader。

包含 Function IDs：N03-F23 `ReplaceCurrentTrafficPolicy(ctx, policy)`、N03-F24 `CurrentNodeUsageMode(ctx)`。Function Issue #768；PM tracking #715；唯一 branch `pm10/n03-f23-n03-f24-current-policy-768`；只允许一个产品 PR。

合同与数据流：`internal/contracts/trafficpolicy` 定义 string-backed `NodeUsageMode` 三值 `max_in_out`、`sum_in_out`、`outbound_only` 及 `TrafficPolicyDocument{node_usage_mode}`。已解码并验证的 typed document → N03-F23 → caller-owned/migrated `state.db` 中 PM10-owned singleton current-policy row；N03-F24 从同一 row 返回 typed mode。缺失、非法 stored value 或 DB read failure 直接返回 error，不得 default/fallback。

兼容要求：`internal/node/traffic.NodeUsageMode` alias shared type，并保持已有 public constant names/values 与 `ComputeNodeUsage` API。修改前 fresh 枚举仓内 callers，并向 PM 报告 exact compatibility impact。

状态边界：N03-F23 必须用单条 SQLite statement 原子 insert/replace singleton；replacement 不清零、不修改 `traffic_counters` 或其他 usage/enforcement state。使用现有 state.db 与 PM10-owned `migrations/node/traffic`；运行时不得另建文件、DB、daemon、slot binding、bundle-current pointer，亦不得复用 traffic_counters。任务明确允许的 source/test 路径仅用于实现与验证，不改变上述运行时边界。

允许代码：`internal/contracts/trafficpolicy/**`、`internal/node/state/trafficpolicy/**`、`migrations/node/traffic/**`；为 alias/兼容验证可修改 `internal/node/traffic/node_usage.go` 与对应 focused test。PM10 migration compatibility allowlist additionally permits only mechanical setup changes in `internal/node/state/counters/repository_test.go` and `internal/node/traffic/counter_service_test.go`, so both existing counter consumers apply the full canonical migration list; counter schema and assertions remain unchanged。允许文档：本文件；PM 负责 PM10 README/tracking/lifecycle。不得修改 PM07/PM08/Controller policy、active catalog、其他 PM current/source 或 Zcode。

错误/日志：采用现有 Node state repository 的 structured DomainError/cause/context 风格，为 replace/read 各自提供稳定 operation/event/failure identity；missing 必须保留 domain not-found identity，invalid stored value 与 DB read failure 必须可区分且保留 cause。不要增加 retry、多层 wrapper、fallback 或无需求校验。

最小证明：三值 typed contract/严格 validation；singleton insert/replace 始终一 row；reopen 后读取；missing/invalid stored mode 失败；replace/read 前后 seeded traffic_counters 完全不变；NodeUsageMode alias/API compatibility。运行 focused test/vet、gofmt、diff/path check 和 fixed-head Standards + Spec review。

不在本任务：N08-F04、C23-F01/C23-F09、C19-F01、N02-F09、identity/report seam、N05-F01、scheduler/Agent runtime、quota/enforcement、Controller/UI，以及任何商业计费、余额、订单、价格、套餐或支付语义。三值只表示节点流量用量计算/计量模式。

启动链：从系统实际分配 cwd 的 `docs/README.md` 唯一链开始，完整读取 USER_REQUIREMENTS、USER_DIALOGUE 索引、archive 索引、Worker route、本文件、PM10 README、live #715/#768、DELIVERY/GITHUB、active N03-F23/N03-F24/N05-F01/N08-F04 catalog/call edges 与实际 state/migration/code。archive/source 只作线索，不恢复动态结论；Worker 不读取、管理或等待 Zcode，候选只报 PM。只使用实际分配 cwd/worktree，不切换或修改共享 `/work/xui`。

## Compatibility report

Fresh enumeration at implementation base `82f04308af3062cf8ace473ef317a16020cd3c57` found only `internal/node/traffic/node_usage_test.go` consuming `NodeUsageMode` and `ComputeNodeUsage`; there are no other in-repository production callers. Replacing the local defined type with an alias to `internal/contracts/trafficpolicy.NodeUsageMode` preserves the existing public constant names and string values, the `NodeUsageModeInboundOutbound` compatibility alias, and the `ComputeNodeUsage(NodeUsageMode, NodeUsageDeltas) int64` signature and behavior. The active catalog edges N08-F04 → N03-F23 and N05-F01 → N03-F24 are future consumers; neither is implemented in this task, so no consumer change is required now.

## Implementation current

Implemented the PM10-owned shared `NodeUsageMode`/`TrafficPolicyDocument` contract with strict JSON decode and typed validation; the existing `internal/node/traffic.NodeUsageMode` is now an alias with unchanged constants and `ComputeNodeUsage` behavior. The canonical `migrations/node/traffic.Definitions()` now returns the ordered version-2 `traffic_counters` and version-3 `current_traffic_policy` migrations. `trafficpolicy.Repository` binds the caller-owned migrated `state.db`, replaces singleton row `singleton_id=1` with one SQLite UPSERT, and reads/validates the stored mode through `NodeUsageModeProvider.CurrentNodeUsageMode(ctx)`.

The repository never writes `traffic_counters`; missing rows return the generic not-found identity, invalid stored modes return the policy-invalid identity, and database failures retain the read/replace operation identity and underlying cause. Focused tests prove strict values, singleton insert/replace, reopen persistence, counter state preservation, invalid/missing failures, repository causes, and alias/API compatibility.

## Verification and review current

- Base/fixed point: `82f04308af3062cf8ace473ef317a16020cd3c57`; implementation commit: `49c0b04feb30f7e2b10dbd18afbaaaa378874889`; same-branch strict JSON repairs: `27f146339542b4d0634c0a5630bb5564d1b9a20e` and `4fd7eb856263d71cbb2d6513870effbef8e94e89`.
- Final focused validation after `e42ae33`: `go test -count=1 ./migrations/node/traffic ./internal/contracts/trafficpolicy ./internal/node/state/trafficpolicy ./internal/node/state/counters ./internal/node/traffic` PASS; matching `go vet` PASS; `gofmt` and `git diff --check` PASS. The broader affected-package validation also passed before the final strict JSON repair.
- One full-suite run at implementation head `49c0b04` passed every package except the known root `permission_probe` case in `internal/node/ipc/common/listen_unix_socket_test.go`; no task package failed.
- Fixed-head review was run on `82f0430...HEAD` with parallel Standards and Spec axes. JSON exact-key/duplicate findings were repaired on the same product branch. The migration-entrypoint finding was repaired in `e42ae33` by making canonical `Definitions()` return ordered v2/v3 definitions and removing `CurrentPolicyDefinitions()`; PM01's runner/registry and N05-F01 consumption remain outside this task, and the provider remains the requested one-method future seam.
- PM10 created the unique product PR [#769](https://github.com/wcyws/xui/pull/769) after accepting the repaired head. PM10 owns merge, Issue close, and branch/worktree reclamation. Last fresh remote target check before implementation was `origin/pm10/n03-f23-n03-f24-current-policy-768@f43aaf3`, then PM10's docs-only startup head `82f0430` was fast-forwarded locally; all repairs remain on the same unique ref.
- Residual handoff dependency: the future state-db composition owner must apply canonical `migrations/node/traffic.Definitions()`; it now receives both ordered PM10 migrations through the existing entrypoint. This Worker did not modify PM01's shared runner/registry or start N08-F04/N05-F01.

## Ready handoff current (post-acceptance repair)

- Fixed-head re-review target: `82f04308af3062cf8ace473ef317a16020cd3c57...e42ae33`. Standards self-review: PASS with no hard finding; the explicit allowlist covers the two mechanical counter test-helper updates, with no counter behavior/schema/assertion change. Spec self-review: PASS; canonical `Definitions()` now creates v2 `traffic_counters` then v3 `current_traffic_policy`, and the second migration seam is gone.
- Auxiliary review window was bounded to two 30-second waits; both reviewers remained running without returning evidence and were interrupted. No further reviewer was created; equivalent same-fixed-head Standards/Spec evidence was completed locally.
- Migration compatibility impact: canonical `Definitions()` changes from one to two ordered entries. Both existing PM10 counter consumers now apply the full list; all counter schema and behavior assertions remain unchanged. No production caller/API signature change was found in the fresh caller enumeration.
- Startup head: `f43aaf3dee60d7d4c13fd4e6616a92381a249c4c`; implementation base/fixed point: `82f04308af3062cf8ace473ef317a16020cd3c57`; repaired implementation head: `e42ae33e36ce8a6ca0093ac7471d58e9c997922d`; Worker final pushed head: `a4e6e9990e13e8c1d30f79aa6ddd7cadb1d45b7f`. Worker detached-head fetch, non-force push, remote equality, and clean-worktree verification passed; PM acceptance then reran the focused tests/vet and diff checks before opening #769.

## Final lifecycle closeout

- Function Issue #768 is CLOSED and product PR #769 is MERGED at exact merge commit `19306d965bd0b081d223e5daa7cab4d55a245e5a`; merged-main focused test/vet passed.
- Formal Worker Session `01a0333a-5e82-7302-af9f-6152147fb4a5` is archived. Its clean worktree `/root/.codex/worktrees/4d3c/xui`, local product branch, and remote product branch were removed after merge.
- PM tracking #715 remains open for the remaining PM10 domain. The next dependency is the stable user-to-client/report seam; N08-F04 and N05-F01 remain explicit future consumers and are not claimed complete here.

文档责任：启动、关键节点和 Ready handoff 时按相关性整理本文件，保留可恢复的合同、状态、证据、阻塞、依赖与下一步；只有真实相关内容转历史时才向 PM 交接精确 archive/index 位置，不只追加。冲突按 Worker → PM10 → Supervisor 上报具体路径、影响与待裁决项，不自行补造产品含义。
