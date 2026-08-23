# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-23
- GitHub：`wcyws/xui`
- 当前产品阶段：runnable Controller、HTTP/HTTPS lifecycle、compile-time embedded SPA 与 retained
  production binary 已完成真实 smoke；Node IPC、Xray compiler/runtime、polling/NodeSnapshot、deployment、
  流量/配额及 Node 自治主链仍未整体闭环。

## 当前工作锁

2026-08-23 新 Supervisor 已按唯一启动链完成 fresh 接管。用户要求：普通 Function 选择、PM 派遣、技术
执行与生命周期收口不逐项申请；除非需要真实产品裁决或正式 Supervisor 交接，否则持续推进。未经用户
明确要求仍不得读取、恢复或管理 Zcode。

任何旧状态、task ID、commit、Issue、PR、Role 或队列记录都只是历史证据。产品行为和优先级服从用户
最新裁决；代码、Git、GitHub、Role 等客观运行状态必须在执行前 fresh 查询，旧快照与 fresh 客观事实
冲突时修正旧快照，不得反向覆盖用户产品裁决。

## 当前 blocker 与下一步

1. 用户已要求当前 Supervisor 因上下文质量风险停止新调度并正式交接。现有 PM01/Worker 不强停：由下一任
   Supervisor 从 fresh 状态继续监督 N01-F02 到自然闭环；交接完成前不得恢复 PM07 或选择下一 Function。
2. 用户已冻结 N01-F02 与 Core 边界：官方 Core 二进制直接复用，XUI 只做外围；Agent 配置为必需的
   `/etc/xui/agent/config.json` 严格 JSON，`core.type=xray` 与 loopback `core.api_address` 必填且无默认端口。
   P0 只实现 Xray，公共合同 core-neutral，并保留未来 sing-box 的最小 adapter seam。产品 blocker 已解除。
   N01-F02 Issue #684 已创建；唯一 Worker 正在实现，尚无产品 PR。
3. N01-F04 AgentHealth provider、N02-F07 handler 与 N02-F02/F04/F06 command common leaves 已闭环；当前为
   PM01-owned `N01-F02 LoadAgentConfig()`。它无 direct callee，并直接解除 N01-F01 的一个阻塞边；不声称
   N01-F01/F03、scheduler、command framing/serve loop 或用户可达 IPC 完成。
4. N02 command wire/version、PM06 transport IR 的字段/side/auth/wire、N08 Bundle staging 映射等仍需 owning
   contract 或真实 provider/consumer；不得由实现猜测，也不得启动 Zcode。

## 已完成能力

- Controller 已具备真实 SQLite core、migration/transaction 基础、Node/Credential repository 与 HTTP 领域
  能力，以及 concrete HTTP server/router 和 Dashboard read route/consumer；production mock 已移除。
- concrete server 已证明真实 listener/SPA 可用，Dashboard provider 缺失时诚实返回 unavailable，而不是伪造
  成功状态。
- `cmd/xpanel-controller` 已闭合 config/key/TLS/embed preflight、DB/migrations、Controller/router、真实
  HTTP/HTTPS listeners、signal cancellation 与 caller-owned DB close；PM16 production build 产出的 retained
  binary 已在移除外置 `web/dist` 后完成 SPA `200`、Dashboard `503 UNAVAILABLE`、未知路由 `404` 与
  `SIGTERM` 退出 `0` 的真实 smoke。
- Node 已具备 state DB/meta、初始化写入 `node.id`、Bundle inspect/target validation 等基础叶子；
  `ListenUnixSocket`、N02-F02 command registry、N02-F04 version validation 与 N02-F06 panic recovery leaves
  以及 N01-F04 AgentHealth provider、N02-F07 health handler 已完成，但不代表 N01 lifecycle、N02
  protocol/composition 或用户可达 IPC 完成。
- 文档已建立唯一入口、Role 路由、current/history 分层、所有 Role 文档责任和按需读取原则。

## 截至 2026-08-23 的最近观察

- Core/Agent spec PR #683 已合并为 `3ce06d858bd9230ddcad10d63f9bb38917d86d65`；本次交接写入前
  `main == origin/main == 3ce06d858bd9230ddcad10d63f9bb38917d86d65`。PR #657 已合并为
  `30c8bf4934848e264953566c880442f9d7a9fc2a`，Issue #656 已关闭，PM00 consumer closeout PR #658 已合并。
  PR #659 已关闭且未合并，不得恢复。
