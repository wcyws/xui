# 当前节点两种 P0 入站完整配置复制 — #1959

## 结果、职责与版本

合同 v1，源基线 `f35b99cc5d40cb9eb7d66dab670b4255fcc2dc92`。integrating `PM16-1959` 直属 `SUPERVISOR`，任务 [#1959](https://github.com/wcyws/xui/issues/1959)、tracking [#5](https://github.com/wcyws/xui/issues/5)，唯一 branch `codex/pm16-inbound-copy-1959`。产品与必要 current/catalog 同唯一 PR，由 PM 独立验收、合并、收口。

可验收结果：当前 Node 的已有 VLESS/Hysteria2 完整配置，经明确选源/新 tag/port 复制为独立新入站；现表单独立编辑→原 Save→同 DB/key 新 Controller/new browser 实际控件回读→现 Clients 显式关联已有 GlobalClient、保原源关联→原 Compile 完整配置/真实身份/maps/trace/默认路由。仅 C29-F04/F05 同源 consumer，不实现 C08-F06/C12-F01，无获准未完成债。

PM assigned `/work/xui/.worktrees/pm16-inbound-copy-1959`。唯一正式 `WORKER-PM16-1959` 直属 PM，assigned `/work/xui/.worktrees/worker-pm16-inbound-copy-1959`，从本冻结 commit 分配 **detached** 树，返回小步已验证 commits，不另建 branch/PR。Worker 初始 `gpt-6.1-sol/high`、never/full：有界 lossless append、原共享失效和已闭合 provider 可复用，默认档适用。PM Sol/max；真实 thread/非空 turn/config/list 回执在 #1959 与 PM assigned `.local/inbound-copy-form/worker-created.json`。

启动唯一链取 [docs/README](../../../README.md)、USER_REQUIREMENTS/DELIVERY、本任务；模型/职责只认 current DELIVERY。本人与上级消息箱标识如上；统一 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`、项目 Python `/work/xui/.local/role-mailbox/venv/bin/python`，通信按 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。不直读消息箱 DB、不用辅助 agent。首核本人实际 thread/非空 turn/config/root环境/never-full/assigned detached冻结HEAD/allowlist/持久列表，以 status 写来源理解、证明边界、下一步。首次真实集成 checkpoint 非审批，无冲突继续。

## 完整适用合同与真实链

完整读取 PRODUCT 产品定义/P0/高级配置与用户身份/中心保存与节点应用/中转内部凭据/非目标与不可违反边界；ARCHITECTURE 总体框架/唯一生成路径/依赖方向；PM16 WEB 的 Typed Draft workspace、Client identity/Binding workspace、Production executable；[draft-workspace-ui 完整消费行为](draft-workspace-ui.md#完整消费行为)。catalog C29-F04/F05 与直接 provider 先核 CSV/MD 同文再读适用正文，历史按问题，不递归全部旧包。

真实链：XrayPage.texts.inbounds→C29-F05复制入口→原 editGroup/formsEditKey→原 Save/REST PATCH→C10-F02→C01-F21/F22 typed Document.Inbounds→同库 GET；现 C29-F08 ClientsPage→C09-F04/C01-F16 独立完整 Binding；C10-F06 CompileFrozen 同次读 Draft/Enabled Binding/GlobalClient→preview.projectInbound→BuildNodeIR→C12-F09/F10→C17-F02，C17-F04 按原 default_outbound_id 取真实 outbound tag。Document.InboundConfig **没有 ClientRefs**；UUID/HY2Auth/CoreEmail/stat 只能来自 PM04 投影。

只读适用源码：现 XrayPage、inboundCreateFields/xhttpFields、InboundBasicEditor/fields、现协议/传输/安全/高级编辑器及 OutboundCopy；ClientsPage/Binding 原选择保存；REST Draft DTO/序列化；app/controller.go 与 httpapi/router.go 实际注册、Draft handlers；drafts/types/patch/preview/frozen_compilation、store/drafts/save、clients/assign_client/Binding repository；BuildNodeIR/两 P0 builder、CompileInbounds/MinimalRouting。只读取本题适用内容，不扩 validator。

## 完整复制行为

1. 唯一输入为当前同份 local inbounds 普通对象数组。复用现必要 lossless 读取（普通 row/string id/tag/protocol）；仅提供 VLESS/Hysteria2 源，明确展示源 ID/tag/protocol。坏 JSON/array/row 保原文本并不可复制，不造空源、修 shape 或补默认；不额外验证全部源 Core 业务合法性，其他协议不提供复制。
2. 用户明确输入非空原新 tag 与十进制整数 port1..65535，沿现创建/Basic 表示规则，不 trim/随机/自动命名/去重。只尾追加一个新对象，ID 为全部当前 ID 中首空闲 `inbound-n`（node-scoped 稳定引用）。**只改 id/tag/port，其余完整保原值**：listen、protocol_config/decryption/flow、全部 transport/security arms 与密钥/ShortIDs/证书、sockopt/final_mask/xmux、default_outbound_id/其他引用、unknown/null/presence/数值 token、有序数组。仅序列化空白变化允许；不经普通 JSON parse/stringify 舍入大数、不 normalize/删 arm/生成参数。所有原对象/顺序/引用及其他三组文本保持。
3. 提示当前节点配置副本、尚未保存、会沿用源连接/安全参数、需独立 Save 并在 Clients 明确关联已有用户；不回显秘密。复制配置不复制/生成用户、凭据、Binding、流量/额度/计数或依赖对象，不扫描重写 opaque raw 引用。复制不自动改路由，只保源 default_outbound_id；改路由仍原 Basic 明确选择。
4. 新对象立即被现 Basic/对应协议/传输/安全/高级表单选择和独立编辑。副本改动不联动源，源后续改动不联动副本。新 ID 保存前后均无自动关联；保存后用户在现 Clients 页面明确勾选两个新 ID并保原源 IDs，单独 Save Binding，再回原 Xray Compile。Client/Binding/API 只读复用，不造第二身份编辑器。
5. 打开/选源/Cancel 零 local 写。Copy Submit 仅原 editGroup；新入口 key/disabled/pending 复用 formsEditKey。相关 inbounds/outbounds 文本、全部实际受影响旧 Submit **含 no-op**、Node/API/Save/重读/恢复失效旧复制编辑；复制反向失效旧表单及两个 REALITY 迟到生成请求。core/raw 独立文本沿原机制，不新建框架/第二数据源/polling/retry。
6. Submit/local 编辑无 HTTP/写库，只有原 Save 持久，失败保 local。Validate/Compile 原 POST{}只读已保存配置/同次身份，未 Save 的复制/编辑 Compile 仍旧；不自动 Save/Compile/Push。重复 tag/port 原 Validate/Compile 真失败，原 Basic 明确纠正，不造 Web 业务 validator/新错误码/假产物。
7. local 词法保真与 typed DB 零值/unknown/null 规范化、renderer 省略/默认/排序/fingerprint/trace 派生分列，不承诺永久字节保真或所有 Core 值合法。VLESS outbound 仍 RAW+REALITY/internal service_uuid，dependency 是图引用，不是 Relay。

## 精确路径与单写者

Worker 产品只写：新 `web/src/features/xray/InboundCopyEditor.tsx`、`inboundCopyFields.ts`、`web/tests/InboundCopyEditor.component.test.mjs`；`web/src/pages/XrayPage.tsx` 仅本入口同源 local/原失效接线与复用 Clients 导航；`web/tests/XrayPage.component.test.mjs` 仅本题公共行为；`web/src/styles.css` 仅必要样式。原 inboundCreateFields/xhttpFields、全部现表单/OutboundCopy、ClientsPage/API/Go只读；不改 package/lockfile/依赖。

Worker 仅本文件末 Worker evidence 追加本人实读、实现/验证/commit/材料，不改 PM 正文/current/catalog。本人 assigned `.local/inbound-copy-form/` 可放必要 source/输入/实际结果、Go seed/typed-normalizer、Python runner/snapshot、Playwright 与缓存；正常 ignored build 产物允许，不改 tracked Go。发现额外必要路径先给 PM 实际反证，由 PM 沿 Supervisor 原位明确，未授权不改。

PM单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/inbound-copy-form.md}`；`workers/{draft-workspace-ui,inbound-create-form}.md` 仅本 consumer 路由/剩余边界；`docs/core/{STATUS,ARCHITECTURE}.md` 仅本能力/协调/缺口；`docs/catalog/active_function_ownership.csv` 与同文 `FUNCTION_CONTRACTS.md` 仅 C29-F04/F05 的 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract 必要同步。永久 owner/calls/callers/edges/points 保持，不标 C08-F06/C12-F01 已实现。共享 local/formsEditKey/current 由本 integrating PM 管理。

所有项目写在本人 assigned；shared 原指派只读。无业务/fallback/兼容删除、Go/API/schema/renderer/依赖变化、跨节点/Template/Relay/WARP/Profile/Core网络/SSH-Push授权。指定资源与独立1937/1943/1947/1950 owner不动，不migration/install/改cron/重做取版，不唤醒accepted。普通实现自主，范围/关键业务/未授权删除冲突以精确反证沿 Worker→PM→Supervisor。

## Reference 本人实读

PM本人核 manifest/只读 checkout `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`，实读 `frontend/src/lib/xray/inbound-clone.ts` 全文件、`pages/inbounds/InboundsPage.tsx` confirmClone、`CloneInboundModal.tsx` state/目标选择/submit；精确 hash/范围在 assigned `.local/inbound-copy-form/pm-reference-read.json`。Worker 必须自行实读相同适用源码、核 checkout/manifest/取舍，不冒用 PM/Supervisor 回执。

采用明确源→独立配置副本、配置与用户处理分离。XUI保显式 tag/port/local Submit/原 Save 和单独已有 Client Binding；拒绝随机port/tag、listen重写、fallback/default修配置、直接API保存、多节点传播、用户/身份/计数复制。共享checkout只读，git信任仅单命令 `git -c safe.directory=<exact path>`，不改全局 config/复制参考业务代码。

## Worker 材料与 PM 独立亲验

旧必要 source 只读入口：[/work/xui/.local/role-resources/01a11bea-2d67-7523-9d27-766315ecff40/README.md](/work/xui/.local/role-resources/01a11bea-2d67-7523-9d27-766315ecff40/README.md)（1951，Binding/full-table）、[1957 README](/work/xui/.local/role-resources/01a11cc4-1a83-7ac2-b05e-c819c3560e66/README.md)（复制/独立 literal oracle）。沿各 task-evidence/source/README.md 最小适配 runner/snapshot，不复制解包重打旧包、不重跑旧全字段/网络矩阵。新 source/输入/结果在各自 assigned `.local/inbound-copy-form/`。

Worker 同时交可运行 source README、明确输入、独立 expected/断言、命令与实际结果；normal build/migrations/new SQLite/持久 key/browser 所需前提写清，不能留到 PM 验收后重建证明入口。PM 独立审完整 diff/真实 provider-consumer/所有 executed source 输入断言，再在本人 assigned 用新 run-root **亲跑**：

1. 公共组件：两协议完整 lossless 复制、首空闲新 ID/明确 tag-port、Cancel、非 P0排除、源副本双向独立编辑；Page全部实际受影响旧 Submit含no-op双向失效、相关文本/Node/API/pending/Save/重读/恢复、两个旧生成guard、原Save失败保local。typecheck、normalproduction build、实际受影响组件，HTTP模拟与production分列。
2. unchanged `web/build-production.sh` 正常embedded SPA/现十四migrations/全新SQLite/持久SecretCodec。准备同Node一个VLESS/一个HY2 **旧源**，含嵌套安全参数、有序列表、一个最大uint64；新副本/新Binding不在seed。两副本必须从新UI Copy建立，现表单独立改一个代表值且源保原→原Save→同DB/key **新Controller/newbrowser profile** 实际两个新目标/ID/tag/port/protocol及协议/传输/安全/高级代表控件inputValue回读。不能只读textarea/API或Compile代替控件，不重验全部旧字段/组合。
3. Copy未Save前原Compile仍完整旧产物；新ID在独立Binding Save前没有自动用户，原关联保持。现 `/clients` 选已有GlobalClient，显式增加两个新ID并保原源IDs，单独Save Binding；原Compile核副本完整配置、真实UUID/HY2Auth/CoreEmail/stat、全部身份/成员/出站maps/每条trace指针和沿用source default_outbound_id的真实路由。同Client跨入站仍原稳定身份。一次duplicate tag或port的原valid=false/Compile失败无产物，经同Basic明确纠正/Save恢复即可，不追加错误矩阵。
4. 复用全schema/all-table snapshot：打开/选择/Cancel/Copy/原表单Submit/重读/Compile pure零写；每Draft Save只目标Document/version/updated_at，version恰+1，created/applied保持。Binding Save单列仅原关系获准字段变化，provider time/created语义照实。源/其他Binding、GlobalClient/统计身份、内部VLESS outbound、独立非零A/B政策/贡献/周期历史、其他Node/Draft/Task/revision/所有其他行保持。compiled新增/排序/trace偏移按稳定ID独立断言。

分列准备输入（旧源/Node/Core/API/真实中心身份/策略账本/证书-key）、normalpolling既有无效SSH-key/sentinel隔离、HTTP模拟与生产、local lossless/typedDB/renderer。只UI/local/中心持久/原Compile，无Core网络/SSH-Push声明。完整其他对象oracle由原输入与明确literal ID/tag/port/代表edit产生，不调产品copy helper推导expected。

## 完成与通信

充分证据即收口。Worker小步验证提交/append证据/材料后report delivered，立即自然final；不创建PR/合并/管理tracking。PM serial集成唯一分支、独立验收唯一产品PR、merge、Issue/#5/current/必要同步、Worker最新自然final后close/fresh精确archive-readback、正常Git/必要资源收口全部完成才向Supervisor delivered并立即自然final。PM原树和本地branch clean留Supervisor，不停PR Ready。

只保指定/未提交与必要source/实际输入结果/交接证据一次引用；可再生DB/key/binary/cache/profile正常回收，无全树ignored/Gitadmin/历史备份。精确任务/lifecycle在#1959/#5/消息箱，current只保能力合同/路由，不为最终SHA另起文档PR。

Zcode：PM fresh四公开队列为空；复制/原共享失效/独立Binding/保存编译为内聚关键结果，无冻结验收成本更低的独立旁包，不填mock/fixture队列、不等待。Worker不读、不管、不等待Zcode。

## PM 独立验收与交付

PM16-1959 本人固定审读 Worker 两提交完整 diff（最终 `4a740f9b7b327f600371336a5ce7996d9998f921`）、实际 provider-consumer/Reference、八份 executed source 的准备输入/literal expected/全对象断言及只读父 runner/seed/snapshot。不是用 Worker PASS 替代本人验收。最终产品只有新复制组件/fields、原 XrayPage 三行同源接线和必要公共组件；原 formsEditKey/pending、两个 REALITY guard、Client/Binding/Save/Compiler 与 renderer 保持。

本人 assigned [可运行 source README](/work/xui/.worktrees/pm16-inbound-copy-1959/.local/inbound-copy-form/source/README.md) 是本题材料入口；[生产结果](/work/xui/.worktrees/pm16-inbound-copy-1959/.local/inbound-copy-form/run/pm-01/summary.json)、[实际控件回读](/work/xui/.worktrees/pm16-inbound-copy-1959/.local/inbound-copy-form/run/pm-01/actual-control-readbacks.json) 与同目录 source/input/expected/全表快照/原 HTTP/编译成功失败/哈希/cleanup 为本人新运行，产品三 source hash 与实际成功 build 一致。原固定 Reference 阅读及取舍见 [Reference](../REFERENCE_NOTES.md#当前节点两种-p0-入站完整配置复制-1959)。只读复用指定旧 source，未复制解包旧包或重跑旧全字段/网络矩阵。

本人亲跑 `cd web && npm run typecheck`、`node tests/InboundCopyEditor.component.test.mjs`、`XUI_INBOUND_COPY_ONLY=1 node tests/XrayPage.component.test.mjs` 通过：两 P0 全 arms/null/unknown/精确 token/有序值、首空闲 ID、明确 tag-port/Cancel/source shape；22 个原入口与新 Copy 的双向 Submit/no-op 失效、两个迟到生成 guard、独立编辑、Save 失败保 local、相关文本/Node/API/真实 deferred pending/Save/重读/恢复。组件采用 HTTP 模拟，只证明 local/lifetime。

本人用 source README 命令在全新 `run/pm-01` 亲跑 unchanged normalproduction embedded SPA/14 migrations/新 SQLite/持久 key 通过。两个旧源仅经新 UI Copy 建立为 inbound-2/4，原 Hysteria 表单只把 HY2 副本 timeout 改为120、源保持90；原 Save 前 Compile 完整等于旧产物。原 Save 后两个新 ID 无自动用户，旧 Binding 保持。同 DB/key 新 Controller、新 profile 实际回读两目标 ID/tag/port/protocol/默认出站及 Basic decryption/flow、gRPC、REALITY 隐藏密钥/有序 ServerNames、最大 uint64 HE delay、HY2 timeout、TLS/有序 ALPN/证书路径/最大 uint64 OCSP 共7组 inputValue。现 Clients 显式选已有 client-a，保源1/3、增加副本2/4并单独 Save Binding；原 Compile 核完整副本配置、真实 UUID/HY2Auth/CoreEmail/stat、全部 maps/每条实际 trace 指针及沿用 default_outbound_id 的真实 prepared-vless 路由。一次 duplicate tag 原 valid=false/Compile500无产物，经原 Basic 明确纠正/Save 恢复完整产物。

全 schema/14表的22个浏览器阶段：18 pure 全部行保持，三 Draft Save 仅目标 Document/version/updated_at 且各+1、created/applied保持，一 Binding Save 单列仅原关系 membership/enabled/provider updated time、created及其他行保持；两正常 shutdown 另核 pure。源/其他 Binding、GlobalClient/统计身份、内部 VLESS service_uuid/RAW+REALITY、独立非零 A/B政策/贡献/周期历史及其他 Node/Draft/Task/revision 保持。只发生三 PATCH/一次 assign，Validate/Compile 原 POST{}，无自动保存/生成/Push。catalog 仅两行八允许字段，CSV/MD 全部精确镜像，其他行/section及 owner/calls/callers/edges/points保持；检查记录在 assigned catalog-final-scope.json。

准备的 Node/Core/API/两旧源、证书-key、已有真实中心身份与独立政策历史为明确输入；normal polling 开启，以原无效加密 SSH-key/sentinel 隔离并实得零 TCP 连接，两个 Controller 正常停止。生产用 renderer 原支持的 matching 单 security arm，local 组件另证全 arms/null/unknown/词法精确；typed DB 规范化、renderer 省略/排序/派生指针分列，不扩大 validator 或声称每个 Core 值合法。仅 UI/local/中心持久/原 Compile，无 Core网络/SSH-Push、跨节点 C08-F06/C12-F01、自动身份/凭据/Binding/流量或引用改写，无债。

产品及必要 current/catalog 同 [唯一产品 PR #1960](https://github.com/wcyws/xui/pull/1960)；精确合并/Issue/#5/Worker 自然终态 close/fresh archive-readback/正常 Git 与必要资源终态落 #1959/消息箱。PM 全部尾项闭合后才 delivered/立即自然 final，PM 原树/local branch clean 留 Supervisor；本段不预写未来生命周期。

## Worker evidence (append only)

### Worker 首个已验证产品步（2026-10-09）

本人 thread `01a11d1a-7af4-7b01-ade5-c06a5c0a5f6c` / turn `01a11d1a-7bc6-77a1-a88d-8f554e1b9b33`，实际 Sol/high、never/full、root 自有 HOME/CODEX_HOME，assigned clean detached 冻结 HEAD 核验后已实际 ff 集成 PM current commit `7ab27b05c39eff8e4f1a818e0130c4789e039bec`。身份/持久列表/配置必要字段与 Reference 本人阅读 hash 在 assigned `.local/inbound-copy-form/`，未复用上级实读声明。本人核固定 3x-ui checkout/manifest `2730e4d071ae7d05225d44930463fccfa89b630e`，读 inbound-clone 全文件、InboundsPage confirmClone、CloneInboundModal 全文件；采用显式源和独立配置副本/身份分离，拒绝随机命名端口、listen重写、fallback、直接保存、多节点及用户计数复制。

新 InboundCopyEditor/inboundCopyFields 只复用 readXHTTPInbounds 的必要 lossless row 读取，尾追加只改 id/tag/port；XrayPage 挂同 texts.inbounds、原 editGroup/formsEditKey/pending/现 Clients 导航，无额外样式或 provider 改动。`node web/tests/InboundCopyEditor.component.test.mjs`、`XUI_INBOUND_COPY_ONLY=1 node web/tests/XrayPage.component.test.mjs` 与 `cd web && npm run typecheck` 通过。公共两 P0 全对象/精确数值/null/unknown/顺序保真、首空闲 ID、明确 tag-port/Cancel/非P0排除；Page 21 原入口双向 Submit（含 no-op）、两个迟到生成 guard、源副本双向原 Basic 编辑、Save 失败保 local、相关文本/Node/API/pending/Save/重读/恢复通过。组件 HTTP 模拟，仅证明 local/lifetime；production/控件重开/Binding/Compile 尚待本题新运行，旧矩阵不重跑。

### Worker 完整关键路径交付（2026-10-09）

首个产品提交 `a9ec44509b33a0a0371f3d7d3e041db792b2b508`。随后补齐另一个实际 VLESS outbound FinalMask Submit，公共 Page 共 **22** 原入口双向失效/no-op，并用真正 deferred Compile pending 核 disabled；本题组件、Page 和原 OutboundCopy 有界回归均通过，日志在 assigned `.local/inbound-copy-form/component-*.log`。没有 Go/API/schema/renderer/依赖/旧表单产品改动，未用辅助 agent。相关未变合同/本人阅读复用；直接链与实际注册/Binding/身份投影/两 P0 编译/默认路由已按本题适用源码核读。

可重跑入口为 assigned [source/README.md](/work/xui/.worktrees/pm16-inbound-copy-1959/.local/inbound-copy-form/worker-evidence/source/README.md)，含 runner、准备输入、独立 literal expected、全对象断言和边界。本人只读复用指定 1951/1957 稳定 README/source 及其 common runner/snapshot，没有复制解包旧包或重跑旧全字段/网络矩阵。执行输入/父 source/产品 build hashes 在新运行 `run/worker-06`，README 列明正常 embedded build、新十四 migrations/SQLite/持久 key、同 DB/key 新 Controller/new browser profile 和必要工具。

`run/worker-06/summary.json`、`actual-control-readbacks.json` 与两个 browser 日志为本次真实成功结果：两副本只经新 Copy UI 建立为 inbound-2/inbound-4；仅副本 HY2 timeout 经现表单改为120，源保持90。原 Save 前 Compile 全旧产物；原 Save 后新 ID 无自动身份，原关联保持。新进程/profile 实际回读两新目标 Basic ID/tag/port/protocol/默认出站及 decryption/flow、gRPC ServiceName、REALITY 密钥/有序 ServerNames、最大 uint64 Happy Eyeballs、HY2 timeout、TLS/有序 ALPN/证书路径/最大 uint64 OCSP 共7组代表控件 inputValue，Cancel 不写。现 Clients 显式保 inbound-1/3 并增加2/4，独立 Save 同一已有 client-a Binding；原 Compile 全副本配置、真实 UUID/HY2Auth/CoreEmail/stat、完整身份/成员/出站 maps、每条实际 trace 指针、源 default_outbound_id 的 prepared-vless 路由均与独立 oracle 一致。一次 duplicate tag 原 valid=false/Compile500无产物，同 Basic 纠正/Save 后完整产物恢复。

生产22阶段每次核完整 schema/14表：18 pure阶段全部行保持；3次 Draft Save 仅目标 Document/version/updated_at、version恰+1、created/applied保持；1次 Binding Save 单列仅原关系 membership/enabled/provider updated time，created及所有其他行保持。独立非零 A/B政策/贡献/历史、其他身份/Binding/Node/Draft/Task/revision、内部 VLESS outbound 均保原；两次正常 Controller shutdown另核全表pure。原HTTP仅3 PATCH及1 assign，Validate/Compile原 POST{}，无自动Save/Push/生成。cleanup.json确认两个Controller停止、正常polling开启及既有无效加密SSH-key/sentinel隔离零连接。

生产准备输入只放原renderer允许的单个匹配security arm；本地组件另证全arms/null/unknown/精确token保真。local词法、typedDB规范化、renderer省略/排序/派生指针分列，未把准备fixture合法性当Web新validator。此结果仅UI/local/中心持久/原Compile，不声明Core网络/SSH-Push或所有Core值合法；PM须审source/input/assertions并在本人assigned新root独立亲跑。可再生DB/key/binary/cache/profile正常回收，保必要source/input/真实结果一次引用；最终提交/交付入口在 assigned `.local/inbound-copy-form/DELIVERY.md`。
