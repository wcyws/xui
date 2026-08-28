# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-29
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

## 当前工作锁

- 正式 Supervisor Session `01a045e9-a38d-7982-8ec4-b2a0f80c49ef` 位于 root saved project/host，系统分配
  worktree `/root/.codex/worktrees/de35/xui`，模型 `gpt-5.6-sol` / reasoning `medium`。本 Session 已从唯一
  启动链完成 fresh 接管；没有跨 Linux 用户 fallback。因本 Session 已发生上下文压缩并收到用户明确
  换届要求，当前冻结新 Function 调度，正在完成 current 持久化与自动 Supervisor 交接。前任 Supervisor
  `01a041e7-c3f0-76e2-88d2-e5f8a154ac83` 已归档。
- N02-F10 的正式 PM08 `01a041ec-5c75-73b1-8703-eff676e00a93` / Worker
  `01a041ef-fbcd-7c71-aa15-afb022752efd` 与 N10-F03 的正式 PM09
  `01a04205-6d6e-7661-95f4-229eb5444e85` / Worker `01a0420a-9c61-7270-8c4c-b045793cfcfa` 均已完成并
  归档；clean worktree、产品本地/远端 branch 均已回收。当前无 Active Reviewer、PM 或 Worker，不恢复旧 Role。
- N05-F01 canonical Reviewer `01a0421a-208b-7313-b30a-b297f6d2b794` 已通过 docs-only PR #810 完成并归档；
  head `449ba13497eabf150779a127df33481ae31f59d0`，merge/current
  `f6329eca8c6ab5585f1d3b65b38ff5e350c79bad`。当前无 Active Reviewer；该 Reviewer 链不恢复。
- 自动交接后的第一条产品链已闭环。正式 PM10 Session `01a045ee-a92a-7c11-a7a5-31406f58af3d` 与唯一
  Worker `01a045f3-94a7-7ff3-b30f-81ff97eaac5d` 均已归档；Worker clean worktree、产品本地/远端 branch
  均已回收。N03-F12/N05-F04 independent cycle delta correction 通过 Issue #813 / PR #814 合入，merge
  `688aa00b5f89ec8fd580e754c15597e186676929`，PM durable closeout/current
  `06df7563f8009f6632c6a4058dc573d7f81cd32b`。
- N03-F02 production traffic migration composition 已由 PM01 经 Issue #817、产品 PR #818、durable closeout
  PR #819 闭环，current `70cfc9a2039af11c29735f7760650b2fdc477287`；production `MigrateStateDB` 已组合
  core、traffic 与 slots definitions。
- N03-F23/N03-F24 full `TrafficPolicyDocument` correction 已由 replacement PM10
  `01a048ce-1e12-7182-b5d9-0b917a85bf33` 经 Issue #820、产品 PR #821、durable closeout PR #822 闭环：
  accepted `81186bd56316b9cd0f26d3bef13f9180c1c3bf4c`，final reviewed
  `c2b2f0304302b20acacf9c8d8f8bef8f52ddf4a1`，产品 merge
  `eea5fd22ccbd252c36767e3e1edcefb5512bb5b5`，durable current
  `9c51c7b421fb8533d5caa4838643ab6ec8fc7ca7`。PM 与 original/replacement Worker 均已归档；replacement
  资源已回收，两个被外部中断的旧 worktree 按恢复约束保留且不得进入。当前无 Active Reviewer、PM 或 Worker。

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
   C23-F09→N08-F04→N03-F23/N03-F24 完整 collection policy apply/read。N03-F12/N05-F04 independent
   `cycle_delta` correction 已通过 #813/#814 完成，N03-F23/N03-F24 full-policy store/read 已通过
   #820/#821/#822 完成；二者均不再是 blocker，但这仍不解除 PM04 identity、compiler maps、C23-F09 与
   N08-F04 full apply 等其余 prerequisites。
   `TrafficCollectReport` 只含 raw_stats、ignored_stats、counters_updated、committed_node_usage_delta、
   boot_changed，不把 canonical 文档或 fake/schema-only 交付当作 blocker 已解除。
4. C23-F09 → C09-F08 → C01-F18 的 Controller policy 链仍受 open Zcode Issue #220 / PR #221 影响；Zcode
   未经用户当轮明确启用不得读取、恢复或管理。没有用户新裁决前保持 Zcode 未启用。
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
| N03-F23/N03-F24 current policy | #820 / #821 / #822 / `9c51c7b` | 完整 typed policy strict store/read 与 v3→v5 upgrade 已闭环；下游 full apply 尚未闭环 |

上述已完成任务的 Worker、产品 branch 和 worktree 均已回收；详情由对应 PM current、Issue/PR 和 Git 历史
保留，本文件不复制完整流水账。

## Fresh 统计线索

- active catalog：543 Functions / 1602 points / 650 call edges。
- 保守完成进度：74/543 Functions（13.63%）、203/1602 points（12.67%）。合同纠正、文档与 bounded
  slice 不重复计数。
- tracking #715 与 PM09 tracking #805 保持 OPEN；fresh 非 Zcode 产品 PR 为空；历史遗留 Zcode stacked PR
  不属于本轮且不得管理。
- `origin/main@9c51c7b421fb8533d5caa4838643ab6ec8fc7ca7` 上 fresh `go test ./...` 暴露三个本次 full-policy/v5
  消费侧旧断言：PM08 `internal/node/deploy` 仍以 mode-only 可比较 struct 断言 N08-F04，PM09
  `internal/node/metrics` 与 PM01 `internal/node/state/core` 仍硬编码 production migration current v4；另有
  `internal/node/ipc/common` permission probe 的既有环境相关失败。继任 Supervisor 接管确认后不得停下，
  应先 fresh 核对并立即派发 PM08 完成 N08-F04 full-policy apply correction，再按 ownership 收敛 PM01/PM09
  的 v5 consumer assertions；不得把这些测试修正扩大成 N05-F01、C23-F09 或其他 Function。
- 共享 `/work/xui` fresh 只读核验为 `main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，落后
  `origin/main@9c51c7b421fb8533d5caa4838643ab6ec8fc7ca7` 240 commits，且存在前任留下的未提交文档差异；本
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
