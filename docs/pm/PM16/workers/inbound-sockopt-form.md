# 已有两 P0 入站完整 Sockopt / Happy Eyeballs 表单 — #1898

## 目标、版本与执行者

冻结合同 v1，产品基线 `d00e9a1ae576c1ef83e47333d514175f6bfc3f87`。用户在现 Xray 工作区明确选择已有 VLESS/Hysteria2，通过完整 Sockopt20、Happy Eyeballs4、customSockopt6 成员列表编辑同一 local typed Draft，原 Submit → Save → 同数据库新进程/新页面重开 → Compile 得到保存字段与原 renderer 输出，不要求手写这一段 JSON。涉及 C29-F04/F07；C16-F03 仅增加 UI 消费证据，provider/永久 ownership 不变。

integrating PM `PM16-1898` 直属稳定 `SUPERVISOR`，唯一正式 Worker `WORKER-PM16-1898` 直属本 PM。[任务 #1898](https://github.com/wcyws/xui/issues/1898) / [tracking #5](https://github.com/wcyws/xui/issues/5)。唯一产品 branch `codex/pm16-inbound-sockopt-form-1898`，一个产品 PR，由 PM 创建、独立验收、合并和全部子链收口。

PM assigned `/work/xui/.worktrees/pm16-inbound-sockopt-form-1898`；Worker assigned `/work/xui/.worktrees/worker-pm16-inbound-sockopt-form-1898`，从含本合同的冻结提交分配 **detached** 树，返回连续小步 commits，不另建 branch/PR。精确冻结 HEAD、thread/非空 turn/持久列表与配置回执在 #1898 及 PM `.local/inbound-sockopt-form/worker-{request,created}.json`。Worker 初始 `gpt-6.1-sol/high`、never/full：现字段控件、对象/列表和 lossless 链成熟，类型交互已核清，默认配置适用。PM 实际 Sol/max；双方使用 root 自有 HOME=/root、CODEX_HOME=/root/.codex、原服务认证，不复制 capi。

PM 原 thread `01a1155d-dd2d-72d1-bf60-5c1350107607` / turn `01a1155d-ddef-7392-9403-849e02fcbd6d` 的 live/独立持久列表、实际 never/full/root/config 和 clean 基线=fresh main 已核，assignment/#1898正文同文，见 `.local/inbound-sockopt-form/startup.json`。本届有限目标包含本结果、必要返修/亲验、同 PR 文档/catalog、Worker/Git/完整本题资源收口；整能力后 PM delivered/natural final，PM 原树留 Supervisor 保全回收，不追加非紧密目标。无本题债。

通信：`/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`。职责、模型、周期、安全返回只取 [DELIVERY](../../../core/DELIVERY.md)，操作只取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。Worker 首核后 status、首次真实集成 checkpoint、完整交付 delivered 并自然 final；PM 独立验收后才 accept。无辅助 agent、直读消息箱 DB、新验证台账、旧 accepted Role 唤醒。

## 必读来源与真实依赖

启动 [docs/README 唯一链](../../../README.md) → 完整 USER_REQUIREMENTS/DELIVERY → 本任务；PM16 README/PLAN/WEB 本 consumer。PRODUCT 完整适用章节：产品定义/P0、高级配置与身份、中心保存与节点应用、非目标/不可违反边界；ARCHITECTURE：总体框架、单一生成路径、依赖方向。CONFIG_FIELDS C16.1 只作覆盖清单，键名按代码 json tags。完整 C29-F04/F07、C16-F01/F02/F03/F04 取 catalog 和 PM06 四 provider 任务；原保存编译取 [Draft 工作区](draft-workspace-ui.md)、API_COMMANDS 四 Draft HTTP 段、PM17 当前领域合同及 c10-f02/c10-f06 任务。catalog CSV/MD 相同正文已核同文；旧执行步骤/历史矩阵不继承。

实际读源码：完整 `internal/xraymodel/advanced/{sockopt.go,sockopt_render.go,happy_eyeballs.go}`；Draft `types/patch/preview/frozen_compilation`、两 P0 typed carrier、compiler/inbounds 的 RenderSockopt；当前 XrayPage、xhttpFields/InboundXMUXFields、tlsFields/InboundTLSEditor；BuildController/router/Draft HTTP及同库 repository 的生产注册均只读。

直接 UI 链：C29-F04 当前 `texts.inbounds` → C29-F07 新 InboundSockoptEditor → 原 `editGroup('inbounds', text)`。后续原 Save/PATCH → 同级 typed `InboundConfig.Sockopt` → 同 DB CompileFrozen/BuildNodeIR → VLESS/Hysteria2 carrier → CompileInbounds/RenderSockopt → backend final JSON。不是 transport 内副本，不把跨 HTTP 的间接 provider 链登记为 Web 直接调用。原显式 Push 才应用。

## 全字段、表示与冻结交互

只选当前 local 已有 protocol=vless/hysteria2；id/tag/protocol/transport.Kind/security.Kind 实际展示且只读。唯一编辑 `inbounds[index].sockopt`；其余字段/入站/三组文本保持。

| 精确 JSON 字段 | Set 类型 |
|---|---|
| mark | signed int32 |
| tcpFastOpen | bool 或 JSON number，显式选择类型 |
| tproxy | string |
| acceptProxyProtocol | bool |
| domainStrategy | string |
| dialerProxy | string |
| tcpKeepAliveInterval | signed int32 |
| tcpKeepAliveIdle | signed int32 |
| tcpCongestion | string |
| tcpWindowClamp | signed int32 |
| tcpMaxSeg | signed int32 |
| penetrate | bool |
| tcpUserTimeout | signed int32 |
| v6only | bool |
| interface | string |
| tcpMptcp | bool |
| customSockopt | 有序 object[]，每项六字符串 |
| addressPortStrategy | string |
| happyEyeballs | 可选对象，四成员 |
| trustedXForwardedFor | 有序 string[] |

HE 四键：prioritizeIPv6 bool、tryDelayMs uint64、interleave uint32、maxConcurrentTry uint32。custom 六键 system/network/level/opt/value/type **均原样 string**，含空值；不漏 network、不把 value 转 number。不要照搬面板 V6Only/tcpcongestion 拼写。

int32=-2147483648..2147483647，uint32=0..4294967295，uint64=0..18446744073709551615。沿现十进制 JSON integer、BigInt 范围与 LosslessNumber 写入，HE 不经 Number。TFO Set 有 bool/JSON number 类型选择，bool 明确 true/false，number 文本只检查合法有限 JSON number，可负/小数/指数，不加非负/整数限制；本地数字 token 保持，float64 解码与 provider int32 上界判断仍原后端。类型/动作切换保尚未提交输入，不自动转型。字符串不 trim/split/dedup；enum 提示不限制原 string，业务/平台组合留原 provider。

- Sockopt 默认 Keep object 保 absent/null/{}；明确 Use object 复用原对象，absent/null 仅建 `{}`；Unset 仅删本目标 sockopt。Common/折叠 TCP及接口/HE/custom/XFF 分组可到达全部字段，折叠不清输入。
- Use 下各 scalar/HE/custom 成员默认 Keep，Set 只写明确输入，Unset 只删该键；未编辑 presence/null/空/false/0/非法/unknown 值和所有 number token保持。无打开即写入、默认 seed、隐藏时清值或 healing。
- HE 默认 Keep，Use 复用或从 absent/null 建 `{}`，Unset 仅删 HE；四成员独立 Keep/Set/Unset。absent 不实例化；present 缺值/zero 只在原 renderer 输出 interleave=1/maxConcurrentTry=4，不写回 Draft。动作切换保暂存成员编辑。
- custom 默认 Keep list，Use 保列表或从 absent/null 建 `[]`，Unset 仅删列表键；Add 追加空 `{}`，不 seed type/level；Remove 只删所选项。每项六成员 Keep/Set/Unset，稳定 row key 防止删前项迁移编辑；保顺序/重复/空/未知成员/token。列表动作切换保编辑。
- XFF 沿现逐行 Keep/Set/Unset；Set 无行=`[]`，Add 空行、Remove 所选行，空/重复/顺序/空格/逗号原样。
- Sockopt/HE 非对象或 custom 非列表/非对象条目无法编辑时明确说明并保 JSON，禁止修复/删除用户数据。标量非法值可 Keep，Set 只检本输入表示/实际类型范围，不复制业务 validator。
- Cancel/no-op 保 local 原文逐字不变；改变只 lossless 回写目标 Sockopt，经原 editGroup 清 validation/preview/Diff。相关 local 文本/目标/Node/API/pending、任一原表单 Submit（含 no-op）、Save/重读/恢复沿现 remount 失效；迟到编辑不覆盖新目标。原 Save 失败保 local，Compile 只读保存值。

local 词法/presence 保真与原 typed DB 解码分开：后端填 scalar 零值、剔除 unknown键、TFO float64 可规范化 token；不声称 DB 字节或未知键 passthrough 保真。HE uint64、typed custom字符串和列表顺序须真实保存/编译精确。

## 允许路径与单写者

Worker 产品仅：XrayPage.tsx；新 features/xray/InboundSockoptEditor.tsx、sockoptFields.ts；现 xhttpFields.ts/InboundXMUXFields.tsx 仅必要复用且原行为不变；styles.css 仅本表单；新 tests/InboundSockoptEditor.component.test.mjs、现 XrayPage.component.test.mjs及确受共用控件修改影响的现组件测试；package.json仅测试注册。均在 web/。无依赖/lockfile变更、无泛化框架。必要同题子组件先在两新文件内组织，确需新文件先向 PM 给精确路径/原因。

Worker 文档只写本文件末“Worker 证据”。PM 单写 README/PLAN/WEB/REFERENCE_NOTES、本文件其余部分、draft-workspace-ui直接consumer事实、PM06 README/C16-F03 UI消费/证明边界、STATUS当前协调/能力、ARCHITECTURE本调用链。catalog CSV/FUNCTION_CONTRACTS 仅 C29-F04/F07 的 input/output/calls/called_by_or_actor/test/paths/active_worker_task/responsibility/state_contract；C16-F03仅UI消费证据入口。active_call_edges仅新C29-F04→C29-F07与双方记录，不改永久owner/points/其他行。

冲突键：web.XrayPage.local.inbounds、C29-F07.Sockopt、现字段控件及上述精确current/catalog字段。禁止backend/API/DB/schema/renderer/Node/Core/SSH/Push、身份Binding/A-B/账本历史修改；不新增/删除/复制/重排入站或改protocol，FinalMask/出站/Profile/扫描/自动Save/Apply/polling不做。无业务/fallback/兼容代码删除授权。真实跨目标/ownership/关键业务或删除冲突沿Worker→PM→Supervisor；普通技术按Reference自主选择。

## 实际 Reference

PM实核只读Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c 的完整 infra/conf/transport_sockopt.go；3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e 的 frontend/src/pages/inbounds/form/transport/sockopt.tsx、schemas/protocols/stream/sockopt.ts、lib/xray/forms/fields/SockoptCustomField.tsx、lib/xray/forms/transport/CustomSockoptList.tsx。Worker须自己实读共享Reference适用文件，不改checkout。

采用显式分组、标题条目Add/Remove、原值回读；复用XUI TLS稳定列表/uint64/字符串行。拒绝面板缺network的五成员、number value/system-type enum、type=int/level=6 seed、整体开关/defaults/HE250、非负限制、TFO bool-only、XFF tags split、跨写transport preset；不复制Core Build外层HE实例化，不引AntD/Zod/依赖或Reference业务代码。

## 随交材料与 PM 亲验

材料仅双方各自assigned `.local/inbound-sockopt-form/`。Worker须交verification.md、proof/run.sh、proof/production-proof_test.go、proof/production-overlay.json、browser/production-browser.mjs、必要仅本地browser package/lock、resource-manifest.json。新输入/成功及失败结果在runs/<new-run>/，专有Go/npm/browser缓存和临时文件在cache/、tmp/。正常build额外ignored web/node_modules、web/dist、web/xpanel-controller、internal/controller/app/spa/dist、tsbuildinfo全部列资源清单；确需别的材料源码先给PM精确理由/路径。

`bash .local/inbound-sockopt-form/proof/run.sh` 从当前cwd可亲跑，PM复制材料源码到自身同名目录后独立新run：正常web/build-production.sh嵌入SPA executable、14生产migrations、新SQLite、正常Controller。overlay只增加本题测试入口，不替换provider/生产注册。可只读借旧入口结构，不运行/修改旧fixture/VM/保全树，不复制旧DB/cache。

允许用真实库/service预备合法Node/两P0 Draft/Core/API、原PM04 Client/Binding/A-B及账本历史，披露它们不是本题创建/Bootstrap能力。浏览器不用成功HTTP拦截或fixture React树：新表单输入两P0代表性全字段/嵌套列表，分别TFO number/bool、HE最大uint64/uint32/false/0及原normalization、custom六字符串含空/重复/顺序、XFF逐行输入；编辑/取消/no-op/原Submit前后DB不写，Save仅Draft Document/version/time变。停Controller/browser，同DB新进程新页面重开，原Compile中保存值及HE原输出归一正确、Compile纯读；其他字段/三组/身份BindingA-B/Task/revision/history/applied保持，零隐式应用、无Push/SSH命令。normal polling保持；如预备不可用SSH key则披露并用TCP sentinel或等效直接观察限定零Node连接。

公共组件最小证明完整类型/presence/词法、列表稳定行、取消/no-op/动作类型折叠保输入、非法表示保local/坏形状不修复、原consumer/target/pending/remount隔离及一个原Save失败保local。受影响现组件/typecheck/正常production build即可；API/provider/renderer/Push未改，不重跑旧SQL500/TLS/SSH/九字段/VM/全平台sockopt效果/HE竞速矩阵，组件模拟与生产证据分开。

PM在accept前独立读fixed diff/真实provider-consumer/材料输入断言，只复制源码到自身树亲跑上述新生产链，核product blobs及实际结果。缺约定材料或必须新增/大改证明入口交原未验收Worker补齐，PM不在accept后长期自写遗漏证明。证据足够即收口，文档变更不重跑未变产品；冻结/能力集成checkpoint无blocker继续，不等阶段审批。

Worker正常关闭全部新进程并保全成功/失败attempt、DB/binary/bundle/ignored/cache/raw symlink；manifest列原相对路径/用途/大小/sha256及退出/保全边界。PM核natural final/completed/error=null、亲验后accept、归档原cwd/service读回，完整detached commits bundle及全部资源归档/digest后回收干净Worker树；PM原树与全部新资源由Supervisor保全回收。共享/work/xui、旧refs/树/VM和独立#1871/#1872/#1856/#1821/#1840/#1842/#1882不动。

Zcode：fresh四公开队列为空；嵌套presence/lossless和真实页面集成需内聚验证，留Codex，不拆mock/fixture/文档填队列、不等外部。PM职责只取协议，Worker不读/管它。

## Worker 证据

- 首核 assigned clean detached `5b5ed4fda83d61dda556d8e33f0088634efe0439`；thread `01a11569-c1e9-7f72-a238-7bf51f376afc` / 非空 turn `01a11569-c2ae-78e2-b4ea-8586cea77896`，live Sol/high、never/full、root自有环境/原socket，持久unarchived列表可见，mailbox attention ready。完整v1/current合同和真实字段/注册链按入口读取，冻结版本不改变。
- 自己实读共享 Xray-core@`5ca6f4b7` 的完整 `infra/conf/transport_sockopt.go` 及 3x-ui@`2730e4d` 四个指定文件；采用字段/类型事实、分组和稳定条目 Add/Remove，复用XUI现XHTTPField/精确integer/string[]控件及TLS稳定列表。拒绝面板seed/非负限制/五成员custom/类型强转/TFO bool-only/XFF分隔/preset跨写和HE250；未复制Reference业务代码或改共享checkout。
- 新 `sockoptFields.ts` / `InboundSockoptEditor.tsx` 实现20字段（16 scalar + TFO + HE + custom + XFF），只写已有两P0同级Sockopt的明确差异；外对象/HE/custom默认Keep，Use从absent/null建空对象/列表，Unset仅指定键。TFO两种类型分别暂存，动作/折叠保持输入；HE uint64/uint32经现BigInt/LosslessNumber。custom六成员全string、稳定行key，Add空对象；本地未编辑presence/非法scalar/unknown/token保持，坏对象/列表形状明确阻止编辑保原JSON。
- XrayPage仅增加原local `texts.inbounds` consumer，接原editGroup与inboundsEditKey/pending/Node/API失效。原Save/Compile/Push/API/backend/renderer和现全部表单保持。
- `npm --prefix web run typecheck`、新Sockopt公共组件、现XrayPage公共组件 PASS；公共seam覆盖完整类型/范围/token、列表稳定行/空重复顺序、取消/no-op/动作输入保存、坏形状、原表单Submit含no-op、原Save失败保local、重读/恢复及Node/API/pending隔离。HTTP为组件模拟，未代替生产验收。日志在 assigned `.local/inbound-sockopt-form/runs/preflight-01/`；现XHTTP/TLS公共组件及正常production build亦PASS。

- 产品小步提交 `28639477a9f721ef91944edce0f599bca4e91a31`；PM指令 `pm16-1898-current-01` handled，精确文档 `a86061ec795d04bbd6cf1f00201fd83546225b10` / `880e41b163007584eab463c230fae5b0e25bef21` 分别实际cherry-pick为 `20f0b7adcfeb7cc9258658fed35e3dc5e2f62df7` / `77c1d0043d1cf1adfb1c71e172792e473b21f0d5`，无冲突；未自行写PM current/catalog。仍原detached树/唯一产品branch由PM持有。
- 首次正常生产集成 `runs/production-upjSPZ` PASS已checkpoint；新runtime路径从空下载/解压后的 `production-SC1aEN` PASS。PM指令 `pm16-1898-proof-01` handled，补新SPA local inbounds lossless等于保存Document及两P0实际TFO两type/value、HE四值/最大uint64、custom六string/双行与XFF逐行prefill回读；不Submit/Save，仅Cancel后全库零写。补后最终 `runs/production-RtCxij` PASS（9.79s），`production-result.json` / `reopened-controls.json` /截图保存实际结果。
- 可亲跑材料齐备：assigned `.local/inbound-sockopt-form/verification.md`、`proof/run.sh`、`proof/production-proof_test.go`、`proof/production-overlay.json`、`browser/production-browser.mjs`、local browser package/lock、`resource-manifest.json`。PM仅复制源码至自身同名目录，从其仓库根运行run.sh即生成正常embedded SPA、14生产migrations、新SQLite/正常Controller；overlay仅新增本题测试入口，不替换生产源码或注册。真实repository/service预备两P0/原Client-Binding/A-B/账本/原history+applied，披露为输入；正常polling未改，预备不可用SSH key与TCP sentinel限定零Node连接。
- 真实表单全类型/列表经原Submit/Save后，同DB新Controller/newbrowser/newpage→原Compile闭环；Cancel/no-op/Submit/Compile及重开/停止均全库零写，Save仅Draft Document/version/time，非Sockopt完整Document、身份Binding/A-B/账本/Task/revision/history/applied原快照保持。HE精确uint64、原零值输出归一及TFO float64原规范化均实证；零Push/隐式应用，不冒称平台/HE竞速效果。
- verification记录全部失败/取消attempt与精确源码SHA256；所有新DB/binary/bundle/cache/tmp/ignored/raw symlink及空目录按实际原路径/用途/大小/digest列完整manifest（manifest自身digest在delivered报告），正常build额外资源及本次工具自动生成.serena元数据也保全。失败浏览器长TMPDIR、首次下载解压中止、一次入口常量及一次locator计数错误均已修复，仅材料；本题进程全部停止，无在途写入。PM亲验/accept/merge/archive/完整回收尚属上级后续，本Worker不代验收。

## PM 独立验收与交付

- PM固定审阅Worker产品 `28639477` / 完整证据 `f1ef8177`，产品集成 `046b8dc5`；五个产品/测试文件逐字相同，PM文档同步与Worker实际 `20f0b7ad/77c1d004` 指定路径同文。完整20/HE4/custom6、动作/presence/lossless、现全部表单与原local/remount调用已独立核清。
- PM新材料仅复制源码和说明，未借Worker DB/binary/cache，亲跑 `bash .local/inbound-sockopt-form/proof/run.sh`：`runs/production-DmNJv1` exit0，正常web/build-production.sh嵌入SPA/14生产migrations/新SQLite及两次正常Controller/新browser/page，TestSockoptFormProduction PASS（9.68s）。新真实页面两P0全字段/类型/有序列表→原Submit/Save→同DB新进程新页面实际local和控件回读→原Compile闭合。
- TFO bool false/负小数指数按原float64回读，HE最大uint64 `18446744073709551615` 与uint32最大/0/false精确；custom六字符串含空/重复/空格、XFF空行/重复/逗号/空格按序存储回读。HE0仅原Compile输出1/4，Draft不回写；local词法与typed DB原零值/unknown剔除/float64规范化的边界不混淆。
- 每个阶段比较完整14表；Cancel/no-op/Submit、重开/Compile/停止零写，Save仅Draft Document/version/time变。去Sockopt后的整个Document、三组local、身份/Binding/A-B/账本/Task/revision/history/applied保持。normal polling未改，预备不可用SSH key原解析失败，TCP sentinel零Node连接；零隐式Push/Apply/SSH命令。
- 合法Node/twoP0 Draft/Core/API、Client/Binding/A-B/账本及原revision/applied经真实repo/service预备，明确为输入；不计Bootstrap/Node/Core/平台Sockopt效果/HE竞速。PM实际读断言/请求/产物/全表及reopened截图。前版新SPA控件回读缺项在accept前交原Worker补足，不由PM长期自写遗漏证明。
- PM `runs/component-OTCaWc` 的新Sockopt/现XrayPage公共组件与typecheck PASS，含原Save失败保local、原全部表单/no-op失效、Node/API/pending/重读/恢复；组件HTTP模拟和真实production分列。共用控件/backend/API/provider/renderer/Push未改，不重跑旧SQL500/TLS/SSH/VM矩阵；旧证明/保全保持原范围。
- 独立证明 `.local/inbound-sockopt-form/verification.md`、source-copy.json与完整新run在PM原树；Worker manifest所有21236资源的19043文件/16原始symlink均已核digest/大小且ignored/untracked无遗漏。完整Worker Git bundle及成功/失败/缓存/ignored/工具元数据按原路径保全归档核内容，再完成真实accept/Git/归档/回收；精确生命周期只在[#1898](https://github.com/wcyws/xui/issues/1898)/[#5](https://github.com/wcyws/xui/issues/5)与消息箱终包保存，PM原树留Supervisor保全回收。本有限周期结果及必要尾项后自然final，不追加目标。