- 产品进度继续使用保守口径：55/541 Functions（10.17%）、145/1598 points（9.07%）；合同、纠错、文档、
  build helper 与 bounded slice 不重复计数，C29-F01/C29-F10 仍不算完整 Function。
- N02-F02 已通过 Issue #661 / PR #663 合入 `main@69334d48e173bb0e08eb25a438fba2296b7af440`；
  PM fixed-head 验收与 merged-main focused test 通过，Worker/产品分支/worktree 和 PM Session 已收口。
- N02-F04 已通过 Issue #665 / PR #666 合入 `75b7d739be7b258fd7f0d83f667666514cac0de6`，PM closeout
  PR #667 合入当前 main；fixed-head Standards/Spec 0/0 与 merged-main affected test 通过，Worker/产品分支/
  worktree 和 PM Session 已收口。
- N02-F06 已通过 Issue #669 / PR #670 合入 `5aed6467e047d83dbad4c808d7ab975049098f15`，PM closeout
  PR #671 合入当前 main；fixed-head Standards/Spec 0/0 与 merged-main focused test 通过，Worker/产品分支/
  worktree 和 PM Session 已收口。
- N01-F04 已通过 Issue #673 / PR #674 合入 `3fd6f3dcf9e37ab7ffc59223032f9470bcb5e875`，PM closeout
  PR #675 合入当前 main；最终 fixed-head Standards/Spec 0/0 与 merged-main focused/race/full tests 通过，
  Worker/产品分支/worktree 和 PM Session 已收口。
- N02-F07 已通过 Issue #677 / PR #678 合入 `ead4967999aabede16ae13c9d16c056aa51f6f79`，PM closeout
  PR #679 合入当前 main；fixed-head Standards/Spec 0/0 与 merged-main tests 通过，Worker/产品分支/worktree
  和 PM Session 已收口。
- 最近合同观察显示 N02-F02 registry leaf 已可独立派发；N02 command wire/version 与其余 handler chain、PM06
  transport arms、N08 staging/apply 边界仍不足以整体派发。不得把单个基础叶子或历史 Reviewer 结论升级为
  整条能力完成。
- 最近文档整理已收口入口、索引、返回链、Role 文档 ownership 与启动提醒，交付见 PR #635。具体
  PM/Worker/Function 文件不属于本轮审核范围。上述观察不是 live 状态替代品，开始后续工作前必须 fresh 验证。
- 2026-08-23 交接 checkpoint：Issue #684 OPEN，tracking #21 OPEN；唯一产品 branch
  `codex/pm01-n01-f02-load-agent-config` 已推送，当前 head `3e60c430d304b35aca542ace2dbe35af26689000`
  只含 PM/Worker 合同，尚无产品 PR。PM01 Session `01a02e56-a7a0-7891-9fcf-18451b850c80` active；唯一 Worker
  `01a02e88-6bc3-7172-abc9-d739b8490114` active，worktree `/home/capi/.codex/worktrees/506e/xui` dirty，
  仅有未跟踪实现文件 `internal/node/agent/config.go` 与 `config_test.go`；Worker 已报告第一段 config TDD 通过，
  正在完成 core-neutral health correction，尚未 commit/handback。下一任 Supervisor 只监督 PM，不得越级读取、
  管理或验收 Worker。
- PM07 Bundle correction Session `01a02e88-6ba1-7d61-a22b-58f6b3d7434f` 只完成 read-only gate 后已归档；
  未创建 Issue/branch/Worker、未修改文件。待 PM01/Worker 全部收口且 fresh 并发允许后，可恢复该 PM；其范围
  是 `internal/contracts/bundle` 的 `core_type/core_version`、通用 `core-config`/`CoreConfig()` 最小纠正，
  不计 Function，不涉及 compiler/runtime/sing-box 实现。

## 状态维护规则

本文件只保存产品阶段、current blocker/下一步、已完成能力和带明确日期的最近观察，不记录上一任 task ID、
动态 Role 清单、临时 branch/worktree 或待查询的 PR 状态。文件级历史清单唯一维护在
[`../archive/README.md`](../archive/README.md)；历史重新相关时按索引精确读取，再用 fresh 事实校验。
