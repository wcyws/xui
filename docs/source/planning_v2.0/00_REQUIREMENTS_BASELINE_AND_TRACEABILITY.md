# 00 — Requirements Baseline and Traceability

> **历史规划证据，不是 current canonical。** 本文件保留原始规划与细节追溯，不定义 current Role、PM
> ownership、启动、Git、合并或并发规范。当前权威入口与覆盖关系只认
> [`docs/source/README.md`](../README.md)、[`docs/user/USER_REQUIREMENTS.md`](../../user/USER_REQUIREMENTS.md)
> 和 [`docs/core/PRODUCT.md`](../../core/PRODUCT.md)。下方历史正文保持原样，仅作证据。

## 0. Authority order

When two statements conflict, use this order:

1. Latest explicit user decision.
2. This Requirements Baseline.
3. `XPanel_PRODUCT_FUNCTIONAL_SPEC_v2.0.md`.
4. Function and module contracts in this package.
5. PM implementation decisions inside an approved lane.
6. Worker implementation details.

A Worker never resolves a conflict by inference. It stops and returns `Waiting PM`.
A PM may resolve implementation defaults only when they do not alter a requirement, public contract, architecture, or approval boundary.
The Global Agent updates this file before propagating any user-visible Spec change.

## 1. Product baseline

