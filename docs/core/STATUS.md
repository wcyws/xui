# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-25
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

## 当前工作锁

- 正式 Supervisor Session `01a03375-8be2-7d02-be0f-2dbeebff36a6` 已在系统分配 worktree
  `/root/.codex/worktrees/309e/xui` 从 `origin/main@8d919e0334be03d68417cf98b22772b9c5be1553` 完成 fresh
  接管；前任 Supervisor Session `01a0331f-a74f-7411-bcf5-078041003d16` 已收到确认并不再出现在 active task
  列表，正式交接完成。
- 原正式 PM10 Session `01a03296-14e6-7c12-8735-1b27786a2abe` 无输出恢复失败后，由 replacement PM10
  Session `01a0337a-cca1-79e3-9aad-2d38f5959683` fresh 完成最终证据回传与 PM-owned 文档收口；两个 PM
  Session 均已归档，PM10 Active Worker 无。
- 正式 PM08 Session `01a03382-c3a4-7b80-8d94-f8c501b8ed9a` 已完成 N08-F04 完整 PM lifecycle 并归档；
  其 Worker、产品 branch/worktree 已回收。后续 N08-F03 replacement PM Session
  `01a0339d-23ad-71d3-9520-907c397169f5` 因当前 Codex usage limit 首次启动与同链恢复均 systemError，
  从未成为 Active Role，未创建 Worker/Issue/branch/PR，clean detached worktree 保全后已归档。
- 用户在 2026-08-25 要求异常中断并立即正式交接；当前冻结全部新调度，无 Active Reviewer、PM 或 Worker。
- 前任曾把 successor 错误创建到另一 Linux 用户环境；该 Session `01a03970-de09-7380-8c5f-1d679023d4d9`
  未完成接管、未派发工作且已归档。用户已明确纠正：先完成同用户交接规则的最小文档补丁，再在前任
  创建者当前 Linux 用户/项目环境中交接；不得因 token/usage 不可用跨用户 fallback。
- Issue #763 / PR #764 及去重 follow-up PR #767 收口本轮交接、术语和全 Role 文档整理要求。产品范围与
  节点流量计量术语只认 [`PRODUCT.md`](PRODUCT.md)；Supervisor 交接方法只认
  [`SUPERVISOR route`](../routes/SUPERVISOR.md)；所有 Role 的整理责任只认
  [`DELIVERY.md`](DELIVERY.md#文档与完成责任)。

## 当前 blocker 与下一步

1. N03-F23/N03-F24 产品 Issue #768、产品 PR #769 和 PM closeout PR #770 已合并；replacement PM10 已向
   Supervisor 返回 DELIVERY 最终短证据包，并通过 PR #774 修正 Worker current 的 implementation SHA、
   整理 tracking #715 正文。该 lifecycle 与 PM-owned current/tracking 已在
   `main@c5def76f75873433c943f5ee77e2c1109a4144f9` 闭环，无剩余 blocker。
2. N08-F04 已通过 Issue #778、产品 PR #779 与 PM closeout PR #780 合入
   `main@fda05e9f04c42d6d8bf28a7f23605113c138cd07`；PM08 strict decode/validate PM10 typed contract 后只调用
   N03-F23，三值、失败停止、store 单次调用及 usage/counter 不变已闭环，无遗留 blocker。
3. fresh call edges 显示 PM10 C23-F09 直接依赖 PM04 C09-F08，C09-F08 又依赖尚未进入 `main` 的 PM04
   C01-F18。C01-F18 已有 open Zcode Issue #220 / PR #221；Zcode 未经用户当轮明确启用不得读取、恢复、
   管理或重复实现，因此这条 Controller policy 链当前冻结。其余顺序为 C01-F18 → C09-F08 →
   C23-F01/C23-F09 → C19-F01 → N02-F09 → identity/report contract → N05-F01。
4. N08-F03 `ExtractBundle(path, staging)` 无重复 Codex Issue/PR/branch，是 N02-F09 的独立前置；但正式 PM08
   启动被外部 usage-limit 阻塞，系统给出的恢复时间为 2026-08-31 14:36。继任 Supervisor 必须 fresh 核验
   可用 token/Role 状态后决定是否恢复同一任务链；不得把失败 Session 当 Active 或自行恢复 Zcode。
5. N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。N04-F02 `StartSlot` 仍缺真实
   CoreSlot/systemd environment/symlink 合同；N02 仍无 accept/serve loop、startup composition 和用户可达 IPC。

下一步只做正式 Supervisor 交接，并严格保持前任创建者当前 Linux 用户/项目环境；若该用户无可用 token，
报告 handoff blocker，不得切换其他用户。继任者从唯一启动链与本 current fresh 接管，先核验 Session、main、
GitHub、token 可用性、open Zcode metadata 与 N08-F03 catalog/code；没有用户新裁决前保持 Zcode 未启用。
handoff prompt 与 `/tmp` 临时交接文件只作路由索引，不覆盖本文件或 fresh 事实。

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
- 保守完成进度：69/543 Functions（12.71%）、189/1602 points（11.80%）。合同纠正、文档与 bounded
  slice 不重复计数。
- tracking #715 保持 OPEN；接管时 fresh 非 Zcode、非 Dependabot open 产品 PR 为空。
- 共享 `/work/xui` fresh 只读核验为 clean `main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，落后
  `origin/main@fda05e9f04c42d6d8bf28a7f23605113c138cd07` 119 commits；不得在该共享 worktree 修改或切分支。
- Zcode 未经用户当轮明确启用，不得读取、恢复或管理。

## 已完成阶段基线

- Controller 已具备真实 SQLite、Node/Credential repository、HTTP/API/SPA、HTTP/HTTPS lifecycle、
  compile-time embedded SPA 与 retained production binary smoke。
- Node 已具备 state DB/meta、Bundle inspect/target validation、基础 IPC command leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；这些能力不代表完整 Agent runtime 或 deployment 主链。
- 完整历史证据按需从 PM current、GitHub 和 [`archive/README.md`](../archive/README.md) 精确读取；不得把
  旧 checkpoint 当 live truth。

## 状态维护规则

本文件只保存当前阶段、工作锁、真实 blocker、下一步和近期仍被消费的证据。整理频率与有效完成标准只由
[`DELIVERY.md`](DELIVERY.md#文档与完成责任) 规定；不得继续追加已收口 Function 的完整流水账。
