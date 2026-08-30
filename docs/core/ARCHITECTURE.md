# XUI 技术框架与代码边界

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
- Controller 离线后，Node 继续维护 Xray、Active Slot、流量、配额、到期、证书续签和恢复。
- 不引入 Redis、消息队列、PostgreSQL、微服务或分布式一致性系统。

### Controller process 与 runtime delivery

- `cmd/xpanel-controller` 是唯一用户可运行的 Controller composition root。它必须消费 canonical config，
  打开/迁移 DB，构造既有真实 services/router，提供真实 HTTP/HTTPS listener，并按 context 完成 bounded
  shutdown；不得使用 fake/no-op provider制造启动完成。
- HTTP/HTTPS 是两个独立 transport，至少启用一个；默认 HTTP 端口 `80` 开、HTTPS 端口 `443` 关。bind、
  port、PEM certificate/key JSON/env 输入和失败行为已冻结并实现，以 [`PRODUCT.md`](PRODUCT.md#controller-运行与交付裁决)
  与 `internal/controller/app/config.go` 为准。
- polling/telemetry 是 optional capability，不是 HTTP/API/SPA startup hard dependency。缺失或失败只改变
  read-side availability，并保留真实诊断；不得阻止主 listener，也不得伪造 ready。
- `SecretCodec` key 由 startup/config 边界按 [`PRODUCT.md`](PRODUCT.md#controller-运行与交付裁决) 的唯一
  合同读取；codec/repository 不自行加载配置，不静默生成或替换密钥。
- production SPA build artifacts 通过 compile-time embedding 进入 Go executable；PM16 拥有 Web build，
  PM00 拥有 Controller embed/provider/composition，运行时不读取外置 `web/dist`。
- Controller HTTPS certificate/key 按 [`PRODUCT.md`](PRODUCT.md#controller-运行与交付裁决) 的显式输入合同
  读取；禁止 fake/self-signed 自动兜底，也不使用 PM12 的 Node certificate autonomy 作为隐式来源。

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

Node Platform 只维护 Agent、UDS common、DB core 和 Meta State。Slot、Traffic、Certificate、Event、System 等状态归相应领域。

### 4. Xray 配置有单一生成路径

```text
Draft / Client / Template
  → Neutral IR
    → Protocol / Transport / Security validation
      → Compiler
        → final Xray JSON
```

- Web 不直接拼 Xray JSON。
- REST DTO 由后端提供方定义并给出示例；PM16 在 `web/src/api` 或对应 feature 中维护 TypeScript 类型。初期不要求引入 OpenAPI/codegen。
- Compiler 不连接 SSH。
- Traffic 不修改 Draft。
- Traffic/Quota 维护独立策略状态并生成 `TrafficPolicyDocument`；deployment bundle 可以同时携带最终 Xray JSON 与 Traffic Policy，但 Traffic 模块不得调用 Draft patch 接口。
- Template 更新不自动覆盖已有 Node Draft。

### 5. 适配器使用注册方式降低争用

- PM00 维护 Controller HTTP common、router 和注册接口；领域 PM 实现自己的 route group/handler。
- PM01 维护 Node IPC envelope、UDS common 和 handler registry；领域 PM 实现自己的 command handler。
- 领域代码通过小型注册函数接入，不把所有路由和 command 写进一个共享大文件。

这些是协作边界，不是僵硬权限系统。需要修改共享契约时，相关 PM 先写清影响，普通变更可直接协作；只有全局冲突时再让 Reviewer 判断。

PM 默认保持路径和状态隔离。确实不能完全拆开的共享 contract 允许 provider/consumer PM 直接沟通和共同评审，但必须指定一个落盘负责人；其他 PM 通过接口消费，避免多个 PM 同时修改同一共享文件。

`internal/contracts/bundle` 的唯一落盘负责人是 PM07，PM08 是评审方和消费者。PM07 必须在 PM08 开始 Bundle Apply 前先落盘最小 `manifest/apply-result` contract；该最小任务只冻结 schema/version、目标 Node/Slot、最终 Xray JSON、可选 `TrafficPolicyDocument` 和逐阶段 Apply result，不要求提前实现 Wave 3 的 Controller deployment 编排。后续 contract 变更仍由 PM07 落盘，PM08 提供 Node Apply 兼容性评审。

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
xraymodel                   → contracts
controller domain           → contracts + xraymodel types（按需）
controller deployment       → compiler + SSH transport + bundle contract
node domain                 → contracts；不依赖 controller
web                         → REST DTO；不依赖 Go 内部实现
```

依赖方向用代码 review 和清晰包边界维持，不设置额外审批脚本。

## 端到端能力地图与失败边界

本节只固定跨模块集成顺序和事务边界；跨模块依赖图必须保持无环，必要时可在 composition 阶段用
callback/event injection 解环，但不得改变 ownership 或事件合同。具体 Function 是否已实现、直接调用边
是否仍成立，必须 fresh 检查 active catalog 与代码；不得从历史图恢复旧 PM ownership。Worker 不得自行
移动下列边界；确需修改时由相关 owning PM 对齐并更新本节。

Program 集成收口至少覆盖：

1. Node 添加与 bootstrap。
2. Client、Draft 与 Xray 编译。
3. Slot A/B 部署与切换。
4. Controller 离线时，Node 的流量、配额和证书自治。
5. Relay、Template、Export、System 与 DD restore。
6. UI 能查看最终 JSON、Diff、Task 阶段、日志与状态。

稳定的端到端能力链如下；箭头表示集成顺序，不表示跨 Role 指挥权：

- 添加/管理 Node：Web → Node/Credential → SSH/Bootstrap → Node Platform → Snapshot。
- 编辑/部署 Xray：Web → Draft → IR → Compiler → Deployment → SSH → Apply。
- 流量/配额/自治：Traffic → Bundle/Deployment → Apply/runtime → Snapshot → Web。
- 域名/证书：Web → Controller policy/Cloudflare → transport → Node ACME → reload → Snapshot。
- DD/恢复：Web → backup/DD → reconnect → bootstrap → Apply/Certificate/Traffic restore。
- 模板/复制/导出：Web → Template → Client → Draft → IR/Compiler semantics。

下列工作流序列用于核对端到端覆盖；编号是 active catalog 的 Function ID，不是当前状态声明：

| 工作流 | 业务能力 | 集成序列 |
|---|---|---|
| WF1 | Controller startup | `C00-F01 → C00-F02 → C00-F03 → C00-F04 → C00-F05 → C02-F01 → C22-F01` |
| WF2 | Create/edit/Push node config | `C10-F01 → C10-F02 → C10-F05 → C11-F04 → C17-F01 → C10-F08 → C17-F09 → C19-F01 → C19-F02 → C19-F03 → N08-F01 → N08-F04 → N08-F05 → N08-F06 → C19-F06` |
| WF3 | Clone configuration | `C08-F05 → C10-F01 → C10-F03 → C08-F09 → C10-F05 → C19-F04` |
| WF4 | One-click bootstrap | `C07-F09 → C07-F01 → C07-F02 → C07-F03 → C07-F04 → N00-F01 → C07-F05 → C07-F06 → C07-F07 → C07-F08` |
| WF5 | Traffic and quota autonomy | `N01-F03 → N05-F01 → N04-F06 → N05-F02 → N05-F03 → N05-F04 → N06-F01 → N06-F05 → N06-F06 → N06-F08` |
| WF6 | Manual traffic reset | `C23-F06 → C05-F05 → N02-F03 → N05-F08 → N06-F11` |
| WF7 | Stage/switch A/B Slot | `C18-F03 → C19-F01 → N08-F05 → N07-F03 → N04-F01 → C18-F06 → N07-F04 → N04-F03 → N04-F02 → N04-F05` |
| WF8 | Encrypted relay | `C20-F01 → C20-F02 → C20-F03 → C20-F04 → C12-F01 → C20-F05 → C13-F01 → C20-F06 → C12-F06 → C20-F09 → C20-F10 → C19-F04` |
| WF9 | Certificate autonomy | `C21-F05 → C21-F06 → C05-F06 → C05-F05 → N09-F02 → N09-F04 → N09-F03 → N09-F05 → N09-F06` |
| WF10 | Poll/display node status | `C22-F02 → C05-F04 → N10-F06 → N10-F07 → C22-F03 → C22-F04 → C28-F02 → C29-F03` |
| WF11 | System/kernel update | `C25-F04 → C25-F05 → C05-F05 → N11-F03 → N11-F04 → N11-F05 → N11-F08` |
| WF12 | DD/reinstall and restore | `C26-F01 → C26-F02 → C27-F03 → C26-F03 → C26-F05 → C26-F06 → C07-F09 → C26-F07 → C27-F04 → C26-F08` |

跨模块事务与失败边界：

- Controller 数据库事务不得跨越 SSH 调用。
- Draft/Revision 创建必须先完成，再上传 Bundle。
- Node policy 与 Slot staging 是两个独立本地事务；Apply runtime 负责执行顺序。
- Xray stats 读取失败不得把累计计数清零。
- 证书任务失败不得停止流量与配额调度器。
- Slot 激活失败必须回到此前的 Active Slot。

## 实现风格

- 先完成最小可用纵向能力，再补高级选项。
- 接口以真实调用方为依据，不预先建立庞大抽象层。
- 错误码、Task 阶段和日志要足以在 UI 和现场定位失败。
- 测试优先覆盖编译、状态转换、配额执行、Slot 切换和恢复等高价值行为。
- 修改前先理解当前代码结构、业务目标、调用关系和影响范围；不得从局部文件直接推断整体逻辑。
- 分析开发、调试或逆向问题时同时检查当前实现、业务流程、系统架构和用户目标，并以用户目标为首要标准。信息不足时先建立最小业务假设，再用代码、工具或上下文验证，根据结果调整；只有验证后仍缺少会改变产品方向的事实时才沿 Role 链询问用户。
- 优先最小修改并保持既有架构和代码风格；不得为表面完成需求引入不合理设计，也不得主动增加无需求的抽象层、配置项或扩展机制。
- 保持主流程与支线逻辑分离，以最少且清晰的代码完成正确业务逻辑。禁止无需求的过度防御、无限重试、多层异常捕获、理论性输入校验和低概率复杂兜底。
- 完成后从入口到最终副作用或输出复查完整链路、调用关系和数据流，删除无意义代码，确认未破坏主业务流程。终极标准是代码逻辑自洽、链路闭环、没有冗余兜底和过度设计。
