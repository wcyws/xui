# XUI 技术框架与代码边界

> 产品行为以 [PRODUCT](PRODUCT.md) 为准：中心保存、单配置 Apply、节点额度 A 与跨节点用户额度 B；本文定义调用和状态 ownership。文档修订与验证范围见 [REVIEW_PROGRESS](REVIEW_PROGRESS.md)，不代表产品实现已经闭环。

## 总体框架

XUI 采用单仓库、Go 模块化单体 Controller + React/TypeScript SPA + 自治 Node Runtime。

```text
Browser
  → Controller REST API
    → Controller domain/service/repository
      → SSH/SFTP
        → xnode CLI
          → Unix Domain Socket
            → xnode-agent
              → Xray / local SQLite / system adapters
```

- Controller：Go 模块化单体、SQLite、React + TypeScript + Vite。
- Node：`xnode-agent`、`xnode` CLI、Node SQLite、Xray 和 systemd adapters。
- Controller 主动连接 Node；Node 不主动回连，不开放公网管理 HTTP。
- Controller 离线后，Node 继续维护 Xray、当前运行配置、本地计量/节点额度、已下发用户限制、到期、证书续签和恢复；中心恢复后补账并同步跨节点用户限制，允许延迟超额。
- 不引入 Redis、消息队列、PostgreSQL、微服务或分布式一致性系统。

### Controller process 与 runtime delivery

- `cmd/xpanel-controller` 是唯一用户可运行的 Controller composition root。它必须消费 canonical config，
  打开/迁移 DB，构造既有真实 services/router，提供真实 HTTP/HTTPS listener，并按 context 完成 bounded
  shutdown；不得使用 fake/no-op provider制造启动完成。
- HTTP/HTTPS 是两个独立 transport，至少启用一个；默认 HTTP 端口 `80` 开、HTTPS 端口 `443` 关。配置字段/文件/env 合同已在 PM00 current 中冻结，消费现有 Controller config，禁止另建来源。
- polling/telemetry 是 optional capability，不是 HTTP/API/SPA startup hard dependency。缺失或失败只改变
  read-side availability，并保留真实诊断；不得阻止主 listener，也不得伪造 ready。
- `SecretCodec` key 由 startup/config 边界从持久化文件和/或环境变量取得；同一 key 必须可跨容器 rebuild
  复用，缺失/无效时 fail closed，不得换钥匙。输入名称、优先级、编码、长度与校验按 PRODUCT 的已冻结合同；codec/repository 不自行加载配置。
- production SPA build artifacts 通过 compile-time embedding 进入 Go executable；PM16 拥有 Web build，
  PM00 拥有 Controller embed/provider/composition，两者通过既有 production build/embed provider 接入。运行时不读取外置
  `web/dist`。
- HTTPS certificate/key 按 PRODUCT 已冻结的 JSON/env 显式 PEM 文件合同加载，禁止 fake/self-signed 自动兜底。PM12 的
  Node certificate autonomy 不自动成为 Controller HTTPS certificate provider。

## 代码组织原则

### 1. 共享内核保持很小

共享内容只包括跨领域确实共同的稳定类型：

- `result` / `errors`
- `task`
- Node `command` envelope
- deployment `bundle`
- telemetry `snapshot`

共享包不承载业务流程，不成为“万能 common”。PM00 负责保持共享契约简洁，但领域错误、状态机和业务规则留在各自包内。

### 2. Controller 使用垂直领域包

每个领域尽量同时拥有自己的 service、repository、migration 和 HTTP adapter：

```text
internal/controller/<domain>/
internal/controller/store/<domain>/
internal/controller/httpapi/<domain>/
migrations/controller/<domain>/
```

Node/Credential、Client/Binding、Draft/Revision、Traffic、Relay、Certificate、Template 等都随业务 PM 垂直归属，避免一个跨全项目 Persistence PM 长期等待所有领域。

### 3. Node 同样按领域垂直组织

```text
internal/node/<domain>/
internal/node/state/<domain>/
internal/node/ipc/<domain>/
migrations/node/<domain>/
```

Node Platform 只维护 Agent、UDS common、DB core 和 Meta State。当前运行配置、Traffic、Certificate、Event、System 等状态归相应领域。

### 4. Xray 配置有单一生成路径

