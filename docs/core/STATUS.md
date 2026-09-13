# XUI 当前状态

更新时间：2026-09-13。以下是 Supervisor 最近核对的高层事实；Git/GitHub/Role 和代码状态使用前仍须 fresh 查询。

## 当前任务与角色

- 用户要求 capi Supervisor 持续按既定角色流程推进；不重复索取常规派遣授权，不在中间汇报停下。产品删除、范围冲突和正式交接仍遵循[当前用户要求](../user/USER_REQUIREMENTS.md)。
- Supervisor：`01a09821-6930-72f2-a5d8-9f81ae36058a`，assigned `/work/xui`，capi 自身环境与认证。
- N08-F05 已通过 [PR #1176](https://github.com/wcyws/xui/pull/1176) 合并，merge `fff391646abb456b0875f938148261b32c41566b`，#1175 CLOSED。PM08 `01a098aa-3324-75a3-940e-78f672e19cf0` 已返回最终证据、完成并归档，干净 5133 worktree 已回收；Worker 由 PM 完成归档和回收。当前无待返回的已派 PM。
- PM07 `01a09884-aa1d-7fe0-b199-03f9fe61f99f` 已完成并归档，干净临时 worktree 已回收。其 Worker 已由 PM07 完成归档和回收，没有待返回的 PM07。

## 最近交付

- 全面文档集成 [PR #1168](https://github.com/wcyws/xui/pull/1168) 已合并；阶段 Review 与继续推进记录 [PR #1170](https://github.com/wcyws/xui/pull/1170) 已合并。[审查范围](REVIEW_PROGRESS.md)和[Apply 阶段 Review](REVIEW_2026-09-13_APPLY_CONTRACT.md)只证明其实际阅读/核对范围，不等于全产品完成。
- PM07 `BUNDLE-CONTRACT + N08-F02` 及直接消费者已通过 [PR #1172](https://github.com/wcyws/xui/pull/1172) 合并，merge `949124c7016fdb3bf3b236a801ffdf133675a53d`；#1171 CLOSED。随后 N07-F03、N08-F05 均已合并，交接前 fresh origin/main 为 `fff391646abb456b0875f938148261b32c41566b`。
- Bundle v2 表达本次配置标识和实际运行/恢复结果，旧 Slot/暂存切换字段、阶段及 A/B 专属校验已按用户批准删除，不兼容旧 Bundle 协议；现有直接消费者已迁移。旧状态库、slot.list、PM09 旧读链及失败恢复保留。
- PM07 独立完成两个目标包测试、直接消费者编译及真实 Bundle→Inspect→MetaRepository target→Extract 核对；产品分支本地/远端均已回收。具体代码/验证证据见 PM07 README 与 #1171/#7/#41，Supervisor 只核对高层闭环。

- PM08 N07-F03 候选配置检查已通过 [PR #1174](https://github.com/wcyws/xui/pull/1174) 合并，#1173 CLOSED。真实 N04-F01 调用、标识/结果/错误 cause 保留、候选/有效配置/策略字节不变经 PM 独立验证。原 PM08 `01a09893-cbd7-7a12-8944-153010cca4f9` 与 Worker 已归档，干净临时工作区和任务分支均已回收。

## 后继边界

N08-F05 已真实消费 N07-F03→N04-F01，连接 Bundle 本次标识与临时候选检查；结果及错误 cause 原样返回，非 xray 明确拒绝。PM 独立 deploy/xray 测试通过，成功和拒绝路径的候选/有效配置/策略字节保持不变。这条检查链不提交配置、策略或运行状态，不启停 Core，不实现 Apply。精确证据见 PM08 README 和 #1175/#1176。

N08-F06、N07-F04、单运行状态存取与 PM09 读链迁移、PM10 资格/限制执行仍是后继工作。collection-policy 落库和现有 leaf 不能冒充完整 Apply 或限制生效；调用依赖未闭合时不得用 no-op 凑主链。中心持久化/显式 Push、节点额度独立、用户额度跨节点和离线补账规则继续以 PRODUCT 为准。Zcode 未启用。

## 共享工作区保全

`/work/xui` 的共享本地 main 仍为旧基线 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，不是远端当前代码；原 main/index 与已有成果不 reset/clean/checkout 覆盖。原始与接管快照位于 `/tmp/xui-docs-preserve-20260912-01a09617` 及 `/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`。root 前任任务 `01a09617-d2f8-7d01-ad41-2b302b12d828` 与其工作区保留。

当前 capi Go 工具链为 `/home/capi/.local/go1.27.1`，由 owning PM/Worker 验证使用，未修改 go.mod/go.sum。正式 Role 仅在各自 assigned worktree 工作，永久 ownership 不因直接消费者例外而变化。

## Supervisor 上下文交接状态

当前 Supervisor 因多轮旧基线、额度中断及交付状态混用风险，已先冻结新增 Function，再等待唯一已派 PM08 N08-F05 自然返回。该链现已完整收口，无待返回 PM、无产品 blocker。已准备[完整交接与可复制提示词](SUPERVISOR_HANDOFF_2026-09-13.md)；下一步创建新的 capi Supervisor，继任者 fresh 确认后归档旧任务并继续推进。本文记录准备完成，不预先声称新任务已创建。
