# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-23
- GitHub：`wcyws/xui`
- 当前产品阶段：Controller 已有真实 HTTP server/router、Dashboard read consumer 和启动依赖装配片段，
  但尚未形成用户可直接运行的 `cmd/xpanel-controller`；Node IPC、Xray compiler/runtime、自治状态与
  deployment 主链也未整体闭环。

## 当前工作锁

PR #635 已于 2026-08-20 合并，先前的通用文档整理工作锁已经解除。2026-08-23 用户要求纠正“root 级
权限”与 Linux 用户名的混淆并交接新的 Supervisor；纠偏文档生命周期见 Issue #636 / PR #637。新
Supervisor 已完成 fresh 接管，交接冻结解除。用户随后要求：除非需要用户产品决策或正式 Supervisor
交接，否则持续推进；中间汇报不得成为停点。尚未 materialize 的创建请求不能计为 Active，未经 fresh
查询不得重复创建；未经用户明确要求仍不得启动 Zcode。

任何旧状态、task ID、commit、Issue、PR、Role 或队列记录都只是历史证据。产品行为和优先级服从用户
最新裁决；代码、Git、GitHub、Role 等客观运行状态必须在执行前 fresh 查询，旧快照与 fresh 客观事实
冲突时修正旧快照，不得反向覆盖用户产品裁决。

## 当前 blocker 与下一步

1. 当前无外部产品 blocker。正式 PM00 的单一创建请求已提交到当前 `capi` 项目环境；materialize 前不计
   Active，Supervisor 持续 fresh 查询且不重复创建。
2. 产品主线的当前动作是由该正式 PM00 先冻结 runnable Controller startup/config contract；
   合同冻结前不得创建 Worker 或开始实现。之后才实现真实 `cmd/xpanel-controller`。已裁决边界包括
   HTTP/HTTPS 可独立启用且至少启用一个、默认 HTTP 80 / HTTPS 443、SPA 编译时嵌入、密钥必须可持久
   迁移且缺失或无效时不得静默替换。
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
- 文档已建立唯一入口、Role 路由、current/history 分层、所有 Role 文档责任和按需读取原则。

## 截至 2026-08-23 的最近观察

- 最近代码观察显示 Controller startup/provider、Dashboard consumer 和 concrete HTTP lifecycle 已分段存在，
  但缺少真实可运行 entrypoint、SecretCodec 输入合同、HTTPS certificate/key 合同和 polling/NodeSnapshot 闭环。
- 最近合同观察显示 N02 后续 command 链、PM06 transport arms 与 N08 staging/apply 边界仍不足以安全派发实现；
  不得把单个基础叶子或历史 Reviewer 结论升级为整条能力完成。
- 最近文档整理已收口入口、索引、返回链、Role 文档 ownership 与启动提醒，交付见 PR #635。具体
  PM/Worker/Function 文件不属于本轮审核范围。上述观察不是 live 状态替代品，开始后续工作前必须 fresh 验证。
- 2026-08-23 新 Supervisor fresh 接管时，只有当前 `capi` 环境的 Supervisor Session 为 Active；旧
  Supervisor 已 idle。错误 root-host PM00 Session 已失败并归档，随后提交的当前用户环境 PM00 创建请求
  仍未 materialize，因此没有 Active PM00。GitHub 核验时 Issue #636 / PR #637 open，PR head 为
  `31055be6571a2ec2ce20f99b3c1449d3894579d2` 且 mergeable；这些仍是带日期观察，后续必须重新查询。

## 状态维护规则

本文件只保存产品阶段、current blocker/下一步、已完成能力和带明确日期的最近观察，不记录上一任 task ID、
动态 Role 清单、临时 branch/worktree 或待查询的 PR 状态。文件级历史清单唯一维护在
[`../archive/README.md`](../archive/README.md)；历史重新相关时按索引精确读取，再用 fresh 事实校验。
