# 已有 Freedom / Blackhole 出站表单 — #1905

## 可验收结果与责任

合同 v1；产品源基线 `2a8590c923af4e3b5eef62bd6d7bbdb21c8171ad`。integrating `PM16-1905` 直属稳定 `SUPERVISOR`，任务 [#1905](https://github.com/wcyws/xui/issues/1905)，tracking [#5](https://github.com/wcyws/xui/issues/5)，[有限周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6038405495)。唯一产品 branch `codex/pm16-outbound-direct-form-1905`；唯一正式 Worker `WORKER-PM16-1905` 直属本 PM。

用户明确选择当前 local Draft 已有 Freedom/Blackhole，以 Freedom 四常用成员、完整 fragment/noises typed 成员和 Blackhole 显式 response.type 控件编辑，沿原 Submit/local → Save → 同 SQLite 同 key 新 Controller 进程、新浏览器 profile/page 的全部实际控件回读 → Compile。两协议共享同源编辑和持久消费链，合为一个结果；完整 OutboundEditor 和协议运行效果保留后继。

PM assigned `/work/xui/.worktrees/pm16-outbound-direct-form-1905`。Worker assigned `/work/xui/.worktrees/worker-pm16-outbound-direct-form-1905`，由 PM 从含本合同的提交创建 **detached** 工作树，返回小步验证的连续 commits，不另建产品 branch/PR。首次创建 request/result、冻结提交及真实 thread/非空 turn/config/独立列表取 #1905 与 PM `.local/outbound-direct-form/`。Worker 初始 `gpt-6.1-sol/xhigh`、never/full：完整 provider 与现 lossless 控件可复用，nested 对象 presence、稳定列表和全新旧表单失效连同生产运行材料需要共同判断，采用允许中间档；后续配置按 DELIVERY 在原自然新 turn 决定。

PM 单写全部 tracked 文档/current/catalog，独占 Worker 实现指导、返修、独立验收、唯一产品 PR 合并及子链与全部新资源收口。Worker 只写下方产品 allowlist 和自有本题运行材料。完整目标与必要尾项完成才 PM delivered/自然 final，PM 原树交 Supervisor 保全回收。旧 #1903 PM/Worker 已 accepted/归档，原会话及旧运行材料保持原状。

## 启动与真实合同

assigned [docs/README 唯一链](../../../README.md) → 完整 USER_REQUIREMENTS/DELIVERY → 本任务；PM16 [本能力 README](../README.md)、[PLAN](../PLAN.md)、[WEB Typed Draft workspace](../WEB.md#typed-draft-workspace)、[Reference](../REFERENCE_NOTES.md)。PRODUCT 读产品定义/P0、高级配置与用户身份、中心保存与节点应用、非目标/不可违反边界；ARCHITECTURE 读总体框架、单一生成路径、依赖方向；CONFIG_FIELDS 9.2 Freedom/Blackhole。完整读 catalog C29-F04/F06、C13-F05/F11、C17-F03，以及原 Save/Compile C02-F17/F18/F20、C10-F02/F06；CSV/MD 同文部分只读一次。

直接 provider 完整合同：PM05 [Freedom](../../PM05/workers/c13-f05-build-freedom-outbound-ir-915.md)、[Blackhole](../../PM05/workers/c13-f11-build-blackhole-outbound-ir-920.md)。原 [Draft workspace 消费合同](draft-workspace-ui.md#完整消费行为)及 PM17 [Save](../../PM17/workers/c01-f22-save-draft.md)、[Compile](../../PM17/workers/c10-f06-compile-preview.md)保持；历史验收矩阵只追溯接口，不重做。创建/通信/验收归档取 WORKFLOW 对应章节，Git 提交/唯一 PR/资源回收取 GITHUB；Worker 不读、管理或等待 Zcode。

通信唯一 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；RPC/管理 Python 只用 `/work/xui/.local/role-mailbox/venv/bin/python`。首次核自有 root HOME/CODEX_HOME/原服务、thread/非空 turn、model/effort/权限、assigned detached HEAD/独立列表后 status 回 PM，说明理解与下一动作。首次真实集成 checkpoint 回 PM，重要事件先 attention 逐条 handle，无阻塞继续。反证和范围冲突沿 Worker→PM→Supervisor；禁止辅助 agent、直读 mailbox DB、复制其他用户认证、另建验证台账或复用 accepted 会话。

真实链：`web/src/api/types.ts` DraftFreedomConfig/DraftBlackholeConfig → C29-F04 当前唯一 `texts.outbounds` → C29-F06 OutboundDirectEditor → 原 `editGroup('outbounds', text)` → C02-F18/C10-F02 typed Save → `drafts.OutboundConfig` → 同库 GET/CompileFrozen → `preview.go` outboundCarriers → BuildNodeIR/C13-F05/F11 → C17-F03 原 renderFreedomSettings/renderBlackholeSettings → backend 最终 JSON。Web 只编辑 typed Draft，不生成最终配置、不调用 Go 内部实现。

## 全部成员与普通布局

所选 `freedom`/`blackhole` 臂须为普通对象；坏 JSON/出站列表/目标臂保原文本并阻止相关表单。初始不自动选择；列表只含当前 local 两协议，显示真实 id/tag/protocol。`id/tag/protocol/send_through/dependency_outbound_id`只读。

| 分组 | 精确 Draft 成员 | Set 输入/原消费 |
|---|---|---|
| Freedom 常用 | `domain_strategy`, `redirect` | 原样 string，无 trim/seed/规范化；原 renderer 输出 domainStrategy/redirect，空值按原规则省略 |
| Freedom 常用 | `user_level`, `proxy_protocol` | 无符号十进制 JSON 整数 0..4294967295，BigInt/LosslessNumber；原 renderer 非零输出 userLevel/proxyProtocol |
| Fragment 对象 | `fragment` | Keep/Use/Unset；Use 仅复用原对象或从 absent/null 建 `{}` |
| Fragment 成员 | `packets` | 原样 string；可提示 tlshello/packet-range，输入不复制 Core 业务校验 |
| Fragment 范围对象 | `length`, `interval`, `max_split` | 各 Keep/Use/Unset，可选对象；各自 `from/to` Keep/Set/Unset，精确 signed int32 -2147483648..2147483647 |
| Noises 列表 | `noises` | Keep/Use/Unset；有序对象行，Add 空对象/Remove 指定项，稳定局部 row key 保其余行编辑及顺序 |
| 每个 Noise 成员 | `type`, `packet`, `apply_to` | 原样 string；可提示 rand/str/base64/hex 与 ip/ipv4/ipv6，保未知/空值及编辑，不随选择清其他字段 |
| 每个 Noise 范围 | `delay` | Keep/Use/Unset，可选对象；`from/to` 精确 signed int32，各 Keep/Set/Unset |
| Blackhole 对象 | `response` | Keep/Use/Unset；Use 仅复用或从 absent/null 建 `{}` |
| Blackhole 成员 | `response.type` | Keep/Set/Unset；Set 为明确选择 `none` 或 `http`，原未知/空/null/absent 保 Keep，Set 时须明确合法选项，不代填 none |

布局沿现表单风格：Freedom 常用四成员、独立折叠 fragment 与 noises；每个 range 两 endpoint 实际控件，每个 noise 四组 typed 成员。Blackhole 独立 response 对象动作和显式两值选择。复用 XHTTPField/FieldEdits 的成员语义和现局部对象/列表模式，必要小组件采用本题前缀，不建通用框架。折叠和对象/成员/列表动作切换保编辑，Use/Set不补默认。

## Presence、lossless 与失效合同

1. 全部成员默认 Keep 完全不写；Set仅写该明确值，Unset仅删该键、不剪父对象。对象 Keep 完全保原子树，Use 只复用/建空对象并应用用户明确成员动作，Unset仅删对象键。列表 Keep保原列表，Use复用/建空列表并应用行编辑，零行 Use为 `[]`，Unset仅删 noises。父 Keep/Unset 下暂存编辑保留且不生效、不阻止 Submit；切回 Use恢复原编辑。
2. 相关 nested 对象非对象、noises非列表/行非对象（含 null 行）保原 JSON并阻止相关表单；不能静默重建。absent/null对象或列表可显式 Use；scalar坏原值可 Keep保原值或明确 Set/Unset，不为未编辑值制造输入错误。范围不接受 wire range-string 别名，仅 endpoint表示/Go范围检查，不校验 from≤to/正值或 Core业务组合。
3. 只写所选协议臂明确差异；保未编辑/unknown子树、对象和出站顺序、numeric token及 absent/null/empty/0，保所有其他协议臂/出站/三组文本。`freedom.final_rules` 的完整正常控件已由 [#2101](outbound-freedom-final-rules-form.md)接入原 Direct 同一 Submit，并经本题 PM 不同输入正常嵌入 SPA 独立亲验；原 #1905 的不写/保全证明保持。该字段沿现 typed 五成员与局部有序行，不加通用路由、targetStrategy/noise/ipsBlocked。
4. Cancel/no-op保原 local原文，不重建或规范化无差异文本。局部词法保真与原 typed持久规范化分开：原 backend忽略 unknown、scalar absent/null为Go零值，Freedom四scalar零值/noises空列表按omitempty省略；fragment/range的非nil空对象保存必有packets/from/to零值，Blackhole response非pointer存储为明确对象/type零值。原renderer ranges转字符串，空scalar/0省略，非nilfragment/noises依原输出；不能宣称 DB字节保真。
5. Submit仅回原 `editGroup`清旧 validation/preview/Diff，无 HTTP/持久/Apply。新控件沿现 `formsEditKey`：inbounds/outbounds手改和**全部原新表单 Submit含 no-op**相互失效；自有目标切换、Node/API remount、pending/Save/重读/恢复 guard保持，core/raw独立编辑保持。原Save失败保已提交local，GET/Compile只读已保存值，原JSON/全部表单/history/restore/Diff/显式Push保持；无自动Save/Push/retry/轮询/探测。
6. Blackhole unknown/空/缺失/null response原真实 Compile失败，无custom/customResponseData/default fallback。可通过同表单显式Use response/Set两值修正；不增加新backend校验。Freedom现builder仅映射及组合检查，Compile成功只证明原保存/编译消费，不代表官方Core接受或 DNS/fragment/noise/阻断网络效果。

无本题业务/fallback/兼容代码删除授权或未完成债。其他协议/stream/Profile、创建删除复制/重排/切协议、默认绑定、backend/API/schema/validator/renderer、Core/SSH/Push、PM04身份BindingA-B/策略账本/历史/独立owner和旧保全均按原边界保持。

## 精确写入路径

Worker tracked 产品：

- `web/src/pages/XrayPage.tsx`；
- 新 `web/src/features/xray/OutboundDirectEditor.tsx`、`outboundDirectFields.ts`，必要子组件名以前述本题前缀开头；
- 现 `web/src/features/xray/{xhttpFields.ts,InboundXMUXFields.tsx,finalMaskFields.ts}`仅确需复用字段/对象/列表且不改变原行为；
- `web/src/styles.css`仅新表单；
- `web/tests/OutboundDirectEditor.component.test.mjs`、`XrayPage.component.test.mjs`及实际受影响上述共享控件原测试；
- `web/package.json`仅注册本题测试，无新依赖/lockfile改动。

PM tracked单写：PM16 README/PLAN/WEB/REFERENCE_NOTES/本任务，draft-workspace-ui仅直接consumer事实，STATUS/ARCHITECTURE仅本能力/当前协调/剩余边界；catalog `active_function_ownership.csv`/`FUNCTION_CONTRACTS.md`仅 C29-F04/F06 的 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract。现C29-F04→F06边复用，active_call_edges/owner/points/其他行保持，不造Web→Go直接边。Worker给PM准确事实，不修改这些文档。

其他tracked只读；具体必要扩路径先由PM按直接依赖证据给Supervisor处理。conflict keys：`web.XrayPage.local-edit/invalidation`、`web.OutboundDirectEditor`、必要共享控件导出和 C29-F04/F06合同。shared assignment仅只读来源，全部本题实现和材料在assigned树。

## 随交可运行材料与独立亲验

Worker自有 `.local/outbound-direct-form/source/` 随实现交 `run.py`（项目venv Python）、seed/snapshot helper、实际浏览器驱动和说明，支持明确 `--repo <assigned> --run <不存在的新run> --binary <本题binary> --build`。普通命令复用 `web/build-production.sh`，由正常生产 migrations建新业务SQLite，生成本题新secret key；起正常embedded SPA executable，通过实际新控件和原Save/Compile完成以下链，再停原进程，用同DB/key起新进程及新浏览器profile/page逐字段回读并Compile。PM将原source完整取得assigned树，独立检查输入/全部断言后亲跑全新PM run；不能用Worker PASS文字代替。

预备最小Node/Core/version/API、已有Freedom/Blackhole及原其他arm/final_rules、真实身份/Binding/A-B策略/非零账本/Task/revision/applied/history在说明和输入中逐项明示；业务输入使用真实repositories/services，必要历史seed明确区分准备与产品动作。正常polling保持，可预备不可解析SSH key在原解析阶段拒绝；若使用TCP sentinel，零连接只证明该隔离前提。无需SSH/VM/Core网络运行。依赖安装、Node/Playwright/浏览器及cache/TMP/XDG/GOCACHE/GOMODCACHE路径明确并落本题local；不从旧运行树/包取材料。

足够的证明：

1. 公共组件完整Freedom四scalar、fragment packets/三range、两个noise的全部scalar/delay及Blackhole两值；nested Keep/Use/Unset和成员Keep/Set/Unset、精确int32/uint32、稳定行增删保其他编辑/顺序、Cancel/no-op、unknown/presence/token与坏shape。实际XrayPage全部原新表单双向Submit含no-op失效及原目标/text/Node/API/pending/Save/重读/恢复，原Save失败保local；只选本题公共行为测试，typecheck/正常production build，无private-helper/call-count证明。
2. 全新正常embedded SPA/production migrations/SQLite，全部本题实际控件输入后原 Submit/Save；至少两noise稳定行输入，含uint32上界/0与range端点。同DB同key新Controller和新浏览器profile/page，打开两协议逐个实际控件切至Use/Set回读全部值；Blackhole分别保存编译none和http。最终Compile精确核四scalar、fragment全部range wire、每个noise含delay/applyTo和response.type，final_rules及原出站/身份/maps保持。截图仅新表单区域，敏感准备输入只留local。
3. 一次通过本表单Unset response/type造成Blackhole原真实失败（或准备非法type后明确纠正）：Save保真实未校验语义，Compile失败无假产物，原错误显示；同表单明确Use/Set none/http、原Save/Compile恢复。不重复旧入站/SOCKS/HTTP/SQL500/TLS/SSH/VM矩阵，不给Freedom添加不存在的业务校验。
4. 只观察本题新业务SQLite的全表一致快照与schema：Cancel/no-op/Submit/已有Draft读取/实际回读/Compile零写，Save只改目标Draft Document/version/time；其他组/其他出站/未编辑成员/final_rules、created_at/applied、全局身份BindingA-B/策略非零账本/Task/revision/history保持。请求事实证明无隐式Push。seed、normalpolling和隔离环境如实披露，不改生产代码制造证明、不读mailbox DB或另建验证台账。

材料不足在原未验收Worker补齐；Worker小步验证提交，首次真实集成checkpoint，完整结果delivered/自然final。PM独立读完整diff/真实provider-consumer/source输入断言并亲跑，能力checkpoint后持续产品文档同PR/exact-headreview/merge和Issue/tracking/Workeraccept/自然终态/archive原cwd列表读回/资源收口，不等阶段审批。任何失败前步阻断依赖动作。

## Reference与资源完成边界

PM已实核共享只读Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/blackhole.go`全文和 `freedom.go`字段/Build/Noise applyTo；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 outbound freedom/blackhole schemas及协议表单对应布局。采用常用/fragment/noises分组、稳定行与显式response选择；拒绝默认seed/切换清值、custom、range-string别名/targetStrategy及通用路由扩张。Worker自己实读适用源码和现XUI控件，不把PM记录冒作阅读回执，不复制Reference业务代码。

本结果含同页状态/持久consumer，保留Codex内聚主线；fresh四Zcode公开队列为空，无独立低成本产品包，不拆mock/fixture/文档填队列或等待。

每个自有source/run/DB/binary/key/bundle/cache/ignored/成功失败attempt/rawsymlink/空目录列原相对路径、type、size和SHA256；symlink按原link字节记录且不跟随。正常build的node_modules/dist/嵌入staging/binary/tsbuildinfo、工具依赖/cache/TMP及所有失败材料纳入完整清单，不清理掩盖失败。PM保存Worker完整原树/所有成果与完整Git history bundle并核逐项digest后，正常回收干净detached Worker树；accepted/naturalfinal/精确archive和原cwd列表分别取证。PM自然final后自己的完整原树留Supervisor保全回收，不强删自身树/失败材料/旧保全。精确lifecycle落#1905/#5与本题终包，不为最后SHA另开PR。

## PM 独立验收与交付

PM完整实读Worker七路径diff、真实DTO/原Save事务/CompileFrozen持久快照/outboundCarriers/PM05两builder及renderer，独立确认产品与原provider-consumer链闭合；七份随交运行源文件的预备输入、全部浏览器控件/全表/编译断言已读，取得版本逐字节匹配delivery digests和Worker最终成功run的source-input。产品集成提交`1a56d681292c89bb129110ebc7e9a70ef02bdbaa`与Worker产品`f963bd499be572986bd487cca572f84e5c3cfb73`七路径一致，无backend/API/validator/renderer变更。

PM在本assigned树以随交`source/run.py --build`亲跑全新`.local/outbound-direct-form/pm-run-01`：原正常production build、embedded SPA和14个production migrations完成，新SQLite/key由真实repos/services准备Node/Draft/Core/API、一个global identity及两Node Bindings、A-B策略/非零账本/两历史revision/Task/原confirmed applied。这是验收预备输入，不是本表单的创建/Push/应用证明。

实际表单输入Freedom四scalar、fragment packets/length/interval/max_split全部typed endpoint、两稳定noises行的type/packet/apply_to/delay全部成员，uint32最大值与0、int32两端及packet空格均核；Blackhole显式none/http分别保存编译。原Submit/local→Save后，Controller PID `1401140`正常退出0，同DB/key启动新PID `1401277`，新Chromium profile/page读回全部22个实际控件并Compile，第二进程退出0。完整compiled settings、range字符串、原final_rules、其他出站、精确大raw number及真实身份/Binding/outbound maps断言通过。

同一Blackhole表单Unset type，经原Save规范化为空type后Compile真实HTTP500/`INTERNAL_ERROR`，保request_id、无Final JSON preview；显式Use/Set/http由同表单原Save/Compile纠正通过，无custom/default fallback。该原业务错误不在本Web层另造验证或掩盖。

42个全业务表/schema一致读事务快照覆盖Cancel/no-op/Submit/已有GET/全部实际控件回读/Compile/reload零写；每次Save只改目标Draft Document/draft_version/updated_at，其他组/出站/臂/final_rules/created_at/applied及身份BindingA-B/策略非零账本/Task/revision历史保持。原typedDB unknown/零值/omitempty规范化及renderer range/零输出按原规则核，与local lossless词法/presence保真分开。真实HTTP无隐式Push。

PM独立公共OutboundDirectEditor完整nested presence/精确数值/稳定列表/取消no-op/坏shape、真实XrayPage全部九原表单与新表单双向Submit含no-op、pending/Save失败保local/重读恢复/Node/API/异步生成失效均通过；原Proxy与共享XHTTP公共回归、typecheck及正常build通过。normal polling保持，两进程原SSH key解析拒绝在TCP前发生，sentinel零连接仅证明预备无效key的隔离。浏览器IPC用`/dev/shm`、磁盘依赖/cache/TMP在本题local；Freedom Compile只证明typed保存和原编译消费，不代表官方Core接受或网络效果。旧入站/SOCKS/HTTP/SQL500/TLS/SSH/VM矩阵未重验。

可运行源、输入版本、亲验log/HTTP bodies/snapshots/22控件值/截图/DB/key/binary/完整资源在PM原树`.local/outbound-direct-form`，入口`ACCEPTANCE.md`、`source-obtained.json`、`pm-checks/results.json`、`pm-run-01/result.json`及`worker-preservation.json`。Worker完整原树28,504项资源、1,819,015,811文件字节已按原路径type/size/digest/mode/raw link逐项取得并核，完整Git history bundle verified；成功和全部失败attempt/cache/ignored均保留。精确唯一PR、正式accept、自然final、原cwd archive/list、Git回收与PM全资源终包按发生事实取[#1905](https://github.com/wcyws/xui/issues/1905)/[#5](https://github.com/wcyws/xui/issues/5)，不在冻结合同中预写未来生命周期完成。
