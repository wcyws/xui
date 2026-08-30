# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-30
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完整完成
记录由 PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 正式 Supervisor Session `01a052d9-ead5-7041-b8cf-3dab7c325819` 位于 `capi` host 的系统分配 worktree
  `/home/capi/.codex/worktrees/9bea/xui`，使用 `capi` 自有环境和 root 级权限能力。
- Reviewer、PM06 及其 Worker 已完成并归档；当前无 Active Reviewer、PM 或 Worker。异常 Reviewer
  `01a0523d-4aee-7f50-97b4-afefaa3100e8` 保持 visible/non-Active/未归档。
- C16-F07 `ValidateXMUX` 已收口：#952 CLOSED、#953/#954 MERGED，durable main
  `4551730872eb1e66c45a853ef3cdc2e9fc4dfd75`；C16-F08 的唯一依赖已解除，但未启动。
- 用户要求本轮自然停止后暂停。恢复前不创建新 Role；恢复时 fresh 查询 main、Session、GitHub、catalog、
  代码和 Zcode 公共接口，不从本快照直接启动 C16-F08。
- 共享 `/work/xui` 已知落后且 dirty，只允许只读核验；新 Role 使用创建流程分配的独立 worktree。

## 当前 blocker 与下一步

- SSH host-key 产品行为已裁决为自动首次保存、变化时自动替换并继续连接，持久化归 PM02 的 Controller
  SQLite；该产品 blocker 已解除，C05-F02 仍需按该合同冻结最小 schema/provider 与连接池工程合同。
- C11-F04 仍缺 C13-F06 的 VLESS 出站构造。旧记录把它与 C15-F03 写成“冲突”，但没有给出同一字段或
  调用链上的实际矛盾；C15-F03 是另一项尚未完成的 TLS renderer，不再把两者捆成一个阻塞。
- C17-F02/F03 仍等待其余 transport/security/advanced renderer；C17-F01 仍等待完整 NodeIR 和 compiler
  callees。C23-F09 等待 C17-F01，N05-F01 再等待 C23-F09 → N08-F04 → N03-F23/N03-F24 的真实链路。
- N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。
- N04-F02 `StartSlot` 缺真实 CoreSlot/systemd environment/symlink 合同；N02 尚无完整 accept/serve loop、
  startup composition 和用户可达 IPC。
- 用户恢复后先 fresh 复核上述依赖，再决定下一项；旧建议和本页 Function 名称都不是派发授权。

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
[`DELIVERY.md`](DELIVERY.md#文档与完成责任)。
