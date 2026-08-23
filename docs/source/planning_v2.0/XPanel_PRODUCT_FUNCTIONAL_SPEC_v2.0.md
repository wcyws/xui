# XPanel Autonomous Xray Node Manager

> **历史规划证据，不是 current canonical。** 本文件保留原始规划与细节追溯，不定义 current Role、PM
> ownership、启动、Git、合并或并发规范。当前权威入口与覆盖关系只认
> [`docs/source/README.md`](../README.md)、[`docs/user/USER_REQUIREMENTS.md`](../../user/USER_REQUIREMENTS.md)
> 和 [`docs/core/PRODUCT.md`](../../core/PRODUCT.md)。下方历史正文保持原样，仅作证据。

## 产品功能规格书（Product Functional Specification）

- 文档版本：2.0
- 日期：2026-08-06
- 状态：可进入实现
- 主要读者：Codex/其他 AI 编程代理、开发者、Reviewer
- 目标规模：1 个局域网 Controller，通常不超过 5 个节点
- P0 Core：Xray only
- Controller 运行形态：Docker 容器，主流 Linux/NAS
- Node 运行形态：Debian 12/13，root 管理，256 MB 起步

> 本文档是重新设计后的唯一功能基线。旧的“单机面板”或“中心持续控制节点”文档不得继续作为实现依据。


> Delivery decomposition, function ownership, direct call graph and concurrent agent workflow are canonical in:
>
> - `00_REQUIREMENTS_BASELINE_AND_TRACEABILITY.md`
> - `01_THREE_ROLE_DELIVERY_SPEC.md`
> - `02_PM_LANE_AND_MODULE_OWNERSHIP.md`
> - `03_FUNCTION_CONTRACT_CATALOG.md`
> - `04_WORKER_PACKAGE_CATALOG.md`
>
> When this document names a function but the detailed catalog assigns an ID/owner/call edge, the detailed catalog controls implementation decomposition. Product behavior remains controlled by the Requirements Baseline.


---

# 0. 最终决策摘要

1. Controller 是可视化配置器、SSH 部署器和探针，不是节点运行依赖。
2. Node 是自治运行单元。Controller/NAS 离线、断网或容器停止时，节点所有已部署功能继续运行。
3. 节点不部署 Web Panel、HTTP 管理 API 或业务数据库服务。
4. 节点常驻进程允许：`xray`、轻量 `xnode-agent`、系统自带服务。
5. Controller 与节点只通过 SSH/SFTP 交互；Controller 主动连接节点。
6. 节点使用两个完整 Xray 运行槽 Slot A/Slot B，同一时间只运行一个；切换由 UI 手动触发。
7. 第一批只支持 Xray，不支持 TUIC 或第二 Core；XUI 复用官方 Core 二进制并只做外围。公共合同
   core-neutral，通过最小 capability adapters 隔离配置渲染/测试、服务控制/健康以及后续专用 API；
   sing-box 未实现前返回 unsupported，不为未知 Core 增加复杂度。
8. 中心 UI 能配置单节点完整 Xray 运行配置并 Push，也能复制节点配置、复用客户端和模板后再修改。
9. Client 身份全局共享；每个节点上的用量、配额、到期、重置、启停状态独立。
10. 节点总流量计算模式支持：`inbound_plus_outbound` 与 `outbound_only`。用户配额始终使用用户 uplink + downlink。
11. 节点总额度、入站额度、客户端节点额度任一耗尽，相关访问立即不可用；判定在节点本地执行。
12. HY2 客户端禁用/到期/配额耗尽允许触发 Xray 重载。
13. 中转机到落地机链路必须加密。默认预设为 VLESS + RAW + REALITY，可选 VLESS Encryption 或 HY2 + TLS。
14. 第一版不提供通用路由 UI。每个入站只绑定一个默认出站，编译器生成最小 `inboundTag -> outboundTag` 规则。
15. 出站支持 Freedom、VLESS、Hysteria2、WireGuard/WARP、SOCKS5、HTTP、Blackhole。
16. Transport、Security、Protocol 必须完全分层。VLESS Encryption 属于 VLESS 协议设置，不属于 Security。
17. Transport P0：RAW、XHTTP、WebSocket、gRPC、Hysteria Transport。
18. Security P0：None、TLS、REALITY；完整保留主流高级字段。
19. 高级流设置必须包含 Sockopt、Happy Eyeballs、FinalMask、QUIC Params、XMUX、Mux/XUDP 等现代 Xray 能力。
20. 节点证书签发与续签在节点本地执行，Controller 负责配置和首次 Push。
21. 静态订阅仅由 Controller 在局域网 UI 中生成和下载，不提供公网订阅服务。
22. 节点允许 SSH 手工修改 Xray 配置；下一次中心 Push 直接覆盖，不做反向导入或自动合并。
23. Controller 以 Web UI 为主，不要求用户进行复杂 CLI 操作。
24. 支持节点内核更新、系统升级、Xray 更新、主备切换、命令执行和 DD/重装。
25. 不实现机场计费、支付、套餐、经销商、TG 通知、复杂订阅、企业审计、RBAC、供应链校验等非核心能力。
26. 只处理常见功能错误；不为小概率事件设计复杂保障。仍保留配置测试、基本启动检查和 Slot 切换失败恢复，因为这是功能本身的一部分。

---

# 1. 产品目标与非目标

## 1.1 产品目标

- 在一个局域网 UI 中记录并管理少量 VPS，避免反复 SSH、查找 IP、编辑 JSON、执行脚本。
- 对每个节点独立配置完整 Xray：入站、出站、客户端、传输、安全、证书、流量策略和 Core Slot。
- 对相似节点进行快速复制：除 IP、root 密码、别名、域名等节点字段外，其余配置可直接复用。
- 全局维护客户端身份；将同一个 UUID/Auth 快速部署到多个节点，而每个节点独立计量。
- 节点脱离 Controller 后仍能执行流量采集、配额、到期、证书续签、Xray 自启和恢复。
- 通过状态页观察节点资源、Xray、Core Slot、证书、流量和客户端状态。
- 支持快速构造入口机 -> 落地机的加密中转链。
- 所有复杂配置允许查看最终 Xray JSON，便于定位问题。

## 1.2 明确非目标

- 不做高可用 Controller、多 Controller 选主或分布式一致性。
- 不做节点主动回连 Controller。
- 不做节点 Web UI 或 HTTP API。
- 不做公网订阅和公网管理入口。
- 不做通用策略路由、GeoIP/GeoSite 分流、Balancer 或复杂 DNS 路由。
- 不做机场商业系统、余额、订单、套餐、支付、工单、邀请、经销商。
- 不做企业 RBAC、审计合规、SIEM、安全扫描或供应链验证。
- 不做自动跨 Core 切换；P0 只有 Xray。
- 不承诺无中断切换；Slot 切换允许短暂断流。
- 不为节点手工修改提供自动合并；中心 Push 以中心 Draft 为准。

---

# 2. 参考基线与事实优先级

实现字段时按以下顺序确认：

1. 目标 Xray 版本的官方配置文档与 Xray-core 源码。
2. 当前 3x-ui 的 Zod Schema、表单、配置往返、分享链接和测试。
3. X-Panel 的管理交互与功能组织。
4. Xray-install、v2ray-agent 等安装/运维流程。
5. `bin456789/reinstall` 的 DD/重装流程。

研究快照：

- 3x-ui 代码参考 commit：`3883882726b708e8b3984b14152db8595d628c01`
- Xray-core 代码参考 commit：`5ca6f4b7d4dc20a881d4330e498892697627ec0c`

参考项目只决定“字段覆盖和交互经验”，本项目不复制其中心/节点通信架构。

---

# 3. 总体架构

```text
Browser
  -> Controller Web UI / REST
       -> Controller SQLite
       -> Config Draft / Template / Global Client
       -> Xray Compiler
       -> Task Engine
       -> SSH/SFTP Transport
            -> xnode CLI (SSH command)
                 -> xnode-agent Unix Socket
                      -> Node SQLite
                      -> Xray local gRPC API
                      -> Xray Slot A / Slot B
                      -> ACME / systemd / apt / DD script
```

## 3.1 Controller 进程

建议采用 Go 模块化单体 + React/TypeScript SPA：

- `xpanel-controller`：Go 后端、SQLite、任务执行、SSH、配置编译、静态文件服务。
- `web`：React + TypeScript + Vite，构建后嵌入 Controller 镜像或由同一容器提供。
- Controller 不需要独立 Redis、消息队列或 PostgreSQL。

## 3.2 节点进程

- `xray`：当前 Active Slot 的 Core。
- `xnode-agent`：本地自治 Agent；只监听 Unix Domain Socket，不监听 TCP。
- `xnode`：按需 CLI；Controller 通过 SSH 调用，CLI 再经 Unix Socket 调用 Agent。
- SQLite：`/var/lib/xnode/state.db`，无常驻数据库进程。
- ACME：P0 使用 `acme.sh` 适配器；由 systemd timer 或 Agent 定时调用。

## 3.3 断连原则

- Controller 离线不改变 Node 的 Active Slot、客户端启用状态或计量状态。
- SSH 中断不回滚已经成功启动的配置。
- 节点只在收到明确 Push/Reset/Switch/DD 命令时修改中心管理状态。
- 本地配额、到期、证书续签和 Xray 重启不依赖 Controller。

---

# 4. 单仓库与依赖边界

```text
xpanel/
├── cmd/
│   ├── xpanel-controller/
│   ├── xnode-agent/
│   └── xnode/
├── controller/
│   ├── app/
│   ├── api/
│   ├── db/
│   ├── nodes/
│   ├── clients/
│   ├── templates/
│   ├── drafts/
│   ├── tasks/
│   ├── sshtransport/
│   ├── bootstrap/
│   ├── deployment/
│   ├── telemetry/
│   ├── traffic/
│   ├── certificates/
│   ├── systemops/
│   ├── dd/
│   └── subscriptions/
├── xraymodel/
│   ├── model/
│   ├── inbound/
│   ├── outbound/
│   ├── transport/
│   ├── security/
│   ├── advanced/
│   ├── compiler/
│   ├── links/
│   └── capabilities/
├── node/
│   ├── app/
│   ├── ipc/
│   ├── state/
│   ├── xrayapi/
│   ├── slots/
│   ├── deploy/
│   ├── traffic/
│   ├── quota/
│   ├── cert/
│   ├── metrics/
│   ├── systemops/
│   └── events/
├── contracts/
│   ├── command/
│   ├── bundle/
│   ├── snapshot/
│   ├── metrics/
│   └── errors/
├── web/
│   └── src/
├── migrations/
├── scripts/
├── testdata/
└── docs/
```

## 4.1 强制依赖方向

```text
contracts -> 无业务依赖
xraymodel/model -> contracts
xraymodel/* -> xraymodel/model
controller/domain modules -> contracts + xraymodel/model
controller/deployment -> controller/sshtransport + xraymodel/compiler
node modules -> contracts；不得依赖 controller
web -> REST DTO；不得自行生成 Xray JSON
```

禁止：

- React 表单直接拼最终 Xray JSON。
- SSH 模块直接修改 Client/Inbound 数据。
- Traffic 模块修改 Draft。
- Xray Compiler 连接 SSH。
- Node Agent 连接 Controller。
- Template 更新自动覆盖 Node Draft。

---

# 5. 通用函数契约与 Debug 规则

## 5.1 函数返回

Go 内部函数优先：

```go
type Result[T any] struct {
    Value T
    Warnings []Warning
}
```

跨进程 JSON：

```json
{
  "request_id": "req_xxx",
  "ok": true,
  "data": {},
  "error": null,
  "logs": []
}
```

## 5.2 错误分类

- `VALIDATION_*`：输入或配置组合错误。
- `NOT_FOUND_*`：实体不存在。
- `CONFLICT_*`：端口、Tag、Revision、Slot 状态冲突。
- `SSH_*`：连接、认证、命令、SFTP 错误。
- `XRAY_*`：配置测试、启动、API、统计错误。
- `NODE_*`：Agent、状态库、命令错误。
- `CERT_*`：签发、续签、绑定错误。
- `DD_*`：重装任务阶段错误。
- `SYSTEM_*`：apt、kernel、systemd 错误。

## 5.3 日志字段

每个跨模块操作至少记录：

```text
request_id, task_id, node_id, module, function,
revision_id, slot, phase, duration_ms, exit_code, error_code
```

不要求复杂审计，但必须能从 Task 详情定位：

1. Controller 调用了哪个函数。
2. SSH 执行了哪条结构化命令。
3. Node Agent 进入哪个阶段。
4. Xray test/start 返回什么。
5. 最终状态写入了哪张表。

## 5.4 Debug 接口

- 所有编译任务可下载 `compiled-config.json`。
- 所有 Push 任务可下载 bundle manifest 和远端执行日志。
- Node 详情可显示 `xnode snapshot --json` 原始结果。
- 流量页可显示最新原始计数器、delta 和 reset epoch。
- 高级配置页可显示 Draft -> IR -> Xray JSON 三层 Diff。

---

# 6. 核心领域模型

## 6.1 Controller 实体

### Node

- `id`, `alias`, `host`, `ssh_port`, `credential_id`
- `os_family`, `os_version`, `arch`
- `enabled`, `poll_interval_sec`
- `traffic_count_mode`: `inbound_plus_outbound | outbound_only`
- `node_quota_bytes`, `node_reset_policy`
- `active_draft_id`, `last_applied_revision_id`
- `last_seen_at`, `connection_state`

### GlobalClient

- `id`, `name`, `enabled`
- `vless_id`, `vless_encryption`, `vless_flow`
- `hysteria_auth`
- `remark`
- 身份字段跨节点复用，不随复制自动重新生成。

