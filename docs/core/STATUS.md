# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-30
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

## 当前工作锁

- 正式 Supervisor Session `01a04c09-89b8-7d73-990b-ba22d331f6f8` 位于 root saved project/host，系统分配
  worktree `/root/.codex/worktrees/5898/xui`，模型 `gpt-5.6-sol` / reasoning `medium`。本 Session 已完成
  fresh 接管并自动续跑；没有跨 Linux 用户 fallback。用户要求本轮完成交接，当前已冻结新增产品调度，正在
  持久化 current 并创建继任 Supervisor。
- PM04 C01-F12 已通过 Function #842 / 产品 PR #843 闭环；原 PM/Worker 已结束并归档，唯一实现 branch 与
  clean Worker worktree 已回收。当前无 Active Reviewer、PM 或 Worker；tracking #830 保持 OPEN。
- 当前 fresh durable main 是 PM closeout `1b796800d6231b3ac8726d3e9221a079877026f2`；C01-F12 产品 merge
  `2fd8a973fd306d8a2ae38da1372e27925901b492`。C01-F12 已解除 C09-F08 的 GlobalClient read-provider
  blocker，但不代表 C09-F08、compiler maps、C23-F09 或 N05-F01 可用。

## 当前 blocker 与下一步

1. N03-F06 A/B `SlotRepo.GetPair()`、N03-F02 production migration composition 与 N07-F01
   `SlotService.GetSlots()` 已形成真实 provider 链。N02-F10 已通过 Issue #802 / PR #803 完整闭环：accepted
   product head `2dffda145ad5541c6d666869ff8048332dffc65e`，final reviewed head
   `449e58211f07686673ac28ecb15c6a8f35df0319`，merge
   `efd84e5f5004e667a966bbb2fc4a6d2040a2903b`，PM durable closeout
   `e35a5c51deb4b6f16076ac67240ff35afca6a5ec`。`slot.list` 已通过真实 registry/N02-F03
   `HandleCommand` success/error wire 消费 N07-F01；无 workaround、functional debt 或 blocker。完整 Node IPC
   accept/serve loop 与 startup composition 仍未实现，不能声称用户可达 Agent IPC runtime 已闭环。
2. N10-F03 已通过 Function Issue #806、产品 PR #807 与 PM durable closeout PR #808 完整闭环：accepted
   head `b962ed7cf8edaa3c7c903d52e0f59703207be3da`，产品 merge
   `5f9e20300d78d4a73d59dfdf1dd7f0036776f1e7`，current main
   `7db56b134a013d9a3403cce5dfa05d02711f8467`。`SlotSnapshotCollector` 对 N07-F01 `GetSlots()` 恰一次调用并
   原样返回既有 SlotPair/error；真实 migration → repo → service → collector 已闭环。N10-F06 与其他 N10
   collectors 仍未实现，不能声称完整 NodeSnapshot/telemetry caller 可用。
3. N05-F01 identity/report canonical 已由 docs-only PR #810 冻结，完整合同见
   `REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md`。N05-F01 仍不可启动，真实 prerequisites 是：
   PM04 C09-F08 stable client/stat identity typed view；compiler-applied user/tag maps；
   C23-F09→N08-F04→N03-F23/N03-F24 完整 collection policy apply/read。N03-F12/N05-F04、
   N03-F23/N03-F24 与 N08-F04 full apply 已完成，不再是 blocker；PM04 typed identity、compiler maps 与
   C23-F09 仍未完成。
   `TrafficCollectReport` 只含 raw_stats、ignored_stats、counters_updated、committed_node_usage_delta、
   boot_changed，不把 canonical 文档或 fake/schema-only 交付当作 blocker 已解除。
4. PM04 C01-F11/C01-F12/C01-F16/C01-F18 已提供真实 Global Client create/read 与 binding upsert/list
   repository 基础。下一条最小主链是 PM04 C09-F08 `ListNodeClients`，严格按 2026-08-29 provider Review
   先恰一次 C01-F18，再按 binding 顺序调用 C01-F12；不得改变冻结的 C01-F18/NodeClientBinding 合同或新增
   Function。PM06 compiler-applied maps 在派发前仍需明确唯一 C17 provider 与 active call edge；PM10 C23-F09
   必须等待 C09-F08 和该 compiler provider。Zcode 保持未启用。
