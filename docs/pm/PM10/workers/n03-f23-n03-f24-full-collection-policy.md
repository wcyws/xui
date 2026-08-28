# N03-F23/N03-F24 — full collection policy contract and persistence correction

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

基线与 lifecycle：fresh `origin/main@70cfc9a2039af11c29735f7760650b2fdc477287`；正式 Worker Session
`01a04808-9829-7a01-a356-d04751b7473f`，`gpt-5.6-luna`/`max`，root saved project/host、完全访问/root own
environment，Codex allocated cwd `/root/.codex/worktrees/cbd4/xui`；clean startup
`f974d48ae0999e88bd2d89f41b0bfdacde073741`，PM 启动验收通过且 Worker active。

不在本任务处理：N05-F01、N08-F04 实现、C23-F09、PM04 identity、compiler maps、scheduler、telemetry、
quota/enforcement、Controller/UI、Agent startup、catalog/global canonical、其他 Function、Zcode 或任何 traffic
counter/cycle 行为修改。

文档整理：本文件保存 task current/证据，PM10 README 保存 Active Worker、验收、PR/merge 和下游交接；只有
真实迁移历史时才更新 archive/index。

上下文规则：遵守 `docs/README.md` 唯一启动链；精确读取
`docs/core/REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md`；fresh 核验 #715/#820、active catalog 的
N03-F23/N03-F24/N08-F04/N05-F01 与直接 edges、相关代码和 #817/#818/#819 production migration composition。
共享 `/work/xui` 只读；只在 Codex 创建流程分配的 cwd/worktree 工作；不得跨 Linux 用户 fallback；Zcode 未启用。

文档冲突：无。发现新的 product/canonical 冲突时停止受影响实现并报 PM，不自行猜测。