### NodeClientBinding

- `node_id`, `client_id`
- `enabled_override`
- `quota_bytes`, `expires_at`, `reset_policy`
- `assigned_inbound_ids`
- `last_observed_usage` 仅作展示缓存，节点是实际用量事实源。

### NodeDraft

- 单节点可编辑配置。
- 包含 Inbound、Outbound、Transport、Security、证书绑定、Slot 目标等。
- 引用 GlobalClient；其他配置通常按值复制。

### NodeRevision

- Draft 的不可变快照。
- 保存 schema version、目标 Xray version、编译 JSON、创建时间和 Push 结果。

### Template

类型：

- `client_set`
- `inbound`
- `outbound`
- `transport`
- `security`
- `full_node`
- `relay_preset`

模板实例化默认深复制，不与源模板保持自动同步。

### RelayLink

- `source_node_id`, `landing_node_id`
- `source_inbound_ids`
- `managed_landing_inbound_id`
- `managed_source_outbound_id`
- `mode`: `vless_raw_reality | vless_raw_encryption | hysteria2_tls`
- `service_client_id`

## 6.2 Node 实体

### CoreSlot

- `slot`: A/B
- `core`: xray
- `version`
- `binary_path`
- `config_path`
- `revision_id`
- `state`: empty/staged/active/standby/failed

### TrafficCounter

- `scope_type`: node/inbound/client/outbound
- `scope_id`
- `uplink_total`, `downlink_total`
- `cycle_usage`
- `last_raw_uplink`, `last_raw_downlink`
- `xray_boot_id`, `updated_at`

### EnforcementState

- `scope_type`, `scope_id`
- `allowed`
- `reason`: enabled/quota/expired/parent_disabled/manual
- `changed_at`

---

# 7. Controller 模块（一级切分 + 函数级二级切分）

## C00 Controller App Bootstrap

**职责**：组装 Controller、启动 Web、数据库、调度器和优雅退出。

**拥有的数据/状态**：进程级配置、组件实例、build 信息。

**允许依赖**：`controller/db`、`controller/api`、各业务 Service；不得包含业务逻辑。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| LoadControllerConfig(path, env) | 配置路径、环境变量 | ControllerConfig | 读取监听地址、DB 路径、SSH 超时、轮询周期、工作目录。 | 日志 APP_CONFIG_LOADED；缺少字段使用默认值。 |
| OpenControllerDB(cfg) | ControllerConfig | *sql.DB | 打开 SQLite，设置 WAL、busy timeout。 | APP_DB_OPEN；失败返回 DB_OPEN_FAILED。 |
| RunControllerMigrations(db) | *sql.DB | MigrationReport | 按版本执行 schema migration。 | APP_DB_MIGRATION_START/DONE。 |
| BuildController(deps) | DB、SSH、Compiler、TaskRunner | *Controller | 显式依赖注入并注册模块。 | APP_BUILD_COMPONENT；禁止隐藏全局单例。 |
| StartController(ctx) | *Controller | error | 启动 HTTP 与后台轮询。 | APP_START；任一组件失败终止启动。 |
| ShutdownController(ctx) | *Controller | error | 停止接单、等待任务阶段结束、关闭 DB。 | APP_SHUTDOWN。 |
| GetBuildInfo() | 无 | BuildInfo | 返回版本、commit、构建时间、schema 版本。 | 供 UI About/Debug 页使用。 |

### 模块验收

- 容器重启后可恢复所有持久化对象。
- 启动失败必须指出具体组件。


## C01 Controller Database & Repositories

**职责**：提供 SQLite schema、事务和实体 Repository。

**拥有的数据/状态**：Controller 全部持久化数据。

**允许依赖**：仅依赖标准库/SQLite driver 与 domain model。

**实现约束**：Repository 返回 domain object，不返回 HTTP DTO。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| Migrate(ctx) | DB | MigrationReport | 创建/升级表和索引。 | 每条 migration 独立编号。 |
| WithTx(ctx, fn) | 事务函数 | error | 提交或回滚。 | 日志 tx_id 与耗时。 |
| BackupControllerDB(dest) | 目标文件 | BackupInfo | 生成一致性 SQLite 备份。 | DB_BACKUP_DONE。 |
| RestoreControllerDB(src) | 备份文件 | RestoreReport | 停止写入后替换 DB 并重新打开。 | 失败不替换当前 DB。 |
| Health(ctx) | 无 | DBHealth | 执行轻量读写检查。 | 供 Dashboard。 |
| NodeRepo.* | Node 查询/保存参数 | Node/列表 | 节点 CRUD。 | 所有写入记录 updated_at。 |
| ClientRepo.* | Client/Binding | 实体/列表 | 全局身份及节点绑定 CRUD。 | UUID/Auth 唯一性错误明确返回。 |
| DraftRepo.* | Draft/Revision | 实体/列表 | 保存可变 Draft 与不可变 Revision。 | Revision 禁止 UPDATE。 |
| TaskRepo.* | Task/TaskLog | 实体/列表 | 任务状态与日志。 | 日志按 sequence 排序。 |
| SnapshotRepo.* | NodeSnapshot/TrafficSample | 实体/列表 | 保存探针缓存和历史统计。 | 支持按节点和时间清理。 |

### 模块验收

- SQLite WAL 模式下轮询与 UI 写入不互相长期阻塞。


## C02 HTTP API & Event Stream

**职责**：提供局域网 Web UI 的 REST API、任务日志流和文件下载。

**拥有的数据/状态**：HTTP 路由、DTO、WebSocket/SSE 会话。

**允许依赖**：调用 Service；Controller 不写业务判断。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| BuildRouter(services) | Service 集合 | http.Handler | 注册 `/api/v1` 和 SPA。 | 启动时打印路由数量。 |
| DecodeJSON(r, dst) | HTTP Request | error | 统一 body 解码与错误格式。 | API_BAD_JSON。 |
| WriteAPIResult(w, result) | Result | 无 | 统一 JSON envelope。 | 附 request_id。 |
| MapDomainError(err) | domain error | HTTP status + APIError | 将业务错误映射为稳定 code。 | 未知错误为 INTERNAL_ERROR。 |
| StreamTaskEvents(taskID) | task_id | SSE/WS stream | 实时输出任务阶段、stdout/stderr、进度。 | 断开不取消后台任务。 |
| DownloadArtifact(id) | artifact_id | 文件流 | 下载编译配置、订阅、备份、日志。 | 文件不存在返回 404。 |
| ServeSPA(path) | URL path | 静态页面 | 返回嵌入式 React 构建。 | API 路由不得被 SPA fallback 吞掉。 |

### 模块验收

- 所有错误响应结构一致。
- 任务日志刷新页面后仍可从 DB 重放。


## C03 Node Inventory

**职责**：管理节点记录、连接状态、探测摘要和节点级默认策略。

**拥有的数据/状态**：Node、NodeSnapshot 最新值。

**允许依赖**：CredentialService、SSHTransport、TaskService。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateNode(input) | alias/host/port/credential | Node | 创建节点记录，不自动部署。 | NODE_CREATED。 |
| UpdateNode(nodeID, patch) | 节点字段 patch | Node | 更新别名、SSH、流量模式等。 | 连接字段变更后清空连接缓存。 |
| DeleteNode(nodeID) | node_id | DeleteReport | 删除中心记录；默认不卸载远端。 | 有关联 Draft/Revision 时要求 UI 明确选择级联。 |
| GetNode(nodeID) | node_id | NodeDetail | 聚合配置、状态、Slot、证书和用量摘要。 | 不实时 SSH。 |
| ListNodes(filter) | filter/sort | []NodeSummary | Dashboard/Nodes 列表。 | 状态来自最近 Snapshot。 |
| TestNodeSSH(nodeID) | node_id | SSHTestResult | 执行 `true`、读取 uname/os-release。 | 显示 DNS、TCP、认证、命令阶段。 |
| ProbeNodeNow(nodeID) | node_id | Task | 创建一次即时探测任务。 | 不修改配置。 |
| RefreshNodeSnapshot(nodeID) | node_id | NodeSnapshot | 调用 xnode snapshot 并持久化。 | NODE_SNAPSHOT_UPDATED。 |
| CloneNodeRecord(sourceID, overrides) | 源节点、IP/凭据/别名替换 | Node | 只复制节点元数据和默认策略。 | 配置复制由 Template/Draft 模块完成。 |
| SetNodeTrafficPolicy(nodeID, policy) | mode/quota/reset | Node | 更新 Draft 中策略，Push 后生效。 | 不直接修改远端。 |

### 模块验收

- 节点离线不会阻止编辑 Draft。
- 最多 5 节点场景列表加载无需分页也可流畅。


## C04 SSH Credentials

**职责**：保存 root 密码/私钥并为 SSH 模块提供解析后的认证材料。

**拥有的数据/状态**：SSHCredential。

**允许依赖**：DB；通过 SecretCodec 接口隔离未来加密实现。

**实现约束**：安全加固不作为 P0 验收项，但代码结构不得把明文 secret 扩散到日志和 DTO。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateCredential(input) | name/type/username/secret | SSHCredential | 保存密码或私钥。 | UI 返回 masked 字段。 |
| UpdateCredential(id, patch) | credential patch | SSHCredential | 更新凭据。 | 通知 SSH Pool 丢弃相关连接。 |
| DeleteCredential(id) | credential_id | DeleteReport | 无节点引用时删除。 | 被引用返回 CREDENTIAL_IN_USE。 |
| ResolveAuth(id) | credential_id | SSHAuth | 解码 secret，构建 password/key signer。 | 不写日志明文。 |
| MaskCredential(entity) | Credential | CredentialView | 隐藏密码和私钥内容。 | 只显示类型、名称、更新时间。 |
| SecretCodec.Encode/Decode | []byte | []byte | P0 可使用 PlainCodec；保留替换接口。 | 禁止业务模块直接访问存储字段。 |


## C05 SSH/SFTP Transport

**职责**：提供所有 Controller -> Node 通信能力。

**拥有的数据/状态**：连接池、会话、命令结果、SFTP 客户端。

**允许依赖**：CredentialService；不得依赖 Node/Client 业务。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| Dial(ctx, endpoint, auth) | host/port/auth/timeout | SSHConnection | 建立 SSH 连接并启动 keepalive。 | 分阶段错误 SSH_DNS/SSH_CONNECT/SSH_AUTH。 |
| GetConnection(nodeID) | node_id | SSHConnection | 复用健康连接或重连。 | 记录 connect_count。 |
| CloseConnection(nodeID) | node_id | error | 关闭缓存连接。 | 凭据/IP 变化时调用。 |
| Run(ctx, nodeID, command, stdin) | 命令、stdin | CommandResult | 非交互执行，捕获 stdout/stderr/exit code。 | 记录 command_name，不记录 secret 参数。 |
| RunStream(ctx, nodeID, command, sink) | 命令、日志 sink | CommandResult | 实时流式输出。 | Task 页面实时显示。 |
| Upload(ctx, nodeID, local, remote) | 文件路径 | TransferResult | SFTP 上传。 | 显示 bytes 和速度。 |
| Download(ctx, nodeID, remote, local) | 文件路径 | TransferResult | SFTP 下载。 | 支持状态/备份文件。 |
| WriteRemoteAtomic(nodeID, path, data, mode) | 远端文件内容 | error | 写临时文件后 rename。 | 仅用于 bootstrap 小文件；配置部署走 bundle。 |
| RemoteStat(nodeID, path) | 路径 | FileInfo | 判断文件/版本存在。 | 不存在不算 SSH 失败。 |
| Ping(nodeID) | node_id | latency | 执行轻量命令测控制面延迟。 | 与网络代理测速区分。 |

### 模块验收

- 一条失败命令不会破坏同节点后续 SSH 重连。
- stdout/stderr 可在任务日志中分别查看。


## C06 Task Engine

**职责**：统一管理 Push、安装、证书、系统更新、DD、探测等长操作。

**拥有的数据/状态**：Task、TaskStep、TaskLog、Artifact。

**允许依赖**：DB、业务 Handler Registry。

**实现约束**：不引入外部队列；单 Controller 内存 worker + DB 状态即可。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateTask(kind, nodeID, payload) | 任务类型/节点/payload | Task | 持久化 queued 任务。 | 返回 task_id。 |
| RegisterHandler(kind, handler) | kind/handler | 无 | 启动时注册任务处理器。 | 重复 kind 启动失败。 |
| RunTask(ctx, taskID) | task_id | TaskResult | 按 Handler 执行并管理状态。 | queued->running->success/failed。 |
| SetPhase(taskID, phase, progress) | 阶段/百分比 | error | 更新 UI 进度。 | phase 使用稳定枚举。 |
| AppendLog(taskID, stream, message) | stdout/stderr/system | sequence | 追加日志并广播。 | 单条限制大小，超长分片。 |
| AttachArtifact(taskID, file) | 文件 | Artifact | 登记可下载产物。 | 编译 JSON、备份、日志。 |
| CancelTask(taskID) | task_id | CancelResult | 取消可取消阶段。 | DD 启动后不保证可取消。 |
| RetryTask(taskID) | 失败任务 | new Task | 复制 payload 创建新任务。 | 原任务保留。 |
| ListTasks(filter) | node/kind/status | []Task | 任务页查询。 | 默认倒序。 |


## C07 Node Bootstrap

**职责**：将一台可 SSH 的 Debian 12/13 转换为受管自治节点。

**拥有的数据/状态**：BootstrapPlan、BootstrapResult。

