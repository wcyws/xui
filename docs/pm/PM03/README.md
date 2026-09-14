# PM03 — SSH Transport & Node Bootstrap

- 建议波次：Wave 2
- 范围规模：20 个 Function ID / 65 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap。

## 边界

**负责：**
- `internal/controller/sshtransport`
- `internal/controller/bootstrap`
- `internal/controller/httpapi/bootstrap`

**不负责：**
- 节点业务对象建模
- Xray 配置编译
- 系统运维与 DD

## 输入与交付

**主要输入：**
- PM00 task/result contracts
- PM01 node package/layout contract
- PM02 credential/auth contract

**主要交付：**
- 实现 SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **SSH 连接、执行与 SFTP** — C05-F01, C05-F02, C05-F03, C05-F04, C05-F05, C05-F06, C05-F07, C05-F08, C05-F09, C05-F10
2. **Bootstrap 计划与阶段** — C07-F01, C07-F02, C07-F03, C07-F04, C07-F05, C07-F06, C07-F07, C07-F08, C07-F09
3. **Bootstrap REST adapter** — C02-F15

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 1 | C02-F15 |
| C05 | 10 | C05-F01, C05-F02, C05-F03, C05-F04, C05-F05, C05-F06, C05-F07, C05-F08, C05-F09, C05-F10 |
| C07 | 9 | C07-F01, C07-F02, C07-F03, C07-F04, C07-F05, C07-F06, C07-F07, C07-F08, C07-F09 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task/result contracts
- PM01 node package/layout contract
- PM02 credential/auth contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## PM02/PM03 起步配合

- PM02 提供 `CredentialRef` / `AuthMaterial`，PM03 不读取 Controller Repository 细节。
- PM03 提供 `Dial/Run/Ping` interface，PM02 的连接测试直接消费。
- 两个 PM 按各自 Repository/transport 边界协作；并发和 Session 安排统一按 [DELIVERY](../../core/DELIVERY.md#全局并发规则)执行。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Bootstrap 安装结果 | `XTLS/Xray-install` | 观察目录、systemd 和安装幂等；SSH transport 自行实现 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `C05-F01` — `Dial(ctx, endpoint, auth)`
2. `C05-F03` — `CloseConnection(nodeID)`
3. `C05-F02` — `GetConnection(nodeID)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- Bootstrap二进制由节点自行下载并校验，按已决 `amd64`/`arm64` 产物选择；PM01提供构建产物，PM03通过远程命令执行节点侧下载/校验，不将SFTP上传改为Bootstrap主流程。

- Bootstrap只完成节点接管和运行基础，配置由中心保存并经 PM07显式 Push；SSH/SFTP是传输，不反向把节点手工配置合并回中心。
- 断连要保留真实执行结果或未知状态；上层用 PM09读取实际运行配置标识核对，不能把传输成功当应用成功，也不自动重放危险操作。
- 首次 SSH 接入自动记录 host-key；key/endpoint 变化后的 re-accept 必须经 UI 确认；普通工具、连接实现和生命周期细节由 PM在已知合同内收敛。

## 当前状态

已交付context-aware authenticated SSH Dial、mandatory host-key verifier与幂等Close，以及exact per-node cached connection eviction/Close；具体接口和验收见 [Dial](workers/C05-F01-SSH-DIAL-184.md) 与 [Close](workers/C05-F03-CLOSE-CONNECTION-270.md)。远端另已交付C05-F02 authenticated pool、Run/RunStream、Upload/Download，以及Bootstrap环境探测、布局和状态初始化provider；这些provider不等于完整C07-F09一键Bootstrap已闭合。二进制自下载和host-key信任按 PRODUCT现行规则执行。

本次编译输入衔接仍缺 C07-F06 的 Core/API 传递：`internal/controller/bootstrap/node_state.go` 的 InitializeNodeStatePlan 当前只有 NodeID/AgentBinary，尚未把显式 Core/API 地址传给 PM01 N00-F01 写 canonical Agent config。后继 PM03 消费中心本次冻结的同源元数据，不在 transport/compiler 内另找地址或补默认值；PM01 writer 与中心 provider 也尚未实现，见 [Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646)。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM03/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [C05-F01-SSH-DIAL-184](workers/C05-F01-SSH-DIAL-184.md)
  - [C05-F03-CLOSE-CONNECTION-270](workers/C05-F03-CLOSE-CONNECTION-270.md)
