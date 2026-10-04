# 完整 XHTTP 入站字段贯通 Draft 与实际应用

合同 v1。能力/Worker 任务 [#1859](https://github.com/wcyws/xui/issues/1859)，tracking [#298](https://github.com/wcyws/xui/issues/298)。integrating PM `PM06-1859` 直属且只向 `SUPERVISOR` 报告；唯一正式 Worker `WORKER-PM06-1859` 直属且只向 PM 报告。原完整指派 `/work/xui/.local/supervisor-xhttp-inbound-20261004/assignment.md` 是授权入口；本冻结不覆盖上位 current。

PM assigned `/work/xui/.worktrees/pm06-xhttp-inbound-fields-1859`，唯一产品分支 `codex/pm06-xhttp-inbound-fields-1859`，初始基线 `9d21a804131aed30dafe324f06dc6da9c46b977f`。Worker assigned `/work/xui/.worktrees/worker-pm06-xhttp-inbound-fields-1859`，从含本冻结合同的提交分配 **detached** 树，不建第二条产品分支/PR。实际冻结提交、thread/turn/model/权限及列表可见性保存于本 Issue 启动回执及 PM `/work/xui/.local/pm06-xhttp-inbound-1859-20261004/worker-created.json`。

Worker 初始 `gpt-6.1-sol/high`、never/full；Reference 语义和入口已由 PM 核清，有界实现使用 DELIVERY 默认档。后续有实际难点才由 PM 按原会话自然新 turn 升档，不中断/重建。本人与下级均使用自有 capi HOME/CODEX_HOME/auth 与 sudo root 能力；凭据不输出。无辅助 agent 授权。

## 到哪里结束

用户在现有正常嵌入 SPA 的 Xray 工作区修改已有 VLESS/XHTTP 入站 typed 字段，显式保存、同库/页面重开、Compile 和原 Deployments 显式 Push 后，字段到达 pinned 官方 Core 并改变实际连接。完整字段来源、保存、renderer、Compiler 和 Push 是一个内聚结果；Mode 单测、手拼 IR、临时替代入口或 PASS 文字不证明完成。

涉及 C14-F01/F03/F05、C17-F02/F03 及直接 carrier/consumer C12-F09、C11-F04、C10-F02/F06、C01-F22、C02-F18/F20、C29-F04。独立 C16-F07/F08 XMUX 只复用，不改行为。完整出站 XHTTP/Relay、downloadSettings、完整协议/transport 表单和 Profile 来源留后继；不放宽 VLESS 出站 RAW+REALITY、不管独立1856或维护1821/1840/1842、不唤醒 accepted 角色。

## 读取与真实调用链

完整读 [docs/README](../../../README.md) → USER_REQUIREMENTS/DELIVERY → 本任务；PM06 [README](../README.md)/[PLAN](../PLAN.md) 的本能力。PRODUCT 产品定义/P0/高级配置与用户身份/中心保存与节点应用/不可违反边界；CONFIG_FIELDS 传输与安全分层和完整 C14.1；ARCHITECTURE 总体/垂直领域包/单一生成路径/依赖方向；catalog 以上完整适用行与同文镜像/直接边。通信与创建/收口按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)，Git 按 [GITHUB](../../../core/GITHUB.md)。Worker 不读/管理/等待 Zcode。

先自己实际读 [Reference 说明](../../../core/REFERENCES.md) 和 [本次已核源码](../REFERENCE_NOTES.md)，不是仅沿用 PM 摘要。必要历史只有 [原 Mode renderer](c14-f05-render-xhttp-settings-869.md) 的旧错误/empty-mode 兼容及独有证据；不把旧 only-Mode 范围或旧全量测试当本题上限，不重跑1855/其他历史fixture。

