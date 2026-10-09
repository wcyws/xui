# VLESS WS/gRPC/XHTTP 静态链接与真实消费 — #1980

[PM15 current](../README.md) · [唯一产品 Issue](https://github.com/wcyws/xui/issues/1980)

## 目标、责任与资源

正常 Clients 的同一次静态导出，为 VLESS WebSocket、gRPC、XHTTP 各产生至少一份可连接配置；真下载文件经固定 v2rayN 的原 Resolve → AppManager.InitApp/真实 Config → CoreConfigContextBuilder.Build → CoreConfigV2rayService.GenerateClientConfigContent → Xray，分别访问真实 marker。交付实现、可运行材料与必要文档；formatter 或解析成功不构成完成。

唯一 integrating `PM15-1980` 直属 `SUPERVISOR`；唯一正式 `WORKER-PM15-1980` 直属本 PM，无辅助 agent。PM assigned `/work/xui/.worktrees/pm15-vless-transport-links-1980`，唯一 branch `codex/pm15-vless-transport-links-1980`，clean 产品基线 `9dd223897063516d2357e4d6e5af9601f2cfed70`。Worker assigned `/work/xui/.worktrees/worker-pm15-vless-transport-links-1980`，detached 于含本合同的冻结提交，返回连续提交供 PM 集成；使用原 Issue/唯一产品 PR。

Worker 初始 `gpt-6.1-sol/xhigh`、never/full：字段合同已由 PM 定向核定，但有效 extra 优先级、真实消费者生成与正常 Push/浏览器整链需同时保持，故在允许范围升至 xhigh。使用本人 capi 的 HOME/CODEX_HOME/认证，不复制账号，不切换或重启 daemon。真实创建、非空 thread/turn、配置、持久列表及 Git 回执写本人 `.local/vless-transport-links-1980/startup.json`；只有原请求已 materialize 才报告创建完成。

Worker 从实际 assigned 的 `docs/README.md` → USER_REQUIREMENTS → DELIVERY → 本完整任务 route 启动，再读 PM15 current、原 static-links 的完整共享行为合同、PRODUCT 定义/P0/高级身份/保存应用/两层限制/非目标、ARCHITECTURE 总体/代码原则/依赖方向、CONFIG_FIELDS transport/security/VLESS 身份、catalog 导航及 C02-F55/C24-F01/F02/F04/F08/F09/C29-F15 完整行与直接调用边。直接 provider/consumer 只定位本链 source/endpoints/static/HTTP/app、Clients/dialog、prepare/runner 与下列 Reference；原其他任务/历史证据按需，旧 lifecycle 不能覆盖 current。首核后用 status 给来源理解、已交复用、剩余与安排。

指令、回执与摘要统一 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`。RPC 用 `/work/xui/.local/role-mailbox/venv/bin/python`。Worker 只向 `PM15-1980` report；PM 只向 `SUPERVISOR` report，按稳定 Role 通信。完整自动推进与自动交接授权已恢复，#1978 的历史手动暂停不约束本题；current 唯一见 DELIVERY/STATUS。

本题 renderer/consumer/证明共享一条结果链，不适合拆 Zcode 旁包；旧 #292 Reserve 不是依赖，空队列不造工作。保持 STATUS 的全部指定保全资源、shared `/work/xui`、Reference、旧 accepted Role/worktree/ref/bundle；它们只读。新任务材料仅放本人 assigned `.local/vless-transport-links-1980/`；通常 ignored build 产物只在本人树生成。

## 单写范围

Worker 可写：

- `internal/controller/export/vless.go`
- `internal/controller/export/vless_transport.go`（确需时新建）
- `internal/controller/export/vless_transport_test.go`（新建）
- `internal/controller/export/static_integration_test.go`
- `web/src/features/export/SubscriptionExportDialog.tsx`
- `web/src/features/export/SubscriptionExportDialog.test.tsx`
- `tools/static-links-proof/prepare.go`
- `tools/static-links-proof/run.mjs`
- 本任务文件：保持冻结合同，写实际修改、Reference 实读、固定 head、运行方法、最小结果和精确文档缺口；交回后由 PM 单写验收与收口。

不必为凑变更修改全部路径。未列新 tracked 路径，先给 PM 精确必要性。PM 单写 README/PLAN/REFERENCE_NOTES、原 static-links 共享合同的指向/历史界、PM16 current/API、STATUS/ARCHITECTURE/DELIVERY_STAGES、当前用户要求/原文索引、指定原文新文件和授权 catalog 字段，全部与产品同 PR。永久 owner、534 Function、签名/DTO/调用边不变。

Compiler、Node/Agent Apply、typed schema/renderer、身份库、账本、source/provider/HTTP/root、Base64/client JSON/all-clients 均保持原合同；不加缓存、第二生成路径、事务或兜底。业务/fallback/兼容代码删除没有本题授权，先沿 Role 链说明作用、原因、影响。

## 复用的共享合同

完整共享合同只有 [static-links](static-links.md)：请求/返回 DTO、applied/saved_draft、原 Frozen 最终认证与当前身份分离、Binding/B/A/独立 Node runtime、blocked/unsupported/unknown、一次准备/生成、HTTP/root/Clients/same-artifact、只读和私有 CA 边界。原 Reviewer/static raw 回执是已交来源，不冒用为本人 Reference 实读。

本题只替换其“VLESS RAW 之外 unsupported”的能力边界。仍从 patch 后所选 `Compiled.Config/JSON` 的最终 inbound/member/stream 取认证与参数；显式 advertised/TLS、源 UUID、decryption 恰 `none` → `encryption=none`、原 TLS/REALITY/pin 规则不变。RAW/HY2 原实现及其他 unsupported 留原语义。flow 空值可用三 transport；`xtls-rprx-vision` 仍只支持 RAW TLS/REALITY，新 transport 非空 flow 精准 unsupported，不能改身份/清 flow 造成功。

query/userinfo/fragment 分别 RFC3986 编码，一次 decode 保留字面 `%41`、`+`、空格和 Unicode；禁止 TrimSpace 后输出。v2rayN 的 `TrimEx` 是 string.Trim：会改变有效 host/path/authority/serviceName/mode 的首尾空白时，对原字段给 unsupported；内部空白/百分号应保真。空 path 的两端 Core 默认 `/` 可省略，空 mode 用其真实默认，不能把未知 network/mode 回退 RAW/auto。失败行保精准 `compiled.inbounds[index]...` 路径，任一失败使整个 artifact 为 null，保原选择顺序。

## 固定 transport 表达

有效 network 按 Xray `StreamConfig.Build`：存在 method 时优先，否则 network；识别 RAW/tcp、ws/websocket、grpc、xhttp/splithttp 的真实别名。配置优先级亦按原 Core：RAWSettings 优先 TCPSettings，XHTTPSettings 优先 SplitHTTPSettings；不能读 Draft typed 值覆盖 final patch。

| 最终 transport | URI 与必需参数 | 有意的方向界与 unsupported |
|---|---|---|
| WS/websocket | `type=ws`；最终 path；独立 host 优先，缺时取 Core 实际消费的 headers.Host；TLS/none | Host header 仅作 Core 的 host 来源；其他非空 headers URI 无完整表示，精准 unsupported。acceptProxyProtocol=true 要求对端 PROXY 协议，unsupported。heartbeatPeriod 是服务器本地探测，不要求客户端相等。WS+REALITY 原 Core 不支持，精准 security 路径。 |
| gRPC | `type=grpc`；serviceName；authority；multiMode=true → mode=multi，否则 gun（Core 两服务均注册） | serviceName 必须原值；authority 是客户端 authority 意图，保留而不当 server 身份。idle_timeout/health_check_timeout/permit_without_stream/initial_windows_size/user_agent 是本地调优；固定 v2rayN 使用真实 Config.GrpcItem/CoreBasicItem，不把 server 本地值复制或要求相等。未知非空字段仍 unsupported。 |
| XHTTP/splithttp | `type=xhttp`；最终外层 host/path/mode；下列公开高级字段进入 JSON `extra`，原数值/false/0/字符串保真 | 有效 mode 仅固定 Core 与 v2rayN 同时支持的 auto/packet-up/stream-up/stream-one（空默认 auto）。有效 headers、downloadSettings、递归 extra、其他未知非空字段不在本子集，精准 unsupported；不输出下载流/私钥/完整 StreamSettings。 |

XHTTP **不是外层与 extra 合并**：原 `SplitHTTPConfig.Build` 在 extra 非 nil 时解码全新配置，用它替换外层高级字段，随后只用外层 host/path/mode 覆盖。`extra={}`/null 因而有效高级字段均为默认；被它遮蔽的外层字段不输出、不阻塞。无 extra 时直接取外层高级字段。有效 extra 中 host/path/mode 被 Core 忽略，本题也只保外层；只处理这一层，不能递归拼接。类型/模式无法被固定消费链表达时给该有效源字段的 unsupported。

可表达公开高级字段为 Core 同名字段：`xPaddingBytes, xPaddingObfsMode, xPaddingKey, xPaddingHeader, xPaddingPlacement, xPaddingMethod, uplinkHTTPMethod, sessionIDPlacement, sessionIDKey, sessionIDTable, sessionIDLength, seqPlacement, seqKey, uplinkDataPlacement, uplinkDataKey, uplinkChunkSize, noGRPCHeader, noSSEHeader, scMaxEachPostBytes, scMinPostsIntervalMs, scMaxBufferedPosts, scStreamUpServerSecs, serverMaxHeaderBytes`；`xmux` 仅 `maxConcurrency, maxConnections, cMaxReuseTimes, hMaxRequestTimes, hMaxReusableSecs, hKeepAlivePeriod`。这些本地调优字段可保留公开表达，不称客户端与服务器必须数值相等。range 按 Core 的整数/范围字符串表达，JSON 使用原 lossless 解码，不把 int64 转 float64。TLS/REALITY 的全部原安全界继续复用。

## 本人 Reference 依据

PM 已实际核 shared checkout clean/HEAD，并读本轮相关源码；原共享实读包只作定位，完整新回执在 PM `.local/vless-transport-links-1980/reference-read.json`。Worker 也实际阅读下列相关正文，记录自己的文件 hash/范围、采用/拒绝原因；不抄 PM/Reviewer 实读声明。

- Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/transport_internet.go`、`transport_method.go` 的 WS/GRPC/SplitHTTP/XMUX 与 extra Build；`transport/internet/{websocket,grpc,splithttp}/{config,hub,dialer}.go` 适用 server/client 正文，区分本地调优与协议约束。
- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/lib/xray/inbound-link.ts` WS/gRPC/XHTTP/extra 分支；只采用 URI 名称与交互定位，不采 fallback host/port、清参数或更宽 encryption/flow。
- v2rayN7.25.4 `7d6a967c18c697f28dc6917122ed3a4993fcf336`：`ServiceLib/Handler/Fmt/{VLESSFmt,BaseFmt}.cs`、`Common/{Utils,Extension}.cs`、`Handler/Builder/CoreConfigContextBuilder.cs`、`Manager/AppManager.cs`、`Handler/ConfigHandler.cs`、`Services/CoreConfig/V2ray/{CoreConfigV2rayService,V2rayOutboundService}.cs` 真实调用与对应 transport 生成。公开固定 commit 的完整原库可在本人 task.local 下载；不修改 Reference/客户端源码。

## 最小运行材料与 literal expected

扩展现有 `tools/static-links-proof/{prepare.go,run.mjs}`，新增 #1980 运行入口/私有目录，保留 #1978 原入口但不运行其 accepted 矩阵。Worker 交前先写独立 literal inputs/expected，不能从新增 renderer 输出反算 expected；运行材料在本人 task.local，tracked runner 可从干净树重建。复用真实 migration/repo/Patch/Compile、私有 SSH/Agent/system-manager 隔离、原 POST Push/Task/Frozen、正常嵌入 SPA/Clients/Blob、固定原 consumer 库与 Xray、HTTP/SQLite 行写 trace，不新造替代 provider/编译/客户端。

正例新 Node/Client，同一 Client–Node 的一个持久 Binding，InboundIDs 明确包含三个目标入站；VLESS UUID `22222222-2222-4222-8222-222222222222`；SNI `vless-transport-1980.xui.test`，私有 CA 签真实 leaf，pin 从 DER 独立 SHA256，显式 advertised `127.0.0.1` 与三个新端口。WS TLS/path `/ws1980`、host 为上述 SNI、ALPN http/1.1；gRPC TLS/serviceName `grpc1980`、authority 为上述 SNI、multiMode=true、ALPN h2，server idle/health 与 v2rayN 本地默认不同仍可连接；XHTTP TLS/path `/xhttp1980`、host 为上述 SNI、mode=packet-up、ALPN h2/http/1.1。

XHTTP 正例 effective extra 用非默认 `sessionIDPlacement=header, sessionIDKey=X-Session-1980, seqPlacement=query, seqKey=seq1980` 和公开 padding 字段；外层放不同 session/seq 高级值，extra 里放被外层覆盖的不同 host/path/mode，证明真实优先级。固定 expected 必须清楚写外层有效 host/path/mode、extra 有效高级值和 URI 一次解码后的对象；不能只断言有 extra。至少一个 transport 的端口或字段由 raw patch 改变，核 final/source/URI/生成 config 一致。端口/ID/marker/工具根采用本题独立 namespace，运行前核空闲。

同一正常 Clients 导出选择三项，先核 source=applied、原 Push 产生真实 Frozen/运行，再保存响应/三条 preview URI/artifact/浏览器下载 bytes 与 SHA256；一 POST、LF 顺序/末 LF，三份消费输入均取同文件对应行。薄 harness 可设本地 SOCKS/GUI统计和独立数据目录，调用原 InitApp/Config/ContextBuilder/Generator；不得人工构造真实 outbound、改原 UUID/transport 字段或修改客户端来连接。保原生成 config、实际版本/hash、Xray 启动/marker 结果，三份均真正访问 marker；不把 parse/-test 结果当连接。

必要反证覆盖新 aliases/final patch、一次 decode 的保留字符、TrimEx 会改值、WS 不可表达字段、gRPC 本地调优非 peer gate、XHTTP extra 的遮蔽/空值/现代必需参数与一个 precise unsupported/no-partial；以相关 renderer/provider/UI 检查和最小真实材料证明，不扩全 Core/TLS/身份历史矩阵。导出请求 HTTP goroutine/SQLite 行写为零，生产 poll/Push 写独立归因，不要求全进程零写。

## PM 亲验与自然完成

Worker 首次 scope/真实 HTTP/Clients/consumer 集成后报 capability checkpoint 并继续，不等审批。交完整 fixed-head、必要测试、原始 literal/响应/Blob/生成配置/marker/trace/version/log 和可运行命令，任务文件记录实测范围/限制，给 PM single-writer 文档精确位置。

PM 独立读全部 product diff、literal 输入与 runner，集成 Worker 连续提交后在自己 assigned 的全新短 `.local/vless-transport-links-1980/p2` root 亲跑正常 Clients → same artifact → 原 v2rayN 完整生成 → Xray → 三个 marker；核 extra 优先级、local tuning、TrimEx/unsupported 和 final patch 的关键证据，并检查足够的相关回归。root 保持短路径以满足 Linux UDS 长度限制，重跑用尚未存在的 p3/p4。原 #1978/其他 accepted 矩阵不重跑。

Worker 完整交付后 `delivered` 并立即自然 final，不等 PM 许可。PM 完成上述独立判断/亲验、必要 current/原文/catalog 同 PR、唯一产品 PR 合并、Issue 关闭、Worker 最新自然 completed/error=null 与无在途写入/待消费续跑输入的 accept/final-close、精确 Git/最小材料保全后才 `delivered` 并立即简短自然 final；PM 自身 clean tree/branch 留 Supervisor。整个目标尚未完成只 report status/checkpoint/decision，不用 delivered 表示提交/运行准备/解析成功。

## 实际执行与证据

WORKER-PM15-1980 本人于 2026-10-09 在 assigned 树完成实现与完整消费；PM 验收/PR/生命周期仍由 PM 单写。启动回执 `.local/vless-transport-links-1980/startup.json` 记录真实非空 thread `01a11fad-6c6a-7d72-8eab-52fe3580e072`、turn `01a11fad-6d29-7703-b6c5-547b729b9d19`、gpt-6.1-sol/xhigh/never/full、本人 capi 环境、完整分页持久列表、初始 clean detached `8441db6086892d56f7357fd07b40c3b12844860f`、Issue/branch 排重与合同 hash。

PM 文档来源已 fetch/实际读/无冲突 cherry-pick：Binding 澄清 `155207223fa4a4af275106f7a69fcc4f1da88b18` → `b97fee1fc37cb3d56fc2440f1d8179f67bee322b`；原 consumer characterization `d2b2e5e1b8744b2ce28140bdd53be7192511c600` → `d5d62d63`；catalog `eda9e527b49a5a7cd01f7378e3a821d8dae1da44` → `4fe16937`。后两项实际全文 hash、534 行、四行 CSV/MD 同文核验见本人 `catalog-sync-read.json`；Worker 没有自行写 PM current/catalog。

产品固定 clean head **`2a17cc89f5553822295d19e9dfa819e4158be7ac`**，连续实现提交 `ee83286f`、`1d2bad9f`、`01db1a96`、`2a17cc89`。七个 Worker 产品路径变化：有效 transport renderer、定向 renderer/provider/UI 检查和原 prepare/runner 新入口。原 dialog 已支持任意持久 Binding IDs，故无需修改组件实现；HTTP/root/source/provider/DTO/typed schema/Node Apply/原 UUID 均沿现实现。

本人 Reference 实读文件 hash/范围与采用/拒绝见 `.local/vless-transport-links-1980/reference-read.json`，真实 provider/root/consumer 见 `provider-chain-read.json`。shared Xray/3x-ui clean 且 HEAD 分别为本合同固定值；私有完整 v2rayN 固定归档 431 个原始文件在消费运行后逐文件仍相同（`original-consumer-source.json`）。薄 harness 为旁边 `TransportProofRuntime` 项目，只 ProjectReference 原 ServiceLib，不修改原客户端文件或生成 outbound。实际 Xray26.7.28、SDK10.0.401、Chrome154.0.8037.97、Go/Node 和二进制/归档 SHA256 见 `actual-versions.json`、proof `versions.json` 与启动日志。SDK 本人从官方原主地址下载并安装，未复制 PM SDK/认证。

### 可复跑入口与已跑范围

从 assigned 干净树运行，HTTP/SSH/Core/SOCKS 冻结端口须空闲，root 必须是本人任务目录内的全新短路径（Linux UDS 长度限制）：

```sh
node tools/static-links-proof/run.mjs transport-deps
/usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export -count=1
node tools/static-links-proof/run.mjs transport-test-ui
(cd web && npm run typecheck)
node tools/static-links-proof/run.mjs transport-proof .local/vless-transport-links-1980/p1
# 重跑改用全新短 root p2/p3；不执行1978入口。
```

Go 导出/HTTP 包检查、三行 Blob/原失效机制组件检查、TypeScript 和正常 embedded SPA build 通过。literal 预期先于新 renderer GREEN，见 `literal-expected.json`、`literal-before-green-receipt.json`；prepare 将独立 `expected.json` 在 Compile/导出前写下。有效 `downloadSettings={}` 曾被空对象判定遗漏，本人核固定 Core 的非 nil Build 后补精确拒绝，保留 RED/GREEN 日志；outer 遮蔽及 null 默认继续通过。aliases/final patch、内部 `%41`/`+`/空格/Unicode、TrimEx 首尾改值、WS 必需 headers/PROXY、gRPC 本地调优、XHTTP extra 替换/空值/lossless number/precise unsupported/no partial 在定向检查内；未重跑 #1978 或其他 accepted 矩阵。

### 本人真实同 Blob 三 marker

完整运行 `.local/vless-transport-links-1980/p1`，原始总日志 `p1.log`，**退出码 0**；`p1/proof-head.json` 为上述 clean head。正常 Controller → SSH/SFTP → 原 CLI/UDS/Agent → Push Task → Frozen/实际 Xray Apply 成功：Task `6d115e7005d994460bdba799993296f2`、revision/runningRevision `3dedca3d4622f5c10fda2be79b938670`。同库实际仅一个 `node_client_bindings` 行，其 InboundIDs 为三目标，见 `p1/persisted-binding.json`；原 UUID `22222222-2222-4222-8222-222222222222`、Binding/B/A/runtime observed_allow 保持。

正常 Clients 默认 applied 同一次 POST 三行预览/响应 artifact/浏览器 Blob 完全同 bytes：1385 bytes，UTF8/LF 三行/末 LF/无 BOM，SHA256 **`6d197bb6dae0565444106d64eec91b3deb4dad9e16ed540e8e0ac4ad927ce1d3`**。原始 request/response、preview、`browser-links.txt`、`artifact-sha256.json` 和 `browser-proof.json` 均在 p1；下载没有第二 POST，输入/source/Binding Save 仍使结果失效。

| 同文件行 | 原生成配置与真实 marker | 关键结果 |
|---|---|---|
| 1 WS | `v2rayN-config-0.json` / `v2rayN-marker-ws.txt` | typed23079 → raw patch final/URI/生成23080；host/path/TLS/SNI/pin/ALPN 保持；marker body `xui-vless-transport-proof-1980-ws`。 |
| 2 gRPC | `v2rayN-config-1.json` / `v2rayN-marker-grpc.txt` | serviceName/authority/multi 保持，原真实 Config 本地 idle60/health20/false/0 与 server9/4/true/12345 不同仍连接；marker body `xui-vless-transport-proof-1980-grpc`。 |
| 3 XHTTP | `v2rayN-config-2.json` / `v2rayN-marker-xhttp.txt` | 外层 host/path/packet-up 胜过 extra 中 ignored 值；effective session header/X-Session-1980、seq query/seq1980 与 padding 对象逐值相同，遮蔽 outer 不混入；marker body `xui-vless-transport-proof-1980-xhttp`。 |

每行消费均直接读同一 `browser-links.txt` 对应行，经原 Resolve → InitApp/真实 Config → ContextBuilder.Build → Generator，完整 ServiceLib 构建 0 Warning/0 Error，再原 Xray 启动与 curl SOCKS 实际访问 marker。原 Profile/本地 Config/三生成配置、三 Xray 日志、marker 服务端时刻/URL、body 与 `consumer-results.json` 全保留。附加最小原 consumer literal/TrimEx characterization 保存 `v2rayN-literal-config.json`、`v2rayN-trim-config.json` 和 `consumer-literal-inputs.json`；这些解析/生成反证没有冒充连接结果。

私有 CA 通过独立 `SSL_CERT_FILE=p1/proof-ca.crt` 提供，URI 不含 CA 或 insecure；pin 从 leaf DER 独立 SHA256。私有 proot 只隔离 canonical Agent config/unit 路径，native service-command server 控制真实 Core/proc/API；不是宿主 systemd/Bootstrap/公开部署证明。

最终 `p1/db-trace-summary.json`：3 次导出请求，export 调用栈行写 **0**、各 HTTP goroutine 请求期间行写 **0**；原 production poll 独立 **2** 次行写（contribution watermarks/usage），总追踪10写，未记录 SQL row 值。原 Push/Save/poll 写独立归因，原生产 polling 没停。完整 trace/Controller/Agent/SSH/Core 原日志保留。首次较长 root 在启动前触及 UDS 限制的失败材料保留；checkpoint 曾提前报告退出/trace终态，随即更正，最终这里只采用实核退出0后的 summary/端口回执。

`verification.json` 是本人综合索引，含原始来源/版本/Blob/三 marker/trace；`ports-released.json` 已逐一 bind 核10冻结端口释放。本人运行进程/写入已收束（见退出0及端口回执）、shared Reference/STATUS 保全资源不改动。最终产品 diff/连续 commit/材料 hash 索引在本人任务目录 `delivery.json`、`worker-product.patch`、`pm-document-imports.patch`、`materials-sha256.json`。

### 交回 PM 单写验收位置

交回后 PM 接单写本实际证据段的独立亲验/最终验收/PR/lifecycle。首次 checkpoint 的终态误报已更正；原 Worker 按 DELIVERY 停止新增实质判断，以 decision974 安全交回既有完整产品与运行事实。PM fresh 核原 turn 的自然 final、completed/error=null、空队列与无在途运行后，安排同一 Worker Role 的唯一继任核原包、换绑/归档并完成剩余最终交付记录；原 decision 不改称 delivered。创建及接管回执见本题 `worker-successor-request.json`、`worker-successor-result.json`、`worker-old-natural-return.json` 和继任 `successor-startup.json`；不新派实现、不重跑已验成果，永久 owner 与唯一产品 branch/PR 保持。

### PM 独立亲验与同 PR 文档

PM15-1980 本人先读全部七路径产品 diff、独立 literal 与真实 provider/consumer/runner，再集成四实现提交为 clean 产品 head **`99b53373a2905fb1cefaa101b9bb8835e1326bd9`**。第一次候选运行在正常 Push 前被 overlay 中重复 import 阻断，保留原 exit1 日志；原 Worker 修正仅 proof overlay 后，PM 在全新短 root `.local/vless-transport-links-1980/p2` 重新完整运行，**runner 退出0**。这次使用自己的 SDK/固定原 ServiceLib、Xray 与依赖环境；ServiceLib 的209个原文件在运行前后与固定归档 hash 全部相同，不修改客户端。

真实正常 Push 的 Task **`9996d8f207eb15a541f7294e98127fd3`** succeeded/applied，revision/runningRevision **`35533d23e267e5258bb10a87560f43b5`**，draft version3。PM 只读 SQLite 核同一 Client–Node 一个持久 Binding 的三个 InboundIDs、原 UUID、当前 applied 指针/原 Frozen、compiled JSON/config 与实际 active Core 配置相同；WS typed23079 经 raw patch 后 final/URI/原生成23080。

同一次正常 Clients POST 的 preview、响应 artifact 与实际下载 Blob 逐字节一致：**1385 bytes、三行、末 LF、无 BOM、SHA256 `5887fba1c2bc38103d4662c93b193df3de79f13e9e93da1944f259cb1ca0f452`**。三行分别经固定原 Resolve → InitApp/真实 Config → ContextBuilder.Build → Generator → Xray，实际收到 `xui-vless-transport-proof-1980-ws`、`xui-vless-transport-proof-1980-grpc`、`xui-vless-transport-proof-1980-xhttp`。独立检查三生成配置及 marker 服务端 URL/body，核 XHTTP 外层 host/path/packet-up 覆盖 extra 的不同 basic 值、extra 非默认 session/seq/padding 胜过被遮蔽外层、gRPC 原客户端本地60/20/false/0与server9/4/true/12345不同仍连接。

PM 的相关 Go renderer/provider/HTTP 与原 TLS helper 回归、三行 artifact/UI 失效机制检查和正常 TypeScript/嵌入 SPA build 通过；未重跑 #1978 accepted 矩阵。实际三次 export 请求的 HTTP goroutine 与 export 调用栈行写均 **0**，原 production poll 独立 **2** 次行写，总追踪10写；poll 没停。最终日志/trace在 runner 退出后读取，十个冻结端口均 bind 核释放。

原始结果在 PM `p2/` 和 `p2.log`；PM 的独立只读核验 `p2-pm-independent-verification.json`、产品审查 `pm-candidate-review.json`、原文件 hash `pm-original-consumer-files.json` 与能力短包 `pm-capability-evidence.json` 指向实际来源。消费者解析/TrimEx/int64 characterization 单独保留在 `pm-consumer-contract-verification.json`，不冒称连接证明。私有 CA 通过独立 `SSL_CERT_FILE=p2/proof-ca.crt` 信任，URI/pin 不替代该信任；私有 proot/canonical unit/native service bridge 的隔离限制保持，不称宿主 systemd/Bootstrap 证明。

PM15 current/Reference、PM16 current/API、STATUS 静态能力/主链缺口、ARCHITECTURE 单生成链、DELIVERY_STAGES 原位同步本实际结果；catalog 源/镜像只改授权四行字段，仍为534 Function，owner/points/签名/DTO/调用边保持。原用户两句自动恢复原文无损保全并由 USER_REQUIREMENTS/archive 索引，原 static-links 保留共享合同与 accepted 证明、只更新能力指向和历史暂停界。文档按 DELIVERY 完整适用正文→原位整理→最终全文核对，STATUS 全部指定保全段逐字不变。产品 merge、Issue、Worker delivered/accept/归档、最小材料与准确 Git 资源终态统一记入[唯一 Issue1980](https://github.com/wcyws/xui/issues/1980)；能力证明与生命周期分别取证。