| ID | Requirement | Primary trace |
|---|---|---|
| RQ-001 | Controller 运行在 NAS/主流 Linux 的 Docker 容器中，不要求公网地址。 | C00,C02,C29 |
| RQ-002 | Controller 仅主动通过 SSH/SFTP 连接节点；节点不反向依赖 Controller。 | C05,C07,C19,C22,N02 |
| RQ-003 | 目标规模通常不超过 5 个节点，UI 优先单节点清晰管理而非大规模调度。 | C03,C28,C29 |
| RQ-004 | P0 节点系统为 Debian 12/13，统一 root 接管。 | C07,N00,N11 |
| RQ-005 | 本地 NAS 可抽象为 Node，但默认不运行 Xray；Controller 与 Node 接口解耦。 | C03,C05,C07 |
| RQ-006 | NAS 离线、断网、容器停止时，节点代理、限额、到期、重置、证书和重启恢复不受影响。 | N01,N03,N04,N05,N06,N07,N09 |
| RQ-007 | 节点不运行完整 Panel、Web UI 或公网管理 HTTP API。 | N00,N01,N02 |
| RQ-008 | 节点允许轻量常驻 xnode-agent；管理命令通过 Unix Socket/SSH 执行。 | N01,N02 |
| RQ-009 | 中心 UI 可编辑某节点完整 Xray 配置并 Push。 | C10,C12,C13,C14,C15,C16,C17,C19,C29 |
| RQ-010 | 支持整节点、入站、出站、客户端集合和模板快速复制复用。 | C08,C09,C10 |
| RQ-011 | 客户端身份全局共享，复制时 UUID/Auth 不自动变化。 | C09,C24 |
| RQ-012 | 客户端用量、配额、到期、重置和启停按节点独立。 | C09,C23,N03,N05,N06 |
| RQ-013 | 节点总额度、入站额度、客户端额度和到期采用父子 AND 判定。 | C23,N06 |
| RQ-014 | 节点总流量模式至少支持 inbound+outbound 双向总量和 outbound-only。 | C03,C23,N05 |
| RQ-015 | 用户配额使用用户 uplink+downlink，并合并同节点多个入站。 | C23,N05 |
| RQ-016 | 普通配置 Push 不清零任何流量；重置必须是显式操作。 | C19,C23,N05,N08 |
| RQ-017 | Hysteria2 用户禁用/到期/满额允许触发受控 Xray 重载。 | N04,N06 |
| RQ-018 | P0 只支持 Xray；TUIC 和第二 Core 后置。 | C11,C17,C18,N07 |
| RQ-019 | P0 主要入站协议为 VLESS、Hysteria2。 | C12 |
| RQ-020 | Protocol、Transport、Security、Advanced Stream 严格分层。 | C11,C12,C13,C14,C15,C16,C17 |
| RQ-021 | P0 Transport 包含 RAW、XHTTP、WebSocket、gRPC、Hysteria Transport。 | C14 |
| RQ-022 | Security 包含 None、TLS、REALITY；VLESS Encryption 属于 VLESS 协议参数。 | C15 |
| RQ-023 | 不得遗漏 Sockopt、Happy Eyeballs、FinalMask、QUIC Params、XMUX、Mux/XUDP 等现代字段。 | C16 |
| RQ-024 | Happy Eyeballs 按竞速参数完整建模，不简化为普通 IPv4/IPv6 枚举。 | C16 |
| RQ-025 | P0 不提供通用路由 UI。 | C17,C29 |
| RQ-026 | 每个入站绑定默认出站，Compiler 生成最小 inboundTag->outboundTag 规则。 | C12,C17 |
| RQ-027 | P0 出站包含 Freedom、VLESS、Hysteria2、WireGuard/WARP、SOCKS5、HTTP、Blackhole。 | C13 |
| RQ-028 | 中转机到落地机链路必须加密，优先低开销；不得默认明文代理链。 | C20 |
| RQ-029 | 节点有两个完整 Xray Slot，同一时刻仅一个运行，主备由 UI 手动切换。 | C18,C19,N04,N07,N08 |
| RQ-030 | Core 更新必须按目标 Xray 版本编译配置，避免旧字段直接复用。 | C11,C14,C15,C16,C17,C18 |
| RQ-031 | 节点可手工修改，但下一次统一或单节点 Push 直接覆盖；不做节点配置反向导入。 | C10,C19,N08 |
| RQ-032 | 证书签发和续签在节点本地自治；Controller 负责配置和 Push。 | C21,N09 |
| RQ-033 | Cloudflare 入站场景支持域名、DNS、代理开关、XHTTP+TLS 等组合。 | C21,C12,C14,C15 |
| RQ-034 | 订阅仅由局域网中心生成静态文件，不提供公网订阅服务。 | C24,C29 |
| RQ-035 | 支持 apt/system upgrade、内核列表/安装/默认内核/重启。 | C25,N11 |
| RQ-036 | 支持对单节点执行 DD/重装，并尽量保存和回填节点重要状态。 | C26,C27,N12 |
| RQ-037 | 中心面向用户只提供 Web UI，不要求复杂 CLI 交互。 | C02,C29 |
| RQ-038 | 支持命令模板、一次性命令和任务实时日志。 | C02,C06,C25,N11 |
| RQ-039 | 不实现机场计费、支付、套餐、经销商、TG 通知、复杂公网订阅。 | C24,C29 |
| RQ-040 | P0 不追求 RBAC、企业审计、供应链校验、Core checksum 等额外保障。 | C00,C04,C18,N07 |
| RQ-041 | 保留 config test、基本启动检查和 Slot 失败恢复，因为它们属于功能正确性。 | C17,C19,N04,N07,N08 |
| RQ-042 | 实现目标是整体功能正确、可用、易调试，不为小概率事件增加复杂架构。 | 全部 |
| RQ-043 | 采用模块化单体：Controller、xnode-agent、xnode CLI、React UI；不拆微服务。 | C00,N00,N01,C29 |
| RQ-044 | 全局 Agent/Supervisor 统管用户沟通、需求基线、Spec 版本和全局进度。 | 交付治理 |
| RQ-045 | 多个 PM Agent 分领互不重叠模块，拥有模块接口、函数调用图和集成目标。 | 交付治理 |
| RQ-046 | Worker 只实现无 catalog-level direct callee 的叶函数切片；所有模块连接、函数连接和共享接口由 PM 实现。 | 交付治理 |
| RQ-047 | 每个 integration target 只有一个 writer；Worker 在隔离 checkout 返回 candidate。 | 交付治理 |
| RQ-048 | Spec/架构偏离走 Deviation Gate；发布、DD 等不可逆动作走显式 Gate。 | 交付治理 |
| RQ-049 | 进度按状态、函数点、候选和测试证据观察，不使用固定期限判断失败。 | 交付治理 |
| RQ-050 | 每个函数必须有 owner、输入输出、直接调用、状态副作用、错误事件和测试要求。 | 函数目录 |
| RQ-051 | 每个模块必须有唯一 PM、路径所有权、依赖/消费者和契约版本。 | 模块目录 |
| RQ-052 | 跨 PM 接口由提供方 PM 拥有、消费方 PM 使用、Supervisor 登记版本；Worker 不修改。 | 交付治理 |
| RQ-053 | 针对单节点的局部 UI 修改仍编译并 Push 完整 Revision，避免远端混合状态。 | C10,C17,C19,N08 |
| RQ-054 | 共享客户端身份在多个节点保持一致，但任何节点/入站满额只影响该节点可用性。 | C09,C23,N06 |
| RQ-055 | 未来跨 Core 流量统一累加，P0 单 Core 的统一 Metric 合同需预留 core 字段。 | C23,N05 |
| RQ-056 | 配置字段参考优先级：目标 Xray 官方结构/源码，其次当前 3x-ui，再参考其他活跃项目。 | C11-C17 |
| RQ-057 | DD 实现置于独立 Adapter/分支模块，可参考成熟重装项目，但不污染普通部署。 | C26,N11 |
| RQ-058 | 任何用户新约束先进入 Requirement Baseline，再传播到受影响 PM/函数/Worker 包。 | 交付治理 |
| RQ-059 | XUI 复用官方 Core 二进制并只做外围；P0 只实现 Xray，公共合同 core-neutral，保留未来 sing-box 的最小真实 Adapter seam。 | C17,C18,C19,N01,N04,N05,N06,N07,N08 |
| RQ-060 | Agent 配置固定为必需的 `/etc/xui/agent/config.json` 严格 JSON；Core 类型/API 地址显式配置，API 端口无默认值。 | N01,N02,N03,N04 |

## 2. Fixed non-goals

- No commercial airport billing, payment, packages, resellers or Telegram bot.
- No public management endpoint and no public subscription service.
- No generic routing editor in P0.
- No second Core or TUIC in P0.
- No microservice topology.
- No enterprise RBAC, compliance audit, supply-chain verification or checksum workflow.
- No automatic cross-Core failover.
- No reverse import/merge of manual node edits.
- No Worker-owned architecture, schema or interface decisions.

## 3. Risk appetite

- Prefer a smaller implementation that works over broad low-probability protection.
- Do not add elaborate recovery, security scanning or generalized plugin systems unless required by a fixed requirement.
- Configuration testing, basic process-start verification, node-local quota enforcement and A/B rollback are functional behavior, not optional hardening.
- DD remains destructive and therefore still requires an explicit UI action and release/irreversible gate.

## 4. Change propagation rule

Every new user instruction must produce:

1. changed/new RQ IDs;
2. affected modules;
3. affected function IDs;
4. affected PM lanes;
5. active Worker packages to freeze or supersede;
6. Spec revision;
7. explicit note whether user approval is complete.

No PM or Worker may silently apply a conversation-only constraint that is absent from this baseline.
