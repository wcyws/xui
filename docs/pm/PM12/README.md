# PM12 — Domain, Cloudflare & Certificate Autonomy

- 建议波次：Wave 4
- 范围规模：39 个 Function ID / 109 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现域名、Cloudflare、证书 Profile/Repository、Node ACME 自治和 REST/IPC adapters。

## 边界

**负责：**
- `internal/controller/certificates`
- `internal/controller/httpapi/certificates`
- `internal/controller/store/cloudflare`
- `internal/controller/store/certificates`
- `migrations/controller/certificates`
- `internal/node/cert`
- `internal/node/ipc/certificates`

**不负责：**
- 中心代替 Node 自治续签
- 通用 DNS 托管平台
- 中转编排

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM01 node platform
- PM02 node inventory
- PM03 transport
- PM17 draft binding
- PM05/PM06 Xray contracts
- PM08 Xray reload

**主要交付：**
- 实现域名、Cloudflare、证书 Profile/Repository、Node ACME 自治和 REST/IPC adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Domain/Certificate Repository** — C01-F50, C01-F51, C01-F52, C01-F53, C01-F54, C01-F55, C01-F56
2. **Controller Domain/Cloudflare/Certificate** — C21-F01, C21-F02, C21-F03, C21-F04, C21-F05, C21-F06, C21-F07, C21-F08, C21-F09, C21-F10, C21-F11, C21-F12, C21-F13, C21-F14
3. **Node ACME 自治** — N09-F01, N09-F02, N09-F03, N09-F04, N09-F05, N09-F06, N09-F07
4. **REST/IPC adapters** — C02-F46, C02-F47, C02-F48, C02-F65, C02-F66, C02-F67, C02-F68, C02-F69, C02-F70, N02-F13, N02-F14

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 7 | C01-F50, C01-F51, C01-F52, C01-F53, C01-F54, C01-F55, C01-F56 |
| C02 | 9 | C02-F46, C02-F47, C02-F48, C02-F65, C02-F66, C02-F67, C02-F68, C02-F69, C02-F70 |
| C21 | 14 | C21-F01, C21-F02, C21-F03, C21-F04, C21-F05, C21-F06, C21-F07, C21-F08, C21-F09, C21-F10, C21-F11, C21-F12, C21-F13, C21-F14 |
| N02 | 2 | N02-F13, N02-F14 |
| N09 | 7 | N09-F01, N09-F02, N09-F03, N09-F04, N09-F05, N09-F06, N09-F07 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM01 node platform
- PM02 node inventory
- PM03 transport
- PM17 draft binding
- PM05/PM06 Xray contracts
- PM08 Xray reload

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node ACME适配 | `acmesh-official/acme.sh` | 已选 acme.sh 合同与安装/恢复源码；已交付真实 F05 安装 producer 与 restart leaf；完整 ACME 尚缺，固定 commit 见 Reference Manifest |
| ACME/DNS接口对照 | `go-acme/lego` | 证书文件/资源写入和真实 PEM 读取对照；不据参考更换已选 ACME 框架 |
| 域名/证书产品流程 | `xeefei/X-Panel` | 交互步骤；保留 Node 自治 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `C01-F50` — `CloudflareRepo.CreateProvider(ctx, provider)`
2. `N09-F01` — `InstallACMEClient()`
3. `N09-F02` — `ApplyCertificatePolicy(policy)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 中心持久保存证书策略并首次Push，Node自治签发/续签与重启恢复；Controller离线不停止已授权续签。
- 证书更新引发reload/restart时继续施加PM10已知限制，不能重新启用额度停用用户；结果交给PM09观测。
- Controller HTTPS证书来源已明确为显式PEM certificate/private-key文件，由PM00启动配置拥有；Node ACME不是其隐式provider，不再把该来源记作待用户裁决。

## 当前状态

N09-F05 已通过 PM 独立验收，唯一 Function [#1369](https://github.com/wcyws/xui/issues/1369) / PR [#1370](https://github.com/wcyws/xui/pull/1370)；领域 [tracking #1030](https://github.com/wcyws/xui/issues/1030) 与全局 [#1367](https://github.com/wcyws/xui/issues/1367)。可恢复技术合同与来源见 [N09-F05 任务](workers/N09-F05.md)，[PM 验收](https://github.com/wcyws/xui/pull/1370#issuecomment-5750128182)保存真实验证及范围限制。

`NewCertificateInstaller(meta).InstallCertificateFiles(input)` 验证本地 PEM/fullchain、配对私钥与显式预期域名，保存本次旧文件备份后安装，并经同一 Node SQLite 的 Meta Get/Set 生产 `cert.installations`。PM12 永久拥有 `CertificateInstallations` / `CertificateInstallation` / `InstallationResult`。按 profile 保固定路径及最近持久化 install 结果，保留其他 profile；文件与 SQLite 非跨介质原子，失败保真实 cause/恢复材料，持久失败不能冒称本次已记录。成功仅表示文件与安装记录成功。

本片 PM `01a0bf0f-4c9a-74d2-8a29-72f6cdf8b004`，assigned `a047/xui`，实核 Astra/medium、danger-full-access/never、自有 capi HOME/CODEX_HOME/gh/sudo，fetch 基线 `47d87c3b`。唯一当前任务 [N09-F07](workers/N09-F07.md) / [#1373](https://github.com/wcyws/xui/issues/1373)，分支 `codex/pm12-n09-f07-certificate-snapshot`；唯一 Worker 待创建核验。本片负责真实同库只读快照与原 PR 验收/merge/收口；F05 终态保留在其任务与 tracking 历史证据，旧 Role 不恢复。

后继分别为 F07 同库 Meta + 指定 PEM 只读、PM09 N10-F05 消费同一 DTO、F06 外层恢复/限制重施加。域名/到期取真实 PEM 的 DNSNames/NotAfter，不造缓存；本片和既有 restart leaf 均不表示完整签发/续签/业务就绪。调用方负责串行安装、保管恢复上下文及备份回收，尚未接入生产 Agent。Controller HTTPS 继续使用 PM00 显式 PEM 合同。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM12/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[N09-F06 ReloadXrayAfterRenew](workers/N09-F06.md) 提供已交付的 restart 适配 leaf，不表示签发、续签与限制重施加整链完成。

## 证书私钥边界

业务证书私钥由Node本地生成；Controller保存并下发证书策略，由Node签发、安装和续签。Controller HTTPS仍消费显式PEM文件，REALITY密钥中心生成属于另一配置功能，不能混同。
