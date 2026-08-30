# N03-F23/N03-F24 — full collection policy contract and persistence correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：把 PM10-owned `TrafficPolicyDocument` collection contract 与 N03-F23/N03-F24 singleton store/read 从
既有 mode-only v3 修正为完整 typed policy；这是同一不可拆 persistence seam，不新增 Function ID/points。

目标与 typed contract：

```text
TrafficPolicyDocument / TrafficCollectionPolicy {
  node_usage_mode: NodeUsageMode
  client_identities: []ClientTrafficIdentity{client_id, xray_user_stat_identity}
  inbound_identities: []TaggedTrafficIdentity{object_id, xray_tag}
  outbound_identities: []TaggedTrafficIdentity{object_id, xray_tag}
}
```

- `node_usage_mode` 只允许 `max_in_out`、`sum_in_out`、`outbound_only`；四个字段在 JSON 中都必须显式存在。
- 三个数组可为空；每个元素的两个字段都非空。
- 同类 map 中 canonical object ID 或 Xray identity/tag 的任何重复、冲突或一对多映射均令完整文档无效。
- 不加入 display、credential、价格/账单、metadata、fallback 或第二套 policy 状态。

输入/输出与调用接口：

- N03-F23 `ReplaceCurrentTrafficPolicy(ctx, TrafficPolicyDocument) error`：先完整 typed validation，再用一次原子
  statement 替换 singleton 的完整 policy；验证或写入失败时旧 policy 零替换；不清零或修改 traffic counters/
  `cycle_usage`。
- N03-F24 `CurrentTrafficCollectionPolicy(ctx) (TrafficCollectionPolicy, error)`：一次 storage read 返回 exact full
  typed policy；missing、非法 mode/map、损坏 JSON/存储直接失败，无 default/fallback。
- 既有 v3 mode-only DB 必须有明确 forward upgrade：保留原有效 mode，并得到合法空 maps；不伪造 identity map，
  不静默 default。fresh production `core.MigrateStateDB` 后必须可完整 store/read。

主要/允许代码路径：

- `internal/contracts/trafficpolicy/**`
- `internal/node/state/trafficpolicy/**`
- `migrations/node/traffic/**`（仅在正确 v3 forward upgrade 确实需要时）

允许文档路径：`docs/pm/PM10/**`。PM_INDEX 已准确且本任务没有真实历史迁移，禁止制造 route/archive diff。

完成证据：strict JSON/typed tests 覆盖三值 mode、空 maps、合法 maps、空字段、canonical ID 重复、Xray
identity/tag 重复或冲突；repository/integration tests 覆盖完整原子替换、N03-F24 exact single full read、missing/
corrupt/invalid 直接失败、失败零替换、重开持久化、真实已存在 v3 mode-only DB forward upgrade 保留 mode 并得
空 maps、fresh production `MigrateStateDB` 后 full policy store/read、counter/cycle usage 不变。运行 focused tests、
affected race/vet、gofmt、diff 和严格 path checks。

修改链路与数据流：strict wire/typed validation → N03-F23 atomic singleton persistence → reopen/production migration
→ N03-F24 one-read decode/validate → future N05-F01 typed consumer。N08-F04 是未来下游 consumer，本任务不修改
PM08 路径。

