# 普通 VLESS 保存源跨节点完整 Copy — #2117

本文 #2117 已交 Copy 与原 seal/失败/亲验保原版本；该时点单出站模板六 gate/旧四覆写 caller 是历史事实。当前普通单出站模板完整 CRUD/current/三引用实例化由 [#2119](vless-outbound-templates.md) 接续；共享 supported/nodeProtocols、整份 node 模板/NodeClone 仍六 gate，Copy/pure 本题不改。

[PM15 current](../README.md) · [产品 Issue #2117](https://github.com/wcyws/xui/issues/2117) · [#1965 历史六类合同](cross-node-outbound-copy.md)

## 本任与完整冻结合同 v1（2026-10-18）

唯一正式 integrating `PM15-2117`，parent=`SUPERVISOR`，产品基线 `e60a568ceb2d9e1fb3c3bd69b808bf760a5994e6`，assigned `/work/xui/.worktrees/pm15-vless-cross-node-copy-2117`，唯一 branch `codex/pm15-vless-cross-node-copy-2117`、Issue/PR。原派前周期见 [主管指派](https://github.com/wcyws/xui/issues/1403#issuecomment-6251538967)。只读授权原包 `/work/xui/.local/supervisor-vless-cross-node-copy-20261018/assignment.md`（SHA256 `48ad70de1447e9061732ba1efc4f76c962c15b6b5bba6c69ab6df1671b325a82`）与 `dispatch.json`；`selection.json/path-audit.json` 是本任实查来源。

PM 实际 thread `01a14f94-512b-7f42-a300-27a4948e41a3`、首非空 turn `01a14f94-521c-7b51-8881-20d6a3e941e2`，`gpt-6.1-sol/max`、never/full、capi HOME=`/home/capi` / CODEX_HOME=`/home/capi/.codex`。本次启动原件在 PM assigned `.local/vless-cross-node-copy/startup.json`。历史 #1965 的 root、手动停令、旧模型和全量路径不继承；既有 accepted 不恢复。本合同完整整合未变行为，历史验收只取稳定入口。

唯一正式 `WORKER-PM15-2117`，parent=`PM15-2117`，使用 `/work/xui/.worktrees/worker-pm15-vless-cross-node-copy-2117`，detached 于含本合同的冻结提交，小步提交由 PM 集成；不另建 branch/Issue/PR，不派辅助 agent，不管理 Zcode。初始 `gpt-6.1-sol/high`、never/full：原同库保存 seam、普通 typed provider 和既有表单已明确，本题是有界完整 carrier 与三引用接线，默认档适用。创建原 request/result、实际 thread/turn/配置/cwd-filtered 持久列表与本人取版回执另存，冻结时尚未创建。

目标：正常 Xray 页面从已保存普通 VLESS RAW/XHTTP/WS/gRPC matching 来源，明确另一 Node、新 tag、三项非空引用各自对应的目标对象，保存一个完整独立副本。原目标控件独立编辑/Save，同 DB-key 新 Controller PID 与新 browser profile 控件回读、完整十二字段 Compile 和显式入站 ID 路由闭合。源保存值、源未保存 local、目标旧值及全库独立状态保持；无获准产品债。

## 启动、来源与技术取舍

唯一启动链为本 assigned [docs/README](../../../README.md) → 完整 USER_REQUIREMENTS、适用完整 DELIVERY → PM_INDEX → PM15 当前及本文。WORKFLOW 完整读取连接/工作树/创建/回执报告/管理者/收口；异常才读定向核查。GITHUB 读完整生命周期。已读未变复用，不递归加载历史验收。首核真实非空 thread/turn、实际 model-effort/权限、自有环境、detached HEAD/cwd-filtered 持久列表、已读来源/理解/缺项，保存本人 `.local/vless-cross-node-copy/startup.json` 并 `report --kind status`，不是仅承诺模型。

业务来源：PRODUCT 产品定义/Controller 运行/P0/高级配置身份/保存应用/A-B 与清零保全/内部 Relay/非目标和硬边界；CONFIG_FIELDS 传输安全/VLESS/下载聚合/Sockopt；ARCHITECTURE 总体/单一生成链/依赖方向。读 #1965 完整业务合同（截至证明/历史前），PM05 `workers/vless-upstream-draft.md` 输入输出与普通 reader/provider，PM06 `workers/xhttp-download-settings.md` typed/唯一编译/正常表单，PM16 `workers/draft-workspace-ui.md` 完整消费行为及 WEB 本题 typed/cross-node/production，PM17 F21/F02/F22 与 frozen/preview 适用合同。

Catalog 完整适用 C08-F07/C13-F01/C29-F04/F06 与原保存 F02/F21/F22、C17-F03/C13-F06 provider，CSV/MD 同文后读一次；API_COMMANDS 原 F07 附属 HTTP。本题不新增 Function、永久 owner 或 call edge。旧 catalog 的六类能力是基线，本题唯一授权以本文和原 assignment 为界，不据它再请求普通技术细节。

真实源码：`create.go`、`vless.go`、`xhttp_download.go`，templates/HTTP `copy_outbound.go`、API types/REST、CrossNodeOutboundCopyEditor、XrayPage 保存源 caller；原 app 同 DB/transactor/DraftRepo 注册、router POST、Patch/GetTx/SaveTx/preview/frozen。模板 `service.go` 的 `supported/readSnapshot/snapshotFrom` 各自六类 gate 保持。

固定 Reference 自己实读并核版本：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/OutboundsTab.tsx` dialer/mutate/openAdd/openEdit 和 `frontend/src/lib/xray/inbound-clone.ts`；Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/outbound/outbound.go` handler、`transport/internet/dialer.go` DialSystem、`transport/internet/splithttp/dialer.go` DownloadSettings 分支。采用显式目标候选、独立 append/原编辑、精确 tag 与独立下载 socket；不采用 JS JSON clone、身份/端口重置、自动清引用/推送。Core 的 parent penetrate 内存覆盖不取消 typed 保存引用。共享 Reference/manifest 只读，代码阅读不称新网络证明。

## Wire、presence 与错误

```text
POST /api/v1/nodes/{id}/outbounds/{outbound_id}/copy
{
  target_node_id: string,
  tag: string,
  dependency_outbound_id: string,
  dialer_proxy_outbound_id: string,
  download_dialer_proxy_outbound_id?: string
}
200 common data: {draft: NodeDraft, outbound_id: string}
```

原四字段精确 required、nonnull string，原 path/返回及 lossless REST 保持。仅新增 optional string `download_dialer_proxy_outbound_id`；省略仅对这项等价空映射。显式 null 不等价省略，判 INVALID_ARGUMENT；非 string 沿 typed decoder API_BAD_JSON。无 aliases/unknown，全部字符串原样，不 trim/猜 tag/自动后缀。源 Node/outbound、target ID/tag 非空，源目标不同。

三引用独立检查：source 对应非空，必须选目标唯一现存 ID；source 对应空，请求必须空。下载 source 非空而新字段省略/空失败；空 source 给非空映射失败。不能借 Copy 清引用，也不预选同名同 tag。两个 dialer ID 各自在同事务解析非空唯一目标 tag；dependency 写目标 ID。结果是原持久 readback，不是合成成功。

JSON 语法、类型、非对象和尾随值沿原 `API_BAD_JSON`400；原 required/null/unknown、新字段显式 null、同 Node/空 tag、来源不支持/坏 matching、映射空值不符、所选 ID 不唯一、所选 dialer 无 tag/tag 不唯一为 `CodeInvalid`→`INVALID_ARGUMENT`400。缺保存 source/target Draft、source outbound、映射对象为 `CodeNotFound`→`NOT_FOUND`404。新 tag 与保留集合冲突 `CodeConflict`→`CONFLICT`409。依赖不可用沿 unavailable503；原 provider code/cause/request_id 保持，未知事务失败为 `templates.copy_outbound_failed`/HTTP500 INTERNAL_ERROR。全部失败零结果、零 Copy 提交；无 retry、假200/成功 fallback，不回显秘密。

Go pure 输入复用 `CreateInput{Source,ID,Tag,DependencyOutboundID,DialerProxy}`，新增明确的下载目标 tag 覆写参数（与 HTTP 的目标 ID 分开命名），须区别未传与明确覆写；旧 caller 未传时保完整原下载值。原模板 `instantiate.go:115` 仅传四覆写字段，其六类 source 的 inactive VLESS.download_settings 仍完整深复制，不因 F07 必选规则拒绝、清空或改写。F07 自己检查非空 source 下载必须映射后才传明确目标 tag。`OutboundCopyInput` 新增下载目标 ID。具体 DTO/clone 组织自主，原入站 Copy、TxRunner/copyDraftTx/API decoder 不改名或另建框架。

## 完整 carrier、普通资格与三引用

1. 原六 active Freedom/Blackhole/socks/http/hysteria2/wireguard 保持。新增 active VLESS 用已有普通 reader 可编辑边界：`service_uuid` absent/null/空 string；transport Kind raw/xhttp/ws/grpc 且对应 Raw/XHTTP/WS/GRPC 对象/typed pointer 存在；security none 或 tls/reality 且对应对象/pointer存在。`{}` 是有效 matching，不要求对象已有字段。服务端真实 typed 解码 service_uuid 为空等价。非空内部及双来源排除；不要求清空其他 inactive arms。
2. 普通 id 缺/null/空、level nil/显式0等未完成输入保原 typed presence，Copy 不升级成完整认证/Compile validator、不生成 UUID、不归一化账户。原 builder 缺身份/组合/字段错误继续在 Compile 真实返回；matching WS+Reality 等可复制 shape 不冒称可编译。
3. 深复制 neutral、ProtocolConfig RawMessage/UIOnlyFields、七个 typed arms、所有 advanced、VLESS id/level 指针、下载与内部 pointer/slice/map，保整数/顺序/presence/上游认证。只覆写新 ID/tag 和明确三引用。当前 CreateOutbound 尚缺普通 id/level 独立指针，必须补齐；不能靠 HTTP roundtrip 的偶然隔离代替 pure 双向隔离。复用原 clone，不 renderer 投影、JS JSON roundtrip 或空 schema 重建。
4. dependency 非空明确目标 ID；common `sockopt.dialerProxy` 非空另选目标 ID→精确 tag；一层 typed `vless.download_settings.sockopt.dialerProxy` 非空第三个目标 ID→精确 tag。三项可不同对象，不复制依赖对象，不解释 opaque/raw。
5. 下载映射也覆盖原六来源的 inactive VLESS arm，不按 active protocol、父 transport 或 penetrate 豁免。source 空保持原空/presence，不创建 DownloadSettings/Sockopt；source 非空不照抄跨 Node 字符串。只一层 typed，不递归。
6. 新 ID 首空闲 `outbound-N`，N 从1，占用目标全部 outbound IDs、全部 inbound default_outbound_id、全部 outbound dependency_outbound_id 非空值，含 dangling。新 tag 精确大小写保留目标全部 outbound tags、全部 in/out common dialer、全部 outbound 一层 typed download dialer 非空值（含 inactive/dangling）。不修复旧值，不激活旧悬空引用。
7. 不全面修复/预验证目标 duplicate/graph/其他 Profile/Core/raw/缺认证，沿原 Validate/Compile。现 Compile 不全面查 dialer tag；配置保存/Compile 与真实 Core 转发分开。

## 一次保存、页面与保全

原链：BuildController 同 DB/transactor/DraftRepo → 原 POST → 一次 WithTx 内 GetTx source/target → 唯一来源/保留/三映射 → C13-F01 完整 pure → 保目标旧 Outbounds 顺序并 append 一个 → 原 PatchService(copyDraftTx) 仅 Outbounds → 原 SaveTx/readback → commit → common/REST/CrossNodeOutboundCopyEditor → 原目标表单/Save/reopen/Compile。缺 Copy Draft 不 GetOrCreate；此前原 GET 初始化是独立提交，证明分列。

仅 target `node_drafts.document/draft_version/updated_at` 三列，每成功 Copy/显式 Save 版本+1。源持久/未保存 local、目标旧值/顺序/Inbounds/Core/RawPatch/CreatedAt/applied、other Node、GlobalClient/Binding、独立非零 A-B/水位贡献/history、Task/revision/key 全保持。无新 schema、第二事务、缓存/CAS/锁/retry/补偿或 Client/Binding writer；不自动 Compile/Push/SSH/改运行状态。

UI 用 `view.draft` 保存源，不取 local；原按钮/直接中心保存提示保持。普通 matching 来源用原 reader，新增 `Target download dialer proxy outbound` 独立 select。三引用初始空，source/target 变化清全部选择；空 source 展示 kept empty。失败保 target/tag/三选择与 code/request_id；沿原 pending/client/view/Node/cancel/generation 迟到响应隔离，不加状态框架。成功只显示真实新 ID、target saved 事实和原目标链接，不 acceptView/自动导航覆盖 source local。

确认保原“复用保存上游认证，秘密隐藏；源 IP/接口/上游/文件须适用目标，文件与网络未检查/部署”。白名单补普通父/下载 address/port、Sockopt interface、TLS/Reality serverName、TLS certificateFile/keyFile 等非敏感环境值；不 dump arms/认证/key/headers，带凭据 URL 沿原隐藏规则。原各六类摘要保持。

只 append，不补 Freedom、自动路由/重排。Normalize 按 tag/ID 排序可能改变隐式默认，原提示保持；证明用原 Inbound Basic 显式选择副本 ID，再原 Compile 到该 tag。历史默认 Freedom 集合意图/PM05 owner 缺口保留。普通模板独立六类 gate、内部 Relay producer/认证、NodeClone/Profile/Binding、完整协议转换、文件部署和 Core/网络/VM/SSH/Push/applied 不扩。

## 精确路径、文档与单写者

Worker 产品仅五文件：

- `internal/xraymodel/outbound/create.go`
- `internal/controller/templates/copy_outbound.go`
- `internal/controller/httpapi/templates/copy_outbound.go`
- `web/src/api/types.ts`
- `web/src/features/xray/CrossNodeOutboundCopyEditor.tsx`

必要定向测试仅八文件：

- `internal/xraymodel/outbound/create_test.go`
- `internal/xraymodel/outbound/raw_carrier_test.go`
- `internal/controller/httpapi/templates/copy_outbound_test.go`
- `internal/controller/app/outbound_copy_integration_test.go`
- `internal/controller/app/outbound_template_integration_test.go`（仅 template gate/共享 pure 受影响断言）
- `web/tests/CrossNodeOutboundCopyEditor.component.test.mjs`
- `web/tests/restApiClient.contract.test.mjs`
- `web/tests/XrayPage.component.test.mjs`

原 Page/REST transport、模板 runtime、其它 helpers/表单、builder/compiler/store/transaction、app/router/runtime、schema/migrations/package/lockfile 只读。必需额外路径带实际反证报 PM→SUPERVISOR，窄授权后再写，不先改后报。无预授业务/fallback/兼容代码删除；普通接线自主，不把旧合同缺实现细节当请示。

Worker tracked 文档仅本文末“Worker 实施证据”；PM 单写正文/PM 证据/current/catalog。PM 精确文档名单为本文件、PM15 README/PLAN/REFERENCE_NOTES、历史 cross-node-outbound-copy、PM05 README、PM16 README/PLAN/WEB/workers/draft-workspace-ui、core STATUS/ARCHITECTURE/DELIVERY_STAGES（仅 Template/Copy/Export 能力行）、catalog API_COMMANDS/active_function_ownership.csv/FUNCTION_CONTRACTS。Catalog 仅 C08-F07/C13-F01/C29-F04/F06 的 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract 八字段与 MD 同文；owner/points/calls/called_by/edges/其余行不改。必要文档同一产品 PR。

本人 source/input/expected/run 在 assigned `.local/vless-cross-node-copy/`；正常 ignored build/cache 允许。共享派工包、旧 #2115/#2113/#2111/#2109/#2107 own-null/r2 两 pointer/旧 sealed 失败及六 Sockopt、c002 lock/ref/archive、PM17 refs/trees/old-stack.bundle 与其它 refs/trees 全保持，只读、不全局 prune、不改治理/memory。

## 可参数化随交材料与独立亲验

PM 在派前从 spec/provider 自己确定 Iris/Nectar/Quartz/Topaz/Cobalt 不同输入，已封存 `.local/vless-cross-node-copy/author-pm-oracle.py`、`pm-oracle-v1/input.json`、9份完整 Document、7份完整 full12 literals 和新 `pm-env-v1/` DB 路径/key。seal SHA256 `4bdf12a98413507db251129fb9e3bc60cf17d481a8dfe2f425a755821623af04`。Worker 不读取/使用 PM 输入或预期；自己选不同名字/数值/reference/fixture，从真实 provider 手写并在首次产品 run 前 seal。预期不从 actual/新 Copy helper 倒填；真 oracle 错误保原 source/seal/失败，有具体 provider 反证才最小新版本。

只读方法入口：#1965 `/work/xui/.local/role-resources/01a11dce-7b02-7550-a849-5cb9a7d54295/README.md`，#2111 `/work/xui/.local/vless-copy/2111/PATH_MAP.md` normalbuild/prepare/控件/full12，#2115 `/work/xui/.local/vless-delete/2115/PATH_MAP.md` schema/全表/BLOB快照。只复用必要方法源码，记录来源 hashes；不复制旧 witness/DB/key/PASS/cache/checkout。

随交 `.local/vless-cross-node-copy/materials/{README.md,run.py,prepare.go,audit.py,setup.sh,source-origin.json}` 或等价短源，必须参数化：

```sh
bash /absolute/materials/setup.sh
PLAYWRIGHT_BROWSERS_PATH=/absolute/materials/browsers /absolute/materials/venv/bin/python /absolute/materials/run.py \
  --repo /absolute/assigned --input /absolute/independent/input.json \
  --oracle-dir /absolute/sealed-oracles --run /absolute/NEW_RUN --go /usr/local/go/bin/go
```

input v1 明确 source_node_id/target_node_id/other_node_id 与 aliases，各 source_baseline_document/target_baseline_document/other_baseline_document，db_path/secret_key_file/controller_port，client_id/client_name/client_email/entry_uuid/hy2_auth/entry_stat_identity，source_inbound_id/target_inbound_id/local_marker；targets 有 source_id/outbound_id/outbound_tag/phase、独立三目标 ID（无下载引用的三来源省略新 wire）、transport/security/upstream_fields/transport_fields/security_fields；copy_edit、route、rich_readback、failure_cases 由 caller 指定。只准备原保存 sources/targets 和独立保全前提，不 seed 成功 copies。

完整 expected 文件为 source/target/other baseline Documents、四 targets.phase Documents、edited/routed Documents；Compile 全十二字段为 baseline、四 phase、edited、routed responses。文件名 `expected-{phase}-document.json` / `expected-{phase}-response.json`，baseline target Document 名 `expected-target-baseline-document.json`。seal 原字节预验；全部 keys/types/values/order/int/maps/trace 与 config/json 精确比较。DB/key/run 必须新，caller 已有新 key复用原字节并验 hash，绝不打印 key。PM 不在 Worker accepted 后补写主要框架。

最小足够证明：

1. 正常嵌入 SPA、真实 BuildController/SQLite，四 saved matching 实际 Copy，XHTTP 完整三非空引用显式三个不同目标，另三保原四-wire；source 未保存 marker 保持。每个目标完整 typed Document/原顺序/大整数/认证/presence、Copy target版本+1、full12 Compile 比派前 literals。
2. 原目标实际控件读四副本六连接字段及代表 matching/security/advanced/下载；用原六字段 upstream 表单改一个副本，未 Save Compile 仍旧持久 literal，原 Save；原 Inbound Basic 明确副本 ID/Save。新 Controller PID、新 browser profile同DB-key实际控件和完整 Document/full12重读，源持久不变。不用 HTTP/JSON 代替实际控件回读，不重跑旧逐字段矩阵。
3. 新下载映射未选/无效目标失败、参数保持/零写；目标一层 typed inactive download dangling 新tag冲突/旧值保持。原 common/dependency/ID 受影响回归最小；真实 SQL target UPDATE 后故障（如 AFTER UPDATE 修改Document令 SaveTx readback失败），原 cause/zero result/全库 rollback；不新故障框架或借 BEFORE-write 拒绝代替。
4. pure mutable双向隔离尤其 id/level/download，普通未完成presence/空matching对象允许、内部/双源/坏matching排除；原六和template六 gate定向回归，含旧模板四参数 caller 的 inactive download 原值保全/独立性。不改模板runtime/资格或重跑旧矩阵。focused Go/HTTP/REST/component/Page、typecheck/正常build通过即止。
5. sqlite_master完整schema、每表每列每行BLOB快照，准备/GET初始化分列；Copy/显式Save只target三列+1，pure/Compile/启停零业务写，其他身份/非零A-B/水位贡献历史/Node/Task/revision/applied/key保持。正常polling使用新key加密故意坏私钥在TCP前失败，真实sentinel零连接；产品poller不关闭。保真实日志/输入/失败/运行结果/端口释放及必要binary，不新Core/网络/SSH/Push证明。

PM 独立审完整 spec/diff/provider/每 input/assertion，再本人不同派前 seal/新DB-key亲跑；Supervisor只核PM整体，不产品终验。合同冻结与真实能力集成 checkpoint是纠偏，非审批，无阻塞自动继续。

## 交付与资源收口

role-mailbox `/work/xui/tools/role-mailbox/role-mailbox`、DB `/work/xui/.local/role-mailbox/state.sqlite3`、socket `/home/capi/.codex/app-server-control/app-server-control.sock`，RPC项目venv。首status、明确指令ack、阶段变化status；完整Worker结果用 delivered 后立即自然 final。原request/result未知仅核同ID，不重复创建。

Worker 交完整产品/定向测试、本人Reference/来源/取版回执、参数化材料/自有不同sealedinput/fulloracle/真实失败与最终run、准确必要原件清单/逐字节hash/干净detached提交。PM负责集成/返修/独立亲验、samePR全部文档、exact-head review/merge/Issue，Worker自然completed/error=null后验收/close/archive、必要source/input/seal/失败/结果/DB-key/binary映射保全与精确干净树回收；仅归档pending按原工具独立待办处理。PM自身tree/branch留SUPERVISOR。完整目标与PM子链资源交清后才PM delivered/自然final，不提前accept或假交付腾槽。

## Worker 实施证据

唯一正式 Worker `WORKER-PM15-2117` 在 assigned detached 树完成产品提交 `649fb1854cc39b6d3af09a3ffd15f3d25a60f989`。启动冻结 `9fd1d19bbd13e51ea7196a5d3b5fc4a57b9033a9`；完整取得 PM 澄清 `b4c6bb4455711b6931ec9a9f3a5aacf703cbc099` 并只集成该文档为 `163a81947ebe3155a07d944f97095727b85cacb2`，`pm2117-shared-caller-v1`、恢复及材料接口审查指令均显式 handled。首核 `startup.json` 原字节保留，完成阅读/实际源码与 Reference hashes、最新 turn `01a15169-9889-7bb3-9406-fe0eeb6542cc`、Sol/high/never/full、自有 capi HOME/CODEX_HOME/detached 与实际环境另存 `.local/vless-cross-node-copy/read-resume-receipt.json`，不存在空会话或模拟核验。

实现仅五产品路径：普通四 matching VLESS资格沿原 reader/pointer存在，不要求对象字段或完整认证；完整 clone补 id/level独立指针，所有已有arm/opaque/advanced/download保持。pure新增可选下载tag覆写，未传时保旧模板四参数caller的完整inactive下载；F07自己强制非空下载明确目标ID→tag，并独立于dependency/common dialer。目标tag保留集合纳入全部一层typed inactive/dangling download；原同库一次Tx/GetTx→pure→原target Outbounds Patch/SaveTx/readback不变。HTTP仅optional第五字段，省略/显式null/非string边界与原四字段保持；Web用保存源、三独立明确选择、非敏感环境摘要及原target编辑链接，保source local与旧回包失效。未改模板runtime/六gate、app/store/reader/compiler、永久owner/调用边或业务fallback。

定向 Go/HTTP/app、旧模板四参数inactive下载及普通gate、pure id/level/download双向隔离和原RAW carrier检查通过；component、原REST/Page本题独立定向入口、typecheck及正常生产build通过。实际日志、命令与每份hash在 `.local/vless-cross-node-copy/verification-index.json`；原REST全文件在本题之前的旧B-policy夹具失败保留，本题入口通过，不修无关业务。实际tracked为五产品、七测试和本文Worker节；授权raw_carrier_test.go未改但定向执行。失败与 fixture/locator修正均保原件，无全仓或旧矩阵扩验。

Worker自己从 typed/provider手写 Basil/Cypress/Dahlia/Fern不同输入与9份完整Document/7份full12，首次normalproduction run前封存 `worker-oracle-v1`；未读/借PM2117 oracle。v1误写WS network=ws，原compiler明确websocket；v2误写shortID，原REALITY JSON明确shortId；仅据各原provider反证最小v2/v3，原author/seal/HTTP/failure永久保留。v3完整成功；v4/v5为额外六字段presence/download dialer控件探针的selector/disclosure失败，原件保留，完整expected未改；v6通过。最终v7以省略form/download/final_mask、完整TLS/Reality描述、具名failure_cases和另一组phase验证参数化接口，预期字节只改文件名映射、不取actual倒填。各版独立新DB/key及准确变化、source/seal/run hashes见 `.local/vless-cross-node-copy/oracle-evolution.json`。

最终固定短包 `.local/vless-cross-node-copy/materials/{README.md,run.py,prepare.go,audit.py,setup.sh,source-origin.json}` 支持 `--repo --input --oracle-dir --run --go`，按caller target.phase/copy_edit.phase/route.phase读完整sealed literals；form缺省upstream，rich缺省只取sealed current Document，安全控件严格原TLS13/Reality5，其server-only原值完整保全；具名或list failure均支持。旧1965/2111/2115只读必要source方法与逐字节hash在source-origin，不用旧DB/key/witness/PASS或复制checkout/cache。准备、GET-existing、trigger安装/删除分别记录；directHTTP不冒称UI错误显示。

最终 `run-v7/result.json` 真实正常嵌入SPA/BuildController/SQLite通过：四保存源实际Copy（XHTTP三不同目标ID，另三原四wire），source未保存marker始终保留；每phase完整Document/full12精确比较，原六连接及matching/security/advanced/download实际控件、独立upstream Edit/未Save旧Compile/原Save、入站Basic明确副本ID。新Controller PID `1518850→1519050`、新browser profile同DB/key控件与完整Document/full12回读通过。六成功保存各仅target三列+1；46动态schema对象、22表、45行、3BLOB含非零独立A-B/watermark/history/Client/Binding/other/source/Task/revision/applied全部保持。缺下载选择UI disabled与真实HTTP400、无效目标404、inactive dangling tag真实UI409、AFTER UPDATE修改Document令SaveTx读回失败真实UI500/no data和全库rollback均通过；Go另核cause/zero result。正常polling未关闭，新key加密坏私钥在TCP前失败，sentinel零连接；两Controller SIGTERM exit0、端口释放、key原字节不变。

交付必要原件逐字节清单 `.local/vless-cross-node-copy/delivery-manifest.json` 包含固定source/input/all-oracles/seals/实际失败及成功runs/schema每表列行BLOB/DB-key/binary/取版恢复与检查日志；正常cache/browser安装/profile目录仅标明可重建，不全局prune。产品无未完成实现债；本结果是中心保存/Compile/回读与保全，不声明Core网络/Node应用/Push。PM仍须独立spec/diff/source-input-assertion审查及本人不同预封input/newDB-key亲验、验收/归档保全与精确收树，Worker不代办PM职责。

## PM 独立验收与交付

PM 已独立审完整 spec、五产品/七改动测试与原 RAW 定向测试、真实 provider/consumer、固定 Reference、全部六份材料及各版 source-input-assertion。普通 matching 只看对象/pointer存在，空 `{}` 和未完成 id/level 原值保全；旧模板只传原四覆写字段，新增 pure 下载参数未传时完整保原 inactive download。原 template 三处 six-source gate、builder/renderer 认证/组合及唯一生成链均未改。产品集成 `cf93dd2f3e59cdbccd1c9376b1ad29047ec6bb8e`，Worker 实施节另按原提交集成；本结果唯一 [PR #2118](https://github.com/wcyws/xui/pull/2118)，current/API/catalog 同 PR、永久 owner/points/call edges 不变。

派 Worker 前 PM 从 spec/原 provider 自己编写 `author-pm-oracle.py`，以 Iris/Nectar/Quartz/Topaz/Cobalt 不同输入封存 `pm-oracle-v1` 的 input、9份完整 Document/7份 full12 literal及自己的新 DB-key；seal SHA256 `4bdf12a98413507db251129fb9e3bc60cf17d481a8dfe2f425a755821623af04`。原17文件/hash、作者/方法来源和密钥原字节首次亲跑前后完全不变，预期零修订；未从 actual、Copy helper 或 Worker 输入生成 expected。参数化材料 hash 与 Worker 最终执行源码逐字节一致，完整字段比较检查 keys/types/values/数组顺序/大整数/maps/trace及config=json。

PM 本人 `pm-run-v1` 第一次正常生产构建、真实 BuildController/SQLite/嵌入 SPA 全部通过。目标保留原六完整对象；四实际页面 Copy 依次生成 `outbound-2/4/5/6`。Nectar XHTTP 的 dependency/common/download 分别显式选 `outbound-1/outbound-3/target-download`，两个 dialer 取得目标精确不同 tag；另三实际请求仅原四字段。源未保存 `pm2117-source-local-UNSAVED-4829` 始终保留，源/other 持久 Document 及目标旧对象顺序不变。

四副本六连接、matching/security与独立本地ID/tag、Sockopt/精确 uint64 HE、Mux/XMUX、下载endpoint/transport/security/socket/XMUX和父/下载opaque FinalMask均从原真实控件回读。仅原 upstream 表单将 Nectar 副本 address 改为 `nectar-independent-copy.pm2117.invalid`，未 Save Compile仍原持久literal；原 Save仅outbounds。原 Inbound Basic明确选 `outbound-6`，未 Save仍旧路由，原 Save仅inbounds。相同 DB-key 新 Controller PID `1523057→1524333`、新浏览器 profile重读四副本/下载控件及入站实际ID选择，完整Document及八次 Compile响应严格等于七份派前 full12 literal。

缺下载选择证明原 UI disabled及直接原 HTTP400；无效下载目标为直接原 HTTP404，两者不冒称 UI 显示错误。目标旧 inactive下载dangling tag冲突经真实 UI409保留输入；真实 AFTER UPDATE修改目标Document令原SaveTx读回失败，经原UI500/no data/request_id，含trigger在内的全库快照完全rollback，Go另核原cause/zero result。trigger安装/删除为独立准备提交，原GET已有Draft零写。四Copy加两Save各仅target `document/draft_version/updated_at`、版本每次+1；纯控件/Compile/启停零业务写。动态全46schema对象、22表45行3BLOB及非零独立A-B/watermark/history、Client/Binding、source/other、Task/revision/applied/key全部保全。polling保持，新key加密故意坏私钥在TCP前失败，sentinel零连接；两Controller SIGTERM正常exit0、端口释放。

PM 定向 Go（complete pure/RAW carrier、HTTP、原controller Copy/真实写后rollback、模板shared pure/gates）及原组件、REST/Page本题定向入口通过，正常生产build已包含TypeScript/Vite/Controller。原未变历史/全部字段和Core网络矩阵不重跑。Worker原B-policy夹具/各版预期及控件失败全部保原件，provider反证只支持其记录的最小版本；PM首次独立运行无预期或控件修订。没有产品实现/证明债，本题结果限定中心保存、原控件重开/Compile及保全，无新增Core/网络/Push/applied证明。

必要原件已逐字节核验并保全至 `/work/xui/.local/vless-cross-node-copy/2117/`：`worker-origin`承接原1447项及原delivery-manifest，`pm-origin`承接原作者/17文件seal/新DB-key/完整执行结果和binary；`PRESERVATION.json`逐项记录原路径→稳定路径/bytes/hash，不复制checkout/cache/Gitadmin。精确最终 review head、merge、Worker自然终态/验收/archive及干净detached树回收事实落 [Issue #2117](https://github.com/wcyws/xui/issues/2117)、原role-mailbox和该稳定目录 `PATH_MAP.md`。PM自身assigned tree/branch留SUPERVISOR；旧2115/2113/2111/2109/2107/null-r2/失败/六Sockopt/c002/PM17/old-stack及其它资源保持。
