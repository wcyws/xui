# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-27
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

## 当前工作锁

- 正式 Supervisor Session `01a041e7-c3f0-76e2-88d2-e5f8a154ac83` 位于 root saved project/host，系统分配
  worktree `/root/.codex/worktrees/fcf4/xui`，模型 `gpt-5.6-sol` / reasoning `medium`。本 Session 已从唯一
  启动链完成 fresh 接管；没有跨 Linux 用户 fallback。
- 前任 Supervisor Session `01a03e3b-d7f1-7b53-9b10-a031dd5aaedc` 已确认 fresh 接管并归档。N02-F10 的
  正式 PM08 `01a041ec-5c75-73b1-8703-eff676e00a93` 与唯一 Worker
  `01a041ef-fbcd-7c71-aa15-afb022752efd` 已完成并归档；clean Worker worktree、产品本地/远端 branch 均已
  回收。当前无 Active Reviewer、PM 或 Worker，不恢复任何旧 Role。
- 下一条可执行主链是新建正式 PM09/唯一 Worker 实现 N10-F03 `CollectSlotSnapshot()`；它只消费已完成的
  N07-F01，不与已收口 N02-F10 混为同一任务，也不得顺带实现 N10-F06 或其他 Function。

## 当前 blocker 与下一步

1. N03-F06 A/B `SlotRepo.GetPair()`、N03-F02 production migration composition 与 N07-F01
   `SlotService.GetSlots()` 已形成真实 provider 链。N02-F10 已通过 Issue #802 / PR #803 完整闭环：accepted
   product head `2dffda145ad5541c6d666869ff8048332dffc65e`，final reviewed head
   `449e58211f07686673ac28ecb15c6a8f35df0319`，merge
   `efd84e5f5004e667a966bbb2fc4a6d2040a2903b`，PM durable closeout
   `e35a5c51deb4b6f16076ac67240ff35afca6a5ec`。`slot.list` 已通过真实 registry/N02-F03
   `HandleCommand` success/error wire 消费 N07-F01；无 workaround、functional debt 或 blocker。完整 Node IPC
   accept/serve loop 与 startup composition 仍未实现，不能声称用户可达 Agent IPC runtime 已闭环。
2. N10-F03 仍未实现，但其唯一 provider N07-F01 已可用，PM09-owned `internal/node/metrics` 与 PM08 provider
   路径隔离，当前可作为独立下一 Function；N10-F06 仍是后续 caller，不属于本次范围。
3. C23-F09 → C09-F08 → C01-F18 的 Controller policy 链仍受 open Zcode Issue #220 / PR #221 影响；Zcode
   未经用户当轮明确启用不得读取、恢复或管理。没有用户新裁决前保持 Zcode 未启用。
4. N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。N04-F02 `StartSlot` 仍缺真实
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
| N03-F12/N05-F04 raw+boot 原子写回 | #759 / #760 / `a8c4f6a` | 单次原子累计并更新 baseline |
| N03-F23/N03-F24 current policy | #768 / #769 / #770 / #774 / `c5def76` | 已实现并完成 PM 证据回传与文档收口 |

上述已完成任务的 Worker、产品 branch 和 worktree 均已回收；详情由对应 PM current、Issue/PR 和 Git 历史
保留，本文件不复制完整流水账。

## Fresh 统计线索

- active catalog：543 Functions / 1602 points / 649 call edges。
- 保守完成进度：73/543 Functions（13.44%）、200/1602 points（12.48%）。合同纠正、文档与 bounded
  slice 不重复计数。
- tracking #715 保持 OPEN；N02-F10 收口后 fresh 当前产品 PR 为空；历史遗留 Zcode stacked PR 不属于本轮且
  不得管理。
- 共享 `/work/xui` fresh 只读核验为 `main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，落后
  `origin/main@e35a5c51deb4b6f16076ac67240ff35afca6a5ec` 198 commits，且存在前任留下的未提交文档差异；本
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