实际 provider：`drafts.InboundConfig.Transport`（`Kind`/`XHTTP` 和嵌套 Go 原字段名）及同级唯一 `XMUX`。现 `PATCH`→C10-F02/F22 json.Marshal/typed decode→同库 GET→C10-F06 短事务冻结 Draft/真实 PM04 身份与 Binding→C11-F04 BuildNodeIR→C12-F09 BuildVLESSInboundIR→C17-F01/F02→RenderXHTTPSettings + 原 RenderXMUX→完整 final JSON/maps/trace。原 Push 从同一 CompileFrozen 建新不可变 revision，匹配策略经真实 Task/SSH/SFTP/CLI/UDS/Agent/Core，整体成功才推进中心 applied。保存/预览不执行/修改 applied、身份/Binding/A/B/账本/历史。

必须实际核 `internal/xraymodel/transport/{transport,validation,xhttp}.go`、`inbound/{vless,advanced_clone}.go`、`outbound/vless.go`、`node.go`、`compiler/{inbounds,outbounds}.go`、`drafts/{types,document,patch,preview,frozen_compilation}.go`、`store/drafts/{repository,save}.go`、`httpapi/drafts/{handler,get,compile}.go`、`app/controller.go`/`httpapi/router.go` 的注册及必要原 Push consumer。PM05/17/16 只读相关当前保存/编译合同与原入口，不展开全领域历史。

## 精确字段、类型与 presence

维持现 `Config` 与 `XHTTPSettings.Mode string` 的兼容；Mode 只在 renderer 将空值解释为 auto。其他新增字段均是可选 typed 值，未提供/null 表示 unset，旧 Mode-only carrier 不引入一批新默认值。显式空字符串、false、0 和空 headers 对象必须保存并渲染原值；不能用值零判断 presence。JSON carrier 继续 Go 字段名，最终 renderer 使用下表 pinned Core 字段名。不建 metadata/schema/migration/缓存或泛型 raw passthrough。

| carrier → Core JSON | typed 值 | 官方实际消费/本题边界 |
|---|---|---|
| Host→host、Path→path | 可选 string | 入站主机/路径检查；原文本保持，Core 自身规范化路径 |
| Mode→mode | 原 string | empty→auto；auto/packet-up/stream-up/stream-one |
| Headers→headers | 可选 map[string]string，区分 unset 与显式 {} | 同一官方解析，客户端请求头；不是自定义入站响应头 |
| XPaddingBytes→xPaddingBytes | 可选 int32 整数或 int32 范围字符串 | 入站 padding 检查与回应；保 authored 类型/文本 |
| XPaddingObfsMode→xPaddingObfsMode | 可选 bool | 入站混淆 padding |
| XPaddingKey/Header/Placement/Method→xPaddingKey/Header/Placement/Method | 可选 string | 官方 placement/method，空值由 Core 默认解释，不回写 |
| SessionIDPlacement/Key→sessionIDPlacement/Key、SeqPlacement/Key→seqPlacement/Key | 可选 string | 入站 session/seq 提取 |
| SessionIDTable/Length→sessionIDTable/Length | 可选 string / int32 整数或范围字符串 | 统一合法解析与客户端 session 生成；入站存储保真 |
| UplinkDataPlacement/Key→uplinkDataPlacement/Key | 可选 string | 入站 body/header/cookie 上行解析 |
| UplinkHTTPMethod→uplinkHTTPMethod | 可选 string | 官方统一 Build 的 GET/mode 约束；客户端发请求 |
| UplinkChunkSize→uplinkChunkSize | 可选 int32 整数或范围字符串 | 客户端分块；入站合法存储/输出保真 |
| NoGRPCHeader→noGRPCHeader、NoSSEHeader→noSSEHeader | 可选 bool | 前者客户端请求，后者入站 SSE 响应控制；不能互换 |
| ScMaxEachPostBytes→scMaxEachPostBytes | 可选 int32 整数或范围字符串 | packet 上行大小，Core 入站取范围上界 |
| ScMinPostsIntervalMs→scMinPostsIntervalMs | 可选 int32 整数或范围字符串 | 客户端节流；入站保真 |
| ScMaxBufferedPosts→scMaxBufferedPosts | 可选 int64 | 入站上传队列；0 由 Core 默认解释 |
| ScStreamUpServerSecs→scStreamUpServerSecs | 可选 int32 整数或范围字符串 | 入站 stream-up 回应时序；不按当前 mode 丢弃保存值 |
| ServerMaxHeaderBytes→serverMaxHeaderBytes | 可选 int32 | 入站 HTTP header 大小，0 由 Core 默认解释 |
| 同级 advanced.XMUXConfig→xmux | 原六字段 | 唯一来源，原 C16-F07/F08 验证/渲染；仅客户端池行为 |

