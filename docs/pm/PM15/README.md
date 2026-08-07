# PM15 — Reuse, Static Export & Template Repository

- 建议波次：Wave 4
- 范围规模：33 个 Function ID / 91 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 Template/Clone/Copy、Template Repository、分享链接、静态订阅和导出 REST。

## 边界

**负责：**
- `internal/controller/templates`
- `internal/controller/export`
- `internal/controller/httpapi/templates`
- `internal/controller/httpapi/export`
- `internal/controller/store/templates`
- `migrations/controller/templates`

**不负责：**
- 公网订阅服务
- 模板自动覆盖节点
- Xray 字段事实定义

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM02 node inventory
- PM04 client contract; PM17 draft contract
- PM05 protocol model

**主要交付：**
- 实现 Template/Clone/Copy、Template Repository、分享链接、静态订阅和导出 REST。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Template 与复制复用** — C08-F01, C08-F02, C08-F03, C08-F04, C08-F05, C08-F06, C08-F07, C08-F08, C08-F09, C08-F10, C08-F11
2. **静态链接/订阅导出** — C24-F01, C24-F02, C24-F03, C24-F04, C24-F05, C24-F06, C24-F07, C24-F08, C24-F09
3. **Template Repository** — C01-F40, C01-F41, C01-F42, C01-F43, C01-F44
4. **REST adapters** — C02-F16, C02-F55, C02-F59, C02-F60, C02-F61, C02-F62, C02-F63, C02-F64

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 5 | C01-F40, C01-F41, C01-F42, C01-F43, C01-F44 |
| C02 | 8 | C02-F16, C02-F55, C02-F59, C02-F60, C02-F61, C02-F62, C02-F63, C02-F64 |
| C08 | 11 | C08-F01, C08-F02, C08-F03, C08-F04, C08-F05, C08-F06, C08-F07, C08-F08, C08-F09, C08-F10, C08-F11 |
| C24 | 9 | C24-F01, C24-F02, C24-F03, C24-F04, C24-F05, C24-F06, C24-F07, C24-F08, C24-F09 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM02 node inventory
- PM04 client contract; PM17 draft contract
- PM05 protocol model

**主要被调用方：** PM00(16), PM17(7), PM05(2), PM04(2), PM02(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 分享链接与导出 | `MHSanaei/3x-ui` | VLESS/HY2 链接和交互 |
| 模板/节点/配置关系 | `remnawave/panel` | 观察对象关系；不建立公网订阅 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C01-F40` — `TemplateRepo.Create(ctx, template)`
2. `C08-F01` — `CreateTemplate(type, source)`
3. `C24-F01` — `BuildClientEndpoints(clientID, selection)`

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
- 阻塞/待协作：无
- 建议第一项：`C01-F40`
