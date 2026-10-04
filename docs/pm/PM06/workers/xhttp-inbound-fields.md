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

Worker 连续实现 `aac2024f61ef63d16204aaa037ded1acb97963d9`→`d2facbe4c6c4718a95b6d31ac3d861a3bf1aef45` 已交，PM 集成为 `61d3908d`→`7c23cd9a01081cc7c460a60df2d556e8e58c8a73`，只改17个产品允许路径；无 metadata/schema/migration/Web/Push 算法或业务/fallback 删除。原 Worker 初始 thread `01a10632-8a69-7eb1-b815-3a45819c149a`、turn `01a10632-8b3b-78c1-9ec7-5a96feeaf152` 为 Sol/high/never/full，自然 completed/error=null，final 与 delivered721已读取。PM 文档 `3205e558` 已由 Worker fetch 精确实读回执719，并由 PM 在自然结束后实际集成为 Worker docs `c61a0943`，已核全部10条文档 blob 相同；不唤醒已结束 Role。

Worker 四定向包、实际 BuildController/39路由/14生产迁移/SQLite/PM04/PATCH→GET→同库重开→Compile 成功；保存只 Draft，成功/失败 Compile 全表保全，新增组合 HTTP500/零产物、旧 Mode-only empty→auto兼容及官方 checker/负控均有证据。原始 Worker 根 `.local/xhttp-inbound-fields-1859/` 的交付/日志/DB/下载工具/cache/外部 telemetry 映射由 PM 完整保全，最终新位置与精确生命周期取 #1859 终包。

## PM 独立验收与交付

产品 fixed head **`7c23cd9a01081cc7c460a60df2d556e8e58c8a73`**：PM 亲验相关四模型包及 `TestDraftXHTTPFieldsProductionSaveReopenCompile`，再由原 `web/build-production.sh` 构建正常 Controller 可执行文件/嵌入 SPA。随后运行新隔离材料 `TestXHTTPInboundEmbeddedSPAOriginalPush`，唯一新 fixture 的全部代码/overlay/browser/命令保全于 `/work/xui/.local/pm06-xhttp-inbound-1859-20261004/`，实际运行根 `/work/xui/.local/pm06-1859-run/r-1041280504/`。旧1855仅复用只读工具 helper 和既有 Playwright 依赖，本题新 Node/DB/config/service/probe，不运行旧业务 fixture 或保全 VM。

正常网页在已有 JSON 工作区编辑全部27个 `Transport.XHTTP` 字段及同级六字段 `XMUX`→显式 Save→Validate/Compile→同库 Controller 进程重开/新页面→Compile；typed authored 字段、逆序范围文本、整数/string、false/其他三组/原 raw 大整数保持，完整 final JSON/maps/Trace 沿实际 production chain。保存窗口 **1.58秒**内14张中心表仅 node_drafts 改变，Node DB/runtime/历史 Bundle 保全，零隐式 SSH/Apply；保存后的 version=3，原 applied 未变。新完整 JSON 再经官方 checker `Configuration OK`。

用户原 Deployments 显式 Push，Task **`f28d89522b546656653b7b9d307df58d`**，新 revision **`7a722dbcec34643f3997f1ce7ee5a3af`**：实际 SSH/SFTP→同次新 CLI→UDS→生产 Agent→pinned 官方 `Xray 26.7.28@5ca6f4b`/proc/API/Stats→整体 `succeeded/applied`，网页原 Refresh显示 Application completed。中心 applied 推进而 Draft/version/更新时间、身份/Binding/A/B/账本/旧 Bundle 保留。测试结束后 Controller/Agent/Core/客户端/browser均退出，不留任务运行服务。

| 实际连接/HTTP行为 | 原显式 Push 前 | Push 成功后 |
|---|---|---|
| 原 host/path XHTTP 配置、同一实际 VLESS身份 | 返回真实 `xhttp-ok` | 拒绝 |
| 新 host/path + header padding/session + query seq + header uplink | 拒绝 | 返回真实 `xhttp-ok` |
| 相同新 host/path/padding但旧 session key | — | 拒绝 |
| 相同新 host/path/session但 body uplink | — | 拒绝 |
| 正确 header上行/query序号 | — | HTTP200 |
| 过短 padding/缺 session header | — | HTTP400 |
| 旧 path/错 host | — | HTTP404 |
| stream-down + NoSSEHeader=true | — | HTTP200，无 SSE Content-Type |
| 自定义回应 X-Padding1859 | — | 实际155字节，落在128–160 |

完整原始日志 `production-run-1.log`、运行根 `production-proof.json`/`browser-proof.json`/`browser-network.json`/`compiled-after-save.json`/`completed-task.json` 与两张正常 SPA 截图相互对应；源文件摘要和 executable/proof 摘要见 `fixed-code-before-proof.json`，验后产品未变化。验证 Go1.27.1/Node26.8.2/Chrome154/Playwright1.57.0，官方 Core SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。

prepared 前提是一个新隔离 Node、合法 SSHcredential/trust/AgentDB/canonical service/API、当前真实 VLESS 身份及 Binding、A/B各1GiB、原成功 baseline Push 与明确 counter/contribution 历史输入。只隔离 systemctl/busctl/proot 服务管理命令，实际 Core 与 Agent/CLI/SSH均生产代码；不宣称宿主 systemd/Bootstrap/保全VM。官方完整出站只作为连接 probe，不放宽产品 VLESS outbound RAW+REALITY。Headers/客户端session生成/uplink分块/NoGRPC/节流/XMUX在入站只证明统一合法解析、保存和输出；其客户端 runtime 非本题新增入站服务器能力。ScStreamUpServerSecs 保真输出，实际时序只按官方适用 stream-up 消费；本 packet-up连接不宣称执行该时序。

唯一产品 PR、exact reviewed/merge、Worker accept/归档读回、Git head删除及完整资源映射/干净树正常回收只在 [#1859](https://github.com/wcyws/xui/issues/1859) 与 [tracking298](https://github.com/wcyws/xui/issues/298) 最终短包登记。完整 capability/runtime 已亲验，剩余尾项未借上述证明预写成功；PM assigned树保留给Supervisor。
