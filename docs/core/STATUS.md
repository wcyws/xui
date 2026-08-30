# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完整完成
记录由 PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 正式 Role、Session、用户、worktree 和 Active 状态是动态事实，接管与每次调度前必须 fresh 查询；本页不保存可漂移的 Session 清单。
- C16-F07 `ValidateXMUX` 已收口：#952 CLOSED、#953/#954 MERGED，durable main
  `4551730872eb1e66c45a853ef3cdc2e9fc4dfd75`。其下游是否 Active、Ready 或已收口只认 fresh
  Issue/PR/Role/代码与 owning PM current，不从本页恢复动态结论。
- 实现只在 assigned worktree；共享树仅作 fresh 只读核验。PM 可按职责检查/回收自己的 Worker worktree，Supervisor 只查高层 metadata；具体边界见 `DELIVERY.md`。

## 当前 blocker 与下一步

- SSH host-key 产品行为已裁决为自动首次保存、变化时自动替换并继续连接，持久化归 PM02 的 Controller
  SQLite；该产品 blocker 已解除，C05-F02 仍需按该合同冻结最小 schema/provider 与连接池工程合同。
- C11-F04 仍缺 C13-F06 的 VLESS 出站构造；C13-F06 relay 标识与 C15-F03
  `allowInsecure`/removed-feature 是两个独立的未决产品选择，均不得直接启动或自行选边。完整冻结范围见
  [`PRODUCT.md`](PRODUCT.md#未决事项)。
- C17-F02/F03 仍等待其余 transport/security/advanced renderer；C17-F01 仍等待完整 NodeIR 和 compiler
  callees。C23-F09 等待 C17-F01，N05-F01 再等待 C23-F09 → N08-F04 → N03-F23/N03-F24 的真实链路。
- N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。
- N04-F02 `StartSlot` 缺真实 CoreSlot/systemd environment/symlink 合同；N02 尚无完整 accept/serve loop、
  startup composition 和用户可达 IPC。
- 每次选择前先 fresh 复核上述依赖，再决定下一项；旧建议和本页 Function 名称都不是派发授权。

## 当前能力摘要

- Controller：真实 SQLite、Repository、HTTP/API/SPA、HTTP/HTTPS lifecycle、compile-time embedded SPA 和
  production binary smoke。
- Node：state DB/meta、Bundle inspect/validation/extraction、基础 IPC leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；尚不代表完整 Agent runtime 或 deployment 主链。
- active catalog：543 Functions / 1602 points；保守完成 104/543 Functions、271/1602 points。
- Zcode 已启用且异步：Codex 主线不等待；动态队列只 fresh 查询。

## 维护规则

更新状态时先删除已经不再消费的流水和重复描述，再写当前变化。已落实且仍需追溯的详细证据留在 PM、
Issue/PR、Git 或必要 archive；完全作废且无追溯价值的内容直接删除。具体责任见
[`DELIVERY.md`](DELIVERY.md#文档责任)。