**允许依赖**：SSH、Task、Node Package、Core Slot。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| BuildBootstrapPlan(nodeID, options) | 节点、Xray 版本、Agent 版本 | BootstrapPlan | 生成安装步骤。 | 计划可在 UI 预览。 |
| ProbeBootstrapEnvironment(nodeID) | node_id | EnvironmentReport | 读取 OS、arch、systemd、磁盘、内存、端口。 | 只阻止明确不支持 OS/arch。 |
| UploadNodeBinaries(plan) | xnode/xnode-agent/xray | TransferReport | 上传二进制或让节点从官方地址下载。 | P0 默认 Controller 上传 xnode，Xray 可官方下载。 |
| InstallNodeLayout(plan) | plan | error | 创建 `/opt/xnode`、`/var/lib/xnode`、`/etc/xnode`。 | BOOTSTRAP_LAYOUT。 |
| InstallNodeSystemd(plan) | unit/timer 模板 | error | 安装 agent、Xray、cert timer。 | systemctl daemon-reload。 |
| InitializeNodeState(plan) | node metadata | NodeInitResult | 调用 `xnode init --json`。 | 写 node_id 与 state.db。 |
| InstallInitialSlots(plan) | 版本和空配置 | SlotReport | 准备 A/B；A 部署初始配置，B 可为空。 | BOOTSTRAP_SLOTS。 |
| VerifyBootstrap(nodeID) | node_id | NodeSnapshot | 检查 Agent、Xray、Slot、SQLite。 | 成功后 Node 标记 managed。 |
| RunOneClickBootstrap(nodeID, options) | 完整输入 | Task | 串联全部步骤。 | 任一步失败保留日志，允许重试。 |

### 模块验收

- 新 Debian 节点可从 root 密码一步完成受管。
- Bootstrap 完成后停止 NAS，Xray 仍运行。


## C08 Templates & Copy/Reuse

**职责**：支持复制整节点或局部配置，减少重复配置。

**拥有的数据/状态**：Template、TemplateVersion。

**允许依赖**：Draft、Client、Xray Model。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateTemplate(type, source) | 类型与配置片段 | Template | 保存可复用快照。 | 模板内容带 schema_version。 |
| UpdateTemplate(id, content) | 模板内容 | TemplateVersion | 创建新版本。 | 不自动修改现有 Draft。 |
| DeleteTemplate(id) | template_id | DeleteReport | 删除模板定义。 | 已实例化内容不受影响。 |
| InstantiateTemplate(templateID, nodeID) | 模板、目标节点 | DraftPatch | 深复制到节点 Draft。 | ClientRef 保持全局引用。 |
| CloneFullNodeDraft(sourceNodeID, targetNodeID, overrides) | 源/目标/节点字段替换 | NodeDraft | 复制完整配置。 | 自动清理源 node_id、IP、证书状态、revision。 |
| CopyInbound(sourceNodeID, inboundID, targetNodeID) | 源入站 | Inbound | 复制入站、Transport、Security 与客户端引用。 | 端口/tag 冲突提示用户修改。 |
| CopyOutbound(sourceNodeID, outboundID, targetNodeID) | 源出站 | Outbound | 复制出站和高级设置。 | 管理型 Relay 引用不得盲复制。 |
| CopyClientSet(clientIDs, targetNodeID, policyDefaults) | 客户端集合 | []NodeClientBinding | 复用相同身份并建立独立节点策略。 | 不生成新 UUID/Auth。 |
| PreviewCopyDiff(source, target) | 源与目标 Draft | CopyPreview | 列出新增、覆盖和节点特有字段。 | UI 确认后执行。 |

### 模块验收

- 复制节点时客户端身份完全相同。
- 复制后目标节点可独立编辑，不反向影响源节点。


## C09 Global Client & Node Binding

**职责**：统一客户端身份，并维护每节点独立配额/到期/绑定。

**拥有的数据/状态**：GlobalClient、NodeClientBinding。

**允许依赖**：DB、Draft。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateClient(input) | name/协议身份字段 | GlobalClient | 生成或接受 VLESS UUID、HY2 auth。 | 身份唯一性检查。 |
| UpdateClient(clientID, patch) | 身份/名称/默认设置 | GlobalClient | 更新全局身份。 | 影响节点需在 UI 标记待 Push。 |
| DeleteClient(clientID) | client_id | DeleteReport | 删除全局身份及绑定。 | 显示受影响节点。 |
| AssignClientToNode(clientID, nodeID, inboundIDs, policy) | 客户端、节点、入站、配额 | NodeClientBinding | 建立节点独立绑定。 | 同节点唯一。 |
| UpdateNodeClientPolicy(nodeID, clientID, patch) | quota/expiry/reset/enabled | Binding | 修改单节点策略。 | 不影响其他节点。 |
| UnassignClientFromNode(nodeID, clientID) | 绑定键 | DeleteReport | 从目标 Draft 移除。 | Push 后远端移除。 |
| ListClientNodes(clientID) | client_id | []ClientNodeUsage | 展示各节点用量与状态。 | 另给 sum_total 仅展示。 |
| ListNodeClients(nodeID) | node_id | []NodeClientView | 节点详情客户端表。 | 合并中心配置和最新节点状态。 |
| ResetClientTraffic(nodeID, clientID) | 节点与客户端 | Task | 调用远端重置该节点客户端用量。 | 不影响其他节点。 |
| SetClientEnabled(nodeID, clientID, enabled) | 节点绑定状态 | Task/Draft | 更新 Draft；可选择立即 Push。 | VLESS 可热应用，HY2 可重载。 |

### 模块验收

- 一个 Client 在两节点身份相同、用量独立。
- 普通 Push 不重置客户端 cycle_usage。


## C10 Node Draft & Revision

**职责**：管理每节点可编辑 Draft、不可变 Revision 和 Push 前 Diff。

**拥有的数据/状态**：NodeDraft、NodeRevision、RawPatch。

**允许依赖**：Xray Model、Compiler、DB。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| GetOrCreateDraft(nodeID) | node_id | NodeDraft | 返回当前 Draft。 | 新节点生成默认 Draft。 |
| PatchDraft(nodeID, patch) | 结构化 patch | NodeDraft | 保存 UI 修改。 | 递增 draft_version。 |
| ReplaceDraft(nodeID, document) | 完整 Draft | NodeDraft | Raw/import 场景整体替换。 | 先做 schema 基础验证。 |
| CloneDraft(sourceID, targetID) | 源/目标节点 | NodeDraft | 调用模板复制规则。 | 不复制应用状态。 |
| ValidateDraft(nodeID) | Draft | ValidationReport | 跨引用、端口、组合和必填检查。 | 错误定位到 JSON path/UI field。 |
| CompilePreview(nodeID, targetSlot) | Draft + Slot version | CompilePreview | 生成 IR、Xray JSON、warnings。 | 不连接节点。 |
| DiffAgainstApplied(nodeID) | Draft/last revision | StructuredDiff | 显示业务层和 JSON 层 Diff。 | 供 Push 确认。 |
| CreateRevision(nodeID, compiled) | 编译结果 | NodeRevision | 保存不可变 Revision。 | 生成 revision_id。 |
| ResetDraftToRevision(nodeID, revisionID) | 目标 revision | NodeDraft | 从历史恢复为新 Draft。 | 不直接 Push。 |
| SetRawConfigPatch(nodeID, patch) | JSON Merge/Patch | NodeDraft | 保存高级补丁。 | 应用顺序在编译后；UI 明确显示。 |

### 模块验收

- 任何 Push 均可追溯到一个不可变 Revision。
- Draft 保存错误不会修改最后已应用 Revision。


## C11 Xray Neutral Model / IR

**职责**：把 UI 业务对象规范化为可编译的 Xray IR，隔离 UI 与最终 JSON。

**拥有的数据/状态**：IR 类型、引用图、schema version。

**允许依赖**：只依赖 contracts；不依赖 SSH/DB。

**实现约束**：虽然 P0 只有 Xray，仍保留 IR 层，避免 UI 与 Xray 版本字段直接耦合。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| NormalizeDraft(draft) | NodeDraft | NormalizedDraft | 补默认值、排序、清理 UI-only 字段。 | 输出 warnings。 |
| ResolveReferences(draft, clients, profiles) | Draft 与引用对象 | ResolvedIR | 展开 ClientRef、证书、Template 值。 | 缺失引用返回 VALIDATION_REF_MISSING。 |
| ValidateGraph(ir) | ResolvedIR | ValidationReport | 检查 tag、端口、ID、依赖循环。 | 错误带 object_id/path。 |
| BuildNodeIR(input) | resolved objects | NodeIR | 生成节点完整中间模型。 | 不写最终 Xray 字段别名。 |
| ComputeIRFingerprint(ir) | NodeIR | sha256 string | 用于 Diff/cache，不用于安全校验。 | 相同语义应稳定。 |
| UpgradeIRSchema(old) | 旧 schema | 新 IR | 执行显式迁移。 | 每次升级有 golden test。 |
| MergeRawPatch(rendered, patch) | 最终 JSON 与用户 patch | JSON | 按定义顺序应用 Raw Patch。 | patch 冲突返回 path。 |


## C12 Inbound Configuration

**职责**：维护现代入站及其协议、传输、安全、客户端和默认出站绑定。

**拥有的数据/状态**：InboundConfig。

**允许依赖**：Client、Transport、Security、Outbound。

**实现约束**：P0 入站协议仅 VLESS、Hysteria2。协议与 transport/security 字段在数据结构和 UI 中分栏。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateInbound(nodeID, input) | common/protocol/transport/security | InboundConfig | 创建 Draft 入站。 | 自动生成稳定 tag。 |
| UpdateInbound(nodeID, inboundID, patch) | patch | InboundConfig | 修改入站。 | 保留 object_id，允许 tag 修改。 |
| DeleteInbound(nodeID, inboundID) | ID | DeleteReport | 删除并解除 Client/Relay 引用。 | 管理型 landing inbound 需从 Relay 删除。 |
| DuplicateInbound(nodeID, inboundID) | ID | InboundConfig | 同节点复制并生成新 tag/端口待修改。 | 客户端身份引用保持。 |
| BindInboundClients(inboundID, clientIDs) | 入站与全局客户端 | InboundConfig | 设置允许的客户端集合。 | 客户端必须已绑定节点或自动创建默认 Binding。 |
| SetInboundOutbound(inboundID, outboundID) | 入站、默认出站 | InboundConfig | 指定唯一默认出口。 | 编译器生成最小路由规则。 |
| SetInboundQuota(inboundID, policy) | quota/reset/enabled | InboundConfig | 配置本地入站额度。 | Push 后 Agent 执行。 |
| ValidateInboundCombination(inbound) | 入站对象 | ValidationReport | 协议/传输/安全兼容矩阵。 | 不允许静默替换用户选择。 |
| BuildVLESSInboundIR(inbound, clients) | VLESS 入站 | InboundIR | 映射 clients、decryption、flow 等。 | VLESS Encryption 与 flow 单独处理。 |
| BuildHysteria2InboundIR(inbound, clients) | HY2 入站 | InboundIR | 生成 version=2、users 与 Hysteria transport。 | 安全必须满足 HY2 组合。 |


## C13 Outbound Configuration

**职责**：维护直接出口、代理出口、中转出口和阻断出口。

**拥有的数据/状态**：OutboundConfig。

**允许依赖**：Transport、Security、Advanced Stream。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateOutbound(nodeID, input) | protocol/common/stream | OutboundConfig | 创建出站并生成 tag。 | 默认 Freedom 存在且不可重复 tag。 |
| UpdateOutbound(nodeID, outboundID, patch) | patch | OutboundConfig | 修改地址、认证、stream。 | 更新引用检查。 |
| DeleteOutbound(nodeID, outboundID) | ID | DeleteReport | 删除未被入站绑定的出站。 | 被引用返回 OUTBOUND_IN_USE。 |
| DuplicateOutbound(nodeID, outboundID) | ID | OutboundConfig | 复制出站。 | 管理型 Relay 出站转为普通副本或禁止。 |
| BuildFreedomOutboundIR(outbound) | FreedomConfig | OutboundIR | 支持 domainStrategy、redirect、fragment、noises、proxyProtocol、finalRules。 | 常用字段表单化，高级字段可 Raw。 |
| BuildVLESSOutboundIR(outbound) | VLESS server/identity | OutboundIR | 生成落地/中转 VLESS 出站。 | 要求加密组合满足 Relay 规则。 |
| BuildHysteria2OutboundIR(outbound) | HY2 address/port | OutboundIR | version=2 + Hysteria transport/TLS/FinalMask。 | UDP 参数在 quicParams。 |
| BuildWireGuardOutboundIR(outbound) | WG/WARP 配置 | OutboundIR | 生成 WireGuard 出站。 | 支持 interface 与 reserved bytes。 |
| BuildSocksOutboundIR(outbound) | SOCKS server/auth | OutboundIR | 生成 SOCKS5 上游。 | UDP 支持由目标配置决定。 |
| BuildHTTPOutboundIR(outbound) | HTTP server/auth | OutboundIR | 生成 HTTP 上游。 | 明确仅 TCP。 |
| BuildBlackholeOutboundIR(outbound) | response type | OutboundIR | 生成阻断出站。 | 用于手工绑定。 |
| ValidateOutboundCombination(outbound) | 出站对象 | ValidationReport | 协议/transport/security/FinalMask 检查。 | 错误路径返回 UI。 |

### 模块验收

- 相同 Outbound 配置复制到另一节点后只需改地址/证书即可 Push。


## C14 Transport Configuration

**职责**：独立建模现代 Transport，并提供协议兼容矩阵。

**拥有的数据/状态**：Raw/XHTTP/WS/gRPC/Hysteria transport settings。