字段专用 typed integer/range scalar 可以用小型 JSON adapter 支持官方整数和字符串，禁止接受任意对象/数组、泛型 Raw/extra。字符串允许官方空串、整数或 `left-right`（含负端点和逆序），各端点按 int32；保存和输出不排序、不 trim、不重新格式化。非法结构/溢出走实际 JSON error，非法范围文本给出字段 finding，不包装输入原文。

## 合法组合与错误

沿原 ValidateTransport 的 kind/arm/mode/稳定排序、先 validator 后 side、错误 CodeRenderXHTTPSettings 与 side/path/validation_code、失败零产物保 cause。ValidateTransport 只新增本 XHTTP 的实际约束，不改变其他 transport：

- Headers 的键大小写任意 Host 都拒绝；host 应通过独立 Host 字段。
- XPaddingPlacement 仅空/cookie/header/query/queryInHeader；XPaddingMethod 仅空/repeat-x/tokenish。
- SessionIDPlacement 和 SeqPlacement 仅空/path/cookie/header/query。
- UplinkDataPlacement 仅空/auto/body/cookie/header；cookie/header 仅 mode=packet-up。UplinkHTTPMethod 保 authored 文本，用官方大小写无关 GET 判定：GET 仅 packet-up；不新增 POST/PUT 白名单或持久改大写。
- XPaddingBytes 按有序端点理解：全零（含空串）交 Core 默认，其余端点必须 >0，不能禁用 padding。ServerMaxHeaderBytes 不允许负值。其他 tuning 只检查真实 scalar/range 形状，不凭理论风险自创业务范围/修复。
- 非空 SessionIDTable 接受官方九个 shorthand 或实际 ASCII 字符集，SessionIDLength 的最小端点 >0，官方组合空间至少 2^31；只验证，不展开/改写保存 table。遵循官方语义用有界数学比较，不为巨大长度构造巨型整数或追加产品上限。
- XMUX 冲突继续由原 RenderXMUX 报错，不能让第二来源或自动删除某值掩盖冲突；不把 XMUX 互斥加进 transport validator。

两合法 side 输出完整上述 authored 字段。客户端专属字段在入站同一官方解析中合法，持久/Compile 保真但不宣称服务器使用；不照抄面板 side/mode pruning。DownloadSettings、extra、UI toggle 不进入新 typed surface。非法 side 保原行为；不做隐式 save/Push/retry/失败修复。所有新 map/pointer/range carrier 和渲染产物不能反向修改调用方输入；只处理新 XHTTP 值的直接 clone，不重构其他协议。

## 唯一允许路径

Worker 产品可改（实际不需就不改）：

```
internal/xraymodel/transport/transport.go
internal/xraymodel/transport/validation.go
internal/xraymodel/transport/xhttp.go
internal/xraymodel/transport/xhttp_test.go
internal/xraymodel/transport/xhttp_fields.go
internal/xraymodel/transport/xhttp_range.go
internal/xraymodel/transport/xhttp_range_test.go
internal/xraymodel/transport/xhttp_validation.go
internal/xraymodel/transport/xhttp_fields_test.go
internal/xraymodel/compiler/inbounds.go
internal/xraymodel/compiler/outbounds.go
internal/xraymodel/compiler/inbounds_test.go
internal/xraymodel/compiler/outbounds_test.go
internal/xraymodel/compiler/xhttp_fields_test.go
internal/xraymodel/inbound/vless.go
internal/xraymodel/inbound/advanced_clone.go
internal/xraymodel/inbound/xhttp_carrier_test.go
internal/xraymodel/outbound/vless.go
internal/xraymodel/outbound/vless_test.go
internal/controller/app/draft_xhttp_integration_test.go
```