GitHub：PM tracking [#715](https://github.com/wcyws/xui/issues/715)；Function correction Issue
[#820](https://github.com/wcyws/xui/issues/820)；唯一 branch `pm10/n03-f23-n03-f24-full-policy-820`；PR 待 Worker
实现后由 PM 创建和管理。

基线与 lifecycle：fresh `origin/main@70cfc9a2039af11c29735f7760650b2fdc477287`；replacement formal Worker Session
`01a048d2-373a-7ac3-a137-1d917b5cef92`，`gpt-5.6-luna`/`max`，root saved project/host、完全访问/root own
environment，Codex allocated cwd `/root/.codex/worktrees/6e98/xui`；clean startup
`1c9cb20f1d7b6400fbd7faf7040da224bd6f6882`，同一 branch/任务链继续。前 Worker
`01a04808-9829-7a01-a356-d04751b7473f` 已由 PM 归档；未读取其 worktree 或未提交内容作为事实。

当前实现与验证：implementation commit `6ea99cd0d9c569f9fe8bd1ff977a1c44cca4f0c1`。

- contract 提供 `TrafficPolicyDocument`/`TrafficCollectionPolicy` 与三类 typed identity；四个 JSON 字段均必需，
  数组可空，嵌套字段严格、空字段/未知字段/重复字段/重复或冲突映射直接失败；三种 usage mode 均保留。
- N03-F23 先完整验证，再用单条 singleton UPSERT 写入 mode 与完整 policy JSON；N03-F24 单次 QueryRow 读取并
  strict decode/validate；缺失、invalid、corrupt 或 mode/JSON 不一致直接失败。traffic counter/cycle_usage 不在
  写链中，失败 replacement 测试证明旧 policy 与 counter 全字段不变。
- PM10 migration v5 `upgrade_current_traffic_policy_collection` 为已记录 v3 mode-only row 添加 policy JSON，保留
  有效 mode 并 backfill 合法空 identity arrays；fresh production `MigrateStateDB` 后 full store/read 可用。
- PASS：`go test ./internal/contracts/trafficpolicy ./internal/node/state/trafficpolicy ./migrations/node/traffic`；
  `go test -race ./internal/contracts/trafficpolicy`；`go test -race ./internal/node/state/trafficpolicy`；affected
  `go vet`（上述三个 package）；`gofmt -l`、`git diff --check`、allowed-path check。
- 全仓 exploratory `go test ./...` 仍受授权范围外旧测试影响：`internal/node/deploy` mode-only test fixture 依赖
  可比较的旧 struct，`internal/node/state/core`/`internal/node/metrics` 仍把 production migration current version
  写死为 v4；另有既存环境相关的 `internal/node/ipc/common` permission-probe 失败。本任务不修改 N08-F04/PM01
  路径；下游应在消费完整 contract、migration version 时更新其测试。

不在本任务处理：N05-F01、N08-F04 实现、C23-F09、PM04 identity、compiler maps、scheduler、telemetry、
quota/enforcement、Controller/UI、Agent startup、catalog/global canonical、其他 Function、Zcode 或任何 traffic
counter/cycle 行为修改。

文档整理：本文件保存 task current/证据，PM10 README 保存 Active Worker、验收、PR/merge 和下游交接；只有
真实迁移历史时才更新 archive/index。

上下文规则：遵守 `docs/README.md` 唯一启动链；精确读取
`docs/core/REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md`；fresh 核验 #715/#820、active catalog 的
N03-F23/N03-F24/N08-F04/N05-F01 与直接 edges、相关代码和 #817/#818/#819 production migration composition。
共享 `/work/xui` 只读；只在 Codex 创建流程分配的 cwd/worktree 工作；不得跨 Linux 用户 fallback；Worker
不读取、管理或等待 Zcode，候选只报 PM。

文档冲突：无。发现新的 product/canonical 冲突时停止受影响实现并报 PM，不自行猜测。

## Final lifecycle closeout

- implementation commit：`6ea99cd0d9c569f9fe8bd1ff977a1c44cca4f0c1`；PM accepted head：
  `81186bd56316b9cd0f26d3bef13f9180c1c3bf4c`；final reviewed head：
  `c2b2f0304302b20acacf9c8d8f8bef8f52ddf4a1`；产品 merge：
  `eea5fd22ccbd252c36767e3e1edcefb5512bb5b5`。
- Function Issue #820 CLOSED；唯一产品 PR #821 MERGED。PM 在 merged product head 独立复跑 focused
  test/race/vet、`go build ./...`、gofmt/diff/path checks，并核对 atomic replace、single read、v3 upgrade 与
  counter/cycle preservation，结果 PASS。
- replacement Worker `01a048d2-373a-7ac3-a137-1d917b5cef92` 已归档；clean worktree
  `/root/.codex/worktrees/6e98/xui`、本地/远端产品 branch 已回收。原外部中断 Worker 保持归档，其 worktree
  未作为实现来源读取或清理。
- #715 保持 OPEN；N05-F01 仍等待 PM04 stable identity、compiler-applied identity/tag maps 与未来
  C23-F09→N08-F04 完整 apply consumer，不能因本 provider correction 单独声明 blocker 已解除。