**允许依赖**：不依赖 Security；只接受 Security 作为验证参数。

**实现约束**：P0 不支持 mKCP、旧 QUIC、旧 HTTP/2 transport、HTTPUpgrade；Raw/WS/gRPC 保留是用户明确要求。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateTransport(kind) | raw/xhttp/ws/grpc/hysteria | TransportConfig | 生成该类型默认值。 | 默认值参考目标 Xray/3x-ui。 |
| UpdateTransport(config, patch) | Transport patch | TransportConfig | 修改字段。 | 类型切换时保留独立草稿缓存可由 UI 实现。 |
| ValidateTransport(kind, config) | 类型与配置 | ValidationReport | 范围、互斥、必填检查。 | 如 XMUX maxConcurrency/maxConnections 互斥。 |
| RenderRawSettings(config) | RawConfig | JSON object | header none/http、request/response。 | 不混入 sockopt。 |
| RenderXHTTPSettings(config, side) | XHTTP + inbound/outbound | JSON object | 输出对应 xhttpSettings；过滤 UI-only 字段。 | 区分 inbound/outbound-only 字段。 |
| RenderWebSocketSettings(config) | WS config | JSON object | path、host、headers、heartbeatPeriod、acceptProxyProtocol。 | headers 往返不丢失。 |
| RenderGRPCSettings(config) | gRPC config | JSON object | serviceName、authority、multiMode。 | 保留版本支持的高级字段。 |
| RenderHysteriaSettings(config, side) | Hysteria config | JSON object | version=2、auth、udpIdleTimeout、masquerade。 | Inbound users 可覆盖共享 auth。 |
| TransportCapabilities(kind, xrayVersion) | 类型/版本 | CapabilitySet | 决定字段是否展示/编译。 | 版本变化集中处理。 |

### C14.1 XHTTP 字段覆盖要求

P0 必须保留 3x-ui 当前模型中的现代字段，不得只实现 path/host：

- `path`, `host`, `mode`: auto/packet-up/stream-up/stream-one
- `xPaddingBytes`, `xPaddingObfsMode`, `xPaddingKey`, `xPaddingHeader`, `xPaddingPlacement`, `xPaddingMethod`
- `sessionIDPlacement`, `sessionIDKey`, `sessionIDTable`, `sessionIDLength`
- `seqPlacement`, `seqKey`, `uplinkDataPlacement`, `uplinkDataKey`
- `scMaxEachPostBytes`, `scMinPostsIntervalMs`, `scMaxBufferedPosts`, `scStreamUpServerSecs`
- `serverMaxHeaderBytes`, `uplinkHTTPMethod`, `headers`
- `uplinkChunkSize`, `noGRPCHeader`
- `xmux`: `maxConcurrency`, `maxConnections`, `cMaxReuseTimes`, `hMaxRequestTimes`, `hMaxReusableSecs`, `hKeepAlivePeriod`
- outbound 侧支持目标 Xray 版本存在的 `downloadSettings`

字段展示可分“常用/高级”，但保存、编译、导入和 Diff 不得丢字段。

## C15 Security Configuration

**职责**：独立维护 None、TLS、REALITY；管理证书引用；VLESS Encryption 仍归协议层。

**拥有的数据/状态**：SecurityConfig、TLSConfig、RealityConfig。

**允许依赖**：CertificateProfile；不得依赖 Transport 实现。

**实现约束**：TLS 常用和高级字段均可保存：serverName、alpn、min/maxVersion、cipherSuites、allowInsecure、fingerprint、rejectUnknownSni、disableSystemRoot、sessionResumption、pinned cert、ECH、证书文件与链设置等。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateSecurity(kind) | none/tls/reality | SecurityConfig | 生成默认设置。 | None 不产生 settings。 |
| ValidateSecurity(config, protocol, transport, side) | 安全与组合 | ValidationReport | 检查可用组合和客户端/服务端字段。 | 不自动降级为 none。 |
| RenderTLSSettings(config, side) | TLS config | JSON object | 生成 tlsSettings。 | 证书路径与客户端 allowInsecure 分开。 |
| RenderRealitySettings(config, side) | Reality config | JSON object | 生成 realitySettings。 | 服务端/客户端字段各自过滤。 |
| GenerateRealityKeyPair(nodeID) | 目标节点或本地工具 | KeyPair | 通过节点 Xray 命令生成。 | 结果写 Draft，不写普通日志私钥。 |
| GenerateRealityShortID() | 无 | string | 生成有效 shortId。 | UI 可重新生成。 |
| BindCertificate(securityID, certProfileID) | TLS 与证书 | SecurityConfig | 引用节点证书路径策略。 | REALITY 不需要证书。 |
| RenderVLESSEncryption(protocolConfig, side) | VLESS decryption/encryption/flow | JSON fields | 在协议 settings/client link 层输出。 | 不得写到 stream security。 |


## C16 Advanced Stream: Sockopt / Happy Eyeballs / FinalMask / Mux

**职责**：集中维护所有可复用的低层传输和混淆能力。

**拥有的数据/状态**：SockoptConfig、HappyEyeballsConfig、FinalMaskConfig、MuxConfig。

**允许依赖**：Transport/Outbound 只引用。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| NormalizeSockopt(config) | Sockopt | Sockopt | 将 0/空值按 wire 规则省略。 | 不把文档示例值强制写入所有配置。 |
| ValidateSockopt(config) | Sockopt | ValidationReport | 检查 enum、范围和 HE 前置条件。 | Happy Eyeballs + AsIs 返回错误/提示。 |
| RenderSockopt(config) | Sockopt | JSON object | 输出完整 sockopt。 | 保留 customSockopt。 |
| NormalizeHappyEyeballs(config) | HE config | HE config | 默认 tryDelayMs/interleave/maxConcurrentTry。 | 明确 prioritizeIPv6。 |
| ValidateFinalMask(config, transport) | FinalMask | ValidationReport | TCP/UDP mask 类型、QUIC 参数范围。 | 非 QUIC transport 也可按 Xray 能力允许部分 mask。 |
| RenderFinalMask(config) | FinalMask | JSON object | 输出 tcp/udp masks 和 quicParams。 | 空数组省略。 |
| ValidateXMUX(config) | XMUX | ValidationReport | maxConcurrency/maxConnections 互斥。 | 范围字符串原样保留。 |
| RenderXMUX(config) | XMUX | JSON object | 作为 XHTTP 子对象输出。 | UI-only enableXmux 移除。 |
| RenderMux(config) | Mux/XUDP config | JSON object | 生成 outbound mux。 | XUDP 策略按版本能力。 |
| CapabilityForAdvancedField(field, version) | 字段与 Xray 版本 | bool/reason | 控制 UI 与编译。 | Debug 页可查看能力矩阵。 |

### C16.1 Sockopt 字段覆盖

- `mark`
- `tcpFastOpen`
- `tproxy`: off/redirect/tproxy
- `acceptProxyProtocol`
- `domainStrategy`: AsIs、UseIP、UseIPv6v4、UseIPv6、UseIPv4v6、UseIPv4、ForceIP、ForceIPv6v4、ForceIPv6、ForceIPv4v6、ForceIPv4
- `dialerProxy`
- `tcpKeepAliveInterval`, `tcpKeepAliveIdle`
- `tcpcongestion`: bbr/cubic/reno
- `tcpWindowClamp`, `tcpMaxSeg`, `tcpUserTimeout`
- `penetrate`, `V6Only`, `interface`, `tcpMptcp`
- `addressPortStrategy`
- `trustedXForwardedFor`
- `customSockopt[]`: system/network/type/level/opt/value
- `happyEyeballs`: `tryDelayMs`, `prioritizeIPv6`, `interleave`, `maxConcurrentTry`

### C16.2 FinalMask 与 QUIC Params 字段覆盖

TCP mask：`fragment`, `sudoku`, `header-custom`, `xmc`。

UDP mask：`salamander`, `mkcp-legacy`, `header-custom`, `xdns`, `xicmp`, `noise`, `sudoku`, `realm`。

QUIC Params：

- `congestion`: reno/bbr/brutal/force-brutal
- `bbrProfile`, `debug`
- `brutalUp`, `brutalDown`
- `udpHop.ports`, `udpHop.interval`
- `initStreamReceiveWindow`, `maxStreamReceiveWindow`
- `initConnectionReceiveWindow`, `maxConnectionReceiveWindow`
- `maxIdleTimeout`, `keepAlivePeriod`
- `disablePathMTUDiscovery`, `maxIncomingStreams`

## C17 Xray Compiler

**职责**：把 NodeIR 编译为特定 Xray 版本可运行 JSON，并生成节点部署 bundle。

**拥有的数据/状态**：无持久化；编译产物。

**允许依赖**：Xray Model/Capabilities；不得依赖 SSH。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CompileNode(ir, targetVersion) | NodeIR/Xray version | CompiledNode | 编译完整 config。 | 输出 warnings、field provenance。 |
| CompileInbounds(ir) | InboundIR 列表 | []JSON | 逐入站编译。 | 错误包含 inbound_id。 |
| CompileOutbounds(ir) | OutboundIR 列表 | []JSON | 逐出站编译。 | 保证唯一 tag。 |
| CompileMinimalRouting(ir) | 入站默认出站映射 | routing JSON | 仅生成 inboundTag -> outboundTag 规则。 | 不提供用户通用路由。 |
| CompilePolicyStats(ir) | 流量/用户 level | policy/stats JSON | 打开 inbound/outbound/user uplink/downlink 统计。 | Agent 所需统计必须完整。 |
| CompileLocalAPI(ir) | API 监听参数 | api/inbound/rule JSON | Xray gRPC API 仅监听 127.0.0.1。 | 端口由 Node 配置固定。 |
| ApplyRawPatch(config, patch) | 编译 JSON/patch | JSON | 最后应用用户高级 patch。 | patch 后重新结构验证。 |
| RenderCanonicalJSON(config) | JSON tree | []byte | 稳定缩进与键顺序（可选）。 | 便于 Diff。 |
| BuildDeploymentBundle(revision, compiled) | Revision/JSON/策略 | Bundle | 生成 core-neutral manifest、`core/config.json`、policy、slot metadata；P0 `core_type=xray`。 | Bundle 不承载 SSH 凭据，不暴露 `XrayJSON` consumer API。 |
| BuildCompileTrace(ir, config) | IR/JSON | TraceMap | 记录 UI object -> JSON path。 | 用于 Debug 和错误定位。 |

### 模块验收

- 同一 Draft/版本重复编译结果稳定。
- 所有支持字段均有 golden config test。


## C18 Core Version & Slot Planning

**职责**：在 Controller 管理 Xray 版本选择、Slot 目标和更新计划。

**拥有的数据/状态**：CoreVersion、SlotPlan。

**允许依赖**：Task、Deployment。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| ListConfiguredXrayVersions() | 无 | []CoreVersion | 列出已缓存/常用版本。 | 允许手工输入版本。 |
| FetchOfficialVersionList() | 官方 release 地址 | []CoreVersion | 供 UI 刷新版本列表。 | 失败不影响已有版本。 |
| CreateSlotPlan(nodeID, slot, version) | 节点/槽/版本 | SlotPlan | 决定安装或复用二进制。 | 只允许 xray。 |
| InstallVersion(nodeID, slot, version) | 目标槽 | Task | 调用远端 xnode 安装。 | 从官方源下载，不做额外签名/checksum。 |
| StageRevisionToSlot(nodeID, slot, revisionID) | 槽与配置 | Task | 将配置部署到非 Active 或指定槽。 | Active 覆盖需 UI 明确。 |
| SwitchActiveSlot(nodeID, targetSlot) | A/B | Task | 手动切换。 | 失败恢复原 Active。 |
| GetSlotState(nodeID) | node_id | SlotSummary | 读取最近快照。 | 可即时探测。 |
| DeleteUnusedVersion(nodeID, version) | 版本 | Task | 删除未被 A/B 使用的版本。 | 使用中返回 conflict。 |


## C19 Deployment / Push

**职责**：把中心 Revision 可靠地上传并应用到单节点。

**拥有的数据/状态**：Deployment、Task、Revision apply result。

**允许依赖**：Compiler、SSH、Node xnode。

**实现约束**：不做复杂 canary/batch 编排；节点少，UI 允许逐个 Push。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| PrepareDeployment(nodeID, draftID, slot) | 节点/Draft/目标槽 | DeploymentPlan | Validate、Compile、CreateRevision、BuildBundle。 | 失败不连接节点。 |
| UploadDeployment(plan) | Bundle | RemoteBundle | SFTP 上传到 `/var/lib/xnode/inbox`。 | 显示 bytes/progress。 |
| ApplyDeployment(plan) | remote bundle path | NodeApplyResult | SSH 执行 `xnode deploy apply --json`。 | Agent 返回逐阶段结果。 |
| PushNodeConfig(nodeID, options) | node/slot/switch_after | Task | 完整 Push 流程。 | 单节点操作。 |
| PushComponent(nodeID, componentPatch) | 单节点局部配置修改 | Task | 实际仍创建完整 Revision 并 Push。 | 避免远端碎片状态。 |
| FinalizeDeployment(result) | NodeApplyResult | Revision status | 更新 last_applied_revision 与 Snapshot。 | 远端成功但中心写库失败时下次探测可恢复显示。 |
| GetDeploymentDiff(nodeID, revisionID) | 历史/当前 | Diff | 业务对象 + JSON Diff。 | UI 可下载。 |
| RollbackToRevision(nodeID, revisionID, slot) | 历史 revision | Task | 重新部署历史配置。 | 流量状态不随 Revision 回滚。 |


## C20 Encrypted Relay / Landing

