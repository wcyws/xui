# 已有 WireGuard 出站已消费字段表单 — #1911

## 结果、职责与版本

合同v1。任务 [#1911](https://github.com/wcyws/xui/issues/1911)，tracking [#5](https://github.com/wcyws/xui/issues/5)；integrating `PM16-1911`，永久领域owner `PM16`，直属稳定 `SUPERVISOR`。完整上级授权 `/work/xui/.local/supervisor-handoff-resume-20261008/next-product-assignment.md` **只读且全文必读**；本合同具体化其交互/随交材料，不代替或扩大授权。

结果：原Xray工作区明确选择当前local已有WireGuard，五组字段表单→原Submit/local→Save→同DB/key新Controller进程、新浏览器实际全部控件回读→原Compile。只证明UI/持久/现编译消费；完整OutboundEditor/WARP向导和隧道效果仍后继。

PM assigned `/work/xui/.worktrees/pm16-outbound-wireguard-form-1911`，唯一branch `codex/pm16-outbound-wireguard-form-1911`，产品源基线 `34b4d588c59e10344fd153df636a89082a1cf71b`。唯一正式 `WORKER-PM16-1911` 直属 `PM16-1911`；PM提交本合同后从冻结commit分配 `/work/xui/.worktrees/worker-pm16-outbound-wireguard-form-1911` **detached** 树，Worker只返回连续小步commits，不建第二branch/PR。冻结SHA、首turn/config/list取原Issue和PM `.local/outbound-wireguard-form/worker-created.json`。

Worker初始 `gpt-6.1-sol/high`、never/full：provider已完整，列表/字节/秘密/失效合同已核清，复用现控件的有界实现适用默认档。PM actual Sol/max。通信只用 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，脚本用 `/work/xui/.local/role-mailbox/venv/bin/python`；本人/上级标识如上，操作取 [WORKFLOW通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，规则取 [DELIVERY](../../../core/DELIVERY.md)。无辅助agent、直读邮箱DB或新验证台账授权。

## 唯一阅读链与直接依赖

启动docs/README→完整USER_REQUIREMENTS/DELIVERY→本任务，PM16 README当前能力与WEB“Typed Draft workspace”；完整读本任务/上级assignment。取PRODUCT产品/P0/高级身份/保存应用/非目标/不可违反边界，ARCHITECTURE总体/单生成路径/依赖方向，CONFIG_FIELDS 9.2 WireGuard，catalog完整C29-F04/F06/C13-F08/C17-F03。CSV/MD正文一致可读一次；不全扫历史。原 [Draft完整消费](draft-workspace-ui.md#完整消费行为)与PM05 [WireGuard当前consumer](../../PM05/workers/c13-f08-build-wireguard-outbound-ir-939.md)保持。

真实链：C29-F04当前texts.outbounds→C29-F06新表单→原editGroup('outbounds',...)→原typed PATCH/Save→drafts.OutboundConfig.WireGuard→同库GET/CompileFrozen→preview.outboundCarriers→BuildNodeIR/C13-F08→C17-F03 renderWireGuardSettings→backend最终JSON。实读XrayPage/相关控件、web/src/api/types.ts DraftWireGuardConfig、drafts/types/patch/preview/frozen_compilation、store/drafts Save、xraymodel/outbound/wireguard.go和compiler/outbounds.go原renderer适用源码；全部后端只读。

## 冻结具体交互

完整输入输出/禁止项先取assignment“行为与真实证明边界”。以下是PM在现控件与固定Reference上作出的普通具体选择：

- 原selector/Edit/dialog/Submit/Cancel结构，只从当前texts.outbounds选已有protocol=wireguard普通对象；identity五字段显示实际只读值。布局为私钥、地址列表、peer列表、reserved/MTU四组，后两组可折叠；折叠或动作切换保所有输入。默认Keep，不从旧GET覆盖local、不实例化absent/null、不seed/trim/规范化。
- private_key string与peer的endpoint/public_key/pre_shared_key string复用成员Keep/Set/Unset。私钥/PSK原摘要隐藏、Set用password，回读可在隐藏input检查；无显示/复制/生成按钮，公开日志/截图/Issue/摘要不含秘密。原JSON和最终JSON业务区域保留。
- addresses列表Keep/Use/Unset：Keep完全保absent/null/[]/原列表，Use复用或为absent/null建空列表；每行一个原样string，稳定key，Add空字符串、Remove仅该行，零行Use写[]。保空/重复/顺序及其他行编辑，不按逗号/换行拆地址。
- peers列表Keep/Use/Unset：Use复用或建空列表，Add空对象、Remove仅该项、稳定key/原顺序。每行三成员Keep/Set/Unset；只写明确成员和增删项，保unknown/原numeric token/其他peer编辑，无默认或别名。
- reserved沿Go []byte的typed JSON **Base64 string/null**。成员Keep/Set/Unset：Keep保原表示，Unset仅删键。原值区区分absent/null/空Base64/原Base64；合法Base64同时显示解码十进制bytes，原非三字节值如实显示、不代改或称业务有效。不能解码的原string显示固定表示错误并保原值，仍可明确Set/Unset纠正；非string/non-null及坏结构禁打开，保原JSON。
- reserved Set单文本框，提示“留空，或三个逗号分隔的0..255十进制字节，例如1,2,3”。空文本写空Base64 `""`；非空只接三个bytes，字节两侧可ASCII空白，不能缺项/符号/小数/指数/越界，然后按原顺序编码Base64。纯空白不是空值；表示错误禁Submit、保输入。不新增numeric-array wire/别名或改backend接受合同。
- mtu复用精确signed int32 Keep/Set/Unset，Set只接原JSON十进制整数表示（含-0），范围-2147483648..2147483647，无空白/小数/指数。不复制非负/密钥/CIDR/endpoint Core业务校验；负MTU/空地址/endpoint/缺必需值由原builder真实失败。
- wireguard必须普通对象；addresses/peers可absent/null或相应string[]/普通对象有序列表。坏JSON/顶层行/相关结构、列表/peer形状保JSON并禁编辑，不静默修复。未编辑scalar/unknown/presence/absent/null/empty/0/精确numeric token与其他子树保持；Cancel/no-op回原local原文。local词法保真和原typed持久解码/omitempty规范化分开，不称DB逐字保存。
- interface/workers保原值、不新增控件、不映射noKernelTun；原renderer不输出二者。最终secretKey/address/peers(publicKey/preSharedKey)/reserved/mtu全由原renderer，reserved序列化仍Base64，peer顺序保持。
- 新表单key接原formsEditKey；全部十一个新旧表单Submit含no-op相互失效。相关inbounds/outbounds文本、目标/Node/API/pending/Save/重读/恢复guard保持，core/raw独立编辑保持。Submit只原editGroup，零HTTP/持久/Apply；Save失败保local，Compile纯读保存值，只有原显式Push应用。
- 原JSON/全部表单/history/restore/Diff、身份Binding/A-B账本、Task/revision/applied保持。无业务/fallback/兼容删除授权；不扩WARP生成/导入/外部账户、AllowedIPs/KeepAlive/DomainStrategy/noKernelTun/remoteDNS/psk/pubKey、其他协议/advanced/创建删除复制、backend/API/schema/renderer/Core/SSH/依赖或自动Save/Push/poll/retry/探测。

## 精确路径与单写者

Worker产品仅web/src/pages/XrayPage.tsx；新增web/src/features/xray/OutboundWireGuardEditor.tsx、outboundWireGuardFields.ts及这两前缀必要子组件；web/src/styles.css仅本表单。xhttpFields.ts、InboundXMUXFields.tsx、finalMaskFields.ts仅确需复用已有字段/列表能力时最小改动且不改原行为。

测试仅web/tests/OutboundWireGuardEditor.component.test.mjs、XrayPage.component.test.mjs及实际受影响上述共享控件原测试；web/package.json仅注册测试，无新依赖/lockfile变化。其他tracked只读；扩路径先给PM直接证据，由PM沿Supervisor取授权。

PM单写docs/pm/PM16的README/PLAN/WEB/REFERENCE_NOTES、本任务及workers/draft-workspace-ui仅新consumer；docs/core/STATUS/ARCHITECTURE仅本能力/当前协调/剩余边界。catalog两文件仅C29-F04/F06授权十字段，复用F04→F06，不改edges/owner/points/其他行。Worker不写tracked文档，在local随交证据报告缺口，PM整合。

conflict keys：web.XrayPage.formsEditKey、web.local.outbounds.wireguard、web.xhttpField reuse、本题current/catalog两行。独立#1882/#1871等owner/STATUS保全不接管，不读其他Role未提交diff、不唤醒accepted。无债/未决关键业务；错误前提给原假设/真实证据/影响/最小修正报PM，独立工作继续。

## Reference实际源码

PM已实读Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` infra/conf/wireguard.go全文，3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` frontend/src/schemas/protocols/outbound/wireguard.ts、frontend/src/pages/xray/outbounds/protocols/wireguard.tsx全文。本地原git对象在/work/xui/reference_projects/{Xray-core,MHSanaei__3x-ui}；3x-ui单命令用git -c safe.directory=/work/xui/reference_projects/MHSanaei__3x-ui读取，不改共享checkout。

采用地址/peer/secret分组、稳定有序peer行及易读逗号bytes；地址用现XUI逐行string、reserved保原Base64 wire。拒绝默认seed/密钥生成/额外协议字段或别名/普通JS数值丢精度。Worker自己实读适用源/控件并记录commit/文件/采用拒绝，不把PM记录当阅读回执。旧#1905比较已解除Freedom/Blackhole缺口，不重验；shared assignment只读。

## 随交材料与PM最小亲验

全部本题ignored材料在各assigned树.local/outbound-wireguard-form。Worker随产品交source/中可运行seed、原production build/Controller运行入口、SQLite全表前后快照断言、浏览器全部新控件/回读/Compile脚本及明确单条运行命令；local DELIVERY.md记录前提/source输入digest/实际结果与失败attempt/限制/commits/路径/资源。命名由Worker定，source只此目录，不新增tracked Go入口/常驻验证台账/生产实验台。可只读复用已收口#1905包source并在本目录改成本题，不写旧包或重跑旧矩阵。

1. 正常typecheck/build、公共组件与实际页面受影响测试：全部字段、稳定addresses/peers增删/切动作保编辑、presence/精确数值/隐藏secret、取消/no-op/坏shape、全部十一表单双向失效含no-op。Save失败保local、NodeAPI/pending/重读恢复和旧异步生成失效仅补本题必要consumer断言。
2. Worker先跑本题真实关键路径并发首次集成checkpoint。PM独立读全部diff、真实provider/consumer、source输入断言，亲跑随交材料到**全新PM run目录/SQLite/key/浏览器profile**：原web/build-production.sh正常production embedded SPA/现production migrations，原repos/services准备已有Node/Draft/Core/API、身份/Binding/A-B非零账本/历史Task/revision/applied。输入、normal polling/无效SSH key或其他隔离限制明示，不改生产代码制造零副作用。
3. 实际浏览器新控件输入全部五组，至少两地址、两peer/两种PSK presence、非零MTU、含0/255三reserved bytes；原Submit/Save后正常关闭。同DB/key **新Controller、新browser profile/page**打开新表单，实际全部控件切可读动作逐项assert input（secret仅内存比对、证据布尔），再原Compile逐字段精确assert Base64/多peer顺序/Interface-Workers保值不输出/其他协议与未编辑字段。不用JSON文本或DB查询代替控件回读。
4. 一次真实空endpoint或缺必需值Save后Compile失败、无假产物；同表单显式纠正Save/Compile恢复。Cancel/no-op/Submit/读/Compile全表/schema零写，Save只变目标Draft Document/version/time；其他Node/Draft、身份Binding/A-B/非零账本历史/Task/revision/applied保持。Compile只读保存值，不夹未保存local；准备与polling限制明确。
5. 够用即收口，不复制旧入站/SQL500/TLS/REALITY/SSH/VM/Core/网络效果矩阵。Worker小步验证提交，report delivered返回exact final head/commit顺序/material/digests/结果限制并自然final、不等批准；PM独立验收才accept，继续唯一产品+必要current/catalog PR合并、Issue/tracking、自然final/archive原cwd列表、完整资源保全/Git回收。整个PM目标完成才delivered/自然final，原PM树留Supervisor。

成功/失败attempt/source/run/DB/key/binary/bundle/cache/ignored/原相对路径/rawsymlink完整原树清单记录type/size/SHA256；symlink记原link字节不跟随，dependencies/TMP/staging全保入口。PM完整保存Worker原树与Gitbundle并逐项核digest后正常回收干净detached树，不强删。精确生命周期在原#1911/#5与local终包，不为最后SHA另开文档PR。

## PM当前事实

真实thread/非空turn/Sol-max/never-full/root原服务、assigned基线与持久列表首核见local startup.json。唯一Worker Sol/high/detached实际首turn已核；四Zcode公开队列首次为空。秘密/同页状态/保存consumer共同闭合，留Codex内聚主线，不拆mock/fixture填队列或等待Zcode。精确启动、授权框架取版、唯一PR与Role/Git/完整资源终态取#1911/#5和本题local终包。

## PM 独立验收与交付

PM已独立读Worker final全部七产品路径、三个产品提交diff、固定Reference实际源码、原provider-consumer与七份source/实际准备输入及全部断言。产品在PM `cb6b9f69`集成，与Worker `cd5710e1`七路径逐字一致；当前source与Worker最终成功run输入逐项digest一致。公共WireGuard全部字段/稳定列表/presence/token/隐藏secret/取消no-op/坏shape、原XrayPage全部十旧+WireGuard共十一表单双向Submit含no-op及Save失败/NodeAPI/pending/重读恢复/旧异步生成隔离、typecheck通过。原合同数字十由现组件枚举纠正，所有原表单要求不变；不重验旧矩阵。

PM亲跑 `.local/outbound-wireguard-form/source/README.md` 单命令至全新 `pm-run-01`，正常 `web/build-production.sh` 嵌入SPA、14 production migrations/SQLite、原repos/services预备Node/Draft/Core/API/身份Binding/A-B非零账本历史Task/revision/applied。实际控件输入private_key、两addresses、两有序peer/PSK有无、reserved bytes 0/255/17、MTU1380，经原Submit/Save；同DB/key新Controller PIDs1438504→1438682及新browser process/profile/page重新打开，十一实际inputValue逐项回读（secret仅内存等值/证据布尔），再原Compile精确核Base64 AP8R/peer顺序/原字段和身份maps/raw大数。Interface/Workers原值仍存储而原renderer不输出。Compile-before-Save确读保存值，未包含local。

一次空peer endpoint由原Save持久，真实Compile返回原INTERNAL_ERROR且无最终preview；同表单显式纠正/Save/Compile恢复。31全表/schema快照证明Cancel/no-op/Submit/读取/实际控件回读/Compile零写；三次Save仅目标node_drafts Document/version/time，其他Node/Draft/协议arm/入站/身份Binding/A-B/非零账本历史Task/revision/applied保持。secret原摘要/password隐藏已目视核，安全log与控件证据无private/PSK原字符串。

可运行source、原命令/environment、成功失败attempt、DB/key/profile/二进制、31完整快照、raw API/Compile及digests在本题local；精确验收见 `acceptance.md`、`acceptance-artifacts.json`、`pm-run-01/result.json`。Raw业务文件含合成secret，只作为本地保全。normal polling保持，预备故意不可解析SSH key在原认证解析阶段拒绝与sentinel零连接只证明本隔离；headless/no-sandbox/disable-gpu、native /dev/shm限制明示。Worker首轮第二PATCH超时完整保留，最终Worker/PM新run未复现，不声称根因。并行SSR测试曾有Vite端口冲突提示，保留原log且顺序新组件复核无提示通过。只证明UI/typed持久/原Compile，无官方Core/WARP/隧道效果；local词法保真与原typed unknown/zero/omitempty规范化分开。

唯一Worker已按PM独立证据accept，原最新turn自然final/completed/error=null和空队列已实际核。唯一产品+必要current/catalog PR、精确archive原cwd列表、完整原路径/rawsymlink/digest/Gitbundle保全与Git回收的最终事实只落#1911/#5及local终包；原PM树留Supervisor，不在current预写未来SHA或收口。