普通同目录命名调整或指派已授权 carrier/preview/node 必要适配先给 PM 实际理由，由 PM 原位冻结精确路径；超出 assignment 才沿 PM→SUPERVISOR。现 Save/repository/HTTP/Push/Node/web/auth 为只读复用，不改算法；无业务/fallback 删除授权。Worker 不改 tracked 文档，由 PM 串行维护本任务及全部授权 current/catalog。

Worker 的源码探索/Reference/验证/错误前提/最终连续提交与资源映射写自己 assigned `.local/xhttp-inbound-fields-1859/`；所有新临时/缓存/工具产物尽量归该树/任务专用环境变量，避免散落父目录。全部新 ignored/空目录/symlink/外部生成资源必须逐项映射，不擅删。保全 shared/.local、指定旧树/ref/bundle/c002/1498/VM/PRIVATE/public H-R；不复跑旧 VM/fixture。

PM 单写文档按 assignment：PM06 README/PLAN/REFERENCE_NOTES/本任务/旧 Mode task；PM05 README 仅 carrier；PM17 README 仅 Draft 消费；PM16 README/WEB 仅 JSON 工作区能力/表单剩余；STATUS/ARCHITECTURE 仅本能力真实链；CSV/镜像仅获准 Function 行、active_call_edges 仅实际边及双方 reverse。无新 API 不改 API_COMMANDS，不改永久 owner/点数。

## 足以完成的最小证明

1. Worker 定向 package 编译/行为测试证明所有新字段/scalar 类型和 presence 的入站/共享出站 renderer、完整 Compiler 产物+唯一 XMUX；原空 mode/合法四 mode与必要官方非法组合、错误零值。对新 map/指针修改产物，断言输入保持；不写全仓/覆盖率/race/vet 工程。
2. 新 app 测试用真实 BuildController/router、生产 migrations/SQLite/PM04 身份/Binding：原 PATCH 保存完整字段→GET→关闭/重开同库→原 POST Compile，final JSON/maps/trace及客户专属字段保真；Compile 不写保存状态、身份/Binding/A/B/applied。旧数据只含 Mode 仍可消费；一个真实新增字段非法组合保持失败。首次真实集成 checkpoint 给 PM，继续完成任务。
3. PM 在自己的 fixed head 亲验正常 production executable 嵌入 SPA、生产 DB：用户 JSON 工作区保存/重开/Compile；新隔离 Node 准备明确合法身份/Binding/A-B/canonical service/Core/API 后，原网页显式 Push 新 revision→真实 SSH/SFTP/CLI/UDS/Agent/官方 Xray `26.7.28@5ca6f4b`→整体 succeeded/applied。至少一组现代 placement/padding 与实际 VLESS 连接加正确/旧配置 negative control，证明字段的实际调用与行为变化；完整入站字段输出再经官方 checker。只隔离 system-manager 命令，不冒报宿主 systemd/Bootstrap/完整出站能力。
4. 所有最小命令、fixed code、实际产物/错误与环境前提落证据，已验代码未变而仅补文档不重跑产品。PM 独立审查不以 Worker PASS 文本代替亲验；全部必要结果满足即可收口。

通信入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一原箱 `/work/xui/.local/role-mailbox/state.sqlite3`。Worker 随 create 登记，禁止再 register；首核实际 thread/turn/model/effort/权限、自有环境、assigned detached/HEAD与独立持久列表后 `report --role WORKER-PM06-1859 --kind status`。提交连续已验证 commits，最终 `report --kind delivered` 给 PM 后自然 final，不等待审批/自归档；普通阶段 status。PM 只等 Worker 时自然结束 turn，由重要事件接续，不轮询。

Zcode：本轮公开四工作 label fresh 为空；这是必须共同验证的 typed provider/renderer/真实 Draft/Push 主线，无独立低风险包，不拆任务填队列或等待外部。业务/ownership冲突沿 Worker→PM→SUPERVISOR；普通错误前提先给 actual evidence，PM 原位纠正冻结并同步真实版本。

## 执行与交付证据

当前已完成 Reference/provider 冻结，产品尚未交付。真实 Worker 启动、fixed commits、PM 独立生产验证、唯一 PR 与自然 final/accept/archive/资源终态按原 Issue 和本节精确链接更新，不预写成功。
