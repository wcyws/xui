# 普通 VLESS/XHTTP 独立 DownloadSettings — 冻结合同 v1.1

## 用户结果与当前状态

任务 [#2095](https://github.com/wcyws/xui/issues/2095)，领域 [#298](https://github.com/wcyws/xui/issues/298)、Web [#5](https://github.com/wcyws/xui/issues/5)。唯一 integrating PM06-2095 直属 SUPERVISOR；PM 创建、管理和验收唯一正式 Worker，无辅助 agent。管理员在正常 Xray 工作区给已有普通 VLESS/XHTTP 配置、编辑或明确移除一层独立下载连接，原 Submit → Save → 同 DB/key 新 Controller/browser 全实际控件回读 → 完整 Compile → 固定官方 Core 真实独立下载正负控闭环。

行为合同保持 v1.1；实现与 PM 独立正常表单、全 authored 保存重开、完整 Compile、TLS 独立下载正负控已通过，保存后空对象的明确 Use 恢复也已在同 DB/key 新进程和新 profile 通过。当前待最终文档/唯一 PR 合并及 Worker 验收、归档、材料保全和干净树回收，**尚未交付收口**。PM assigned `/work/xui/.worktrees/pm06-xhttp-download-2095`，唯一 branch `codex/pm06-xhttp-download-2095`，起点 `094ec275afd986b734c3cbcab64f4d922c26b294`。原指派 v1 `/work/xui/.local/supervisor-xhttp-download-20261017/assignment.md`，sha256 `167eb13a4d88715fc269bb9f42d664b0a66381ea550b10d7e6709ac2ad5d3eb7`；同目录 issue-body/cycle 是完整授权，user-direction 是用户原文。首次原生自核及后续证据取 assigned `.local/xhttp-download-settings/pm/` 与原 Issue/消息箱。

v1.1 只澄清固定 Core 日志夹具前提及面板 schema 的实际路径，产品行为/allowlist/原派工不变。固定 Core 默认 warning，而必需下载 endpoint 日志为 info；允许基线准备时由原 RawPatch 保存 `{ "log": { "loglevel": "info" } }`，全部 Save/Compile/正负控保持该原输入。RawPatch 不构造/修改下载字段，不新增产品路径或改写 Compiled.JSON；PM oracle 的这项元数据修订保原封存和原因记录，不从运行结果反推预期。

适用 spec：[PRODUCT](../../../core/PRODUCT.md) 的 P0、身份、保存应用、Core 扩展及硬边界；[CONFIG_FIELDS](../../../core/CONFIG_FIELDS.md) C14.1/C15/C16 与 VLESS 出站；[ARCHITECTURE](../../../core/ARCHITECTURE.md) 唯一生成链；catalog C13-F01/F06、C17-F03、C29-F06/F07，直接复用 C14-F05、C15-F03/F04、C16-F03/F06/F08。Function ID/owner/points及原边保持；按[#2095 补充授权 v1](https://github.com/wcyws/xui/issues/2095#issuecomment-6235711452)同步 C13-F06/C17-F03 → C14-F03/C15-F02/C16-F02/C16-F05/C16-F07 的十条真实 validator 边。共用规则仅取 [DELIVERY](../../../core/DELIVERY.md)，启动、通信、收口按 [Role workflow](../../../core/CODEX_ROLE_WORKFLOW.md)。

## Typed 与唯一编译链

在 `outbound.VLESSConfig` 增加可选 `DownloadSettings *XHTTPDownloadSettings`，JSON 名 `download_settings,omitempty`。一层聚合类型只含：

| 成员 | 既有类型/表示 | 行为 |
|---|---|---|
| `address` / `port` | string / int | 下载自己的显式目标；非空且无首尾空白，port 1..65535 |
| `transport` | `transport.Config` | Kind 固定 xhttp，唯一 matching XHTTP arm；复用完整 27 字段 |
| `security` | `security.SecurityConfig` | 独立 none/TLS/REALITY，matching arm 沿原验证 |
| `sockopt` | `*advanced.SockoptConfig,omitempty` | 可选完整原 socket 对象 |
| `final_mask` | `*advanced.FinalMaskConfig,omitempty` | 可选原 TCP/UDP ordered masks、QUIC/UDP hop |
| `xmux` | `*advanced.XMUXConfig,omitempty` | 可选下载自己的六字段 |

该类型没有 protocol/id/level/ServiceUUID/Mux/另一个 DownloadSettings；不递归、不放入通用 transport 类型、不创建第二业务 outbound。普通上游账号仍只在父 VLESS settings。nil/typed null 沿原 JSON 规范化；非 nil 空对象与显式 false/0/空字符串/空列表/空 map 保原叶语义。没有新 API/schema/migration、RawPatch、第二配置源或继承回填。

原 Save/Frozen/BuildNodeIR 直接传递 typed 数据；新增聚合的所有可变成员在 C13-F06 builder 和 C13-F01 inactive VLESS carrier clone 中深复制，含 XHTTP 指针/map/range、security 列表/证书、Sockopt TCPFastOpen 的可变 JSON/HE/custom/XFF、FinalMask RawMessage/QUIC/port ranges 和三个可选对象本身。六协议 Copy gate 不变，不开放 VLESS Copy/内部 Relay。

C17-F03 在原 XHTTP 分支唯一合成 `streamSettings.xhttpSettings.downloadSettings`：`address`、`port`、`network: "splithttp"`、`security`、matching tlsSettings/realitySettings、完整 xhttpSettings；可选 sockopt/finalmask 只在对象非 nil 时调用原 renderer 输出；可选 xmux 放在下载自己的 xhttpSettings.xmux。无下载时原产物保持；不改叶 renderer 或原顶层 XMUX/Mux。

聚合存在只允许普通 VLESS（原 id 来源、service_uuid 为空）、父 matching XHTTP 且父 Mode 非 stream-one；下层必须 matching XHTTP。下层 Mode 完整沿原 validator，**不套父 stream-one 禁令**。地址/端口及聚合组合失败带清楚 `download_settings` 子路径；原叶错误保原 validation code 并定位到下载子路径，最终整体 Compile nil/no artifact，含前面已有有效 outbound 的情形。不要静默忽略父非 XHTTP 上的下载对象。

下层 TLS 实际 H3（仅 ALPN `["h3"]`）与 congestion 按原大小写规则等于 brutal 时明确拒绝，避免固定 Core panic。多 ALPN、none、REALITY 及 force-brutal 不套此禁令，仍受原叶验证。该增量不扩成通用 FinalMask 或上层限制。不新增理论 HTTP 校验、默认回填、自动互斥联清、fallback/无限重试。

## 固定 Core 语义与 Reference 取舍

只读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`、3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，共享 `/work/xui/reference_projects/` 不写。已验 Reviewer findings/sources 在原指派同目录 reviewer/，只证明来源/建议，不是产品验收。Worker 按下列完整函数及本题代码实读；不抄未知 JSON passthrough：

- Core `infra/conf/transport_method.go` SplitHTTPConfig/XMUXConfig/Build；`transport_internet.go` StreamConfig/Build；`transport/internet/{memory_settings.go,config.go}` 目标/继承；`splithttp/dialer.go` decideHTTPVersion/getHTTPClient/Dial；`client.go` HTTP 请求/响应；`config.go` 所用 placement/path/header defaults；`hub.go` requestHandler/session map；`internet/dialer.go` DialSystem、`system_dialer.go` DefaultSystemDialer.Dial。
- 面板 `frontend/src/schemas/protocols/stream/{xhttp,index}.ts`、`pages/xray/outbounds/transport/xhttp.tsx`、`schemas/forms/outbound-form.ts`、真实 hydrate/raw adapter 与 `lib/xray/stream-wire-normalize.ts`。此固定版本下载是未知 JSON 透传，没有完整 typed 下载表单；借用布局/控件分组，不采用 normalize 剪值、seed 或 legacy 迁移。

下载 GET 使用父生成的同一 session ID，目标、TLS/REALITY、Host/Path/headers/padding/session placement 自己取值；Mode 保存/输出/验证与实际固定 stream-down GET 方向分开。下层 SessionIDTable/Length 不另生成 session，seq/uplink 参数不驱动这个 GET；NoSSEHeader/缓冲/响应时间/header limit 属服务端，保值/输出不冒客户端网络效果。27 字段名/类型严格复用原 XHTTP；下层 XMUX 使用独立 connection pool。父 Sockopt penetrate=true 在 Core 内存阶段**整体覆盖**下载 Sockopt；XUI 保存/输出两个原对象，不 merge、不回写。上层其他值不会给下载默认目标/security。

## 正常表单

接入现 `OutboundVLESSXHTTPEditor`，只通过原普通 source reader 选择已有 ordinary VLESS/XHTTP。父身份、Kind、账号与上层组合只读；已有缺凭据恢复仍走原六字段表单。下载是一组可折叠字段，初始 Keep；明确 Use 编辑/创建，Unset 移除。创建只建立本题固定 XHTTP 结构，不预填地址/端口/security/字段值。

endpoint 两字段、XHTTP 27、自己的 security Kind 及 TLS 13 客户端字段/REALITY 五客户端字段、Sockopt、FinalMask、XMUX 都使用原 Keep/Set/Unset 与对象 Keep/Use/Unset。security Kind 是管理员明确选择；TLS/REALITY matching 对象通过明确对象操作维护，不按 Kind 自动删除其他成员、生成凭据或 seed chrome。服务端 TLS/REALITY 成员可原样存储，客户端控件和 SideOutbound 输出保持原边界。AllowInsecure=true 保原 Save 语义并在原 Compiler 拒绝，不自动 pin。

复用现 XHTTPField、原 TLS/REALITY field definitions、FinalMask value/list/QUIC 控件和 XMUX6；Sockopt 仅在获准两个原文件拆纯值读取/转换与受控字段复用，原 wrapper 接口和行为保持，不能伪造 protocol/id 来复用业务 outbound。所有本题 authored 成员的 action/value/type/list/map/presence 在新 Controller/browser 真实控件回读。

取消不提交；无变更 Submit 返回原 lossless text（含数字 token/未编辑成员），仍沿原 editGroup/formsEditKey 使其他打开表单与生成请求失效。折叠保当前编辑；原目标/text/Node/API/pending/Save/reload/restore 生命周期、两 REALITY guard、失败 Save 保 local 不变。不加第二 key/状态机；Submit 无 HTTP/写库，Save 单独持久，Compile 只取已保存值。明确移除、Unsaved Compile、恢复都必须证明。

## 单写范围与随交

PM 单写本合同和所有获准 docs/catalog，管理唯一产品 branch/PR、独立亲验/review/merge及 Worker 收口。Worker assigned detached 树 `/work/xui/.worktrees/worker-pm06-xhttp-download-2095`，只返回连续 commits，不建第二 branch/PR，不改 docs/catalog。唯一正式 Worker 默认 `gpt-6.1-sol/high`：聚合/叶复用和真实 Core 边界已核清，工作有界；必要升档按 DELIVERY 在原 thread 新 turn。无辅助 agent。

Worker 允许现有产品文件：

- `internal/xraymodel/outbound/{vless.go,create.go}`；`internal/xraymodel/compiler/outbounds.go`。
- `web/src/api/types.ts`；`web/src/features/xray/{OutboundVLESSXHTTPEditor.tsx,outboundVLESSXHTTPFields.ts,SockoptFields.tsx,sockoptFields.ts}`。

允许新增产品文件：

- `internal/xraymodel/outbound/xhttp_download.go`；`internal/xraymodel/compiler/xhttp_download.go`。
- `web/src/features/xray/{OutboundVLESSXHTTPDownloadFields.tsx,outboundVLESSXHTTPDownloadFields.ts}`。

允许现有测试：`internal/xraymodel/outbound/{vless_test.go,create_test.go}`、`internal/xraymodel/compiler/outbounds_test.go`、`web/tests/{OutboundVLESSXHTTPEditor.component.test.mjs,XrayPage.component.test.mjs}`。允许新测试：`internal/controller/drafts/xhttp_download_integration_test.go`、`internal/xraymodel/outbound/xhttp_download_test.go`、`internal/xraymodel/compiler/xhttp_download_test.go`。新文件是落点，不要求为形式全部创建。

Worker 单写自己树 `.local/xhttp-download-settings/` 的最小参数化生产材料、输入/运行原件、hash、startup/报告。PM 单写自己同名 pm/ 的独立输入/oracle/运行/审核，Worker 不读取或改写 PM oracle。共享旧资料只读。名单外真实依赖给 PM 精确路径/最小理由，仅停相关写入；业务删除未授权，发现兼容/备用流程报告作用、原因、影响沿原链处理。

最小材料优先适配 `/work/xui/.local/raw-transport-fields/2093/PATH_MAP.md` 指定 materials 五源，只取源码，不复制旧 DB/key/input/run。以 README/setup/prepare/audit/run 等少量源码交可重跑路径，prepare 放 Go module 内以调用真实 migrations/repositories；参数包含不同普通上游/入口身份、Node/Draft IDs、两实际 endpoint、ports/host/path/TLSpin、下载各组编辑值、独立数据库路径/secret key及完整预期入口。只读复用固定官方 Core `/work/xui/.local/raw-transport-fields/2093/pm/core/xray`，sha256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。

材料须正常 embedded SPA/production build/真实 migrations、新 SQLite/key，所有新增组真实编辑而非仅 JSON 注入；原 Save、新 PID/profile 控件、完整 Compile、纯读/Save 全库证据及一条真实下载正负控。夹具和断言代码都可审核，错误前提与失败 attempt 保原件，不只交 PASS。材料不足由原未 accepted Worker 补齐；PM 探针问题由 PM 修正。

## Worker 验证与 PM 独立验收

1. Worker 同交完整实现、定向 Go/TS/正常 production build、clone/presence/聚合错误与整体 nil、受改共享组件及 reciprocal Submit/no-op/两 guard/Save 失败检查，最小 runnable 生产/Core 材料及一套独立输入完整结果。旧未改叶/身份证明按固定版本复用，不重跑 #2093 或全库矩阵。
2. PM 在 Worker 实现前封存本人不同输入与完整十二成员 literal oracle（assigned `.local/xhttp-download-settings/pm/pre-dispatch/`）；不能从实际 Compile 反推预期。亲跑正常表单全 authored 字段 → Submit（零 HTTP/写库）→ Save → 同 DB/key 新 PID/profile 全控件 → 完整 Compile。取消/no-op/明确移除/unsaved 仍旧、原实际错误与同表单明确恢复都核全响应。核 config/json、warnings、validation、身份/bindings/outbound map/trace 与全部未改字段。
3. 全 sqlite_master/schema/表/行/BLOB 快照，原身份/Binding/stat/非零独立 A-B/水位/历史/applied precondition 保持；Save 只目标 Draft document/version/time。准备历史与无效本地 SSH key/sentinel 隔离只作夹具，不冒 Node 健康/应用，正常 polling 不关闭。
4. 官方固定 Core 收保存后**完整未改写** Compiled.JSON，明确父 packet-up、不同真实下载 endpoint（可同 host 异 port）、正确 TLS pin/SNI、普通合法账号、Browser Dialer 关闭。两个前端必须进入同一个真实 XHTTP handler/session map；透明夹具转发可用，两不共享 session listener 不可。记录完整 JSON hash、Core “XHTTP is downloading from …”、下载连接/响应和 marker；只阻断下载端点，其他配置/上行/身份保持，新 Core/client/session取不到 marker；恢复后成功。PM 不同输入、新 DB/key亲跑，不为成功编辑 compiled 产物。
5. PM 独立读完整固定 diff/spec/真实调用与所有材料/断言，证据足够后能力 checkpoint → 唯一产品及必要 docs/catalog PR exact-head review/merge → Worker delivered/accept/自然终态/空队列/精确归档与材料保全/干净树回收。PM 全目标与 PM-owned 子链尾项完成才 delivered/natural final，自身树和 lifecycle 留 Supervisor。

## PM 文档、通信与退出边界

PM 同 PR 更新 assignment docs_existing/docs_new 精确名单：PM06 本能力/PLAN/Reference/C17-F03，PM05 carrier/clone，PM16 下载表单与原组件，PM17 typed Save/Frozen 事实，CONFIG_FIELDS C14.1、ARCHITECTURE 单链、STATUS 当前本能力；原位修正失效 current，不删除其他有效合同。catalog 源/镜像仅 C13-F01/F06 的 input/output/responsibility/test/paths，C17-F03 的同组加 debug_event/active_worker_task，C29-F06/F07 的同组加 debug_event/state_contract/active_worker_task；manifest 仅上述两个固定源本题路径/引用。新 helper 不立 Function，新实际 edge先报告 caller/callee/path。消息1672已定向报告；原任务补充授权 v1 额外只允许两 caller 的 calls、五 callee 的 called_by_or_actor及对应镜像字段，同轮给 `docs/catalog/active_call_edges.csv` 追加上述十行，保原成员/边和其他 cells，owner 按 PM05/PM06 原登记推导。补充正文 SHA256 `51061cc1f5503aa93fb360239cde8af6047b607d20a3618de1514636f85f1f83`；原 assignment v1 保留。用户原文逐字归档 `docs/archive/2026-10-17_USER_AUTOMATIC_TAKEOVER.md` 并唯一索引。

消息箱 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；Worker parent PM06-2095，PM parent SUPERVISOR。首次真实来源/非空 turn/model-effort/never-full/自有环境/cwd/HEAD/持久列表自核后写自己的 startup 并 status。首次 Worker 启动由 PM 核 actual turn/config/list 后登记回执。冻结和能力集成 checkpoint 发布精确版本给 Supervisor，取得/集成回执沿原链；检查点不审批，无真实 gating 继续。普通 status 静默，完整目标才 delivered。只等下级且无独立工作按 DELIVERY 自然结束 turn/事件接续，不造 noop/假状态。

保全旧身份/gates/shared key/两 guard/独立 A-B/历史，原 c002、PM17 refs、old-stack.bundle、#2056、Role probe、旧 Relay及独立文档链资源不接管、不回收。本题只证明保存/编译及这一条独立下载消费，不宣称 applied/完整 Relay，不扩所有 mask/XMUX/OS/VM/Push 矩阵。需节点优先原授权 10.1.2.22，秘密仅本地受限 profile；新基础设施/真实产品权限冲突沿原链。技术实现按完整 Reference 自主；业务删除先获用户授权。
