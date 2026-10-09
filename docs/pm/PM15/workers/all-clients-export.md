# 多 Client 静态文件 ZIP — #1986

[PM15 current](../README.md) · [唯一 Issue #1986](https://github.com/wcyws/xui/issues/1986)

## 目标、版本与执行者

正常 Clients 工作区明确加入不同 Client 各自现有持久 Binding 的连接，逐项调用原静态导出，预览每个原结果并下载同次完整 ZIP；解压后原文件真实消费。本题是一个可验收结果，不按 Function 拆派。原 raw/Base64/native 已交证明按未改版本复用，本题只补集合、ZIP 和其页面/消费链。

唯一 integrating PM15-1986，parent SUPERVISOR；assigned `/work/xui/.worktrees/pm15-all-clients-export-1986`，唯一产品分支 `codex/pm15-all-clients-export-1986`，冻结基线 `f536c703b29497eb2ec1049e55677a64a44b011e`。授权完整来源为 `/work/xui/.local/supervisor-all-clients-export-20261009/{assignment.md,path-audit.json,reference-read.json}` 及 Issue 正文；来源的阅读回执不冒用为本人实读。

唯一正式 Worker WORKER-PM15-1986，parent 本 PM；PM 首次提交本合同及 current 后，创建 `/work/xui/.worktrees/worker-pm15-all-clients-export-1986` detached 于该指定提交，返回连续提交供本 PM 集成，不另开分支、Issue 或 PR。初始 `gpt-6.1-sol/xhigh`、never/full：多 Client 的页面失效、逐次原 provider 与 ZIP/原文件消费需要一起实现和验证，合同与来源已经明确。使用 capi 自有 HOME/CODEX_HOME/认证，不复制认证；无辅助 agent。

首轮从实际 `docs/README.md` 唯一链进入 Worker route，再完整读本合同、PM15 current、适用 PRODUCT/ARCHITECTURE、下述共享正文/catalog/provider/Reference。核本人真实持久 thread/非空 turn/config、环境/认证/socket、按 assigned 分页列表、detached HEAD 和允许路径。**先实际取得、读并集成 PM 指定冻结 commit，报告该实际 SHA、理解、证明边界、当前写入者及安排**，不能只引用 PM 的来源阅读记录。创建请求/结果和实际启动/取版回执落各自本题私有目录及本任务。

## 完整集合与 ZIP 合同

附属 `POST /api/v1/subscriptions/export/all-clients`，C02-F55 原 common DecodeJSON/error/envelope 薄适配到 `C24-F07 ExportAllClients(ctx, ExportAllClientsRequest) (ExportAllClientsResult,error)`。原单 Client POST 和 F09 签名/行为保持。

```json
{
  "clients": [
    {"client_id":"client-a","source":"applied","format":"raw","selection":[{"node_id":"node-a","inbound_id":"vless-a","advertised":{"host":"edge-a.example","port":443},"tls":{"server_name":"edge-a.example"}}]},
    {"client_id":"client-b","source":"applied","format":"xray_json","local_socks_port":10880,"selection":[{"node_id":"node-b","inbound_id":"hy2-b","advertised":{"host":"edge-b.example","port":8443},"tls":{"server_name":"edge-b.example"}}]}
  ]
}
```

`clients` 必须非空，每项是原完整 `ExportRequest`，`client_id` 按原字符串精确唯一，不 trim/改名/自动枚举或合并。集合与每项原 validation 在 provider 读取前完成：复用原 `validateRequest`，省略 source 按原 applied 处理，不复制一套校验或改变原单项行为。每个 Client 只含同一个 Node 的非空不同现有入站选择；不同 Client 可选不同 Node/格式。raw/base64 保原多选择，xray_json 恰一个选择及显式整数本地端口 1..65535，缺/null/无效为原 INVALID_ARGUMENT400，typed 错值沿 API_BAD_JSON400。

按输入顺序每项 **原 F09 一次 → 原 F01 一次 → 原 renderer/F08**。不从 F07 直接调用 F01，不复制 provider/renderer，不共享同 Node source、不新增事务/cache/身份库或原子快照主张；各次原 read_at 独立。

HTTP200 的 `data` 精确形状：

```json
{
  "clients": [
    {"client_id":"client-a","entry_name":"client-0001/xui-links.txt","result":{"rows":[],"artifact":{"filename":"xui-links.txt","media_type":"text/plain; charset=utf-8","content":"原完整内容"}}},
    {"client_id":"client-b","entry_name":"client-0002/xui-xray-client.json","result":{"rows":[],"artifact":{"filename":"xui-xray-client.json","media_type":"application/json","content":"原完整内容"}}}
  ],
  "artifact":{"filename":"xui-all-clients.zip","media_type":"application/zip","encoding":"base64","content":"标准RFC4648 padded Base64的ZIP二进制"}
}
```

其中 `result` 是同次原完整 `ExportResult`，不缩减 rows、URI、安全事实或原 artifact。示例空 rows 仅省略展示，不是成功请求返回合同。`entry_name` 为输入序号 `client-%04d/` 加原 F09 固定 artifact.filename；序号超过四位自然扩展，不用 Client ID/name/email 构造路径，不排序或加 manifest。自己的原 artifact 为 null 时 `entry_name=null`；其他成功 Client 的映射/原结果仍保留。

所有项有完整原 artifact 才用 Go 标准 `archive/zip` 内存 writer 按顺序 Create/Write，成功 Close 后发布 ZIP；writer/write/close error 保 cause、零整体结果。ZIP entry 字节逐一等于**本次对应** `artifact.content` 的 UTF8 字节：raw 原 URI/LF/末 LF；Base64 原整段文本、不预解码、无外层 LF；native 完整原 JSON/两空格缩进/末 LF，不重建/换认证。只外层 ZIP 二进制有明确 `encoding=base64` 载体。

任一所选 row blocked/unsupported 时仍逐 Client 取得原结果与诊断，但整体 `artifact=null`，不跳 Client/入站、不造空成功文件、不产 partial ZIP。原 unknown 可 exportable。mandatory provider/renderer error 停止并返回原 cause、零整体结果，不能把已读的前项以 partial envelope 返回；当前 Client/Node 真缺404、mandatory503/500、源/限制/unsupported200/null及 optional观察 safe unknown 沿原公共错误链。

## 原共享来源、格式与信任边界

完整共有 DTO/source/身份/限制/URI 只在 [static-links](static-links.md) 的“入口、一次生成与文件”“真provider与source”“最终参数与URI子集”“错误”“页面”正文；[subscription-file-import](subscription-file-import.md) 的“完整格式、调用与错误合同”“本人 Reference 与 consumer 边界”；[vless-transport-links](vless-transport-links.md) 的“复用的共享合同”“固定 transport 表达”；[xray-client-json](xray-client-json.md) 的“完整 wire 与同文件行为”“一次来源、受限 URI 与 native 映射”“固定 Reference 与信任边界”正文均适用。修改与交付时完整读适用正文并原位整理，旧实验流水不通扫。本题 ZIP 全合同及新证据只在本文件，原任务只接共有调用/入口。

applied 原不可变 Frozen 最终成员认证，current 身份仅变化诊断，当前 Binding/B/A 与独立可信 Node 观察分层；saved_draft 一次原 CompileFrozen 明确 unapplied。原 VLESS RAW/WS/gRPC/XHTTP、HY2 支持子集、URI component escaping、auth/PSK/extra/lossless数值不变；固定消费者 TrimEx/清 ALPN/pin 转换边界不由 ZIP 修复。native 无 pin 正常 CA/SNI，固定 Xray leaf pin 命中先于 CA/SNI；官方 HY2 URI 正常 CA/SNI 再 pin，不能混写。额外私有 CA 信任和原 proot/service-command bridge 隔离继续披露。

真实链需读 catalog 双镜像的 C24-F07/F09/F01/F02/F03/F04/F05/F06/F08、C02-F55/F01/F02/F03、C29-F15、C00-F04；直接 provider C01-F12、C09-F07、C10-F06、C23-F12/F01/F10、C22-F03 与其适用边。实际 `export/{types,endpoints,static,base64,xray_client}.go`、HTTP/common/router、root 同一 exporter 构造、原 Draft applied reader/CompileFrozen、Client/Binding/B/A getter、薄 observation、REST lossless decoder、Clients/BindingEditor/dialog、proof prepare/run 对应完整函数需本人读取。不改这些领域来源语义或永久 ownership。

## 正常页面与 API

原 SubscriptionExportDialog 在已保存 Client/Node/Binding 上用原 source/格式/选择/endpoint/TLS/本地端口输入，增加明确 `Add to ZIP` 动作；不 POST、不要求用户手写 JSON 或凭据。页面维护仅原请求 IDs/连接意图的临时集合，显示每 Client/Node/format/选择摘要。相同 Client 再加入明确替换该 Client 条目、保位置，首次加入追加；可移除/清空，集合空不能 preview。切换所选 Client/Node以继续加入不清其他已加入请求，但使旧 batch 结果失效。

附属 AllClientsExportDialog 只 POST 一次集合，显示每 Client 的原安全 rows/URI、完整 artifact.content 与 entry 映射；任何失败行清楚显示整体 ZIP 不可下载。下载只从该响应外层 Base64 解码一次为 bytes，Blob `application/zip`/固定 filename，无新 POST/ZIP库/前端 native JSON renderer/持久下载URL。

相关 source/format/selection/advertised/TLS/本地端口/Client/Node 改变及持久身份 Save/Binding Save/Unassign/Delete/Reload 均使旧集合结果失效，递增 token 拒绝迟到；API 实例变更清集合与结果，卸载不让旧响应回来。加入/替换/移除/清空同样失效。不保存凭据快照或把未保存 Binding/身份作有效来源，不新增 GetOrCreateDraft/Save/Push/同步；原 BindingEditor GET/原单项 token 和下载行为保持。ApiClient/REST/类型增加真实方法，逐项复用原完整结果 decoder，包括 lossless int64；mock/unavailable诚实 unavailable。

## 精确单写及 catalog

Worker 只写以下 **27个最大路径**，未必要的原文件不改；本新任务由 PM 首次冻结，开始实施后交 Worker 单写材料，PM review 收回前不并写：

```text
internal/controller/export/all_clients.go
internal/controller/export/all_clients_test.go
internal/controller/export/types.go
internal/controller/export/static.go
internal/controller/export/static_integration_test.go
internal/controller/httpapi/export/all_clients.go
internal/controller/httpapi/export/all_clients_test.go
internal/controller/httpapi/export/static.go
internal/controller/httpapi/export/static_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
internal/controller/app/controller.go
internal/controller/app/controller_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/staticExportAllClients.test.ts
web/src/pages/ClientsPage.tsx
web/src/features/export/SubscriptionExportDialog.tsx
web/src/features/export/SubscriptionExportDialog.test.tsx
web/src/features/export/AllClientsExportDialog.tsx
web/src/features/export/AllClientsExportDialog.test.tsx
tools/static-links-proof/prepare.go
tools/static-links-proof/run.mjs
docs/pm/PM15/workers/all-clients-export.md
```

PM 单写 **14个 current/catalog路径**：`docs/pm/PM15/{README.md,PLAN.md,REFERENCE_NOTES.md,workers/static-links.md}`；`docs/pm/PM16/{README.md,WEB.md}`；`docs/pm/PM00/README.md`；`docs/core/{STATUS.md,ARCHITECTURE.md,DELIVERY_STAGES.md}`；`docs/catalog/{API_COMMANDS.md,active_function_ownership.csv,FUNCTION_CONTRACTS.md,active_call_edges.csv}`。Worker 精确文档缺口交 PM，不跨写；集合外真实必需位置沿原 Worker→PM→Supervisor 链报最小扩展，不扩目录。

catalog CSV/MD 相同字段值、534行和 IDs/points/永久owner保持。C24-F07仅 name/input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract；C02-F55仅 input/output/calls/debug_event/test/paths/active_worker_task/responsibility/state_contract；C29-F15仅 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract，name/calls保持。C24-F09仅 called_by_or_actor加F07；C24-F01仅 called_by_or_actor去F07。C00-F04仅 input/output/test/active_worker_task/responsibility/state_contract；C02-F01仅 input/output/test/active_worker_task/state_contract，仅注入/路由事实。C00/C02 Markdown缺的现CSV Implementation paths原值可补，CSV paths不改；F07真实paths/task补齐。

call edges只移除 `C24-F07→C24-F01`，新增 `C24-F07→C24-F09`、`C02-F55→C24-F07`。root同一 `export.NewService` 实例同时注入 StaticExporter/AllClientsExporter，不把构造注入造为业务edge；production route_count由44加为45。其他Function/edge/source/provider不变。

## 本人 Reference 与复跑材料

PM 本人已核两个 shared checkout clean/固定 HEAD并实读下列适用完整源码，hash/实际范围在 PM assigned `.local/all-clients-export/reference-read.json`。Worker也记录自己的实读，不抄 Supervisor/PM/accepted 的声明。

| 固定来源 | 适用正文 | 采用/拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/sub/service.go` inboundLinks；`frontend/src/hooks/useClients.ts` exportClients；`frontend/src/utils/index.ts` FileManager | 采用明确各身份导出和同次Blob；拒绝 email normalize、fallback host/prime Client、跳过错误/public订阅；未把其单项导出说成ZIP实现证明 |
| Go1.25.0 本机标准库 | `archive/zip/writer.go` NewWriter/Create/CreateHeader/Close全文 | 顺序原字节 entry、成功Close后发布，不引第三方归档/密码/持久库 |
| Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `main/run.go` executeRun/startXray；outbound default；TLS verifyPeerCert/GetTLSConfig | ZIP原文件直接 config-test/run/marker；pin与正常CA/SNI原语义保持，不改 Core 或文件迁就 |

复用 **原** `tools/static-links-proof/{prepare.go,run.mjs}` 的正常 Controller/同SQLite/repositories/原 Push/嵌入SPA/SSH/SFTP/CLI/UDS/Agent/真实固定Core/trace结构，仅增加本题分支。运行输入/依赖/产物全部在本人 assigned `.local/all-clients-export/`，不写其他 Role/旧accepted/shared Reference。源码 staged SPA仍沿原 overlay，原模式行为不变。

新增复跑入口（普通内部实现可择优，但交回命令、输入/schema和断言必须可直接复跑）：

```sh
node tools/static-links-proof/run.mjs all-clients-deps
node tools/static-links-proof/run.mjs all-clients-proof .local/all-clients-export/p1 http://127.0.0.1:21986 .local/all-clients-export/worker-input.json
```

deps 在本题私有目录，固定 Xray26.7.28 官方ZIP SHA256 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`、原 proot commit `25dc6a3134891f98a79f57ce1c2c1b23ff15cad1`、Playwright1.64.0/宿主Chrome；真实version/hash与退出保存。无需重新下载构建原v2rayN矩阵，原native直接消费已足本题最小真实消费。

本题唯一私有 fixture JSON 输入：`fixture_id,node_id,server_name,clients`；`clients`恰两个完整literal `{id,name,email,vless_uuid,hy2_auth,xray_user_stat_identity}`。Worker用 `worker-private-1986`、`zip-worker-node-1986`、`zip-worker-1986.xui.test`，Client `zip-worker-a-1986`/`zip-worker-b-1986`，UUID分别 `88888888-8888-4888-8888-888888888888`/`99999999-9999-4999-8999-999999999999`，auth/stat不同并含 `%41`/`+`/Unicode。两个 Client 均经原 ClientCreator/Assigner建真实独立身份与 enabled Binding（VLESS/HY2两ID）和显式 B；源不能手造导出或 applied，必须原 Push形成不可变修订。固定私有端口 SSH21886/HTTP21986/VLESS23086/HY2 UDP23186/Core API23286/marker23386/两SOCKS23486、23586；短root确保UDS<108bytes，前后端口bind可核。PSK按原native可保真值，证书随机新建；所有literal expected在导出之前从fixture输入/明确合同保存，不从生成结果反推。

正常 Clients 实际加入 A 的 native VLESS 单连接和 B 的 native HY2 单连接，显式各本地端口，集合一次POST、完整per-Client预览及一个ZIP Blob。解压标准ZIP，按JSON映射核全部entry数量/顺序/原完整内容/UTF8字节/hash相等；ZIP/native文件核各自原认证及原完整内容不串用户；stat identity只在原source成员映射核对应关系，不新增到ZIP/native文件，native既有字段保持。**至少一个解出的完整原native文件不改字节，直接固定Xray config-test/run取得真实marker**；复用原两consumer loop可对两原文件分别消费，记录额外CA/leaf pin、argv/PID/自然退出和marker。可在同fixture补一次raw A/Base64 B集合验证三格式原字节，旧消费者矩阵不重跑。

Go/HTTP测试覆盖逐项F09/F01/source读取次数与顺序、三格式原字节、两个真实不同认证Client、applied/current身份隔离、任一blocked/unsupported全ZIP null但全部原诊断、mandatory后项失败零结果/原cause、不合法集合与native读取前拒绝；ZIP用标准Reader解压验证完整entry，而非只匹配编码字符串。REST/UI定向验证实际POST/result lossless字段/编码Blob、正常加入替换移除清空、多Client原facts、同次预览下载无第二POST、状态失效与迟到响应。root/router测试验证同实例实际新路由；必要包测试/typecheck与原正常运行链足够，不写形式Gate或扩大旧测试。

## PM 独立新输入与验收

PM自己已写私有 `.local/all-clients-export/pm-input.json`，fixture `pm-private-1986`、Node `zip-pm-node-1986`、SNI `zip-pm-1986.xui.test`；Client `zip-pm-a-1986`/`zip-pm-b-1986`，UUID `66666666-6666-4666-8666-666666666666`/`77777777-7777-4777-8777-777777777777`，各auth/stat不同。PM在**本人assigned**新p2执行同已交runner，先亲读实际diff/producer→consumer、fixture和literal expected，核独立输入不同于Worker，再亲跑：

```sh
node tools/static-links-proof/run.mjs all-clients-deps
node tools/static-links-proof/run.mjs all-clients-proof .local/all-clients-export/p2 http://127.0.0.1:21986 .local/all-clients-export/pm-input.json
```

PM独立核两真实Client/Get/Binding/同SQLite/原Push来源，POST与完整rows/认证/限制/ZIP映射、同次preview/Blob/解压字节、至少一完整原native实际config-test/run/marker；trace原导出stack及HTTP goroutine零写，原poll独立保持。核真实进程退出/端口释放、deps/version/Reference未改和原材料可复跑。Worker缺运行材料/证明前提交**原未accepted Worker**补，不先accept再由PM重写实验室。Worker测试与PM独立运行分开，失败保原输入/cause且标明后继成功，不抹掉失败。

## 交付、文档与子链收口

当前状态：合同已冻结，产品尚未实施；native/raw/Base64历史已交，新的集合与ZIP尚无运行证明。冻结checkpoint后继续；首个真实HTTP/root/页面集成及能力checkpoint都是检查点，不等审批。唯一 Worker交完整实现、最小材料、测试/真实运行与文档缺口，delivered后立即自然final；PM核自然completed/error、独立亲验及唯一产品PR/Issue合并后才accept/归档Worker。

必要current/catalog/共享正文与产品同PR原位整理；发布依赖文档实际fetch/read/integrate指定版本并回执，再执行依赖动作。仅文档变更不重跑未变产品测试。PM产品验收/返修/合并、Worker验收/归档/必要证据稳定迁移及worktree资源回收归PM；Supervisor只核本PM能力短包/文档/生命周期。PM clean assigned/唯一branch及本人原证据留Supervisor。

必要Worker运行证据先稳定迁到 role-resources，保存source→destination/hash映射再按原工具收口，不搬整个checkout/ignored/Git管理目录。STATUS所有保全、#1498、两历史accepted未确认和两历史paused Worker不reconcile/重发/调查/唤醒；raw/Base64/native原accepted不重验。旧#1984 PM/Worker材料已在稳定role-resources，仅有问题按指定handoff追原证据。

Zcode按PM自然规划/收口核真实依赖、价值、隔离和成本。本结果的DTO/dispatcher/正常页面/ZIP原文件消费共享关键链，当前无独立划算旁包；四execution/return标签本轮Supervisor已核空，#292 Reserve不是依赖，不逐Function索none。整个获派能力、产品/current/文档、Issue/PR与子链资源完成才向SUPERVISOR delivered并立即自然final；普通status不结束尚有可执行安排的工作。
