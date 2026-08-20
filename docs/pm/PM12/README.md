# PM12 — Domain, Cloudflare & Certificate Autonomy

- 建议波次：Wave 4
- 范围规模：39 个 Function ID / 109 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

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

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM01 node platform
- PM02 node inventory
- PM03 transport
- PM17 draft binding
- PM05/PM06 Xray contracts
- PM08 Xray reload

**主要调用方：** PM01(3), PM09(1)

**主要被调用方：** PM00(19), PM03(7), PM01(2), PM17(1), PM05(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| ACME/DNS Provider | `go-acme/lego` | 签发、续签和错误分类 |
| 域名/证书产品流程 | `xeefei/X-Panel` | 交互步骤；保留 Node 自治 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C01-F50` — `CloudflareRepo.CreateProvider(ctx, provider)`
2. `N09-F01` — `InstallACMEClient()`
3. `N09-F02` — `ApplyCertificatePolicy(policy)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：Controller HTTPS 证书/私钥输入来源尚未由用户裁决。PM00拥有 Controller startup/config
  contract；PM12未来的域名/ACME/Node证书自治不得被默认当作 Controller HTTPS 证书来源，也不得生成或
  信任 fake certificate。只有显式跨 PM 合同冻结后才对齐。
- 建议第一项：`C01-F50`
