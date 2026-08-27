# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-27
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

## 当前工作锁

- 正式 Supervisor Session `01a03e3b-d7f1-7b53-9b10-a031dd5aaedc` 位于 root saved project/host，系统分配
  worktree `/root/.codex/worktrees/8267/xui`，模型 `gpt-5.6-sol` / reasoning `medium`。本 Session 已从唯一
  启动链完成 fresh 接管；没有跨 Linux 用户 fallback。
- 前任 Supervisor Session `01a03c21-9f35-7290-b59a-61a4770cd72d` 已确认接管并归档。N03-F06 的正式
  Reviewer `01a03e0f-5d54-7851-8d68-c8a471874847`、PM08
  `01a03e0c-abda-7a62-a299-b3e1471b356f` 与唯一 Worker
  `01a03e17-d6ac-7be3-a6f1-29af2a296844` 均已归档；fresh task 列表无 Active Reviewer、PM 或 Worker。
- N03-F02 composition correction 的正式 PM01 `01a040ac-445f-7de2-82b6-82e1075eabf0` 与唯一 Worker
  `01a040b0-621b-7da1-8ef6-9b20aba3bbfe` 已完成并归档，相关 branch/worktree 均已回收。当前不恢复任何旧
  Role。N07-F01 的正式 PM08 `01a040c6-fdc5-7941-8667-760b4b43734d` 与唯一 Worker
  `01a040cc-6473-74c0-abf3-03603c91cc8a` 也已完成并归档，相关 branch/worktree 均已回收。下一条明确主链
  是新建 PM08/唯一 Worker 实现 N02-F10 `HandleSlotList(req)`。
- 本 Supervisor 会话已发生上下文压缩，按 Supervisor route 直接触发正式换届。新调度现已冻结；当前没有
  在途 PM/Worker 需要等待，也没有创建 N02-F10 PM。换届期间唯一动作是由新 Supervisor 从本 current 和
  fresh 事实完成接管；接管确认后才可恢复上述 N02-F10 主链。

## 当前 blocker 与下一步

1. N03-F06 已通过 Reviewer canonical PR #790、Function Issue #791 与产品 PR #792 完整闭环，并由 PM08
   durable closeout 合入 `main@39e88ae8bdb17d1456ef6cfb372dff9fff5c1c7a`。accepted product head 为
   `fac62c975f0e223abf6999f83568f97121508579`，最终 PR head 为
   `5b5c5f0f500fa6bc54cc12e60497ddfac039fa9e`，产品 merge 为
   `7c2c12e2aeda1652e1a206be45c5967003f4d5cb`。A/B schema、single-active invariant 与单次 SQLite snapshot
   `SlotRepo.GetPair()` 已进入 main；无 workaround 或本 Function functional technical debt。
2. N03-F02 production composition correction 已通过 Issue #794、产品 PR #795 与 PM01 closeout PR #796
   完整闭环，合入 `main@bbc0b56004aa669b711303978393df5f7e73eb71`。唯一 Node migration runner 现显式组合
   node core v1 与 PM08 slot v4 Definitions；fresh、legacy core-only upgrade 与 replay 均已证明，N07-F01 前的
   production composition blocker 已真实解除。
3. N07-F01 已通过 Function Issue #798、产品 PR #799 与 PM08 durable closeout 合入
   `main@516722e76a2f5a2b95a7dc29e8171313d964d300`。`SlotService.GetSlots()` 调用注入的 N03-F06 `GetPair`
   恰一次并原样返回 pair/error；真实 production composition integration 已通过。N07-F01 provider service
   已可用，但 N02-F10/N10-F03 callers 仍未实现，不能声称 slot-list IPC 或 telemetry caller 可用。下一步新建
   PM08/唯一 N02-F10 Worker；但当前因 Supervisor 强制换届冻结，必须由新 Supervisor fresh 接管后才可
   派发。不得恢复旧 PM/Worker，也不得顺带实现 N10-F03 或其他 Function。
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
| N03-F12/N05-F04 raw+boot 原子写回 | #759 / #760 / `a8c4f6a` | 单次原子累计并更新 baseline |
| N03-F23/N03-F24 current policy | #768 / #769 / #770 / #774 / `c5def76` | 已实现并完成 PM 证据回传与文档收口 |

上述已完成任务的 Worker、产品 branch 和 worktree 均已回收；详情由对应 PM current、Issue/PR 和 Git 历史
保留，本文件不复制完整流水账。

## Fresh 统计线索

- active catalog：543 Functions / 1602 points / 649 call edges。
- 保守完成进度：72/543 Functions（13.26%）、197/1602 points（12.30%）。合同纠正、文档与 bounded
  slice 不重复计数。
- tracking #715 保持 OPEN；换届冻结时 fresh 非 Zcode、非 Dependabot、以 `main` 为 base 的当前产品 PR
  为空；历史遗留 Zcode stacked PR 不属于本轮且不得管理。
- 共享 `/work/xui` fresh 只读核验为 `main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，落后
  `origin/main@0497b717c99cce8e567b77efb86acf8e34002116` 186 commits，且存在前任留下的未提交文档差异；本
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