5. N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。N04-F02 `StartSlot` 仍缺真实
   CoreSlot/systemd environment/symlink 合同；N02 仍无 accept/serve loop、startup composition 和用户可达 IPC。

## 与 N05-F01 相关的已完成前置

| 能力 | Fresh 合并证据 | 当前边界 |
| --- | --- | --- |
| N05-F02 stat name parser | #716 / #717 / `32231e1` | pure leaf，尚未接入 collector |
| N05-F03 raw delta | #722 / #723 / `6c4161f` | 保留历史累计，尚未接入 collector |
| N04-F06 Xray stats query | #734 / #739 / `1083beb` | 真实 loopback gRPC provider |
| N04-F10 Xray boot identity | #753 / #754 / `297dc07` | 真实 process identity provider |
| N05-F05 三种计量模式 | #752 / #756 / `57813c5` | pure node usage 计算 |
| N03-F10 counter baseline read | #757 / #758 / `e1b9588` | 真实 SQLite read |
| N03-F12/N05-F04 raw+boot 原子写回 | #813 / #814 / `688aa00` | 独立 cycle delta 已闭环；N05-F01 仍受 identity 与完整 policy 链阻塞 |
| N03-F23/N03-F24 current policy | #820 / #821 / #822 / `9c51c7b` | 完整 typed policy strict store/read 与 v3→v5 upgrade 已闭环 |
| N08-F04 full policy apply | #824 / #825 / `d0b156b` | 完整三类 identity strict apply 与 store exact-once 已闭环 |
| PM04 C01-F11 Global Client create | #831 / #834 / #833 / `1aa1c02` | 真实 migration/repository create 已闭环；GlobalClient read 与 C09-F08 尚未实现 |
| PM04 C01-F16 binding upsert | #836 / #837 / `b423591` | 真实 typed binding migration/repository upsert 已闭环；GlobalClient read 与 C09-F08 尚未实现 |
| PM04 C01-F18 binding list | #838 / #840 / `4665242` | 真实 typed node binding list 已闭环；GlobalClient read 与 C09-F08 尚未实现 |
| PM04 C01-F12 Global Client get | #842 / #843 / `1b79680` | 真实 exact-ID typed read 已闭环；C09-F08 尚未实现 |

上述已完成任务的 Worker、产品 branch 和 worktree 均已回收；详情由对应 PM current、Issue/PR 和 Git 历史
保留，本文件不复制完整流水账。

## Fresh 统计线索

- active catalog：543 Functions / 1602 points / 651 call edges。
- 保守完成进度：78/543 Functions（14.36%）、211/1602 points（13.17%）。合同纠正、文档与 bounded
  slice 不重复计数。
- tracking #715、PM09 #805 与 PM04 #830 保持 OPEN；本轮 Codex 产品/closeout PR 已合并并回收分支。
- N08-F04、PM01/PM09 v5 assertions 与 PM04 C01-F11/C01-F12/C01-F16/C01-F18 的 focused/affected tests、
  build/vet/race 均由 integrating PM
  在 fixed head 与 merged main 验证通过。既有 `internal/node/ipc/common` permission probe 环境相关失败
  不属于这些任务；继任 Supervisor 使用 fresh 测试事实，不恢复旧 correction。
- 共享 `/work/xui` 最近只读核验仍为 `main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，落后
  fresh `origin/main` 且存在前任留下的未提交文档差异；本
  Supervisor 不得在那里修改、切分支或清理这些差异。
- Zcode 未经用户当轮明确启用，不得读取、恢复或管理。

## 已完成阶段基线

- Controller 已具备真实 SQLite、Node/Credential repository、HTTP/API/SPA、HTTP/HTTPS lifecycle、
  compile-time embedded SPA 与 retained production binary smoke。
- Node 已具备 state DB/meta、Bundle inspect/target validation/extraction、基础 IPC command leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；这些能力不代表完整 Agent runtime 或 deployment 主链。
- 完整历史证据按需从 PM current、GitHub 和 [`archive/README.md`](../archive/README.md) 精确读取；不得把
  旧 checkpoint 当 live truth。

## 状态维护规则

本文件只保存当前阶段、工作锁、真实 blocker、下一步和近期仍被消费的证据。整理频率与有效完成标准只由
[`DELIVERY.md`](DELIVERY.md#文档与完成责任) 规定；不得继续追加已收口 Function 的完整流水账。
