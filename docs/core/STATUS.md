# XUI 当前状态

- 文档版本：v3.8 P0
- 更新时间：2026-08-23
- GitHub：`wcyws/xui`
- 当前产品阶段：Controller 已形成可构建、可运行的 `cmd/xpanel-controller`，具备真实 HTTP/HTTPS
  lifecycle、编译时嵌入 SPA、Dashboard read consumer 和确定路径 production binary；Node IPC、Xray
  compiler/runtime、polling/telemetry、deployment 与自治状态主链仍未整体闭环。

## 当前工作锁

2026-08-23 runnable Controller 与 production artifact 链已完成：PR #657 合并并关闭 #656，PM00 随后
从 merged main 完成 retained binary 的真实 consumer smoke，最终 PM00 current/handoff 由 PR #658 合并。
本轮进入正式 Supervisor 交接冻结，不启动下一 Function。用户要求除真实产品决策或正式 Supervisor
交接外持续推进；中间汇报不得成为停点。未经用户明确要求仍不得启动 Zcode。

任何旧状态、task ID、commit、Issue、PR、Role 或队列记录都只是历史证据。产品行为和优先级服从用户
最新裁决；代码、Git、GitHub、Role 等客观运行状态必须在执行前 fresh 查询，旧快照与 fresh 客观事实
冲突时修正旧快照，不得反向覆盖用户产品裁决。

## 当前 blocker 与下一步

1. 当前无外部产品 blocker；当前停点仅为用户要求的正式 Supervisor 交接。下一 Supervisor 必须先 fresh
   核验 Git/GitHub/Role，再在需要新的产品授权时向用户给出最小明确选择；不得自动启动下一 Function。
2. 保守产品完成度为 `50/541 Function IDs = 9.24%`；按 catalog points 为
   `131/1598 = 8.20%`。基线 `45/541、117/1598` 后只新增计入 C01-F08、N02-F01、C00-F01、
   C00-F05、C00-F06；合同、纠错、docs/closeout、build helper 和未完整闭合的 C29-F10、C29-F01
   bounded slice 不重复计数。
3. 已结束的 Zcode sidecar 历史验收口径保持 `125/125 = 100%`；若与产品 Function 临时等权，综合工作量
   为 `(50+125)/(541+125) = 175/666 = 26.28%`。该值不是产品完成度、Function points 或端到端可用度，
   且不构成恢复 Zcode 的授权。
4. 下一真实产品链需从未闭合主链中选择，主要候选包括 N01/N02 用户可达 Node IPC、Xray
   compiler/runtime、polling/NodeSnapshot、deployment 与 Node 自治。具体优先级和新 Function 授权不得
   由旧交接快照代替用户裁决。
5. N02 command protocol/handler registry/version wire、PM06 transport IR 的字段/side/auth/wire、N08 Bundle
   staging 映射等仍缺 owning contract 或真实 provider/consumer；合同明确前不得直接派发实现。

## 已完成能力

- Controller 已具备真实 SQLite core、migration/transaction 基础、Node/Credential repository 与 HTTP 领域
  能力，以及 concrete HTTP/HTTPS server/router、Dashboard read route/consumer、配置/secret/TLS preflight、
  blocking lifecycle 和真实 `cmd/xpanel-controller`；production mock 已移除。
- `./web/build-production.sh` 已在 merged main 证明 fresh Web build、exact staged SPA copy 与 retained ignored
  `web/xpanel-controller`；移除外置 `web/dist` 和 staging 后，该 binary 仍提供 SPA `200`、Dashboard
  `503 UNAVAILABLE`、unknown API `404`，并在 SIGTERM 后退出 `0`。
- Node 已具备 state DB/meta、初始化写入 `node.id`、Bundle inspect/target validation 等基础叶子；
  `ListenUnixSocket` listener leaf 已完成，但不代表 N01 lifecycle、N02 protocol/composition 或用户可达 IPC 完成。
- 文档已建立唯一入口、Role 路由、current/history 分层、所有 Role 文档责任和按需读取原则。

## 截至 2026-08-23 的最近观察

- fresh closeout 显示 PR #657 已合并为 `30c8bf4934848e264953566c880442f9d7a9fc2a`，Issue #656 已关闭；
  PM00 docs-only PR #658 已合并为 `7d1e997536c1ee7fd4ab5dde9767b960498820ff`。接管时仍须重新查询。
- Controller runnable entrypoint 和 production artifact 已闭合；polling/NodeSnapshot、Node IPC、Xray
  compiler/runtime、deployment 和自治链仍未闭合，不得由当前真实 binary 推导为整个 P0 可用。
- 最近合同观察显示 N02 后续 command 链、PM06 transport arms 与 N08 staging/apply 边界仍不足以安全派发实现；
  不得把单个基础叶子或历史 Reviewer 结论升级为整条能力完成。
- 最近文档整理已收口入口、索引、返回链、Role 文档 ownership 与启动提醒，交付见 PR #635。具体
  PM/Worker/Function 文件不属于本轮审核范围。上述观察不是 live 状态替代品，开始后续工作前必须 fresh 验证。
- 2026-08-23 本次交接前 fresh 核验：`/work/xui` clean，`main == origin/main ==
  7d1e997536c1ee7fd4ab5dde9767b960498820ff`；PM00/Worker 均非 Active，只有当前 Supervisor Active。
  这些仍是带日期观察，下一 Supervisor 必须重新查询。

## 状态维护规则

本文件只保存产品阶段、current blocker/下一步、已完成能力和带明确日期的最近观察，不记录上一任 task ID、
动态 Role 清单、临时 branch/worktree 或待查询的 PR 状态。文件级历史清单唯一维护在
[`../archive/README.md`](../archive/README.md)；历史重新相关时按索引精确读取，再用 fresh 事实校验。
