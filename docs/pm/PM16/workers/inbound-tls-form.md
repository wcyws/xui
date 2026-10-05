# 已有 VLESS/Hysteria2 入站 TLS 表单 — #1880

合同 v1。integrating PM `PM16-1880` 直属 `SUPERVISOR`，唯一正式 Worker `WORKER-PM16-1880` 直属 PM。[任务 #1880](https://github.com/wcyws/xui/issues/1880)、[tracking #5](https://github.com/wcyws/xui/issues/5)，涉及 C29-F04/F05 的已有入站安全表单子集，永久 ownership/点数不变。完整上位指派 `/work/xui/.local/supervisor-tls-form-20261005/assignment.md` 与 Issue 同文；本合同落实其交互与证明，不覆盖上位要求。

PM assigned `/work/xui/.worktrees/pm16-inbound-tls-form-1880`，唯一产品 branch `codex/pm16-inbound-tls-form-1880`，源基线 `090eededb648a50130d00d9c90432aeacdce4dca`。PM提交本冻结后，从该提交分配 `/work/xui/.worktrees/worker-pm16-inbound-tls-form-1880` **detached**。Worker返回连续已验证提交，不创建第二branch/PR；exact冻结SHA、thread/turn/config/独立列表和启动回执取本题local `requests/worker-created.json` 与#1880。本题local根 `/work/xui/.local/pm16-inbound-tls-form-1880-20261005`。

Worker初始 `gpt-6.1-sol/high`、never/full：既有typed provider、lossless字段控件和生产证明入口可复用，主要是有界数组/证书行与同源接线，用DELIVERY默认档；PM actual `gpt-6.1-sol/max`。自然新turn按真实难点沿原thread升档，无辅助agent授权。

## 结果与完整适用来源

用户明确选已有 `protocol=vless|hysteria2`、`security.Kind=tls` 入站，完整TLS16/证书6在同local Draft编辑，经原Save/同库进程新页面重开/Compile及原网页显式Push改变实际TLS配置，原合法身份新连接保持、错误身份拒绝。到本能力、文档与正式生命周期尾项结束；REALITY、新建/删除/复制/重排入站、protocol/transport切换、出站/Profile/ACME/文件分发仍为独立目标，无本题债或业务代码删除授权。

启动 [docs/README](../../../README.md) 完整 → [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)/[DELIVERY](../../../core/DELIVERY.md) 完整 → 本任务完整；PM16 [README](../README.md) 当前1880与[WEB typed Draft workspace](../WEB.md#typed-draft-workspace)/production executable完整相关消费行为。适用来源必须读完整章节，不递归历史：

- PRODUCT产品定义/P0/高级配置与身份/中心保存与节点应用/[TLS allowInsecure映射](../../../core/PRODUCT.md#tls-allowinsecure-与-pinned-xray-映射)；CONFIG_FIELDS传输与安全分层、两P0入站。
- ARCHITECTURE总体框架/[单一生成路径](../../../core/ARCHITECTURE.md#4-xray-配置有单一生成路径)/依赖方向。
- catalog C29-F04/F05、C15-F02/F03、C10-F06；[原Draft API](../../../catalog/API_COMMANDS.md#c02-f17-draft-get-http冻结) GET/PATCH/Validate/Compile完整合同。相同CSV/MD正文PM已核同文读一次；C10-F02/C02-F17五处旧措辞非同文但含义一致，差异在 `preflight/catalog-equivalence.json`，本任务不改其行或新定行为。
- [原workspace完整消费行为](draft-workspace-ui.md#完整消费行为)、[Hysteria对象/状态边界](hysteria-inbound-form.md#对象操作与字段分组)、[C15-F02矩阵](../../PM06/workers/C15-F02.md)和[C15-F03 TLS合同](../../PM06/workers/C15-F03.md)完整。复用1865→1867结论，不重启accepted角色或重验旧流水。
- 提交/同步取GITHUB；首核/通信/交付取CODEX_ROLE_WORKFLOW对应章节。Worker不读、管理或等待Zcode。

## 当前值与表单操作

唯一输入是当前 `texts.inbounds`，不从GET旧对象或最终Core JSON重建。只选择已有两P0/Kind=tls；id、tag、protocol、transport.Kind、security.Kind按真实值只读。security/TLS必须为对象；坏JSON/必要对象形状报错保原文本，不修Kind/arm或补默认。原安全矩阵保持：VLESS的RAW/XHTTP/WS/gRPC+TLS；Hysteria2必须Hysteria+TLS；其他组合留原后端报错，不自动降级。

前15成员默认 **Keep / Set / Unset**：Keep不写，Set只写明确值，Unset只删该成员。未编辑absent/null/空/false/0/原非法值、未知于编辑器的字段、其他入站/组全部保持。字符串原样，折叠/显示切换不trim/seed/清值；只检本次Set的类型与表示范围，业务版本/组合留原provider。

ALPN/CurvePreferences用string逐行输入与明确Add/Remove；空行值、重复和顺序保持，零行Set为 `[]`。不按逗号/空白拆分。Keep仍保原值，Unset只删键；原不合法成员可Keep。

Certificates默认 **Keep original list**，完整保absent/null/[]与原条目。明确 **Use list / edit entries** 复用现列表，原absent/null仅建空 `[]`；明确 **Unset certificates** 只删Certificates。Use下每条六成员Keep/Set/Unset；明确Add certificate追加空 `{}`，Remove certificate只移除所选条目，保其余条目与本轮编辑对应。无差异且原已是列表为no-op，取消全部不提交；无默认证书seed、条目排序或inline PEM。必要形状为数组/对象条目，坏形状报错保JSON，不猜转换。

提交只把目标明确TLS差异写回同 `texts.inbounds`；取消/no-op返回原文本。lossless parse/stringify保未编辑数字token（大整数/指数/小数尾零）、对象/数组顺序与presence，允许局部排版变。Go保存scalar absent/null会规范化零值并输出现成员，证书 `omitempty` 省略空/false/0；数组按原nil/empty语义保存。local词法保真不等于DB原字节保真。

打开绑定当前文本/目标。相关inbounds修改、任一原表单提交（含no-op）、Node/目标/API变化、workspace pending、Save/重读/恢复开始或返回失效旧TLS编辑。复用原inboundsEditKey/disabled/lifetime guard；其他三组local保持，提交沿editGroup清validation/preview/Diff。原Save失败保已提交local；Save只持久Draft，Compile只读已保存值，只有原显式Push应用。原basic/XHTTP/XMUX/WS/gRPC/Hysteria/JSON/history/restore/Diff保留，无新API/缓存/第二配置源/自动Save-Push/轮询重试。

## 全字段与原 renderer 边界

typed路径 `inbounds[].security.TLS`，前15键使用Go名，证书成员使用真实JSON tag；不是最终Xray lowercase载体。

| TLS成员 | Set类型 | 当前入站输出/作用 |
|---|---|---|
| ServerName | string | 保存；仅出站输出，入站不生效 |
| ALPN | string[]行 | 共同输出alpn |
| MinVersion / MaxVersion | string | 共同输出min/maxVersion；空或1.0/1.1/1.2/1.3映射由原后端检查 |
| CipherSuites | string | 共同输出cipherSuites |
| AllowInsecure | boolean | 保存；true原Compile typed error/零产物，false不输出旧wire键 |
| Fingerprint | string | 保存；仅出站输出，入站不生效 |
| RejectUnknownSNI | boolean | 入站输出rejectUnknownSni |
| DisableSystemRoot | boolean | 保存；仅出站输出，入站不生效 |
| EnableSessionResumption | boolean | 共同输出enableSessionResumption |
| CurvePreferences | string[]行 | 共同输出curvePreferences |
| PinnedPeerCertSHA256 | string | 保存；仅出站输出，入站不生效；不是数组 |
| VerifyPeerCertByName | string | 保存；仅出站输出，入站不生效 |
| ECHServerKeys | string | 入站输出echServerKeys，值不公开、不生成/解析密钥 |
| ECHConfigList | string | 保存；仅出站输出，入站不生效 |
| Certificates | 列表/对象条目 | 入站输出certificates |

| 证书成员 | Set类型 | 输入边界 |
|---|---|---|
| certificateFile / keyFile | 原样string | 目标Node已有certificate/private-key文件路径，不探测/上传/分发 |
| usage | 原样string | 可提示encipherment/verify/issue，Core解释留原后端 |
| ocspStapling | uint64 | JSON无符号十进制整数 `0..18446744073709551615`，BigInt检范围、LosslessNumber写，不用JS Number |
| oneTimeLoading / buildChain | boolean | 明确true/false，local false/0/空与后端omitempty分开说明 |

建议常用ALPN/min-max/CipherSuites/证书，高级服务端RejectUnknownSNI/session/curves/ECH，六个仅保存字段注明入站不生效；AllowInsecure明确版本限制。Worker自主组织React交互；提示不能禁保存AllowInsecure、代填pin/name、放宽认证或把Compile错误当成功。

## provider/consumer 与 Reference

只读provider：`internal/controller/drafts/{types,document,patch,preview,frozen_compilation}.go`，`internal/xraymodel/security/{security,tls,validation}.go`、`node.go`、`inbound/{vless,hysteria2}.go`、`compiler/inbounds.go`。链：表单→XrayPage原Save/PATCH→同库typed Draft→CompileFrozen/BuildNodeIR/两P0 typed inbound→ValidateSecurity/RenderTLSSettings(side=inbound)→原Compiler→原显式Push的Frozen/revision/Bundle→SSH/SFTP/CLI/UDS/Agent/固定官方Core。身份来自PM04 Client/Binding，表单无直接renderer/HTTP/SSH/Apply调用。

只读UI起点XrayPage、现features/xray编辑控件与lossless-json/公共组件测试，复用现组件，不增schema框架或依赖。Worker自己实际读以下共享Reference并记录取舍，不只引用PM已读：

- `/work/xui/reference_projects/MHSanaei__3x-ui` HEAD `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/inbounds/form/security/tls.tsx`、`frontend/src/schemas/protocols/security/tls.ts`。采用字段分组/证书列表/显式增减；拒绝默认seed/trim/分隔转换/枚举缩减/inline PEM/证书与密钥生成、MasterKeyLog/ECH sockopt/新依赖。
- `/work/xui/reference_projects/Xray-core` HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/transport_security.go`完整TLSConfig/TLSCertConfig/Build。真实uint64/文件路径/removed AllowInsecure为依据；side-filter服从XUI C15-F03。观察证书/协商可定向读 `transport/internet/tls/config.go`。

PM已实核HEAD/干净状态并读源码，文件SHA256见本题 `preflight/reference-read.json`；不复制Reference业务代码，不重派750/重验旧VM。

## 单写路径与资源

Worker产品写入仅以下路径，非必要不改：

```text
web/src/pages/XrayPage.tsx
web/src/features/xray/InboundTLSEditor.tsx
web/src/features/xray/tlsFields.ts
web/src/features/xray/InboundTLSCertificateFields.tsx  # 仅确需子组件
web/src/features/xray/xhttpFields.ts                  # 仅必要字段控件复用，原行为保持
web/src/features/xray/InboundXMUXFields.tsx             # 仅必要字段控件复用，原行为保持
web/src/styles.css                                    # 仅本表单
web/tests/InboundTLSEditor.component.test.mjs
web/tests/XrayPage.component.test.mjs
web/package.json                                     # 仅确需注册测试，无依赖/lock变更
```

其余API/backend/旧表单/共享Reference只读。超路径必要性先给PM具体文件/影响，PM沿直属Supervisor处理，不静默扩大。Worker不写tracked文档/catalog、不创建PR/合并；PM单写本任务与assignment指定current/catalog，同唯一产品PR。

Worker全部新脚本/overlay/browser/DB/cache/attempt/证据置本题local `worker/`，PM独立运行置 `proof/`/`runs/`；TMP/XDG/npm/Go cache归本题local，标准ignored build输出按实际映射保全。原材料只读参考入口设计：`/work/xui/.local/pm16-hysteria-inbound-form-1867-20261004/proof/{production-proof_test,production-node-helper_test,production-ssh-helper_test}.go` 和 `browser/production-browser.mjs`。在本题复制/最小适配、运行新实例；不改/复跑旧fixture/Node/VM/tree/ref/bundle/shared.local/c002/1498/PRIVATE/public H-R，不接管1871/1872/1856或维护1821/1840/1842。

所有新attempt包括失败项保留。资源给小映射及机器manifest（路径/type/size/hash/raw symlink/空目录/作用/停止状态），巨大清单仅机器查。完整Git history bundle与被回收Worker generated/local保全核验后normal回收干净detached树；PM原assigned树留Supervisor，其余资源保持。

## Worker 材料与 PM 亲验

Worker同任务交可运行入口/前提，材料在 `worker/proof/`、入口命令在 `worker/verification.md`。复用现正常build/薄Go overlay/browser入口，不向产品树塞实验框架。必须运行所验checkout的正常 `web/build-production.sh` executable嵌入SPA与真实生产migrations/SQLite；新TLS值通过表单而非JSON textarea/API拦截输入。预备数据用原service/repository/HTTP，不直接改业务DB；真实保存失败用隔离同库实际repository/closed DB等失败并保恢复入口，不mock response。

1. 公共组件实际交互：TLS16/证书6、列表增减、string[]空/重复/顺序、uint64最大/越界拒绝/无舍入、Keep/Set/Unset/local保真/取消/no-op/折叠不清值、原Save失败保local与文本/目标/pending隔离、原表单/history/restore/Diff受影响行为。typecheck/build与必要受影响组件足够，不追加全量协议/安全/覆盖率矩阵。
2. 新生产两P0：各由TLS表单原Save→真实GET→同库进程/新页面重开→Compile，真实版本/保存来源、完整字段表达和准确side-filter有据；至少一次实际保存失败保local与中心状态。Save/Compile零隐式SSH/Apply，身份/Binding/A-B/账本历史/旧Bundle保持。
3. 真实AllowInsecure=true：表单保存成功，原Compile失败/无成功产物，持久字段仍true；同表单显式false修正并原Save/Compile恢复，wire无旧allowInsecure。不能mock/自动修正。
4. 一条代表性VLESS+RAW+TLS应用链：预备证书A/B具有相同合法SAN/可信CA、原身份/Binding/A-B/旧Bundle。初始A/TLS1.2可连接；新表单换certificateFile/keyFile至B、MinVersion=MaxVersion=1.3，Save/Compile/重开期间仍服务A/1.2。随后一次**原网页显式Push**→真实SSH/SFTP/CLI/UDS/Agent/固定官方Core，观察B指纹/TLS1.3，TLS1.2负控失败；原合法身份新连接保持、错误身份拒绝。若真实入口有不同更短观察方式，先带证据给PM同合同决定，不能只证最终JSON。两P0保存编译和一条实际应用已足够，不重跑1859–1867/TLS全矩阵。
5. 披露预备Node/SSH/service、TLS/CA、身份Binding/A-B与system-manager隔离，不称本题创建/分发这些能力，不计完整Bootstrap/宿主systemd/ACME。私钥/凭据/ECH值不公开日志/评论/截图；私有运行材料0600保全，公开只列安全字段/指纹/事实。生产样本不需把uint64极值应用Core。

PM独立读diff/真实provider-consumer、检查输入/断言并亲跑2–4关键路径，可复用Worker材料但不以PASS文本代替判断、不重写相同入口。证据充分更新同PR current/catalog、review exact head、合并及Issue/Worker/全部本题资源收口；无blocker继续，不等新增审批。

## 通信与停止位置

唯一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享箱 `/work/xui/.local/role-mailbox/state.sqlite3`；本人 `WORKER-PM16-1880` / 上级 `PM16-1880`，PM上级 `SUPERVISOR`。首核 actual thread/非空turn/model/effort/never-full、自有capi HOME/CODEX_HOME/config/auth/sudo、assigned detached/HEAD/独立列表及所读版本后status回执，说明现provider已证明什么、本题还要交什么及下一动作。按CODEX_ROLE_WORKFLOW通信章节执行，规则只取DELIVERY/GITHUB。

首次真实consumer集成Worker→PM checkpoint后继续；反证/路径问题沿Worker→PM，跨目标/ownership/产品裁决才PM→Supervisor。变化在原合同提交/实际取版并回执。完成连续commits/可运行材料/验证限制/资源映射后delivered+自然final，不等accept、不自归档。PM核自然completed/error=null/final，独立验收后accept、精确archive/list读回、normal资源收口。整个1880能力及尾项后PM向Supervisor delivered/natural final；只等Worker时PM自然结束turn，由重要事件接续。理解/上下文触发按DELIVERY原链decision交接，保任务/成果。

PM自然规划四公开Zcode label均0，29 OpenPR/40heads与10个既有保全nonPR一致；本表单/同源保存编译/实际应用是主线紧密结果，无独立值得拆出的包。

## 实现与验收证据

冻结提交 `b561f39ce98c9d0aabe28d8c7d33022446222724`；首核版本/Reference/CSV-MD核对在本题preflight。唯一Worker原thread `01a109d9-9d98-7103-8f1a-d4e2ebbe5db2`、首turn `01a109d9-9e55-7152-addc-c776dade6f05` 已启动，actual Sol/high、never/full、assigned detached/HEAD与独立列表一致；请求/创建/list证据在requests/#1880。实现、PM亲验及Git/Role/资源终态取得后记录，不能预写merge/accept/archive。

## 同角色接续（首次压缩，2026-10-05）

触发：本任PM thread `01a109cd-3fa3-7e23-8b7c-5e9a4deae78a` / 本turn `01a109dd-f925-71a1-a2fd-ad380907c3e7` 在 `2026-10-05T02:23:18.386Z` 首次上下文压缩。已知次数1，自己的rollout仅提取压缩事件与当前配置，证据 `preflight/compaction-handoff.json`。按当前DELIVERY首次压缩硬边界，本任停止业务判断、尚未开始的产品集成/亲验/accept/merge/回收，只保全移交，以`decision`交直属Supervisor安排同角色继任；不是交付或新增审批。上级仍为Supervisor thread `01a109c6-0513-79a0-8a93-1a8c63962f99`，本人actual Sol/max、never/full及原assigned cwd匹配，无显式pause。继任尚未创建，本任不自建、不换绑、不归档。

本任已交的是冻结合同与启动事实：产品PR [#1881](https://github.com/wcyws/xui/pull/1881) 为唯一Draft、base main，原文档head `86be982cd3ec83faf81c2b0f8047ed4ca879922f`；本次只补接续文档，准确发布head取#1880交接评论。Worker原detached树核得提交 `88267e5a007987cc0865fb8e26f6da5498043cc4`，取样时工作树clean、原turn仍inProgress/error=null/actual Sol-high，代码尚未集成PM分支。该提交仅作保全定位，未做diff/断言/生产证据验收，Worker仍可按原合同提交后续成果。

待处理checkpoint为role-mailbox message `752` / notification `rm-4246010967d8459d91a323cb427a81c7`，Worker于 `2026-10-05T02:21:44.294+00:00` 报告TLS16/证书6已通过原editGroup进入同texts.inbounds与原REST Save，公共组件及typecheck通过，uint64/逐行string[]/模拟Save500与no-op失效有检查。证据 `worker/attempts/xray-component-03.log` 存在；这里只接收其声明并移交，未读断言或判PASS，不代替PM亲验。Worker明确尚需真实SQLite两P0保存/同库重开/Compile、AllowInsecure真失败恢复、VLESS证书A→B与TLS1.2→1.3原显式Push。checkpoint逐条handle只表示接收/保全移交，不能accept；实际handle/decision回执见本题requests交接证据。

首次压缩触发时Worker仍在执行，故按异常交接保留唯一产品写入owner/原绑定/合同，PM不能继续等齐或启动验收。之后Worker已回归（见下段），不再称仍有在途Worker执行；本任仍只写已获准PM文档和本题local，不因新重要事件撤销交接。不打断/重建Worker、不用pause阻断通知，返修仍由新绑定PM沿原合同处理。无在途PM生产运行/SSH/Apply/DB写入或合并，PM产品验证、Worker accept/archive、本题资源最终manifest/bundle/回收、Issue/tracking关闭均未做。

Worker最终回归：message `756` / notification `rm-067b807de19a4b9094d145dc5f2e8d98`，于 `2026-10-05T02:28:45.086+00:00` delivered。原thread/首turn live已idle、completed/error=null、actual Sol/high；detached最终HEAD `2b551f3f51598b5d60cb24762fa061954f166236`且树clean，本任仅核元数据与材料存在性，尚未核final item/产品diff/输入断言或亲跑。Worker称最终head正常生产嵌入SPA/14migrations/SQLite两P0保存重开Compile、实际SQL500保local、AllowInsecure真实失败恢复及一条原显式Push证书A→B/TLS1.2→1.3/身份正负控已复跑；这是待独立验收的声明。入口 `worker/proof/run.sh`，说明 `worker/verification.md`，安全摘要/实际保全核验 `requests/delivery-756-handoff.json`，其 `worker/attempts/reproduction-final.log`、`worker/preflight/final-artifacts.json`、`worker/resource-manifest.json` 均存在。handle仅接收并移交，accept/集成/亲验/合并与资源收口交正式继任，当前仍不验收；准确发布/handle/decision回执取本题requests和#1880接续评论。

下一任由Supervisor沿原创建权限安排；核本任最新自然final、completed/error=null及无在途执行后takeover同一PM Role，Worker绑定保持。严格从assignment及docs唯一启动链定向读取本任务/current/适用合同与所读版本，fresh核Git/GitHub/两Role和暂停/消息/指令；checkpoint的已核事实与未核声明分开回答。然后收原Worker连续提交/可运行材料，独立检查真实provider-consumer、按本合同亲验关键路径，必要返修仍沿唯一Worker，能力集成checkpoint、同唯一PR产品/current/catalog、exact-head review/merge及完整生命周期/资源收口后才PM delivered。不把首次检查点视作已交付，不因换任重跑旧1865→1867矩阵或接管其他目标。

本题local `handoff.md` 是准确版本/请求/事件与待办的小入口；`resource-map.md` 为小资源映射，根 `resource-manifest.json` 只是Worker启动时的初始机器清单，不能作为最终停止/回收证据，Worker最终声明的机器清单在 `worker/resource-manifest.json`待独立核验。所有原新attempt/DB/cache/证明和两工作树保留，未验收不回收；旧保全资源不动。请求、取版、发布及实际处理回执在本题 `requests/`，完整历史仅按入口查，不复制进启动链。

## 正式继任与本轮停止位置

唯一正式继任 `01a109e4-9f87-7743-9c41-4cda2d3cf205` / 首turn `01a109e4-9fea-7c50-995a-7785a0a950eb` 已核actual Sol/max、never/full、自有capi环境/认证权属、assigned唯一branch/HEAD/独立持久列表及规则blob/SHA256。完整理解回执 `successor-ready.json`；旧任最新turn `01a109e4-64fb-7430-a744-e49f380f1964` 已fresh核自然final、completed/error=null与无在途队列，随后接管原PM16-1880、再核无活动后精确archive/list读回。创建/ready、接管、归档分别取证，见 `requests/successor-handoff-complete.json` 及[#1880](https://github.com/wcyws/xui/issues/1880#issuecomment-5987121361)/[tracking5](https://github.com/wcyws/xui/issues/5#issuecomment-5987121576)。上段“尚未创建”等取样属于旧任历史，不是当前执行指令；未ack旧任收到的原指令。

原Worker/thread/detached与v1保持。已独立读delivery756连续diff、实际Draft/IR/Compiler与XrayPage consumer；产品 `88267e5a→2b551f3f` 已cherry-pick为 `ba9a616c→29bd9dbc20c8efafc949d97c7a2695c5e227ec25`，受影响TLS/Xray/XHTTP/Hysteria/transport组件及typecheck通过（REST模拟仅组件边界，`proof/pm-ui-checks.json`）。独立发现证明入口覆盖CODEX_HOME且用CREATE/DROP TRIGGER直接改schema，沿原Worker必要返修；原请求 `pm16-1880-proof-entry-repair-20261005` 和同thread新turn `01a109eb-415a-7cf0-96aa-277e539d699d` 保留。原Worker仍是证明材料唯一作者，本PM不改其在途材料；其修后原结果保全终包762及自然final已返回，PM复制同hash必要原入口至独立材料并从fixed head525a490c亲验通过，详见下段。exact review/merge、Worker accept/archive与全资源实际收口以原Issue最终包为准。

已完整取得原assignment及v1，最新仅追加停派节，SHA256 `83bfe5648de4c383690e80f101610f23bd91fe8750f8c8edff789531b82beefa`。用户原文[“停止派发新任务, 等待本轮收敛后暂停”](https://github.com/wcyws/xui/issues/1403#issuecomment-5987116349)立即停止新独立任务，只继续本1880必要返修/独立亲验/唯一PR1881合并、原Worker/PM自然生命周期与全资源尾项；完整后delivered/natural final，Supervisor高层收口后显式pause，当前无提前pause或下一能力派遣。永久规则、allowlist/owner与其他独立任务/保全资源不变。

本继任在 `2026-10-05T02:38:22.081Z` 首次压缩，已知次数1、原rollout事件取证；当即停止业务并准备移交后，用户直接明确“请注意本轮无需交接, 你持续收敛 (仅限本轮, 我特批)”。仅此轮依该明确授权继续，不重置次数、不改DELIVERY、不安排第二继任；原文/触发/事实入口 `requests/user-current-round-exception.json`，对Supervisor能力检查点message759。

## PM 独立验收与交付

产品仅七个授权Web文件：InboundTLSEditor/tlsFields组织已有两P0的TLS16/证书6，必要共享XHTTPField控件增加string[]/uint64与ECH隐藏；XrayPage原inboundsEditKey/pending→editGroup接线，两个公共组件入口覆盖完整字段/证书行/uint64/presence/词法/取消/no-op/坏shape及原consumer失效隔离。实际独立读完整diff与原BuildController/HTTP/PatchService/repository/CompileFrozen/BuildNodeIR/ValidateSecurity/RenderTLSSettings消费链，无新API/backend/依赖/第二真值/业务删除。组件HEAD `29bd9dbc20c8efafc949d97c7a2695c5e227ec25` 与亲验HEAD `525a490c00f91e344d4b8de7c08dfcb0358e579c` 产品代码相同，中间仅获准文档；typecheck、TLS/Xray/XHTTP/Hysteria/transport受影响组件和正常 `web/build-production.sh` 均通过。组件REST模拟不算产品生产证明。

原Worker修后delivery762已核原thread最新turn `01a109f0-f7d8-7cd3-9f99-af30d16467fc` 自然final、completed/error=null、runtime idle与queue空；原author的verification/artifact/hash/manifest与修后结果一致，旧汇总及全部失败attempt保留。PM复用同hash入口/薄Go overlay/browser源码至 `proof/pm-material-01`、复制本题缓存并在PM新 `runs/t-1005605390` 执行，未重写证明或修改Worker在途材料。选中的唯一test为 `TestInboundTLSFormEmbeddedSPAOriginalPush`，exit0；正常Controller executable嵌入SPA、14生产migrations（2001–2014）与真实SQLite/原REST/PM04/IR/Compiler，浏览器新TLS表单输入两P0全部16字段与证书6，无JSON textarea编辑/API拦截。

真实失败以文件系统POSIX WAL_WRITE_LOCK竞争使正常Controller原PATCH返回500，不执行SQL写入或schema建删；local四组/原version/applied、全部14中心表/sqlite_master与Node表/runtime文件/SSH计数保持。F_UNLCK+close后原Save200仅Draft/version/time变；真实GET的TLS与所有明确表单输入一致，Compile200为原side-filter最终JSON，六出站专属字段不在入站wire，原raw大整数/身份保持。AllowInsecure=true经同表单保存成功，原HTTP Compile500无data/preview；同库真实PreviewService.CompileFrozen返回零Frozen与 `security.tls_allow_insecure_unsupported`，同表单显式false/原Save/Compile恢复且旧wire键不输出。正常关Controller后以同DB/key新进程、浏览器新page重开，完整保存值/metadata再Compile保持；Save/Compile零隐式SSH/Apply。

预备原baseline Push后证书A/TLS1.2；保存/编译/重开期间仍A/1.2。原网页仅一次显式Push→真实认证SSH/SFTP→xnode CLI→UDS→实际Agent→固定官方Core26.7.28/5ca6f4b整体succeeded/applied，新revision与原baseline不同。实际CA/SAN校验的peer fingerprint由A变B，协商TLS1.3；强制TLS1.2失败。前后均用新的官方VLESS客户端进程，原合法身份隧道成功、错误身份拒绝；原身份/Binding/A-B/账本历史/旧Bundle保持，Push不改已保存version/time。浏览器原手动Refresh确认完成；15个真实API请求/各阶段方法状态在安全network材料中。

全部实际新Controller/Core/Agent/SSH/browser已正常停止；PM顺序核本题run进程与openfd空，首次并发只读验库产生的临时fd观察保留且随后排空，不把该观察当服务遗留。原Worker/current/PR/Git/资源最终事实取#1880/tracking5终包，不预写未完成accept/archive/merge。证据根为本题local：`proof/pm-ui-checks.json`、`pm-independent-review.json`、`pm-production-start.json`、`pm-production-result.json`、`pm-production-verified.json`、`pm-production-01.log`、`pm-runtime-after-inspection.json`；新run中的production/browser/network/save-failure/typed-error及private输入全部保留。真实Controller SHA256 `d19469561a6104f1c724668135029463d88a3850ffdf7c453d81f829d1ac83b8`，官方Core SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。

明确预备全新Node/SSH信任/原凭据/AgentDB/canonical service/API、CA与同合法SAN的A/B ECDSA P256叶证书和目标已有文件、原PM04 VLESS/HY2身份/Binding、A-B1GiB、原baseline Bundle及历史贡献、精确本地Freedom marker规则。systemctl/busctl/proot仅隔离宿主管理/FHS命令，实际官方Core/proc/API/Stats/SSH-SFTP/CLI-UDS/Agent运行；不称宿主systemd/Bootstrap或证书签发/分发/ACME由本题交付。TLS16/证书6完整表达与两个P0存储编译及一条VLESS应用链足够，不重跑旧provider/TLS/1865–1867矩阵或保全fixture/VM；REALITY/出站/Profile/ACME/文件分发仍原owner后继，无本题获准未完成债。

## 当前 REALITY consumer 边界

TLS #1880及必要生命周期/资源已全闭合，原合同与独立证明保持。新 [#1889](inbound-reality-form.md#pm-独立验收与交付)只读复用本表单的公共local/pending/remount和字段组件语义，已接原REALITY九字段表单并通过独立新生产Save/实际失败恢复/同库重开Compile/原网页Push及身份正负控；既有TLS验收与旧轮停派/压缩特批不覆盖新指派。REALITY前四服务端字段输出、后五仅存储，中心生成/扩字段及出站/Profile/ACME/文件分发仍后继。