```text
Draft / Client / Template
  → 同次冻结的配置、身份与显式 Core 元数据
    → PM05 neutral 基础 + typed inbound/outbound 节点聚合
      → PM06 Compiler（含最终配置检查、identity maps 与 trace）
        → final Xray JSON
```

C11-F04 已在 [PR #1242](https://github.com/wcyws/xui/pull/1242) 交付 `xraymodel.BuildNodeIR(NodeBuildInput) (NodeIR, error)`，精确输入及验证见 [PM05 合同](../pm/PM05/workers/C11-F04.md)；C17-F01 已在 [PR #1246](https://github.com/wcyws/xui/pull/1246) 交付 `compiler.CompileNode(CompileInput) (CompiledNode, error)`，其[显式输入和产物合同](../pm/PM06/workers/c17-f01-compile-node.md)供 PM17 消费。
PM05 唯一拥有 `internal/xraymodel/node.go`、`node_test.go`，父包复用现有 ir/inbound/outbound；不能让
ir 反向 import 已依赖它的 builders。聚合返回同次 resolved neutral NodeIR、typed inbound/outbound 列表及
warnings/validation 信息；neutral 视图继续供图校验、routing/stats 与 trace 使用，不从最终 JSON 反建。

PM17 保存并冻结配置、按实际入站投影 PM04 持久凭据和统计身份，另传显式 Core/version/APIAddress 与
raw patch 的 presence/value。C09-F08 已提供绑定及统计身份，但不含凭据，也不是跨 Draft/Client 的原子快照；
PM17 已通过 C10-F06 衔接 PM04 事务读入口完成冻结与实际协议投影。Compiler 不读 DB、不补身份或默认端口。
[Review #1249](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308) 确定的 PM17 typed Draft 创建/读取与生产 migration 注册已由 [C01-F21 / #1254](https://github.com/wcyws/xui/pull/1254) 交付；真实修改保存由 [C01-F22 / #1259](https://github.com/wcyws/xui/pull/1259) 交付，真实预览由 [C10-F06 / #1264](https://github.com/wcyws/xui/pull/1264) 交付，完整替换保存服务由 [C10-F03 / #1270](https://github.com/wcyws/xui/pull/1270) 交付，局部编辑保存由 [C10-F02 / #1274](https://github.com/wcyws/xui/pull/1274) 交付，C02-F18 HTTP adapter已由 [#1278](https://github.com/wcyws/xui/pull/1278) 交付；该PATCH已由 [PM00 #1280](https://github.com/wcyws/xui/pull/1280) 接入真实BuildController/BuildRouter；编译预览HTTP适配器C02-F20已由[#1284](https://github.com/wcyws/xui/pull/1284)交付，真实preview Controller装配已由[PM00 #1286](https://github.com/wcyws/xui/pull/1286)交付；其他服务与HTTP/UI入口仍是后继能力。Document 保存配置及引用，不复制 PM04 身份/绑定为第二份可变真相；只有 nodeID 的初始记录明确尚未配置 Core 元数据，不生成示例默认。PM17 PreviewService 在一次短事务中，通过自身 GetTx 纯读与 PM04 事务读入口冻结配置、绑定、凭据与统计身份，结束事务后编译。直接使用 `*sql.DB` 的原 Get/List 不会因外包 `WithTx` 自动加入同一事务。PM04 已通过 [#1266](https://github.com/wcyws/xui/pull/1266) 交付显式 `GetTx` 与 `ListBindingsByNodeTx`，全部查询使用同一个 caller 提供的 `*sql.Tx`，不自行管理事务；[PM04 消费示例](../pm/PM04/README.md#pm17-同事务消费示例)保留整批失败丢弃边界。PM17 自有 Draft GetTx 与 `CompilePreview(ctx,nodeID)` 已由 [#1264](https://github.com/wcyws/xui/pull/1264) 实际消费这些入口；[配套构造示例](../pm/PM17/README.md#下游最小消费示例)使用同一已迁移 Controller DB 的 transactor/repositories。Core/target/API/patch 来自持久 Document，没有另一个 target override；缺 Profile provider 时保留真实 resolver 错误。
C17-F01 对 patch 后最终 JSON 核对 identity maps 并调用 F10；C10-F06 消费其返回的 trace，PM10 消费同次
compiled artifact，不为策略独立重编译。中心 target/API 元数据已有真实持久读写与编译投影，C10-F03 ReplaceDraft 在 schema 检查后直接消费 F22 Save，接收 caller 指定目标 NodeID、完整 Document 和显式 Version，返回真实持久结果；不隐式建行、递增版本或推进 applied。C10-F02 PatchDraft 则通过 F21 读取/创建，替换明确提交的typed配置组，按已读Version加一后调用F22返回真实保存值；未选字段保留，不接收Traffic Policy/Quota，不改F03版本合同。两个repo调用各自事务，无跨调用原子性/CAS承诺。C02-F18 `httpdrafts.NewPatchHandler(DraftPatcher)`已在独立真实HTTP链消费F02并返回持久Draft，四组DTO与原值保持沿PM17冻结合同；PM00 #1280已在BuildController用同一DB/transactor构造真实Draft repo/service，经Services交给BuildRouter注册PATCH /api/v1/nodes/{id}/draft。真实HTTP保存与数据库重开完整Draft读回已由PM独立验收；编译预览也已由#1284/#1286接入真实Controller：同一DB/transactor/Draft+Client repositories构造现有PreviewService，经Services.DraftCompiler注册POST /api/v1/nodes/{id}/draft/compile；F20只做传输映射，完整产物/Trace来自F06，json字段以RawMessage返回可读对象。目标/Core/API/patch读取保存Document，成功/失败均不改Draft，缺行不创建。C10-F01读取服务已由[#1290](https://github.com/wcyws/xui/pull/1290)交付：NewGetService依次消费F21 GetOrCreate与F08 ListNodeClients，返回DraftView（持久Draft、独立NodeClients只读视图），不把绑定/统计身份写入Document。F21缺行初始化version1未配置空态；F08失败返回零view/原错误，已完成初始化保留，不承诺跨读取原子性。C02-F17 GET adapter已由[#1294](https://github.com/wcyws/xui/pull/1294)交付，PM00 [#1296](https://github.com/wcyws/xui/pull/1296)已用同一DB/transactor和真实Draft/Client repositories构造NewGetService/NewNodeClientListReader，经Services.DraftReader接入BuildRouter的GET /api/v1/nodes/{id}/draft。PM独立验证真实SQLite初始化、已有内容不变、绑定身份视图及错误后的初始化保留；读取不是跨Draft/Client原子快照。其他Draft HTTP/UI尚未接通，不表示Push或节点运行成功。其余 C10 服务、其他入口装配及 PM03→PM01 的同源 Agent 配置
传写仍未接入，不能用已有 Agent config reader 冒充这些 provider。

- Web 不直接拼 Xray JSON。
- REST DTO 由后端提供方定义并给出示例；PM16 在 `web/src/api` 或对应 feature 中维护 TypeScript 类型。初期不要求引入 OpenAPI/codegen。
- Compiler 不连接 SSH。
- Traffic 不修改 Draft。
- Traffic/Quota 维护独立策略状态并生成 `TrafficPolicyDocument`；deployment bundle 可以同时携带 Core 类型、目标 Core 配置与 Traffic Policy，但 Traffic 模块不得调用 Draft patch 接口。
- Template 更新不自动覆盖已有 Node Draft。

### 5. 适配器使用注册方式降低争用

- PM00 维护 Controller HTTP common、router 和注册接口；领域 PM 实现自己的 route group/handler。
- PM01 维护 Node IPC envelope、UDS common 和 handler registry；领域 PM 实现自己的 command handler。
- 领域代码通过小型注册函数接入，不把所有路由和 command 写进一个共享大文件。

这些是协作边界，不是僵硬权限系统。需要修改共享契约时，相关 PM 先写清影响，普通变更可直接协作；只有全局冲突时再让 Reviewer 判断。

PM 默认保持路径和状态隔离。确实不能完全拆开的共享 contract 允许 provider/consumer PM 直接沟通和共同评审，但必须指定一个落盘负责人；其他 PM 通过接口消费，避免多个 PM 同时修改同一共享文件。

`internal/contracts/bundle` 的唯一落盘负责人是 PM07，PM08 是评审方和消费者。共享输入包含 schema/version、目标 Node、本次配置标识、Core 类型/配置与所需独立策略；结果包含目标 Node、本次配置标识、实际运行配置标识、阶段与真实应用/恢复结果。公共边界不使用 `XrayJSON` 或目标 Slot。PM07 负责中心编排与中心已应用记录，PM08 负责节点检查、唯一运行配置应用及节点实际状态；仅节点运行与限制确认成功后中心才推进已应用状态。后续 contract 变更由 PM07 落盘，PM08 提供兼容性评审；已有实现需按此修订，不能因当前代码仍含 Slot 就反推产品要求。

PM17/PM04 分别保存中心 Draft 与 Client，Push 由 PM07 固定本次内容，经 PM05/PM06 编译、PM03 传输给 PM08。配置检查前不提前提交新策略；运行失败保留真实阶段及恢复结果；回包未知时经 PM09 读取同一节点的实际配置标识核对。各入口复用同一 Apply 成功条件，不另建证书、Relay 或恢复专用的部署真相。

PM10 同时拥有节点 A 计量/执行与中心 B 账本/资格判断，PM09 负责主动拉取和快照传输/展示，不能由展示聚合器替代记账。最小数据链为 node/user 身份、累计贡献与采集信息 → 中心持久化已入账进度 → 用户资格 → 节点持久化并执行 → 每节点实际结果。PM04 提供用户身份与绑定，PM01 提供命令注册，PM08 提供 Core 执行，PM16 显示已保存、已应用及未同步状态。A/B reset 保留历史/raw baseline，B 重置后的离线迟报按中心收到时间计入新周期；不把传输重试变成重复入账。

Bootstrap、普通 Push、Core 重启、证书重载和状态恢复均须重施加已知限制后才能报告业务就绪；节点离线只执行本地 A 与最近用户资格，不自行推算其他节点消费。

`go.mod` 由 PM00 维护整体一致性，但其他 Go PM 可以为本领域加入必要的直接依赖，不需要等待专门审批；避免顺手升级无关依赖即可。`web/package.json` 由 PM16 维护。

## 目标代码树

```text
xui/
├── go.mod
├── cmd/
│   ├── xpanel-controller/
│   ├── xnode-agent/
│   └── xnode/
├── internal/
│   ├── contracts/{result,errors,task,command,bundle,snapshot}/
│   ├── controller/
│   │   ├── app/
│   │   ├── store/<domain>/
│   │   ├── httpapi/{common,<domain>}/
│   │   └── <domain>/
│   ├── xraymodel/{ir,inbound,outbound,transport,security,advanced,compiler}/
│   └── node/
│       ├── agent/
│       ├── install/
│       ├── ipc/{common,<domain>}/
│       ├── state/<domain>/
│       └── <domain>/
├── migrations/{controller,node}/<domain>/
├── web/
├── testdata/
├── reference_projects/
├── tools/
└── docs/
```

## 依赖方向

```text
contracts                   → 不依赖业务包
xraymodel/compiler          → xraymodel（PM05 节点聚合）→ ir/inbound/outbound
inbound/outbound            → ir + transport/security/advanced
xraymodel 基础              → contracts
controller domain           → contracts + xraymodel types（按需）
controller deployment       → compiler + SSH transport + bundle contract
node domain                 → contracts；不依赖 controller
web                         → REST DTO；不依赖 Go 内部实现
```

依赖方向用代码 review 和清晰包边界维持，不设置额外审批脚本。

## 实现风格

- 先完成最小可用纵向能力，再补高级选项。
- 接口以真实调用方为依据，不预先建立庞大抽象层。
- 错误码、Task 阶段和日志要足以在 UI 和现场定位失败。
- 测试优先覆盖编译、状态转换、配额执行、单配置应用和恢复等高价值行为。
- 修改前先理解当前代码结构、业务目标、调用关系和影响范围；不得从局部文件直接推断整体逻辑。
- 分析开发、调试或逆向问题时同时检查当前实现、业务流程、系统架构和用户目标，并以用户目标为首要标准。信息不足时先建立最小业务假设，再用代码、工具或上下文验证，根据结果调整；只有验证后仍缺少会改变产品方向的事实时才沿 Role 链询问用户。
- 优先最小修改并保持既有架构和代码风格；不得为表面完成需求引入不合理设计，也不得主动增加无需求的抽象层、配置项或扩展机制。
- 保持主流程与支线逻辑分离，以最少且清晰的代码完成正确业务逻辑。禁止无需求的过度防御、无限重试、多层异常捕获、理论性输入校验和低概率复杂兜底。
- 完成后从入口到最终副作用或输出复查完整链路、调用关系和数据流，识别无意义代码并按用户删除确认规则处理，确认未破坏主业务流程。终极标准是代码逻辑自洽、链路闭环、没有冗余兜底和过度设计。