**职责**：快速创建入口机到落地机的加密中转链，并自动生成两端配置。

**拥有的数据/状态**：RelayLink、managed inbound/outbound/service client。

**允许依赖**：Node Draft、Inbound、Outbound、Security。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateRelayLink(input) | source/landing/source inbounds/mode | RelayLink | 创建 service client、落地入站、源出站并绑定。 | 仅一层中转。 |
| BuildRelayPreset(mode) | 三种 mode | RelayPreset | 生成默认低开销加密组合。 | 默认 VLESS RAW REALITY。 |
| GenerateRelayServiceIdentity(mode) | 模式 | Global/managed credential | 生成专用 UUID/Auth。 | 不与用户客户端混用。 |
| ConfigureLandingInbound(link) | 落地节点/端口 | InboundConfig | 创建 managed inbound。 | 默认只允许 service client。 |
| ConfigureSourceOutbound(link) | 落地地址/协议 | OutboundConfig | 创建 managed outbound。 | 绑定 stream/security。 |
| BindSourceInbounds(link, ids) | 源入站列表 | DraftPatch | 设置默认出站。 | 生成最小路由。 |
| UpdateRelayLink(id, patch) | 地址/端口/mode | RelayLink | 同步修改两端 Draft。 | 需要分别 Push 两节点。 |
| DeleteRelayLink(id) | relay_id | DeletePlan | 删除 managed 对象并解除绑定。 | 不自动删除普通用户对象。 |
| ValidateRelayEncryption(link) | link | ValidationReport | 禁止明文链路。 | None security 仅在启用 VLESS Encryption 且模式允许时通过。 |
| PreviewRelayDeployOrder(link) | link | []Step | 先落地后入口。 | UI 按顺序 Push。 |

### 模块验收

- 中转链默认加密。
- 落地配置完成前入口出站不会被标记为已部署。

### C20.1 中转预设

1. `vless_raw_reality`（默认）
   - Protocol：VLESS
   - Transport：RAW
   - Security：REALITY
   - 可选 flow：`xtls-rprx-vision`
   - 适合低延迟、低开销、无需域名证书的国外节点链路。

2. `vless_raw_encryption`
   - Protocol：VLESS
   - Transport：RAW
   - Security：None
   - VLESS Encryption：启用
   - 用于追求更低配置成本；UI 明确显示其外观与 REALITY 不同。

3. `hysteria2_tls`
   - Protocol：Hysteria2
   - Transport：Hysteria
   - Security/TLS：按 Xray HY2 要求生成
   - 支持 FinalMask、QUIC Params、UDP Hop。

## C21 Domain / Cloudflare / Certificate

**职责**：管理业务域名、Cloudflare DNS、节点本地 ACME 签发和续签。

**拥有的数据/状态**：DNSProvider、Hostname、CertificateProfile、CertificateState。

**允许依赖**：Node Draft、SSH、Task。

**实现约束**：证书私钥在节点生成；NAS 离线时节点 timer 独立续签。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateCloudflareProvider(input) | name/token/zone | DNSProvider | 保存 CF 配置。 | P0 不做复杂权限审计。 |
| CreateHostname(input) | fqdn/node/address/proxied | Hostname | 建立域名与节点绑定。 | 支持 A/AAAA。 |
| UpsertDNSRecord(hostnameID) | hostname | Task | 通过 Controller 或节点脚本调用 CF API。 | 记录 record id/结果。 |
| SetCloudflareProxy(hostnameID, proxied) | 橙云开关 | Task | 修改 DNS proxied。 | 与证书操作分离。 |
| CreateCertificateProfile(input) | hostname/CA/mode/path | CertificateProfile | 定义节点证书策略。 | 默认 ACME DNS-01。 |
| PushCertificatePolicy(nodeID, profileID) | 节点/策略/token | Task | 写节点配置并安装 timer。 | token 留在节点供自治续签。 |
| IssueCertificateNow(nodeID, profileID) | 节点/策略 | Task | 执行 `xnode cert issue`。 | 结果回写状态。 |
| RenewCertificateNow(nodeID, profileID) | 节点/策略 | Task | 执行强制续签。 | 允许 Xray reload/restart。 |
| GetCertificateStatus(nodeID) | 节点 | []CertificateState | 显示域名、到期、最近续签。 | 来自 snapshot。 |
| BindHostnameToInbound(nodeID, inboundID, hostnameID) | 绑定 | Draft | 设置 address/SNI/cert。 | CF XHTTP/TLS 向导使用。 |
| BuildCFXHTTPPreset(input) | node/hostname/port | DraftPatch | 生成 VLESS Encryption + XHTTP + TLS + CF 配置。 | 协议/transport/security 分层保存。 |


## C22 Telemetry & Probe

**职责**：定期拉取节点系统、Xray、Slot、证书和流量摘要。

**拥有的数据/状态**：NodeSnapshot、MetricSample、NodeEvent 缓存。

**允许依赖**：SSH、Task、DB。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| ScheduleNodePolling() | 节点列表 | 无 | 按每节点间隔创建轻量探测。 | 默认 30 秒。 |
| PollNode(nodeID) | 节点 | NodeSnapshot | SSH 执行 `xnode snapshot --json`。 | 失败标记 offline，不影响节点。 |
| ParseNodeSnapshot(raw) | JSON | NodeSnapshot | 契约版本校验与映射。 | 原始 JSON 可供 Debug 下载。 |
| StoreNodeSnapshot(snapshot) | snapshot | error | 更新 latest 与可选历史。 | 状态转换生成 event。 |
| ComputeConnectionState(previous, current) | 前后快照 | state/event | online/offline/degraded。 | 不主动修复节点。 |
| GetSystemHistory(nodeID, range) | 节点/时间 | Series | CPU/mem/disk/network。 | 历史保留可配置。 |
| GetXrayHistory(nodeID, range) | 节点/时间 | Series | Xray RSS、restart、连接、流量。 | 用于图表。 |
| TriggerManualProbe(nodeID) | 节点 | Task | 立即采集详细状态。 | 不等待周期。 |

### 模块验收

- NAS 停止后节点不产生依赖错误。
- 恢复后首次轮询正常显示本地累计流量。


## C23 Traffic & Quota Controller View

**职责**：配置节点/入站/客户端计量策略，展示节点上报状态并下发重置。

**拥有的数据/状态**：TrafficPolicy、UsageView、ResetCommand。

**允许依赖**：Client、Node、Telemetry；实际执行在 Node。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| SetNodeQuota(nodeID, quota, resetPolicy, mode) | 节点策略 | Draft | 配置节点总额度。 | mode 仅两种。 |
| SetInboundQuota(nodeID, inboundID, policy) | 入站策略 | Draft | 配置入站总额度。 | 可禁用额度。 |
| SetClientQuota(nodeID, clientID, policy) | 节点客户端策略 | Binding | 配置用户额度/到期。 | 节点独立。 |
| GetNodeTraffic(nodeID) | 节点 | NodeTrafficView | 显示 node/inbound/outbound/client usage。 | 数据来自最新 snapshot。 |
| GetClientTrafficAcrossNodes(clientID) | 客户端 | ClientAggregateView | 按节点列出并计算展示总和。 | 总和不参与任何节点执行。 |
| ResetNodeTraffic(nodeID) | 节点 | Task | 远端重置 node cycle。 | 不默认重置 client。 |
| ResetInboundTraffic(nodeID, inboundID) | 节点/入站 | Task | 远端重置入站 cycle。 | 作用域明确。 |
| ResetClientTraffic(nodeID, clientID) | 节点/客户端 | Task | 远端重置用户 cycle。 | 只改单节点。 |
| BuildTrafficPolicyBundle(nodeID) | Draft 策略 | TrafficPolicyDocument | 随配置 bundle 下发。 | 配置 Push 不改变 usage。 |
| ExplainUnavailable(nodeID, clientID, inboundID) | 状态组合 | []Reason | 返回 node/inbound/client/expiry 原因。 | UI 显示精确阻断层级。 |

### C23.1 流量计算定义

设 Xray Stats 原始增量：

- `IU`：所有 inbound uplink delta
- `ID`：所有 inbound downlink delta
- `OU`：所有 outbound uplink delta
- `OD`：所有 outbound downlink delta

节点总流量：

- `inbound_plus_outbound`：`IU + ID + OU + OD`，双侧均计费。
- `outbound_only`：`OU + OD`。

入站额度：该 inbound 的 uplink + downlink。

客户端节点额度：该 Client 在此节点全部已绑定入站的 user uplink + downlink 合计。

访问允许条件：

```text
node.enabled
AND node quota available
AND inbound.enabled
AND inbound quota available
AND node-client enabled
AND node-client quota available
AND node-client not expired
```

不进行跨节点额度自动调配。一个节点用满不会扣另一个节点额度，但该节点上的所有客户端均可能因节点总额度用满而不可用。

## C24 Static Subscription & Export

**职责**：在局域网 UI 中按需生成静态客户端文件。

**拥有的数据/状态**：ExportProfile、临时 Artifact。

**允许依赖**：Client、Node Draft/Applied Endpoint、Link Builder。

**实现约束**：不做公网 token、用户订阅页面、UA 分流或在线订阅刷新。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| BuildClientEndpoints(clientID, selection) | 客户端/节点/入站选择 | []Endpoint | 展开可用连接。 | 可选择 Draft 或 last applied，默认 applied。 |
| BuildVLESSShareLink(endpoint, client) | VLESS 配置 | URI | 生成 VLESS URI。 | 包含 transport/security/encryption/flow。 |
| BuildHysteria2ShareLink(endpoint, client) | HY2 配置 | URI | 生成 hysteria2 URI。 | 保留 ALPN、FinalMask 等可编码字段。 |
| ExportRawLinks(clientID, selection) | 选择 | text file | 每行一个 URI。 | 静态下载。 |
| ExportBase64(clientID, selection) | 选择 | text file | Base64 URI 列表。 | 不启动订阅 server。 |
| ExportXrayClientJSON(clientID, selection) | 选择/本地端口 | JSON file | 生成 Xray 客户端配置。 | P0 支持。 |
| ExportAllClients(selection) | 客户端集合 | zip | 批量静态导出。 | 仅局域网下载。 |
| PreviewExport(selection) | 选择 | ExportPreview | UI 预览节点/标签/链接。 | 不保存长期 URL。 |


## C25 System Operations & Kernel Update

**职责**：通过 UI 执行常用系统管理、内核更新、优化和自定义命令。

**拥有的数据/状态**：SystemOperationTask、CommandTemplate。

**允许依赖**：SSH、Task、Node SystemOps。

**实现约束**：用户不需要 CLI；UI 表单和按钮调用这些函数。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| GetSystemInfo(nodeID) | 节点 | SystemInfo | 读取 OS/kernel/packages/services。 | 来自 snapshot 或即时任务。 |
| RunAptUpdate(nodeID) | 节点 | Task | 执行 apt update。 | 实时输出。 |
| RunSystemUpgrade(nodeID, options) | upgrade/dist-upgrade | Task | 升级系统包。 | 完成后提示是否重启。 |
| ListAvailableKernels(nodeID) | 节点 | []KernelPackage | 读取 apt 可安装内核。 | Debian 12/13。 |
| InstallKernel(nodeID, package) | 内核包 | Task | 安装指定内核。 | 不自动 DD。 |
| SetDefaultKernel(nodeID, kernel) | 版本 | Task | 更新启动项。 | 实现由 Node adapter。 |
| RebootNode(nodeID) | 节点 | Task | 执行 reboot 并轮询 SSH 恢复。 | 期间状态 offline 属正常。 |
| ApplyNetworkTuning(nodeID, preset) | BBR/FQ/TFO/sysctl preset | Task | 应用常用优化。 | 模块化脚本。 |
| RemoveProviderBloat(nodeID, selections) | 服务/包列表 | Task | 停止/卸载用户选择的监控或冗余组件。 | 不自动猜测全部服务。 |
| RunCommandTemplate(nodeID, templateID, params) | 模板参数 | Task | 渲染受控命令并运行。 | 显示最终命令（secret 除外）。 |
| RunCustomCommand(nodeID, command) | 用户输入命令 | Task | 单次非交互执行。 | UI 显示 stdout/stderr/exit code。 |


## C26 DD / Reinstall

**职责**：从中心发起单节点 Debian 重装，并在 SSH 恢复后回填 XPanel/Xray 状态。

**拥有的数据/状态**：DDPlan、DDTaskState、RestorePackage。

**允许依赖**：Backup、SSH、Bootstrap、Deployment。

**实现约束**：DD 是独立功能分支；不接厂商 API，不支持 IP 变化自动发现。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CreateDDPlan(nodeID, options) | Debian12/13/root密码/hostname/network | DDPlan | 生成重装计划和脚本参数。 | P0 adapter 参考 bin456789/reinstall。 |
| CapturePreDDState(nodeID) | 节点 | RestorePackage | 拉取 slot、配置、证书策略、流量状态、xnode DB 导出。 | 失败允许 UI 强制继续。 |
| UploadOrInvokeDDScript(plan) | DD plan | CommandResult | 下载/执行选定脚本。 | 记录脚本版本和命令。 |
| MarkDDRebooting(taskID) | 任务 | error | 进入等待 SSH 阶段。 | SSH 中断不记任务失败。 |
| PollSSHAfterDD(nodeID, expected) | IP/port | SSHRecovery | 周期重连并识别新系统。 | 超时由用户再次继续探测。 |
| RebootstrapAfterDD(nodeID, restore) | 恢复包 | TaskSteps | 安装 xnode、Xray Slot、systemd。 | 复用 Bootstrap 模块。 |
| RestoreNodeState(nodeID, restore) | RestorePackage | RestoreReport | 恢复配置、客户端策略、usage、证书策略。 | 先恢复 state.db，再部署配置。 |
| FinalizeDD(nodeID) | 节点 | NodeSnapshot | 启动 Active Slot并探测。 | 更新 Controller 状态。 |
| ResumeDDTask(taskID) | 中断任务 | Task | 从已持久化阶段继续。 | 避免浏览器刷新丢失。 |


