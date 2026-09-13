# XUI 当前状态

更新时间：2026-09-13。以下是 Supervisor 最近核对的高层事实；Git/GitHub/Role 和代码状态使用前仍须 fresh 查询。

## 当前任务与角色

- 用户要求 capi Supervisor 持续按既定角色流程推进；不重复索取常规派遣授权，不在中间汇报停下。产品删除、范围冲突和正式交接仍遵循[当前用户要求](../user/USER_REQUIREMENTS.md)。
- Supervisor：`01a09821-6930-72f2-a5d8-9f81ae36058a`，assigned `/work/xui`，capi 自身环境与认证。
- 当前派遣为 PM08 `N07-F03 CheckCandidateConfig`：[Issue #1173](https://github.com/wcyws/xui/issues/1173)。PM08 `01a09893-cbd7-7a12-8944-153010cca4f9` 已启动，assigned `/home/capi/.codex/worktrees/f158/xui`，实际 `gpt-6-astra / medium`、完全访问、approval never 已核对。Worker 由 PM08 创建、验收并记录；不得以此派遣记录代替实时 Active 状态。
- PM07 `01a09884-aa1d-7fe0-b199-03f9fe61f99f` 已完成并归档，干净临时 worktree 已回收。其 Worker 已由 PM07 完成归档和回收，没有待返回的 PM07。

## 最近交付

- 全面文档集成 [PR #1168](https://github.com/wcyws/xui/pull/1168) 已合并；阶段 Review 与继续推进记录 [PR #1170](https://github.com/wcyws/xui/pull/1170) 已合并。[审查范围](REVIEW_PROGRESS.md)和[Apply 阶段 Review](REVIEW_2026-09-13_APPLY_CONTRACT.md)只证明其实际阅读/核对范围，不等于全产品完成。
- PM07 `BUNDLE-CONTRACT + N08-F02` 及直接消费者已通过 [PR #1172](https://github.com/wcyws/xui/pull/1172) 合并，merge `949124c7016fdb3bf3b236a801ffdf133675a53d`；#1171 CLOSED。本轮派遣前 fresh origin/main 为该提交。
- Bundle v2 表达本次配置标识和实际运行/恢复结果，旧 Slot/暂存切换字段、阶段及 A/B 专属校验已按用户批准删除，不兼容旧 Bundle 协议；现有直接消费者已迁移。旧状态库、slot.list、PM09 旧读链及失败恢复保留。
- PM07 独立完成两个目标包测试、直接消费者编译及真实 Bundle→Inspect→MetaRepository target→Extract 核对；产品分支本地/远端均已回收。具体代码/验证证据见 PM07 README 与 #1171/#7/#41，Supervisor 只核对高层闭环。

## 后继边界

N07-F03 只消费现有 N04-F01 Xray TestConfig，关联候选配置标识并保留真实结果与失败原因；不提交配置、策略或运行状态，不启停 Core，不实现 Apply。精确接口和最小文件由 owning PM08 冻结。

N08-F05/F06、N07-F04、单运行状态存取与 PM09 读链迁移、PM10 资格/限制执行仍是后继工作。collection-policy 落库和现有 leaf 不能冒充完整 Apply 或限制生效；调用依赖未闭合时不得用 no-op 凑主链。中心持久化/显式 Push、节点额度独立、用户额度跨节点和离线补账规则继续以 PRODUCT 为准。Zcode 未启用。

## 共享工作区保全

`/work/xui` 的共享本地 main 仍为旧基线 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，不是远端当前代码；原 main/index 与已有成果不 reset/clean/checkout 覆盖。原始与接管快照位于 `/tmp/xui-docs-preserve-20260912-01a09617` 及 `/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`。root 前任任务 `01a09617-d2f8-7d01-ad41-2b302b12d828` 与其工作区保留。

当前 capi Go 工具链为 `/home/capi/.local/go1.27.1`，由 owning PM/Worker 验证使用，未修改 go.mod/go.sum。正式 Role 仅在各自 assigned worktree 工作，永久 ownership 不因直接消费者例外而变化。
