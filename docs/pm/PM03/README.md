# PM03 — SSH Transport & Node Bootstrap

- 建议波次：Wave 2
- 范围规模：20 个 Function ID / 65 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap。

## 边界

**负责：**
- `internal/controller/sshtransport`
- `internal/controller/bootstrap`
- `internal/controller/httpapi/bootstrap`（规划路径，当前尚未创建）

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

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- Bootstrap二进制由节点自行下载并校验，按已决 `amd64`/`arm64` 产物选择；PM01提供构建产物，PM03通过远程命令执行节点侧下载/校验，不将SFTP上传改为Bootstrap主流程。

- Bootstrap只完成节点接管和运行基础，配置由中心保存并经 PM07显式 Push；SSH/SFTP是传输，不反向把节点手工配置合并回中心。
- 断连要保留真实执行结果或未知状态；上层用 PM09读取实际运行配置标识核对，不能把传输成功当应用成功，也不自动重放危险操作。
- 首次 SSH 接入自动记录 host-key；key/endpoint 变化后的 re-accept 必须经 UI 确认；普通工具、连接实现和生命周期细节由 PM在已知合同内收敛。

## 当前能力任务 #1813

唯一 [Bootstrap可信固定发行与真实管理闭环](workers/bootstrap-managed-node.md)，[Issue #1813](https://github.com/wcyws/xui/issues/1813)，tracking #269。Integrating PM03-1813负责同一产品PR；已核正式PM thread `01a100ae-4e18-70e3-9403-830eecf1a3d9` / 首turn `01a100ae-4f11-7753-8454-999b101e2996` 为Astra/medium、never/full、root自有环境，assigned分支及基线匹配。唯一Worker `WORKER-PM03-1813` 已由PM创建：thread `01a100b4-1ca1-74c1-a256-d1ed1e0c1a0c` / 首turn `01a100b4-1d9b-72d2-8769-1ae704ff0cf8`，Astra/medium、never/full、detached冻结提交 `20eb5b0c`；rollout及列表可见，启动回执记录tracking。

目标是已有Node/SSH→HTTP Task→节点校验固定公开发行→同源canonical配置/稳定身份/原新counter→真实Core/Agent启动→fresh health/snapshot→Task终态。只完成管理接管，不生成业务Draft/A/B、不Push、不冒业务revision/限制Complete；未知安装不覆盖、不自动重放。必要跨域授权与精确catalog字段见唯一任务，永久owner不变。PM执行正式发行与固定head独立验收；构建或202不算交付。

固定 `71fa9033` 已由PM在唯一隔离Debian12.15 amd64 / systemd252实例验证：同源空业务typed编译与官方Core checker、真实Core/Agent unit安装/enable/root启动、fresh health与snapshot管理闭环成立；无source仍unavailable，未产生业务revision/A/B。此前临时配置缺.json的真实失败已最小修复。实际只读目录故障后安全重试保留Node身份及counter整行（含原更新时间），已启动状态重放拒绝unknown，重复首次请求不改文件/PID。此阶段资产为预发行前安装接缝测试而本地传入，不计节点自下载；[产品PR #1814](https://github.com/wcyws/xui/pull/1814)仍为草稿，HTTP/固定发行/最终验收尚未完成。

发行来源已获用户裁决（`sup1813-public-artifacts-01`）：源码`wcyws/xui`保持私有，PM创建公共二进制仓库`wcyws/xui-releases`；唯一task v2冻结源码H与公共metadata R的精确关联。旧私有发行/tag/assets不改，原Worker同Session修正resolver/publish；公共发行/HTTP/Push终验及merge/accept尚待完成。

## 当前状态

2026-09-14 在文档总分支基线 `582551d0` 核对代码与 GitHub；下列“已交付”只指相应接口和消费者，不代表完整产品验收。

- [长期 tracking #269](https://github.com/wcyws/xui/issues/269)；文档整理已随 [PR #1304](https://github.com/wcyws/xui/pull/1304) 合并，逐文件证据见下方 DOCUMENT_REPAIR_1303。当前指派取[STATUS](../../core/STATUS.md#当前协调与工作方式)和消息箱；旧文档批次不构成停派要求。
- C05-F01/F03 已交付 authenticated Dial 与 per-node eviction/Close；C05-F02 连接池已被 Run、RunStream、Upload、Download 实际消费。Controller 将 Run 接入 Node SSH 测试与内核列表 HTTP，将 CloseConnection 接入 Node 更新；不能再称 pool 无生产 consumer。连接池的健康检查/失效重连目标尚未实现，cache hit 直接复用，C05-F08…F10 仍待实现。
- C07-F02 已经消费 Run；C07-F04/F06 已经消费 RunStream，分别执行环境探测、目录创建和状态初始化。#990/#993 已合并，对应 Function Issue 已关闭。C07-F09、Bootstrap HTTP 与 DD 恢复调用仍未实现，不把 provider 交付当一键安装完成，也不把流式 sink 当 Task 页面实时日志已接通。
- 通用 SFTP Upload/Download 已交付。现行 catalog 已删除 C07-F03→Upload 的旧边；Bootstrap 的 xnode、Agent、Xray 二进制目标是节点自下载并在执行前校验。当前 init 接收的是节点本地产物路径，尚无节点自下载/校验编排，不能据路径参数声明校验已完成。
- Agent unit 已是无参数 `ExecStart`，旧 config-only 阻塞已解决。C07-F06 `InitializeNodeStatePlan` 仍只有 NodeID/AgentBinary，缺少与中心本次冻结输入同源的 Core 类型/显式 API 地址传递；PM01 `InitNodeConfig`/`InitNode` 的 canonical Agent config writer 及上游来源仍待接通。已有 reader/unit 不替代 writer，不能另找地址或补默认端口，见 [Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646)。
- C07-F02 当前五命令识别 Debian 12/13、内核、架构、systemd 与 UID；磁盘/内存/端口仍是 catalog 有效目标而未实现。识别 arm/386 不意味着允许发布或安装；P0 仅 amd64/arm64，下载前拒绝其他架构的责任仍在节点部署链。

本批逐文件范围、验证与精确交接见 [DOCUMENT_REPAIR_1303](DOCUMENT_REPAIR_1303.md)。普通领域产品缺口保留在本页与对应 task，不以删除目标掩盖实现差距。

## 接口与任务证据

全部本地任务说明由此进入。正文保存有效接口与原版本验证证据；后续开发仍从唯一启动链 fresh 核对，不恢复旧分支/派遣指令。

| Function | 技术说明 |
|---|---|
| C05-F01 | [SSH Dial](workers/C05-F01-SSH-DIAL-184.md) |
| C05-F02 | [Authenticated pool](workers/C05-F02-CONNECTION-POOL.md) |
| C05-F03 | [CloseConnection](workers/C05-F03-CLOSE-CONNECTION-270.md) |
| C05-F04 | [Run](workers/C05-F04-RUN.md) |
| C05-F05 | [RunStream](workers/C05-F05-RUN-STREAM.md) |
| C05-F06 | [Upload](workers/C05-F06-UPLOAD.md) |
| C05-F07 | [Download](workers/C05-F07-DOWNLOAD.md) |
| C07-F02 | [ProbeBootstrapEnvironment](workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md) |
| C07-F04 | [InstallNodeLayout](workers/C07-F04-INSTALL-NODE-LAYOUT.md) |
| C07-F06 | [InitializeNodeState](workers/C07-F06-INITIALIZE-NODE-STATE.md) |