## C27 Backup / Import / Export

**职责**：备份 Controller 数据与单节点可恢复状态。

**拥有的数据/状态**：BackupManifest、RestorePackage。

**允许依赖**：DB、SSH、Node。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| BackupController() | 无 | Artifact | SQLite + 配置文件打包。 | 从 UI 下载。 |
| RestoreController(file) | 备份包 | Task | 校验基本格式并恢复。 | 重启 Controller 后生效。 |
| BackupNode(nodeID) | 节点 | Artifact | 调用 xnode export-state 并下载。 | 包括 state DB、slots metadata、config、cert policy。 |
| RestoreNode(nodeID, package) | 节点/备份 | Task | 上传并调用 xnode import-state。 | 不自动切换 Slot，除非选项指定。 |
| ExportNodeDraft(nodeID) | 节点 | JSON/YAML artifact | 导出中心 Draft。 | 可用于人工保存。 |
| ImportNodeDraft(nodeID, file) | 节点/文件 | Draft | 导入为 Draft。 | 不读取节点手工配置。 |


## C28 Dashboard & Statistics

**职责**：提供少量节点的直观状态、用量和操作入口。

**拥有的数据/状态**：只读 ViewModel。

**允许依赖**：Node/Traffic/Task/Telemetry。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| GetDashboardSummary() | 无 | DashboardSummary | 在线数、总流量、异常任务、证书、Slot。 | 不实时 SSH。 |
| GetNodeCards() | 无 | []NodeCard | 每节点状态、内存、Xray、quota、客户端数。 | 最多 5 节点优先完整展示。 |
| GetTrafficOverview(range) | 时间范围 | TrafficOverview | 按节点/inbound/outbound/client 汇总。 | 跨节点只做展示加总。 |
| GetRecentTasks(limit) | 数量 | []Task | 最近操作与结果。 | 点击进入日志。 |
| GetExpiringItems(days) | 天数 | ExpirySummary | 客户端到期与证书到期。 | 节点本地执行状态为准。 |


## C29 Controller UI Modules

**职责**：实现清晰、节点优先的 Web 操作界面。

**拥有的数据/状态**：React 页面状态与表单 Schema。

**允许依赖**：REST API；不得直接访问数据库或 SSH。

**实现约束**：一级导航：Dashboard、Nodes、Clients、Templates、Deployments、Statistics、Settings。节点完整管理集中在 Node Detail。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| DashboardPage() | API data | UI | 节点卡、总体流量、最近任务。 | 加载错误按模块显示。 |
| NodesPage() | Node list | UI | 新增、测试 SSH、复制、Bootstrap。 | 不隐藏离线节点。 |
| NodeOverviewTab(nodeID) | Node detail | UI | 系统/Xray/Slot/证书/流量摘要。 | 提供即时刷新。 |
| NodeXrayEditor(nodeID) | Draft | UI | 入站、出站、客户端、transport/security 分栏。 | 保存 Draft 与 Push 分离。 |
| InboundEditor() | Inbound schema | UI | 协议、传输、安全分步表单。 | 兼容矩阵动态过滤但不混合命名。 |
| OutboundEditor() | Outbound schema | UI | Freedom/中转/WARP 等。 | 每入站选择默认出站。 |
| AdvancedStreamEditor() | sockopt/finalmask/xmux | UI | 常用字段 + 折叠高级字段。 | Raw JSON 可见。 |
| ClientsPage() | global clients | UI | 身份、节点绑定、各节点用量。 | 创建一次，多节点复用。 |
| TemplatesPage() | templates | UI | 保存和实例化配置。 | 不做自动模板同步。 |
| DeploymentsPage() | tasks/revisions | UI | Diff、Compile、Push、Rollback、日志。 | 每个步骤可 debug。 |
| StatisticsPage() | traffic APIs | UI | 节点/inbound/outbound/client 统计。 | 显示计量模式。 |
| CertificatesPage() | domain/cert | UI | CF DNS、签发、续签、绑定。 | 显示节点本地状态。 |
| SystemPage(nodeID) | system ops | UI | 更新内核、升级、优化、命令。 | Web 控制。 |
| DDPage(nodeID) | DD options/status | UI | 重装与回填进度。 | 仅单节点。 |
| SubscriptionExportDialog() | client selection | UI | 生成并下载静态文件。 | 无公网 URL。 |
| RawConfigDebugPanel() | Draft/IR/JSON/trace | UI | 查看最终配置、Diff 和错误 path。 | 主要 Debug 工具。 |

# 8. Node 模块（自治运行）

## N00 Node Layout & Installer

**职责**：建立节点文件布局、systemd unit、SQLite 和初始配置。

**拥有的数据/状态**：节点文件和 service。

**允许依赖**：由 xnode CLI 执行。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| InitNode(config) | node_id/路径/API port | InitResult | 创建目录、state.db、默认 meta。 | 幂等。 |
| InstallAgent(binary) | binary path | InstallResult | 安装 xnode-agent 与 xnode。 | 显示版本。 |
| InstallSystemdUnits(templates) | unit templates | error | 安装 agent/xray/cert units。 | daemon-reload。 |
| CreateNodeDirectories() | 无 | LayoutReport | 创建 etc/var/opt/run 路径。 | 权限失败明确路径。 |
| DetectNodeEnvironment() | 无 | EnvironmentReport | Debian/arch/systemd/资源。 | 供 bootstrap。 |
| UpgradeNodePackage(binary) | 新二进制 | UpgradeResult | 替换 xnode/agent 并重启 agent。 | 版本可回显。 |


## N01 xnode-agent Lifecycle

**职责**：运行本地自治循环：命令 IPC、流量采集、额度执行、证书和健康任务。

**拥有的数据/状态**：进程状态、scheduler。

**允许依赖**：Node State、Xray API、IPC。

**实现约束**：目标空闲 RSS 5-15 MB；可设置 Go memory limit，但不把极端内存优化作为功能阻塞。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| RunAgent(ctx, cfg) | NodeConfig | error | 打开 DB、启动 UDS、启动周期任务。 | AGENT_START。 |
| LoadAgentConfig() | `/etc/xui/agent/config.json` | AgentConfig | 严格读取 traffic/path 与 `core.type`、`core.api_address`；P0 只接受 Xray。 | traffic 默认 `5s`；API loopback `host:port` 必填且无默认端口；失败 `node.agent_config_load_failed`。 |
| StartSchedulers(ctx) | Agent deps | error | 启动 traffic/health/cert/cleanup ticker。 | 每个 job 独立 recover。 |
| AgentHealth() | 无 | AgentHealth | 返回 uptime、goroutine、DB 与 active Core 状态。 | 公共字段为 `core_type`/`core_healthy`；P0 adapter 检查 `xray.service`。 |
| ReloadAgentConfig() | 无 | error | 配置变更后重载非关键参数。 | 无需重启 Xray。 |
| ShutdownAgent(ctx) | 信号 | error | 停止接单、提交当前 delta、关闭 UDS/DB。 | AGENT_STOP。 |

### Agent 配置与 Core Adapter 冻结合同

- `xnode-agent` 只读取必需文件 `/etc/xui/agent/config.json`；缺失、不可读或无效即启动失败，不读取
  env/CLI 替代值，也不搜索其他路径。
- 根字段固定为 `traffic_interval`、`state_db_path`、`ipc_socket_path`、`core`；`core` 固定为 `type`、
  `api_address`。两层对象都拒绝未知字段。
- `traffic_interval` 使用 Go duration string，缺省 `5s`；两个路径缺省分别为 `/var/lib/xui/state.db` 与
  `/run/xui/agent.sock`。
- `core.type`、`core.api_address` 必填。P0 只接受 `type=xray`；`api_address` 必须是显式 loopback
  `host:port`，没有默认端口。`127.0.0.1:10085` 只可作为示例。
- load 失败使用 code `node.agent_config_load_failed`、event `NODE_AGENT_CONFIG_FAILED`、op
  `agent.LoadAgentConfig`，附 phase/path/field（适用时）并保留 cause；成功事件为
  `NODE_AGENT_CONFIG_LOADED`，不记录配置内容。
- XUI 使用官方发布的 Core 二进制。“Compiler”只将规范化模型渲染为 Core 配置，不编译 Core 源码。
  公共 AgentConfig、AgentHealth、Bundle 和编排合同使用 core-neutral 命名；Xray 细节位于 adapter 内。
- 最小 adapter 以能力拆分：配置渲染/测试、服务 start/stop/reload/status/health；stats、用户变更等仅在
  实现时增加专用 capability。P0 只注册 Xray adapter；sing-box 预留稳定类型但未实现时返回 unsupported。


## N02 Unix Socket Command Router

**职责**：让 xnode CLI 以结构化 JSON 调用 Agent，不暴露网络端口。

**拥有的数据/状态**：UDS、Command registry。

**允许依赖**：contracts/command。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| ListenUnixSocket(path) | socket path | listener | 监听 `/run/xnode/xnode.sock`。 | 启动时清理旧 socket。 |
| RegisterCommand(name, handler) | 命令名/handler | 无 | 注册 deploy/slot/traffic/cert/system 命令。 | 重复命令失败启动。 |
| HandleCommand(conn) | UDS connection | CommandResponse | 解码请求、调用 handler、编码响应。 | 带 request_id。 |
| ValidateCommandVersion(req) | schema_version | error | 检查契约版本。 | 不兼容返回 COMMAND_VERSION_UNSUPPORTED。 |
| StreamCommandLogs(req, writer) | 长任务日志 | 无 | 逐行 JSON event。 | xnode CLI 转发到 SSH stdout。 |
| RecoverCommandPanic(handler) | handler | error response | 避免 Agent 进程因单命令退出。 | 记录 stack 供 debug。 |


## N03 Node SQLite State

**职责**：保存自治计量、Slot、Revision、证书、事件和任务状态。

**拥有的数据/状态**：state.db。

**允许依赖**：SQLite driver；无 Controller 依赖。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| OpenStateDB(path) | DB path | *sql.DB | WAL + busy timeout。 | NODE_DB_OPEN。 |
| MigrateStateDB(db) | DB | MigrationReport | 创建节点表。 | 版本独立于 Controller DB。 |
| WithStateTx(fn) | 事务函数 | error | 计量/状态原子更新。 | 短事务。 |
| GetMeta/SetMeta(key) | 键值 | 值 | node_id/schema/API port 等。 | meta 修改记录。 |
| SlotRepo.* | SlotState | 实体 | A/B 状态。 | 仅 Slot 模块写。 |
| CounterRepo.* | TrafficCounter | 实体 | 原始和 cycle counter。 | 按 scope 唯一。 |
| EnforcementRepo.* | EnforcementState | 实体 | 允许/阻断状态。 | 记录 reason。 |
| EventRepo.Append/List/Ack | NodeEvent | 序号 | 本地事件队列。 | Controller 不在线也保留。 |
| ExportState() | 无 | SQLite/JSON package | 供 backup/DD。 | 关闭或一致性备份。 |
| ImportState(package) | 恢复包 | RestoreReport | 恢复自治状态。 | 完成后 Agent reload。 |


## N04 Xray Process & Local API

**职责**：管理 Active Xray systemd、配置测试、gRPC 统计和 VLESS 热操作。

**拥有的数据/状态**：Xray runtime adapter。

**允许依赖**：Core Slots、systemd、Xray local gRPC。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| TestConfig(binary, configPath) | Xray binary/config | TestResult | 执行 Xray 官方 config test。 | 保存 stdout/stderr。 |
| StartSlot(slot) | CoreSlot | RuntimeStatus | 切换 systemd env/symlink 后启动。 | XRAY_START。 |
| StopActive() | 无 | RuntimeStatus | 停止当前 Xray。 | 不修改 Slot metadata。 |
| RestartActive() | 无 | RuntimeStatus | systemctl restart。 | HY2 重载使用。 |
| GetRuntimeStatus() | 无 | RuntimeStatus | PID、RSS、started_at、exit。 | snapshot 使用。 |
| QueryStats(pattern, reset) | stats query | []RawStat | 调用 127.0.0.1 gRPC API。 | 失败不清空本地计量。 |
| AddVLESSUser(inboundTag, user) | tag/user | error | HandlerService 热添加。 | 失败可 fallback restart。 |
| RemoveVLESSUser(inboundTag, email) | tag/email | error | HandlerService 热移除。 | Agent 额度执行。 |
| ReplaceHysteriaUsers(config) | 新配置 | error | 写配置并重启。 | 允许短暂中断。 |
| GetXrayBootID() | PID/starttime | string | 标识计数器生命周期。 | 防止重启 delta 错算。 |
| ReadRecentLogs(lines) | 行数 | LogChunk | journalctl xray。 | UI 节点日志。 |


## N05 Traffic Collector

**职责**：周期读取 Xray Stats，计算 delta 并持久化 node/inbound/outbound/client 用量。

**拥有的数据/状态**：TrafficCounter。

