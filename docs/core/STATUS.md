# XUI 当前状态

- 文档版本：v3.6 P0
- 更新时间：2026-08-20
- 当前阶段：用户要求与所有 Role 文档同步已完成；等待用户确认下一步，再继续 runnable Controller 最小产品链。
- GitHub：`wcyws/xui`

## Fresh gate

- 结果：**GREEN，文档同步完成**。
- 本轮唯一 active Supervisor task 是 `01a01ee3-422e-77f3-8151-6acd97a104d8`；用户要求先完成所有文档
  工作，当前没有 Active Reviewer/PM/Worker，也不启动或等待 Zcode。
- `gpt-5.6-sol / medium`，`uid=0(root)`，`HOME=/root`，`CODEX_HOME=/root/.codex`，cwd `/work/xui`，
  GitHub active account `wcyws`；danger-full-access / filesystem unrestricted / sandbox disabled /
  approval never。
- fresh fetch 时本地 `main == 75f10bf985328e5b8d18e7846c3d32ee8a6c66d5`，
  `origin/main == 132512b1db8b8d560c490f2c8f501c2ddd7c90d1`，本地 `main` 落后 34 个提交。
- 接手时受保护的 10 modified + 5 untracked 文档重组已完整保全到
  `codex/docs-role-sync-20260820`，并 rebase 到 current `origin/main`；本地 `main` ref 未改写，未 reset/覆盖。
  内容与链接校验已完成，唯一 docs-only integration 是 PR #633；其 live merge/check 状态使用前 fresh 查询。

## Active Role 与冲突

- Supervisor：`01a01ee3-422e-77f3-8151-6acd97a104d8`，唯一 active XUI Role。
- 先前 PM01、PM06、PM08 preflight 与阶段 Reviewer 均已结束；无 Active PM/Worker。旧 task ID 与完整过程
  只按 archive 索引追溯，不作为 live 状态。
- N02 command contract 与 PM06 transport IR/side/auth/wire
  均为已证明 blocker，不得伪造或直接重启。
- 用户当前没有要求管理 live Zcode；不沿用旧动态计数。需要使用时必须 fresh 查询，当前不为 Zcode 造活。

## 已完成且不可重复

- PM01 N02-F01：PR #610 MERGED，Issue #609 CLOSED。
- PM02 C01-F08 `NodeRepo.Update(ctx,node)`：PR #618 MERGED，Issue #617 CLOSED；accepted head
  `9b7eec5ff4cd7f710023115eeea72e7d964f8a85`，merge
  `0e16ef7bf2e35353b36c3df55fdb554b3d5ca8a0`；PM closeout 已在 current main。
- 上述 PM/Worker 已结束；旧 dirty ccd4 worktree残留必须保全，不得强删、reset或静默恢复。
- Controller startup/provider、production mock removal、Dashboard read route/consumer 与 concrete HTTP lifecycle
  已通过 Issue #619–#632 分段合入；最新 merge 为 PR #632 的
  `132512b1db8b8d560c490f2c8f501c2ddd7c90d1`。concrete server 已证明真实 listener SPA 200，以及 Dashboard
  provider 缺失时诚实返回 `503 UNAVAILABLE`；尚未形成用户可运行的 `cmd/xpanel-controller`。

## 当前下一步

1. 用户要求、原始表达索引、入口、所有 Role 路由、Supervisor 摘要、core 产品/架构/delivery/状态与相关
   ownership 文档已经同步并通过 PR #633公开；本轮未启动产品 Role，等待用户下一步指令。
2. 用户确认继续后创建正式 PM00，先冻结 runnable Controller startup/config contract：HTTP/HTTPS 独立开关、
   默认端口、至少启用一个、SecretCodec file/env 输入及校验、embedded SPA boundary、HTTPS certificate/key
   输入与失败行为。已裁决项和未决项必须分开；关键选择仍缺时只报 bounded blocker，不创建 Worker。
3. PM00 合同 canonical 且完整后，才创建最小 Worker 实现真实 `cmd/xpanel-controller`；polling/telemetry
   缺失不得阻塞 HTTP/API/SPA，状态必须诚实，禁止 fake。
4. PM01 已确认 N02-F02/F03/F04 当前缺 request/response、handler signature、registry、version wire、
   Agent/CLI 与用户可达 root chain；单做或打包都会发明语义/形成孤立基础设施，不创建 Worker或 Zcode task。
5. PM06 已确认 Raw/WS/GRPC为空、Hysteria仅version/timeout，且缺 IR transport consumer、side/auth、
   精确字段范围、默认/省略、返回/错误 wire；捆绑四 arm不是最小任务，单加字段是 no-op，不创建 Worker。
6. PM08 preflight 已确认 N08-F03 仍缺 Bundle component 到 staging 文件树映射、未知组件处理、staging
   创建/清理边界和 `ExtractReport` 字段；禁止实现或交给 Zcode，直到 owning contract 明确。
7. 前序合入 canonical main 后，Supervisor 指派 owning/integrating PM 管理相应 Zcode branch/package；
   PM 把 Zcode 当特殊的大 Worker，负责 fresh harvest、freeze、branch/PR、返回验收/返修和文档整理，
   Supervisor 只接收短证据与冲突/生命周期状态。Zcode 应优先承接与主线并发的独立叶子；PM00/PM09
   新合同合入后重新检查解锁项。当前没有满足合同/消费者条件的叶子，保持为空，不制造 busywork。

## 真实未完成边界

- N01 Agent lifecycle、N02 command protocol/registry、process composition、schema/policy 与用户可达 IPC
  尚未整体完成。
- PM06 transport Raw/WS/GRPC arms仍缺真实字段，Hysteria 缺 side/auth；不得直接伪造 C14 renderer。
- Controller process、完整 Xray compiler/runtime、Node 自治、polling、Slot、traffic/quota 等主链仍未闭合；
  不得制造 fake/no-op provider、schema、policy 或完成声明。
- 当前 Controller concrete server/router/Dashboard real consumer 已存在，但缺 `cmd/xpanel-controller`、
  concrete polling scheduler 和 NodeSnapshot；production mock 已移除。startup 的部分产品决定已明确，
  具体 SecretCodec 输入合同和 HTTPS certificate/key 来源仍待 PM00冻结或精确上报用户。

## 文档状态规则

本文件只保留与当前工作直接相关或近期仍会消费的状态、依赖证据、阻塞和下一步。关联弱/无关联、被
替代或短期不再消费的内容主动无损迁入索引化历史；不是每次状态变化都机械归档，也禁止每轮全量读取、
全量分离或重建摘要。以后重新相关时按索引精确恢复。

历史分层前完整状态：
[`../archive/2026-08-20_STATUS_FULL_PRE_HISTORY_SPLIT.md`](../archive/2026-08-20_STATUS_FULL_PRE_HISTORY_SPLIT.md)。
