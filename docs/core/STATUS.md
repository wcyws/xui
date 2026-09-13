# XUI 当前状态

更新时间：2026-09-13。以下是 Supervisor 最近核对的高层事实；Git/GitHub/Role 和代码状态使用前仍须 fresh 查询。

## 当前任务与角色

- 用户要求 capi Supervisor 持续按既定角色流程推进；不重复索取常规派遣授权，不在中间汇报停下。产品删除、范围冲突和正式交接仍遵循[当前用户要求](../user/USER_REQUIREMENTS.md)。
- Supervisor：`01a098b7-7cf0-7c71-a06c-d12f867b6f29`，assigned `/home/capi/.codex/worktrees/afd7/xui`。真实 turn_context 已核验 capi 自身环境、Astra medium、完全访问、approval never；前任 `01a09821-6930-72f2-a5d8-9f81ae36058a` 已收到接管证据并归档，共享 `/work/xui` 保留。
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

## 本轮接管与下一步

交接文档 [PR #1178](https://github.com/wcyws/xui/pull/1178) 已合并，#1177 CLOSED；接管 fresh HEAD=origin/main=`913e15cc5404c9a37795036c8bc6cb8c1f0e0a61`。已核验近期合并与归档列表：无待返回 PM，近期任务分支和临时工作区已回收。旧 Zcode 队列和其他历史工作区不恢复、不清理。

[Issue #1179](https://github.com/wcyws/xui/issues/1179) / [PR #1180](https://github.com/wcyws/xui/pull/1180) 记录继任与[运行状态跨 PM Review](REVIEW_2026-09-13_RUNNING_STATE.md)。Reviewer `01a098b9-4f11-7441-b539-a7242f1ccbc4` 已 completed/idle、归档，干净临时工作区已回收；交付完成后无待返回 PM；当前 PM08 `01a098c6-64a8-7bb0-8271-9c35d129b354` 已正式 active，执行 [Issue #1182](https://github.com/wcyws/xui/issues/1182)。

下一最小组由 PM08 集成：N03-F07/F08、N07-F01、N02-F10，附 PM09 N10-F03 直接适配与 schema 前向迁移。旧 A/B schema 仍由真实 migration runner 注册，现存 Slot 读链只有测试组装；不得声称单运行状态已接入生产。

用户已批准具体业务删除与旧库策略：替换 SlotRepo/GetSlots/slot.list 和 PM09 A/B 读取为单配置状态；保留历史 v4 migration 身份，接续现有最高版本前向迁移；保留唯一 active 元数据为待核对来源，移除非 active 槽元数据，不能据旧 active 推定实际运行或已应用。其他 state 表、计数/raw baseline、配置/二进制及必要恢复副本保留，不停当前服务、不删除整个 state.db、不物理回收旧文件。尚未执行任何该范围删除。

完整 Apply 还缺真实 Core 配置/进程绑定、运行身份确认及 PM10 资格/限制执行；这些属于 owning PM 后继实现合同，不能使用 systemctl start 的 nil、policy 存储或 unknown 回执冒充完成。目录与 PM current 的精确纠正清单已保存在 Review，由获授权 owning Role 在后续落盘。

最新裁决按[用户原文](../archive/2026-09-13_USER_RUNNING_STATE_APPROVAL.md)：实现细节先仔细审核参考源码并结合 XUI 自主落定，只有重大冲突才询问用户。本片删除范围已批准，不重复申请。

PM08 assigned `/home/capi/.codex/worktrees/e08c/xui`，真实 turn_context 已核验 Astra medium、完全访问、approval never；由 PM 创建/管理唯一 Luna max Worker、维护领域文档和完成普通产品 PR 验收/合并。Supervisor 不介入 Worker 实现。