**允许依赖**：Xray API、State DB。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CollectTrafficOnce() | 无 | TrafficCollectReport | 查询所需 stats 并更新 delta。 | 每 5 秒默认。 |
| ParseXrayStatName(name) | stat name | scope/direction/id | 解析 user/inbound/outbound uplink/downlink。 | 未知项忽略并 debug。 |
| ComputeDelta(lastRaw, currentRaw, bootChanged) | 计数值 | delta | 处理递增、重启归零。 | bootChanged 时 current 作为新周期 delta 或按策略处理。 |
| ApplyCounterDelta(scope, delta) | scope/delta | TrafficCounter | 同时更新 total 和 cycle。 | 事务。 |
| ComputeNodeUsage(mode, deltas) | 计量模式 | bytes | inbound+outbound 或 outbound only。 | 模式来自本地 policy。 |
| AggregateClientUsage(clientID) | 客户端 | bytes | 合并该节点所有入站 user stats。 | 身份 email/tag 映射稳定。 |
| SnapshotTraffic() | 无 | TrafficSnapshot | 生成 Controller 拉取结构。 | 含 raw/delta/cycle/reset。 |
| ResetScope(scopeType, scopeID) | 作用域 | ResetResult | cycle_usage=0 并更新 reset epoch。 | 不修改 raw baseline。 |

### 模块验收

- Xray 重启后不产生负 delta。
- NAS 离线时本地计量继续。


## N06 Quota & Expiry Enforcer

**职责**：根据本地策略和流量状态实时允许/拒绝节点、入站和客户端。

**拥有的数据/状态**：EnforcementState、ResetCycle。

**允许依赖**：Traffic、Xray API、State DB。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| EvaluateAllPolicies(now) | 当前时间 | EnforcementPlan | 计算 node/inbound/client 状态。 | 每次采集后调用。 |
| EvaluateNodePolicy(policy, usage) | 节点策略/用量 | Decision | 判断总额度。 | reason=node_quota/manual。 |
| EvaluateInboundPolicy(policy, usage, parent) | 入站策略 | Decision | 节点不可用时继承 parent_disabled。 | 独立额度。 |
| EvaluateClientPolicy(binding, usage, parents, now) | 客户端策略 | Decision | 判断 enabled/quota/expiry/parent。 | 每节点独立。 |
| ApplyEnforcementPlan(plan) | 状态变化 | ApplyReport | 只处理变化项。 | 避免每 5 秒重复重载。 |
| DisableVLESSClient(binding) | 客户端/入站 | error | 调用 RemoveVLESSUser。 | 多入站逐个处理。 |
| EnableVLESSClient(binding) | 客户端/入站 | error | 调用 AddVLESSUser。 | 配置仍存在于本地 policy。 |
| ApplyHysteriaClientChanges(changes) | HY2 变化集合 | error | 批量重建 users 并重启一次。 | 短暂中断允许。 |
| DisableInbound(inboundID) | 入站 | error | 重建配置或移除 handler。 | 按支持能力选择。 |
| DisableNodeTraffic() | 节点总额度满 | error | 禁用业务入站/用户，不停止 Agent/SSH。 | 所有用户不可用。 |
| ProcessScheduledResets(now) | 时间 | ResetReport | daily/weekly/monthly/fixed/manual。 | 重置后重新启用满足条件对象。 |

### 模块验收

- 节点额度满时即使客户端仍有额度也不可用。
- HY2 多个用户同时变化只重启一次。


## N07 Core Slot Manager

**职责**：管理两个完整 Xray 槽的版本、配置、Active/Standby 和手动切换。

**拥有的数据/状态**：CoreSlot A/B。

**允许依赖**：State DB、Xray Process。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| GetSlots() | 无 | SlotPair | 读取 A/B 和 Active。 | 保证最多一个 active。 |
| InstallCore(slot, version, source) | 槽/版本/官方 URL | InstallResult | 下载或接收 Xray 二进制。 | 不做额外 checksum。 |
| StageConfig(slot, revision, config) | 槽/revision/config | StageResult | 写槽目录并执行 TestConfig。 | 测试失败 slot=failed，不影响 Active。 |
| ActivateSlot(target) | A/B | SwitchResult | 停当前、启目标、检查进程。 | 失败重新启原槽。 |
| MarkStandby(slot) | 槽 | error | 更新 metadata。 | 不启动。 |
| RollbackActive() | 无 | SwitchResult | 切回 previous active。 | UI 明确操作。 |
| DeleteSlotContent(slot) | 非 Active 槽 | error | 清空版本/config。 | Active 禁止。 |
| RepairSlotState() | systemd + DB | RepairReport | 启动时对齐实际进程。 | 仅修复明显状态。 |


## N08 Deployment Apply

**职责**：接收已上传 bundle，更新节点 policy 和目标 Slot。

**拥有的数据/状态**：Inbox、DeploymentRecord。

**允许依赖**：IPC、State DB、Slot Manager。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| InspectBundle(path) | bundle path | BundleManifest | 读取 schema/node/revision/core type/version。 | 不做密码学验证。 |
| ValidateBundleTarget(manifest) | node_id/schema | error | 防止明显推错节点或版本。 | 功能性校验。 |
| ExtractBundle(path, staging) | bundle | ExtractReport | 解包到临时目录。 | 失败清理 staging。 |
| ApplyPolicyDocument(policy) | 流量/客户端策略 | PolicyApplyResult | 事务写 state DB。 | 不清零 usage。 |
| StageBundleToSlot(manifest, config) | 目标槽 | StageResult | 调用 SlotManager.StageConfig。 | Active 仍运行。 |
| SwitchIfRequested(manifest) | switch_after_apply | SwitchResult | 可选手动 Push 时立即切换。 | 由 UI 参数控制。 |
| RecordDeployment(result) | 结果 | DeploymentRecord | 保存 revision/slot/status。 | snapshot 可回传。 |
| CleanupInbox() | 无 | CleanupReport | 清理旧 bundle。 | 保留最近 N 个。 |


## N09 Certificate Autonomy

**职责**：在节点本地签发/续签证书并通知 Xray 重载。

**拥有的数据/状态**：CertificatePolicy、CertificateState。

**允许依赖**：acme.sh adapter、State DB、Xray Process。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| InstallACMEClient() | 无 | InstallResult | 安装 acme.sh。 | 按需运行。 |
| ApplyCertificatePolicy(policy) | 域名/CF token/path/timer | error | 写 root-only 配置并安装 timer。 | NAS 离线可运行。 |
| IssueCertificate(profileID) | 策略 | CertificateState | 执行 DNS-01 签发。 | 日志隐藏 token。 |
| RenewDueCertificates(now) | 当前时间 | RenewReport | 检查并续签。 | 默认每日 timer。 |
| InstallCertificateFiles(result) | ACME 产物 | error | 安装到固定路径。 | 权限正确。 |
| ReloadXrayAfterRenew() | 无 | error | 配置测试后 restart/reload。 | 失败保留原证书文件。 |
| GetCertificateSnapshot() | 无 | []CertificateState | 域名、路径、到期、最近结果。 | Controller 拉取。 |


## N10 System Metrics & Snapshot

**职责**：生成 Controller 所需的一次性节点快照。

**拥有的数据/状态**：无长期业务状态；读取系统和 State DB。

**允许依赖**：State、Xray、systemd。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| CollectSystemMetrics() | 无 | SystemMetrics | CPU/load/memory/swap/disk/network/uptime/kernel。 | 命令/文件读取失败字段标记 unavailable。 |
| CollectXrayMetrics() | 无 | XrayMetrics | PID/RSS/version/start/restart/listeners。 | 不依赖公网。 |
| CollectSlotSnapshot() | 无 | SlotPair | A/B 版本/revision/state。 | State DB。 |
| CollectTrafficSnapshot() | 无 | TrafficSnapshot | node/inbound/outbound/client。 | State DB。 |
| CollectCertificateSnapshot() | 无 | CertSnapshot | 证书状态。 | State DB/文件。 |
| BuildNodeSnapshot() | 全部采集器 | NodeSnapshot | 组合统一契约。 | 每段带 duration/error。 |
| PrintSnapshotJSON() | CLI | stdout JSON | `xnode snapshot --json`。 | Controller 解析。 |


## N11 Node System Operations

**职责**：执行 apt、kernel、优化、重启和自定义命令。

**拥有的数据/状态**：操作日志。

**允许依赖**：shell/systemd/apt。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| AptUpdate() | 无 | CommandResult | apt-get update。 | 流式输出。 |
| SystemUpgrade(mode) | upgrade/dist-upgrade | CommandResult | 非交互升级。 | 返回 reboot_required。 |
| ListKernels() | 无 | []KernelPackage | 已安装和可用内核。 | Debian adapter。 |
| InstallKernel(package) | 包名 | CommandResult | 安装内核。 | 不自动重启。 |
| SetDefaultKernel(version) | 版本 | CommandResult | 更新 grub 默认项。 | 输出最终默认。 |
| ApplyTuningPreset(preset) | sysctl/limits | ApplyReport | 应用 BBR/FQ/TFO 等。 | 模块脚本分文件。 |
| RemoveSelectedServices(list) | 服务/包 | CommandResult | 停止/禁用/可选卸载。 | 由 UI 明确选择。 |
| Reboot() | 无 | ack | 触发系统重启。 | 返回后 SSH 断开正常。 |
| RunCustomCommand(command) | shell string | CommandResult | root 非交互执行。 | 完整 stdout/stderr/exit code。 |


## N12 Node Events & State Export

**职责**：保存离线期间事件并支持 Controller 拉取/备份。

**拥有的数据/状态**：NodeEvent、sequence cursor。

**允许依赖**：State DB。

### 函数级切分

| 函数/方法 | 输入 | 输出 | 主要行为 | 可观察点与错误 |
|---|---|---|---|---|
| AppendEvent(type, payload) | 事件 | sequence | 记录 quota/reset/restart/cert/deploy。 | 不要求企业审计。 |
| ListEvents(after, limit) | cursor | []NodeEvent | Controller 增量拉取。 | 按 sequence。 |
| AckEvents(sequence) | cursor | error | 标记已读取，可清理旧事件。 | 不影响功能状态。 |
| ExportRuntimeState() | 无 | RuntimeStatePackage | 供 backup/DD。 | 包含 traffic/reset/slot/policy。 |
| ImportRuntimeState(package) | 恢复包 | RestoreReport | 恢复后重新评估 quota。 | 避免恢复后误启用已超额用户。 |
| CleanupOldEvents(policy) | 保留策略 | CleanupReport | 清理已 ACK 旧事件。 | 磁盘保护。 |

# 9. Xray 配置功能范围

## 9.1 P0 入站协议

### VLESS Inbound

- `clients[]`: 全局客户端 UUID、email/tag、level、flow、encryption/link metadata。
- 服务端 VLESS Encryption/Decryption 相关字段按目标 Xray 版本输出。
- Transport：RAW、XHTTP、WebSocket、gRPC。
- Security：None、TLS、REALITY；组合由能力矩阵限制。
- 流量统计必须为每个客户端生成稳定的 user stat identity。

### Hysteria2 Inbound

- `protocol: hysteria`
- `settings.version: 2`
- `settings.users[]`: `auth`, `email` 等目标版本字段。
- Transport 固定为 Hysteria Transport。
- `hysteriaSettings`: version、auth、udpIdleTimeout、masquerade。
- QUIC 调优统一进入 `finalmask.quicParams`。
- 客户端变更允许受控重载 Xray。

## 9.2 P0 出站协议

### Freedom

- `domainStrategy`
- `redirect`
- `userLevel`
- `fragment`: packets/length/interval
- `noises[]`: type/packet/delay
- `proxyProtocol`
- `finalRules`：保留字段能力，但不建设通用路由 UI。
- Sockopt/Happy Eyeballs 适用于最终拨号。

### VLESS Outbound

- address、port、id、encryption、flow、level。
- 支持 RAW/XHTTP/WS/gRPC。
- 支持 TLS/REALITY。
- 支持 Mux/XUDP、Sockopt、FinalMask。

### Hysteria2 Outbound

- settings.version=2、address、port。
- Hysteria Transport auth、TLS、FinalMask、QUIC Params。

### WireGuard / WARP

- privateKey、addresses、peers、endpoint、publicKey、preSharedKey、reserved、MTU、workers 等目标 Xray 主流字段。
- WARP 向导负责生成/导入 Cloudflare WARP 账户参数。
- 可作为入站的默认出站，隐藏源站出口 IP。

### SOCKS5 / HTTP

- 服务器地址、端口、认证、用户 level。
- HTTP 明确仅 TCP。

### Blackhole

- 用于显式阻断。

## 9.3 不实现的 Xray 功能

P0 不提供 VMess、Trojan、Shadowsocks、TUIC、mKCP、HTTPUpgrade、TUN、Tunnel/Dokodemo、复杂 Fallback、Reverse、通用 DNS/路由/Balancer、Observatory。

Raw JSON Patch 可以保留未表单化字段，但这些字段不进入 P0 正式验收范围。

---

# 10. Controller API 草案

## Nodes

- `GET /api/v1/nodes`
- `POST /api/v1/nodes`
- `GET /api/v1/nodes/{id}`
- `PATCH /api/v1/nodes/{id}`
- `DELETE /api/v1/nodes/{id}`
- `POST /api/v1/nodes/{id}/test-ssh`
- `POST /api/v1/nodes/{id}/probe`
- `POST /api/v1/nodes/{id}/bootstrap`
- `POST /api/v1/nodes/{id}/clone`

## Draft / Xray

- `GET /api/v1/nodes/{id}/draft`
- `PATCH /api/v1/nodes/{id}/draft`
- `POST /api/v1/nodes/{id}/draft/validate`
- `POST /api/v1/nodes/{id}/draft/compile`
- `GET /api/v1/nodes/{id}/draft/diff`
- `POST /api/v1/nodes/{id}/push`
- `GET /api/v1/nodes/{id}/revisions`
- `POST /api/v1/nodes/{id}/revisions/{revision}/rollback`

