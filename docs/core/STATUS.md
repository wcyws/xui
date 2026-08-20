# XUI 当前状态

- 文档版本：v3.6 P0
- 更新时间：2026-08-20
- GitHub：`wcyws/xui`
- 当前产品阶段：Controller 已有真实 HTTP server/router、Dashboard read consumer 和启动依赖装配片段，
  但尚未形成用户可直接运行的 `cmd/xpanel-controller`；Node IPC、Xray compiler/runtime、自治状态与
  deployment 主链也未整体闭环。

## 当前工作锁

用户最新要求是在开始新工作前，先按语义整理所有非具体工作相关文档。本轮只做文档整理、索引、导航
和机械修复，不启动产品 PM、Worker 或 Zcode。该通用文档链现已完成语义整理与一致性验收，工作锁解除；
后续按用户当前明确任务推进。

任何旧状态、task ID、commit、Issue、PR、Role 或队列记录都只是历史证据。产品行为和优先级服从用户
最新裁决；代码、Git、GitHub、Role 等客观运行状态必须在执行前 fresh 查询，旧快照与 fresh 客观事实
冲突时修正旧快照，不得反向覆盖用户产品裁决。

## 当前 blocker 与下一步

1. 当前无通用文档 blocker。唯一启动链、权威顺序、用户/产品 canonical、Role/Session 责任、路由、
   current/history 边界和历史索引已经收口；本轮未审查或修改具体 PM/Worker/Function 工作文件。
2. 后续产品主线的最短下一步是冻结 runnable Controller startup/config contract，再实现真实
   `cmd/xpanel-controller`。已裁决边界包括 HTTP/HTTPS 可独立启用且至少启用一个、默认 HTTP 80 / HTTPS
   443、SPA 编译时嵌入、密钥必须可持久迁移且缺失或无效时不得静默替换。
3. SecretCodec 的文件/环境变量名称、优先级、编码和长度，以及 HTTPS certificate/key 的生产来源与失败
   行为仍需形成 canonical contract；不得由实现猜测或使用 fake/no-op provider。
4. N02 command protocol/handler registry/version wire、PM06 transport IR 的字段/side/auth/wire、N08 Bundle
   staging 映射等仍缺 owning contract 或真实 provider/consumer，合同明确前不启动对应 Worker 或 Zcode。

## 已完成能力

- Controller 已具备真实 SQLite core、migration/transaction 基础、Node/Credential repository 与 HTTP 领域
  能力，以及 concrete HTTP server/router 和 Dashboard read route/consumer；production mock 已移除。
- concrete server 已证明真实 listener/SPA 可用，Dashboard provider 缺失时诚实返回 unavailable，而不是伪造
  成功状态。
- Node 已具备 state DB/meta、初始化写入 `node.id`、Bundle inspect/target validation 等基础叶子；
  `ListenUnixSocket` listener leaf 已完成，但不代表 N01 lifecycle、N02 protocol/composition 或用户可达 IPC 完成。
- 文档已建立唯一入口、Role 路由、current/history 分层和按需读取原则；本轮继续修复剩余索引与返链闭环。

## 截至 2026-08-20 的最近观察

- 最近代码观察显示 Controller startup/provider、Dashboard consumer 和 concrete HTTP lifecycle 已分段存在，
  但缺少真实可运行 entrypoint、SecretCodec 输入合同、HTTPS certificate/key 合同和 polling/NodeSnapshot 闭环。
- 最近合同观察显示 N02 后续 command 链、PM06 transport arms 与 N08 staging/apply 边界仍不足以安全派发实现；
  不得把单个基础叶子或历史 Reviewer 结论升级为整条能力完成。
- 最近文档观察显示历史文件、Reviewer 报告和原始用户表达已有数据，但入口、唯一索引职责和部分相对链接
  仍需本轮收敛。具体 PM/Worker/Function 文件不属于本轮审核范围。上述观察不是 live 状态替代品，开始
  后续工作前必须 fresh 验证。

## 状态维护规则

本文件只保存产品阶段、current blocker/下一步、已完成能力和带明确日期的最近观察，不记录上一任 task ID、
动态 Role 清单、临时 branch/worktree 或待查询的 PR 状态。文件级历史清单唯一维护在
[`../archive/README.md`](../archive/README.md)；历史重新相关时按索引精确读取，再用 fresh 事实校验。
