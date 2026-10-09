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

PM 独立读全部 product diff、literal 输入与 runner，集成 Worker 连续提交后在自己 assigned 的全新 `.local/vless-transport-links-1980/pm-proof-*` root 亲跑正常 Clients → same artifact → 原 v2rayN 完整生成 → Xray → 三个 marker；核 extra 优先级、local tuning、TrimEx/unsupported 和 final patch 的关键证据，并检查足够的相关回归。原 #1978/其他 accepted 矩阵不重跑。

Worker 完整交付后 `delivered` 并立即自然 final，不等 PM 许可。PM 完成上述独立判断/亲验、必要 current/原文/catalog 同 PR、唯一产品 PR 合并、Issue 关闭、Worker 最新自然 completed/error=null 与无在途写入/待消费续跑输入的 accept/final-close、精确 Git/最小材料保全后才 `delivered` 并立即简短自然 final；PM 自身 clean tree/branch 留 Supervisor。整个目标尚未完成只 report status/checkpoint/decision，不用 delivered 表示提交/运行准备/解析成功。

## 实际执行与证据

尚未创建 Worker、尚未实施或验证；真实创建回执、实现/运行 head、PM 亲验与资源终态由相应 writer 在发生后原位更新，精确产品 PR/生命周期索引取本 Issue。