## Clients

- `GET/POST /api/v1/clients`
- `GET/PATCH/DELETE /api/v1/clients/{id}`
- `POST /api/v1/clients/{id}/assign`
- `PATCH /api/v1/nodes/{node}/clients/{client}`
- `POST /api/v1/nodes/{node}/clients/{client}/reset`

## Slots

- `GET /api/v1/nodes/{id}/slots`
- `POST /api/v1/nodes/{id}/slots/{slot}/install`
- `POST /api/v1/nodes/{id}/slots/{slot}/stage`
- `POST /api/v1/nodes/{id}/slots/{slot}/activate`

## Traffic

- `GET /api/v1/nodes/{id}/traffic`
- `POST /api/v1/nodes/{id}/traffic/reset`
- `POST /api/v1/nodes/{id}/inbounds/{inbound}/traffic/reset`
- `GET /api/v1/clients/{id}/traffic`

## Relay

- `GET/POST /api/v1/relays`
- `PATCH/DELETE /api/v1/relays/{id}`
- `POST /api/v1/relays/{id}/deploy`

## Certificates/System/DD/Subscriptions

- `POST /api/v1/nodes/{id}/certificates/issue`
- `POST /api/v1/nodes/{id}/certificates/renew`
- `POST /api/v1/nodes/{id}/system/upgrade`
- `POST /api/v1/nodes/{id}/system/kernel/install`
- `POST /api/v1/nodes/{id}/system/reboot`
- `POST /api/v1/nodes/{id}/commands`
- `POST /api/v1/nodes/{id}/dd`
- `POST /api/v1/subscriptions/export`
- `GET /api/v1/tasks/{id}`
- `GET /api/v1/tasks/{id}/events`

---

# 11. 数据库表草案

## Controller SQLite

- `nodes`
- `ssh_credentials`
- `global_clients`
- `node_client_bindings`
- `node_drafts`
- `node_revisions`
- `templates`
- `template_versions`
- `relay_links`
- `dns_providers`
- `hostnames`
- `certificate_profiles`
- `tasks`
- `task_steps`
- `task_logs`
- `artifacts`
- `node_snapshots`
- `metric_samples`
- `node_events_cache`

关键唯一索引：

- `global_clients.vless_id`
- `(node_client_bindings.node_id, client_id)`
- `(node_revisions.node_id, revision_number)`
- `(tasks.id, task_logs.sequence)`
- `(relay_links.source_node_id, landing_node_id, id)`

## Node SQLite

- `meta`
- `core_slots`
- `deployments`
- `traffic_counters`
- `traffic_reset_cycles`
- `enforcement_states`
- `client_policies`
- `inbound_policies`
- `node_policy`
- `certificate_policies`
- `certificate_states`
- `node_events`
- `local_tasks`

---

# 12. 关键状态机

## 12.1 Push/Deployment

```text
DRAFT
 -> VALIDATING
 -> COMPILED
 -> UPLOADING
 -> STAGING
 -> TESTING
 -> STAGED
 -> [optional SWITCHING]
 -> APPLIED

任一步失败 -> FAILED；Active Slot 不受影响，除非已进入 SWITCHING。
```

## 12.2 Slot Switch

```text
STANDBY_READY
 -> STOPPING_ACTIVE
 -> STARTING_TARGET
 -> VERIFYING_TARGET
 -> ACTIVE

失败：STOP_TARGET -> START_PREVIOUS -> RESTORED
```

## 12.3 客户端本地状态

```text
ALLOWED
 -> BLOCKED_MANUAL
 -> BLOCKED_EXPIRED
 -> BLOCKED_CLIENT_QUOTA
 -> BLOCKED_INBOUND_QUOTA
 -> BLOCKED_NODE_QUOTA
```

父级恢复且客户端自身条件满足时，Agent 自动恢复。

## 12.4 DD

```text
PLANNED
 -> BACKING_UP
 -> STARTING_REINSTALL
 -> WAITING_DISCONNECT
 -> WAITING_SSH
 -> REBOOTSTRAPPING
 -> RESTORING_STATE
 -> RESTORING_SLOTS
 -> STARTING_XRAY
 -> COMPLETED
```

---

# 13. Bundle 与 IPC 契约

## 13.1 Deployment Bundle

```text
bundle.tar.gz
├── manifest.json
├── core/config.json
├── policy/traffic-policy.json
├── slot/slot.json
├── cert/certificate-policy.json
└── debug/compile-trace.json
```

`manifest.json`：

```json
{
  "schema_version": 1,
  "node_id": "node_xxx",
  "revision_id": "rev_xxx",
  "target_slot": "B",
  "core_type": "xray",
  "core_version": "vX.Y.Z",
  "switch_after_apply": false,
  "created_at": "RFC3339"
}
```

共享 Bundle 合同使用 `core_type`/`core_version` 与 `core/config.json`，不得向 consumer 暴露 `XrayJSON`
专有 API。P0 builder 只生成 `core_type=xray`；未来 sing-box adapter 复用同一 envelope。Bundle 不要求
签名/checksum；解包失败或 node_id 明显不匹配时拒绝。

## 13.2 xnode CLI

命令示例：

```text
xnode snapshot --json
xnode deploy apply --bundle /path --json
xnode slot list --json
xnode slot activate B --json
xnode traffic reset --scope client --id client_xxx --json
xnode cert issue --profile cert_xxx --json
xnode system kernel-list --json
xnode system command --stdin-json
xnode state export --output /path
```

CLI 仅是 Web Controller 的远端接口，不要求最终用户直接使用。

---

# 14. UI 信息架构与关键流程

## 14.1 一级导航

1. Dashboard
2. Nodes
3. Clients
4. Templates
5. Deployments
6. Statistics
7. Settings

## 14.2 Node Detail

- Overview
- Xray Configuration
  - Core Slots
  - Inbounds
  - Outbounds
  - Clients
  - Transport Profiles（可选视图）
  - Security/Certificates
  - Advanced Stream
  - Raw JSON / Compile Trace
- Traffic
- Certificates
- System
- Commands
- Deployments
- DD / Reinstall

## 14.3 单节点修改并 Push

1. 打开 Node -> Xray Configuration。
2. 修改 Inbound/Outbound/Client/高级字段。
3. 保存 Draft。
4. 点击 Validate。
5. 查看错误、warnings、最终 JSON 和 Diff。
6. 选择目标 Slot。
7. 点击 Push；可选择仅 Stage 或 Stage 后切换。
8. 在任务抽屉查看 Upload/Test/Apply/Switch 日志。

## 14.4 复制节点

1. Nodes -> Clone。
2. 选择源节点。
3. 输入目标别名、IP、SSH 密码、域名替换。
4. 默认复制完整 Draft、客户端身份、配额策略、Core 版本。
5. 清除源节点使用量、应用 Revision 和证书运行状态。
6. 进入目标 Draft 快速编辑。
7. Bootstrap + Push。

## 14.5 中转链

1. Relays 或 Node Outbound -> Create Relay。
2. 选择入口节点、落地节点。
3. 选择需要走落地的入口 Inbound。
4. 默认模式 VLESS RAW REALITY。
5. UI 自动创建落地入站与入口出站。
6. 先 Push 落地，再 Push 入口。
7. 页面显示两端流量与状态。

---

# 15. 测试规格

## 15.1 Compiler Golden Tests

每个组合至少一个完整 golden JSON：

- VLESS + RAW + REALITY + Vision
- VLESS + RAW + VLESS Encryption
- VLESS + XHTTP + TLS + VLESS Encryption + XMUX
- VLESS + WebSocket + TLS + Cloudflare Host
- VLESS + gRPC + REALITY
- Hysteria2 inbound + TLS + FinalMask Salamander + QUIC Params
- Hysteria2 outbound + UDP Hop
- Freedom + Happy Eyeballs
- WireGuard/WARP outbound
- VLESS relay source/landing pair

## 15.2 Round-trip Tests

`Form DTO -> Domain -> IR -> Xray JSON -> UI Preview` 不得丢失：

- Sockopt 全字段
- Happy Eyeballs
- XHTTP session/xPadding/XMUX 字段
- FinalMask mask settings
- QUIC Params
- TLS/REALITY 高级字段

## 15.3 Node Unit Tests

- Counter delta 正常增长。
- Xray restart 后 boot_id 变化不产生负值。
- node quota、inbound quota、client quota 优先级。
- 到期和周期重置。
- 多个 HY2 用户同时变化只重载一次。
- Slot B 配置失败不影响 Slot A。
- Slot 切换失败恢复原 Active。
- 普通 Push 不清零流量。
- Import state 后重新评估已超额客户端。

## 15.4 E2E 场景

1. Debian 12 256 MB 节点一键 Bootstrap。
2. 创建 VLESS RAW REALITY，Push 后连接成功。
3. 创建 VLESS XHTTP TLS + CF DNS/证书，节点独立续签配置存在。
4. 创建 HY2，多用户统计和额度生效。
5. 一个 Client 部署到两节点，身份一致、用量独立。
6. Node A 总额度用满，Client B 即使有余额也在 A 不可用，Node B 不受影响。
7. 节点设置 outbound_only，节点总用量只累计 outbound stats。
8. 停止 NAS/Controller，等待客户端用满后节点本地禁用。
9. 安装第二 Xray 版本到 Slot B，手动切换并切回。
10. 复制完整节点 Draft 到新节点，只修改 IP/密码/域名即可部署。
11. 创建入口 -> 落地 VLESS REALITY 中转。
12. 配置 Freedom Happy Eyeballs。
13. 配置 WARP 出站并绑定入站。
14. 更新 Debian kernel、重启后 Agent/Xray 恢复。
15. DD Debian 12/13，恢复 xnode、Slot、配置和流量状态。
16. 从 UI 导出静态 VLESS/HY2 文件。

---

# 16. 实施顺序（供 Codex 拆任务）

## Milestone 1：骨架和契约

- Monorepo、Go workspace、React。
- Controller/Node SQLite migrations。
- contracts：command/bundle/snapshot/errors。
- 基础 Task + SSH + Node inventory。

## Milestone 2：Node Runtime

- xnode-agent、UDS、xnode CLI。
- Xray Slot A/B。
- Xray config test/start/status/API。
- snapshot。

## Milestone 3：Xray Model/Compiler

- Global Client、Node Draft/Revision。
- VLESS/HY2 inbound。
- 全部 P0 outbounds。
- RAW/XHTTP/WS/gRPC/Hysteria。
- TLS/REALITY/VLESS Encryption。
- Sockopt/HE/FinalMask/QUIC/XMUX/Mux。
- Golden tests。

## Milestone 4：Push 与 UI

- Compile preview、Diff、bundle、SFTP、apply。
- Node Detail 全套编辑 UI。
- Slot stage/switch/rollback。

## Milestone 5：Traffic Autonomy

- Stats collector、Node DB counters。
- node/inbound/client quota。
- reset/expiry。
- VLESS hot change、HY2 reload。
- Statistics UI。

## Milestone 6：Reuse / Relay / Certificates

- Client 多节点复用。
- Template/Clone。
- RelayLink。
- Cloudflare/DNS/ACME/证书自治。
- Static subscription export。

## Milestone 7：System / DD

- apt、kernel、reboot、tuning、commands。
- backup/export/import。
- bin456789/reinstall adapter。
- DD 回填流程。

---

# 17. 完成定义（Definition of Done）

一个模块只有在满足以下条件后才算完成：

1. 函数接口与本 Spec 一致或在 ADR 中记录变更。
2. 关键函数具有结构化日志和稳定错误 code。
3. 有单元测试或可重复的集成测试。
4. UI 字段能保存、重新加载、编译，不静默丢失。
5. 远端操作在 Task 页面能看到阶段、日志、结果。
6. 节点离开 Controller 仍能执行本地职责。
7. 配置错误可定位到模块、对象 ID 和字段 path。
8. 不把其他模块业务逻辑临时塞进大型 service 文件。

---

# 18. Reviewer 检查表

- [ ] Controller 是否只是 Push/Pull，不参与节点运行判定？
- [ ] Node Agent 是否不监听 TCP/HTTP？
- [ ] Protocol/Transport/Security 是否完全分离？
- [ ] VLESS Encryption 是否未错误归入 TLS/REALITY？
- [ ] HY2 QUIC 参数是否位于 FinalMask.quicParams？
- [ ] Happy Eyeballs 是否为完整 RFC 8305 模型，而非简单 v4/v6 枚举？
- [ ] XHTTP/XMUX/Sockopt/FinalMask 字段是否能完整往返？
- [ ] 每个入站是否明确绑定唯一默认出站？
- [ ] 中转链路是否始终加密？
- [ ] Client 身份是否共享、节点用量是否独立？
- [ ] Node/inbound/client 额度父子关系是否正确？
- [ ] outbound_only 是否只使用 Xray outbound uplink/downlink？
- [ ] Push 是否不会清空 usage/reset 状态？
- [ ] Slot A/B 是否只有一个 Active？
- [ ] DD 后是否恢复节点状态、配置和 Slot？
- [ ] UI 是否能查看最终 JSON、Diff、Task 日志？
- [ ] 是否避免了机场商业、复杂路由和非目标安全工程？

---

# 19. 参考资料

- Xray official configuration: https://xtls.github.io/config/
- Xray inbound/outbound/transport/sockopt/finalmask/Hysteria documentation
- XTLS/Xray-core: https://github.com/XTLS/Xray-core
- MHSanaei/3x-ui: https://github.com/MHSanaei/3x-ui
- Xray official installer: https://github.com/XTLS/Xray-install
- bin456789/reinstall: https://github.com/bin456789/reinstall
