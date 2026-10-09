# 静态订阅文件整体导入 — #1982

## 目标、职责与版本

唯一产品 [#1982](https://github.com/wcyws/xui/issues/1982)，target `main`，产品分支 `codex/pm15-subscription-file-1982`；PM assigned `/work/xui/.worktrees/pm15-subscription-file-1982`，初始 clean `c7976ec87ac45657a2f49a2c7ae634caf2b450aa`。正式 integrating `PM15-1982` 直属稳定 `SUPERVISOR`；唯一正式 Worker `WORKER-PM15-1982` 直属该 PM，不使用辅助 agent，不另建 Issue、实现分支或第二产品 PR。Worker 使用 PM 分配的 detached tree，返回基于冻结提交的连续提交。

交付的是正常 Clients 下载一份可整体导入的静态订阅文件：同一 Client–Node 持久 Binding 中已有入站，在原 dialog 选择 raw/Base64；同次返回 preview 和下载 Blob；完整 Blob 直接进入固定原 v2rayN 批量入口，实际持久产生多个 Profile，其中导入的代表 VLESS 经原生成链/Xray 连接 marker。helper、脚本准备、解析成功或未核退出都不是交付。

本次新增格式的合同与必要证明唯一落点为本文件。完整 source/身份/限制/URI 合同仍只有 [static-links](static-links.md)，传输子集仍只有 [vless-transport-links](vless-transport-links.md)。#1978/#1980 已验比较及结果按版本复用，不冒用原 Role 实读、不重跑历史完整矩阵、不唤醒 accepted Role。原指派及路径审计在只读 `/work/xui/.local/supervisor-subscription-file-20261009/{assignment.md,reference-read.json,path-audit.json}`。

PM 负责冻结、shared current/catalog 单写、集成、返修、独立亲验、唯一产品合并和 Worker/资源收口。Worker 交完整实现与最小可运行材料，在本文件记录自己的实读和执行，交回后本文件的验收/生命周期由 PM 单写。`status/checkpoint` 不等于交付或审批；持续自动推进有效，paused=0，旧手动停派不适用本题。边界冲突沿 Worker→PM→Supervisor 原链处理。

## 完整格式、调用与错误合同

原 `POST /api/v1/subscriptions/export` 接受 `format: "raw" | "base64"`，不添加自动格式猜测。其余 DTO、合法 selection、source 默认、身份、限制和 HTTP 错误完整复用共享合同：默认 `applied` 原不可变 Frozen，显式 `saved_draft` 原编译并标 unapplied；非空同 Node、不同已选入站，显式 advertised/TLS，不复制认证或来源。

一次 F09 调原 F01 `BuildClientEndpoints(ctx, request)` 准备 source/当前事实，raw 分支原 F04；Base64 分支 F05 `ExportBase64(preparedEndpoints)` **调用原 F04 一次**，只包装 F04 完整 artifact，再交原 F08。F05 不读 source/数据库/观察、不逐行重渲染、不重编 applied、不请求另一个 raw HTTP。唯一新 active 边为 `C24-F09→C24-F05`，保既有 `F05→F04`；不加 `F05→F01`。

| 格式 | filename | media_type | content |
|---|---|---|---|
| raw | `xui-links.txt` | `text/plain; charset=utf-8` | 原 F04 URI 按选择顺序拼 LF，包含末 LF；原字节保持 |
| base64 | `xui-subscription-base64.txt` | `text/plain; charset=utf-8` | 原 F04 全部 content 的 UTF-8 字节，经 RFC4648 标准 alphabet/padding 编码为一段 ASCII；无 BOM、无折行、无外层末 LF |

完整例：原 raw content 为 `vless://example\nhysteria2://example\n`，Base64 content 为 `dmxlc3M6Ly9leGFtcGxlCmh5c3RlcmlhMjovL2V4YW1wbGUK`；解码逐字节等于原列表，末 LF 也在编码内。此例仅说明封装，不声明这些示例 URI 可连接。preview `rows` 保持原 URI、顺序、source/identity/Binding/B/A/runtime/reasons，不将 URI 替换成 Base64；UUID/HY2Auth、百分号、Unicode、label、final patch 均不改。

任一 row blocked/unsupported 时 F04 原 `artifact=null`，F05 原样保 rows/null；不能编码空值成成功文件，不能 partial。F01/F04 mandatory error 时保原 cause、零结果，HTTP 保原 400/404/500/503 及 source blocked/unsupported 200/诊断语义，不添加兜底、重试或特殊格式错误链。F05 不新增理论性校验或空 selection 业务行为，原 dispatcher 已负责合法输入。

UI 增加 `Export format` select，选项 `Raw links`、`Base64 subscription file`，默认 raw，沿原输入失效机制管理 format。保原 `Export static links`、`Static links export`、`Preview static links` 和 raw 下载按钮；下载按钮显示当前 artifact 的确切文件名。format 变化清旧结果/下载并递增原 request token；迟到旧格式不能覆盖新格式，原 source/输入/Client/Node/Binding Save 失效保持。只 `new Blob([artifact.content], {type: artifact.media_type})`，不在前端编码或再 POST。说明 Base64 是文件编码，额外信任仍由客户端另供。

导出只读：不初始化/保存、写 revision/Task/Push/reset、账本、快照，不新增 cache/source/DB。没有公开订阅 URL/token/server、远端刷新、all-clients/ZIP、多 Node、client JSON、Template/Relay/完整 VLESS 出站。原 unknown 不冒充执行，来源冲突/当前身份变化/限制差异的诊断及原 raw/transport 子集保持。

## 本人 Reference 与 consumer 边界

PM 已实际核 shared 3x-ui/Xray checkout clean/HEAD，并读取本次包装与固定 consumer 的适用正文；文件 hash/范围在 PM assigned `.local/subscription-file-import/reference-read.json`。原 Supervisor/Reviewer 记录仅定位，不能作为 Worker 本人实读。

| 固定来源 | 本次适用原调用 | 采用与拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/sub/controller.go:448–507`，逐 URI 加 LF，完整列表 `base64.StdEncoding.EncodeToString` | 只采用完整列表编码；拒绝公网路由/统计头/记录回写/自动格式 |
| v2rayN7.25.4 `7d6a967c18c697f28dc6917122ed3a4993fcf336` | `ConfigHandler.AddBatchServers` 2037–2135、common 1627–1704；原 Fmt、协议 Add、SQLite InsertAll/SaveConfig、AppManager.InitApp/ProfileItems、SqliteHelper/ProfileItem | 整份下载原文本直接 `AddBatchServers(config, text, "", false)`；原流程解码/解析/分配 ID/持久保存。harness 不预解码导入、不手造或手写 Profile、不改原客户端 |
| 同固定 v2rayN | VLESSFmt、BaseFmt query 一次 decode、Hysteria2Fmt、ConfigHandler 协议 Add、CoreConfigContextBuilder、CoreConfigV2rayService/V2rayOutboundService | 从真实导入 readback 的 VLESS Profile 用原 ContextBuilder/Generator，不手造 outbound；如实核原字段转换 |
| Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | 原 VLESS/TLS/final patch 范围取共享已验合同；实际运行固定 binary | 代表性连接证明新导入结果可用，不再做历史两 P0/三 transport/部署全矩阵 |

原 v2rayN 批量路径会 `TrimEx` HY2 auth/PSK 等字段、清 HY2 ALPN；HY2 URI 带 pin 时原 consumer 转 `AllowInsecure=true`。这些限制不能靠 Base64 修复，不 trim/rewrite 原 source 迁就客户端。正向 HY2 fixture 使用无首尾空白的原 auth/PSK，保内部空格、保留字符和 Unicode；其 ALPN/pin 原值在文件里保真，readback 对原转换分别披露。原 #1978 官方 HY2 消费首尾空白与 pin/CA 比较仍有效，不宣称此固定 v2rayN 保全部 HY2 字段或已做 HY2 网络证明。VLESS 原 TrimEx 不可保值的 transport 输入仍精准 unsupported，gRPC 客户端本地调优、XHTTP extra 优先级仍取 #1980。

私有 CA 必须另给 Xray `SSL_CERT_FILE`；URI/Base64 没有建立信任。原 proof 的 proot 仅隔离 Agent canonical config/unit 路径，native service-command bridge 控制实际 Core/proc/API；不称 host systemd/Bootstrap 证明。真实 normal Controller/DB/embedded SPA/Push/SSH/SFTP/CLI/UDS/Agent/生成/Xray/marker 均须执行并核退出。

## 单写路径与文档责任

Worker 仅可写以下 **13 个精确 tracked 路径**，不能扩整目录：

```text
internal/controller/export/static.go
internal/controller/export/endpoints.go
internal/controller/export/base64.go
internal/controller/export/base64_test.go
internal/controller/export/static_integration_test.go
internal/controller/httpapi/export/static_test.go
web/src/api/types.ts
web/src/api/restApiClient.ts
web/src/features/export/SubscriptionExportDialog.tsx
web/src/features/export/SubscriptionExportDialog.test.tsx
tools/static-links-proof/prepare.go
tools/static-links-proof/run.mjs
docs/pm/PM15/workers/subscription-file-import.md
```

`endpoints.go` **只改 validateRequest 合法 format 条件**，F01 source/事实组合其余行为不变。`restApiClient.ts` **只在 isStaticExportResult 的 artifact.filename 条件接受原 xui-links.txt 或冻结 xui-subscription-base64.txt**；其余 rows、媒体、content、envelope、null、error 和单 fetch 语义不变，不扩 API/test 目录，不增加编码、来源或校验机制。该第13条 Worker/第26条产品路径由 Supervisor decision985 窄扩授权，更新的原 assignment SHA256 为 `4100605d0ad724c52614688a76c74d4e1d6042bd696f899c7054109eea305f6f`。原 raw filename 条件真实漏接本次能力，修补不改变新业务目标或授权业务删除；PM 发布本合同精确提交，Worker 实际 fetch/读取/集成回执后才能写该路径。

Go DTO、provider、renderer及正常 root/HTTP handler 不另扩。preserve 原 raw/transport runner 入口；新增本次 mode 共用原准备/正常启动，不复制来源或另造证明平台。业务/fallback/兼容代码删除未授权，确需删除先报告作用/原因/影响，PM 沿原链处理。

PM 单写其余 **13 个精确路径**：PM15 README/PLAN/REFERENCE_NOTES/static-links；PM16 README/WEB；core STATUS/ARCHITECTURE/DELIVERY_STAGES；catalog API_COMMANDS/active_function_ownership.csv/FUNCTION_CONTRACTS/active_call_edges.csv，完整名单取原 assignment/path-audit。只替换当前 raw-only/Base64 planned 与本次接线；保原有效行为及 accepted 证明，不预写 merge/archive。Worker 给这些文件的具体缺口位置，不自行改。

catalog 保 534 Functions/permanent owner/points/signatures/其他字段，F04 row 不动；六行字段按原 assignment 精确子集修改，F01 仅 input format/共享指向，MD/CSV 同文，边仅 F09→F05。STATUS 保全段全保，#1498/c002/PM17 refs/old-stack/shared Reference/历史 accepted 消息资源不动。路径外必要文件先给精确用途和影响申请窄扩。

执行 [DELIVERY 文档三步](../../../core/DELIVERY.md#文档与完成责任)：修改前完整读适用正文/引用/唯一落点，原位替换失效内容保有效合同与原证明，交付前完整检查最终适用正文/调用/引用。当前合同由 PM 冻结提交通过原分支发布，Worker 必须在自己的实际 detached tree 读取该版本并回 receipt，不使用共享可写副本。

## 可运行材料与 PM 亲验路径

所有 PM/Worker 运行材料只在各自 assigned `.local/subscription-file-import/`，normal ignored build 仅自身树。复用 `tools/static-links-proof/prepare.go` 与 `run.mjs` 的 normal 同库/root/Push/agent 链，新增 `file-deps`、`file-test-ui`、`file-proof`（按必要性可用 file-prepare/request/browser/consumer 内部入口），不改变 accepted mode。

冻结新 literal：Node `subscription-file-node-1982`，Client `subscription-file-client-1982`，stat `subscription-file-stat-1982`；UUID `33333333-3333-4333-8333-333333333333`；HY2Auth `file:%41:@/?#+ 空格/用户`；Salamander PSK `file-psk:%41+ 空格/用户`。Node alias `Subscription %41+ 用户`；入站 ID `vless-file-1982`/`hy2-file-1982`，tag `a-vless-file`/`b-hy2-file`。VLESS typed port 23081 经原 final patch 成 23082，RAW/TLS/vision/ALPN `http/1.1`；HY2 23182/h3/Salamander；显式 host 127.0.0.1/SNI `subscription-file-1982.xui.test`，新私有 CA 和 leaf pin 独立派生。SSH 21882、HTTP 21982、Xray API 23282、marker 23382、consumer SOCKS 23482；marker `xui-subscription-file-proof-1982`，URL `http://127.0.0.1:23382/marker`。启动前核自己的端口/UDS 可用；Worker 与 PM proof 顺序跑，不共用运行实例或旧产物。

Worker 首轮 `.local/subscription-file-import/p1` 在真实 Base64 HTTP 响应后因原 REST filename 条件被拒而退出1，未进入完整导入/marker成功；原失败日志和已清理端口/进程证据保留。获准窄扩后用全新 `.local/subscription-file-import/p1b` 重跑，不复用 p1 的响应或产物作成功。PM **独立亲跑**在自己的全新 `.local/subscription-file-import/p2`，命令：

```sh
node tools/static-links-proof/run.mjs file-deps
node tools/static-links-proof/run.mjs file-test-ui
node tools/static-links-proof/run.mjs file-proof .local/subscription-file-import/p2 http://127.0.0.1:21982
```

PM 先读全部 diff/literal/runner 和真实 provider/consumer，核源码 hash，与固定归档未改，再复用 Worker 材料亲跑，不能只接其报告。最小有辨识力 Go dispatcher/编码/null/error/HTTP 格式及 UI format 迟到/失效/同 Blob 回归；TypeScript/build 按实际变化。source/身份/限制及历史 raw/transport 全矩阵不重复。

必要新证据分别保存并断言：

1. 正常 Clients 原 dialog 选择 Base64、同一次 POST request/response/rows、真实 Blob；独立解码字节等于该次 rows URI 顺序加末 LF，literal auth/label/final 字段完整；raw 与 format 失效/迟到、blocked/unsupported/null、mandatory 零结果做最小相关检查。
2. **完整 Blob 原文本**直接进原 `AddBatchServers`，原 `InitApp`/Config/SQLite 数据目录，返回真实导入数为 2；真实 `ProfileItem` 持久 readback 数量、端点、认证、label、VLESS 参数/HY2 可保字段以及原 ALPN/pin 转换。原方法自己分配真实 ID/写 SQLite/SaveConfig。保存完整 input hash/SQLite/config/readback；在导入 process 自然退出后核数据库，不能内存结果冒充持久。
3. 从该 readback 的 VLESS 原 Profile 走原 ContextBuilder/Generator，固定 Xray26.7.28 真实运行，经 SOCKS 请求 marker，核内容/退出及生成 config 中源 UUID/final port/flow/TLS/SNI/ALPN/pin。私有 CA 额外信任与隔离范围明确。
4. 复用现 trace 自然获得本次导出 HTTP goroutine/stack 零写、生产 poll 独立写；不开第二证明实验室。记录 fresh ports/进程清理与 runner 退出 0；不把准备、decode、import、marker 互相替代。

## Worker 启动、报告与完成

创建前 PM 已判断：产品接线薄，但整份 Blob/原批量 SQLite 与原生成/Xray 证明材料需同一 Worker 连通，选 `gpt-6.1-sol/xhigh`，never/full；不拆消费者旁包或辅助 agent。真实 thread/turn/assigned/配置只能由 create/result 与 Worker 首次核验填执行证据，不预造。Worker route 为本文件，从实际 docs/README 唯一链进来，完整读本合同、shared static/transport、七 catalog/API、直接 provider/consumer、适用 PRODUCT/ARCHITECTURE/Reference 和通信返回正文；Worker 不管理 Zcode。

统一入口 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，RPC 用 `/work/xui/.local/role-mailbox/venv/bin/python`。capi 自有 HOME/CODEX_HOME/认证/socket；首次 fresh 核非空 thread/turn、实际 model/effort/never/full、自己的分页持久列表、detached/HEAD/Issue/路径和取得合同版本，向 **PM15-1982** `report --kind status`：来源理解、已交证明边界、剩余、本人允许写入、下一授权动作。只向 PM 报告，不能查询上级控制链。

集成链首次真正连通后 `checkpoint` 给真实最小证据并继续，无阻塞不等审批。遇具体缺口/范围冲突沿原链，不自行扩大；按 DELIVERY 管理周期及压缩自查，安全交回仍续同任务原链。完成后 commit 连续成果/完整任务执行/可复跑材料，实际检查 clean/no在途进程，`delivered` 后立即自然简短 final，真实 completed/error=null/无待消费续跑输入由 PM 独立核。不预写 accepted/archive；PM 返修用原 Worker/Issue/分支/PR，不另创建实现者。

PM 自己已在规划自然节点分别查四个 Zcode execution/return 标签，均为空；本结果接线/文件/批量持久/连接共享一次结果，拆冻合同/验收不更省，故不拆旁包；旧 #292 非依赖。后续返回自然节点按当前协议核。

## 执行与验收

WORKER-PM15-1982 本人在 assigned detached clean `92b9d01087d2ca2f13b99ead90c19385d5f61c6a` 开始；完整合同 SHA256 `c0e042de7e64966beb5f98fa0f63ffb0765f22f00d88d21bef59bb8096448ecb`。本人非空持久 thread `01a11ffa-96c6-7e42-9390-ec1fcca55bb3`、turn `01a11ffa-97ab-76c0-b14e-0717992e75a3` 的实际 `gpt-6.1-sol/xhigh/never/full` 由原 turn_context 与 status/live 核实，capi 自有 HOME/CODEX_HOME/socket，分页持久列表找到本人。daemon 全局默认与本 turn 显式配置区分，不据默认冒报。原始回执在本人 `.local/subscription-file-import/startup.json`、`thread-read.json`、`turns.json`、`persistent-list.json`。

本人从 assigned README 唯一链完整读 USER_REQUIREMENTS/DELIVERY、本任务与 shared static/transport 合同、七 catalog 源/镜像/API和直接边、适用 PRODUCT/ARCHITECTURE、WORKFLOW 创建/通信/返回；原 Supervisor assignment/reference-read/path-audit只作核边界，#1978/#1980有效证明按版本复用、不唤醒或重跑原矩阵。Reference 本人实读和 hash 在 `.local/subscription-file-import/reference-read.json`：3x-ui原完整列表编码；固定原 v2rayN AddBatchServers/common、Fmt/协议 Add、真实ID/SQLite/SaveConfig、InitApp/ProfileItems、ContextBuilder/Generator及字段转换。采用原完整列表包装/真实批量导入；拒绝公开服务、自动格式和源字段重写。shared Xray/3x-ui HEAD clean与冻结一致。

PM纯文档 `88f04e0238dcb230d4bdceb5b700df93033cfd35` 实际 fetch并 cherry-pick 为 `38b30e4d`，本人完整读 PM16 current/WEB API与static段、API C02-F55、core static正文并 handled/receipt。此导入只含 PM 六个文档路径，无本人越权改单写；原冻结业务合同/12路径/literal不变，PM不重复cherry-pick该导入。新实现继续基于此 detached 链返回连续提交。

首次实现提交 `1a168db641e3c319cb76316dcb2926875e436d31` 含原 dispatcher/F05包装、UI格式、最小回归及新file runner；Go两个适用包、UI回归和TypeScript通过，normal build通过。首次全新 `.local/subscription-file-import/p1` 实跑 **退出1**：原Push成功（Task `41a127c2310dc41f129185562ea1a7d6`、revision `1f7d33f059353af21125df7a706c526f`），HTTP完整Base64/literal断言通过，但原REST consumer只接受raw filename，把Base64响应判为 `fetch/invalid_response`，浏览器等待URI超时。该次没有Blob/批量导入/marker或最终trace成功证据；原日志和失败事实在 `p1.log`、`p1-failure.json`、`p1/request.log`，本人端口与进程已停净，不预解码旧HTTP冒充批量成功。

具体必要路径缺口为 `web/src/api/restApiClient.ts` 的 `isStaticExportResult` artifact filename predicate（原877行），仅接受合同两个确切filename，其余校验/解析/错误链保留。Worker原decision984已向PM申请，PM原request985确认并沿原链申请窄扩；获准前本人未写该文件，不申请额外test路径。Supervisor decision985窄扩授权由PM `b4cc6887` 实际fetch/cherry-pick为 `cd05c2c9`，README冲突采用PM发布原完整文件，其余执行保留；本人完整读更新原assignment/path-audit及task授权/亲验正文，assignment SHA256 `4100605d0ad724c52614688a76c74d4e1d6042bd696f899c7054109eea305f6f`、audit `8060c844ff15ffdec19efbe6146177789d18d6be383074984fc86d77bc29f9da`、取版task `50bd36dfb6e5027a56a8a417cbdfc0627b79ee1f83946d5ec4015b4a52cc51d3`。handled/receipt989后才补上述单predicate；PM不重复集成文档副本，未取等价实现203ad0bc。

独立原consumer构建退出0、0警告/0错误，固定归档431个原文件逐字节核未改；独立构建只证明材料可构建。`60b2ecb6` 在允许runner内增加源码前后hash、实际SQLite/Config文件与hash、Binding/Frozen/Task持久readback、端口前后核验；`6019d76edcfe1b21a66c9ea6e54a5e578fdf6d69` 只修已授权REST predicate及本执行记录。新 `p1b` 以下实际成功与原失败p1分别保留。

本人全新 `.local/subscription-file-import/p1b` 在 clean `6019d76e` 实际运行，宿主session `88193` 核 **退出0**，非脚本准备或未核退出。材料/日志只在本人题内目录；正常 ignored build只在本人树。关键证据：

| 实际链路与结果 | 本人 `.local/subscription-file-import/` 证据 |
|---|---|
| 正常14 migrations/原provider持久Binding与Draft、原Push/SSH/SFTP/CLI/UDS/Agent应用；Task `8e6fab69e7b44c19b634ba0e409869c6` succeeded，revision `5abe61088da3ec79b7480cd6f6b1c23b`；typed23081/final23082、两个入站源身份/限制/observed_allow完整 | `p1b.log`，`p1b/{literal-input,push-result,persistent-source-readback,response-raw,before-applied-response}.json`；应用前blocked/null保持 |
| 原Clients默认raw→Base64，**一次**POST同次预览与真实Blob；948 ASCII字节无外层LF，SHA256 `395b896fe403fb96cdce3805ec0b222a922ace406c7fecb0ae20618387c84147`；独立解码711 UTF8字节等于同次两个URI顺序加末LF，literal auth/PSK/Unicode/label/final字段保持；format/source/Binding Save失效 | `p1b/browser-{request,response,preview,proof}.json`、`p1b/browser-subscription.txt`、`p1b/artifact-sha256.json`；`decoded-for-verification.txt`仅核字节，**不作为导入input** |
| 原完整Blob文本直接 `ConfigHandler.AddBatchServers(config,text,"",false)`，原InitApp/Config/SQLite，真实返回2；导入进程自然退出后SQLite readback两条真实Profile：VLESS ID `5241294692594808762`、HY2 ID `5671205410074967103`，原客户端自行分配/InsertAll/SaveConfig | `p1b/v2rayN-{import,persistence,sqlite-readback}.json`；`p1b/v2rayn-data/v2rayN/guiConfigs/{guiNDB.db,guiNConfig.json}`，分别69632/4789字节及hash保存 |
| 另一进程从同实际数据库ProfileItems读取持久VLESS，原ContextBuilder/Generator生成，固定Xray26.7.28用独立私有CA连接真实SOCKS marker；生成UUID/23082/vision/TLS/SNI/http1.1/pin与输入一致 | `p1b/v2rayN-{persisted-profiles,local-config,config}.json`、`p1b/v2rayN-xray.log`、`p1b/v2rayN-marker.txt`，内容 `xui-subscription-file-proof-1982`；`consumer-results.json` |
| 固定v2rayN归档全部431原文件前后逐字节/hash未改；没有手造source/Profile/outbound。原HY2内部literal保持，ALPN h3→空、pin→AllowInsecure=true、TrimEx限制如实披露；未新增HY2网络声称 | `p1b/original-consumer-{before,after}.json`，`p1b/consumer-results.json`；私有CA/proot范围仍取上文 |
| 本次3次export stack及HTTPgoroutine均**零写**，原生产poll2次独立写；runner退出0后本人进程为空，七TCP及HY2UDP端口实际bind核释放 | `p1b/db-trace.jsonl`、`p1b/db-trace-summary.json`、`p1b.ports-before.json`、`p1b/ports-released.json`、`p1b/runner-result.json` |

必要验证实际通过：`go test ./internal/controller/export ./internal/controller/httpapi/export -count=1`（完整列表/一次原source、blocked/unsupported null、mandatory零结果/cause、HTTP格式），`node tools/static-links-proof/run.mjs file-test-ui`（默认raw、format双向迟到隔离/同Blob/原输入与Save失效），`npm --prefix web run typecheck`；p1b真实normal build再次包含最新REST的TypeScript/Vite/controller/CLI/Agent构建，原consumer构建0警告/0错误并实际导入/生成自然退出0。各日志在 `go-tests.log`、`ui-tests.log`、`typecheck.log`、`p1b.log`；未重跑accepted历史矩阵。首次真实部分链checkpoint983和完整链checkpoint990边界准确，最终路径/文档/clean/进程核验随交付短包返回。

文档唯一新增格式/执行落点仍本任务，最终适用全文/引用/调用/原限制均由Worker核；只写授权13路径，PM纯文档取版分清origin/本地副本。此为Worker实证交付，PM自己的全新p2独立亲验与accept/产品生命周期尚由PM决定；其余current/catalog由PM单写，不预写merge/archive或代PM验收。


## PM 独立亲验与交付

PM15-1982 实际集成完整 Worker 连续实现：`1a168db6→203ad0bc`、`60b2ecb6→adaa4148`、`6019d76e→8d0ce9b3`、最终执行文档 `07ef3e48→63a173dc`；PM 自有文档 `88f04e02/b4cc6887` 的 Worker 副本 `38b30e4d/cd05c2c9` 不重复导入。独立审完整差异、原 F01/provider/URI/dispatcher/REST/UI 与原批量 consumer/持久/生成调用；补丁严格26产品/13Worker路径，endpoints仅format条件、REST仅两个冻结filename。原534 Functions/permanent owner、F04整行/其余字段、唯一新F09→F05边、STATUS全部保全段及shared/accepted资源保持。

本人在 clean `8d0ce9b327e35010cfe44f7f7d71cf7999774c61`、全新 assigned `.local/subscription-file-import/p2` 运行冻结的 `file-proof`，宿主session **57803实际退出0**（UTC 2026-10-09 09:42:10开始）。独立源码/依赖、数据库、私有CA、Node/Core/浏览器/导入进程全部与Worker分开；后续只更新文档，不重跑未变产品。原始材料/日志在本题 `p2/`、`pm-proof.log`，本人逐项核验短包 `pm-capability-evidence.json`，不是接收Worker报告作本人证明。

| 实际亲验结果 | PM assigned `.local/subscription-file-import/` 原始证据 |
|---|---|
| 正常14 migrations/持久Client–Node Binding/Draft，原Push→SSH/SFTP/CLI/UDS/Agent/Core/限制应用成功；Task `ffed590fdc5ee292e6e171d5bac8b573`，revision `7743422d7270457fdb70bc46b9365a64`、DraftVersion3与LastApplied/原Frozen/Node receipt一致 | `p2/{literal-input,push-result,persistent-source-readback}.json`；应用前source=null/artifact=null在`before-applied-response.json` |
| 原Clients默认raw→Base64；一次页面POST同次两原URI preview/Blob948 ASCII字节，hash `a519aa313288321b68a4311d89ec0f7370b6d5854d891d2ffef5291f975e6de7`；独立解码711 UTF8字节恰为两URI原顺序及末LF，无外层BOM/折行/LF | `p2/browser-{request,response,preview,proof}.json`、`browser-subscription.txt`、`artifact-sha256.json`；仅核字节的`decoded-for-verification.txt`不送导入 |
| 整份真实Blob原文本直接原 `AddBatchServers(config,text,"",false)`，原InitApp/Config/InsertAll/SaveConfig返回2；导入进程自然退出后直接SQLite核两真实Profile，第二进程原ProfileItems从同数据库再读 | `p2/v2rayN-{import,persistence,sqlite-readback,persisted-profiles}.json`和`v2rayn-data/v2rayN/guiConfigs/{guiNDB.db,guiNConfig.json}`；VLESS ID `5494876186504540929`、HY2 ID `5305096402122929535` |
| 两Profile完整可保字段与原URI/literal对应：endpoint/认证/label/SNI/pin，VLESS原UUID、final23082、RAW/TLS/vision/http1.1/chrome，HY2原auth/Salamander内部保留字符、空格及Unicode；原ALPN h3→空、pin→AllowInsecure=true单独披露 | 原数据库readback/`consumer-results.json`；没有改source/URI迁就TrimEx，未新增HY2网络证明 |
| 持久导入VLESS原ContextBuilder/Generator输出，固定Xray26.7.28/真实SOCKS访问marker `xui-subscription-file-proof-1982`；UUID/23082/flow/TLS/SNI/ALPN/pin逐项匹配；新leaf DER SHA256 `7d368fd9b820668b1636a6ac39ae680b07b6035d109ec8b0693eaa8c69539299`独立核得 | `p2/v2rayN-{local-config,config}.json`、`v2rayN-xray.log`、`v2rayN-marker.txt`、`proof-ca.crt`；私有CA通过SSL_CERT_FILE另供 |
| 固定v2rayN全部431原归档文件前后逐字/hash未改；三export请求stack/HTTPgoroutine均零写，原poll两次独立写；全链实际退出0后无fixture进程、七TCP/HY2UDP重新bind成功 | `p2/original-consumer-{before,after}.json`、`db-trace.jsonl`、`db-trace-summary.json`、`ports-released.json`，`pm-capability-evidence.json` |

本人相关Go两个包、原format组件最小回归均实际退出0，日志 `pm-go.log`/`pm-ui.log`；原F01一次source/observation、完整列表/null/mandatory零结果/cause、HTTP格式和默认raw/格式双向迟到/原Save输入失效均有辨识力断言。最新REST由正常p2 TypeScript/Vite/Controller/CLI/Agent构建与真实浏览器响应核；原consumer构建0warnings/errors，import/generate进程分别自然退出0。补充实际REST模块回放原p2响应及raw/null/error：两冻结filename接受、未知filename/错误rows/media/content/envelope/JSON拒绝、原backend/network cause和单fetch保持，`pm-rest-check.json/log`明确fetch模拟。该回放首轮exit1仅因harness误以普通JSON number比原lossless-json对象，改为原lossless stringify线值比较后exit0，未改产品；`pm-rest-check-first-failure.log`保留。Worker p1原exit1/已清理证据也保留，不冒称先前成功、不重跑#1978/#1980 accepted历史矩阵。

Worker delivered991的必要61份原始失败/成功日志、request/response/Blob、真实SQLite/Config、Profile readback/marker/trace、Reference hashes、取版/最终task与交付短包已逐字复制到PM本题 `worker-return-evidence/`（375949bytes），manifest保原路径/新路径/hash及Worker07ef3e48。保留p1真实exit1和已清理证据，不备份整树、可重建SDK/下载/二进制或原认证；Worker树回收前先保这些必要材料，PM独立p2仍是验收依据。

本题返回自然节点本人fresh核四个Zcode execution/return标签仍为空，保单个完整结果，旧#292不作依赖。唯一产品/Issue、Worker completed/error=null/无排队输入、accept/精确归档及必要证据迁移/Git回收的最终事实由原Issue与PM交付包记录；本节已核能力，未预写未来merge/archive。PM自身clean assigned树/分支留Supervisor。
