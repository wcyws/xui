# 已有普通 VLESS 上游六连接字段表单 #2083

合同 v1；integrating `PM16-2083` 直属稳定 `SUPERVISOR`，唯一新正式 `WORKER-PM16-2083` 直属本 PM。
任务 [#2083](https://github.com/wcyws/xui/issues/2083)，领域 [#5](https://github.com/wcyws/xui/issues/5)，
上级 [#1403 本周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6228157754)。
Function：C29-F04/F06；直接既有 provider C13-F06/C17-F03，不新增 Function、调用边或 ownership。
唯一产品分支 `codex/pm16-vless-upstream-form-2083`，产品基线 `8c5e1d164e83a37ca003c180fb851ef068205d8e`。
PM assigned `/work/xui/.worktrees/pm16-vless-upstream-form-2083`；PM 提交本合同后从同一冻结 commit 分配
`/work/xui/.worktrees/worker-pm16-vless-upstream-form-2083` detached 树，不另开产品分支/PR。

## 可验收结果与用户要求

管理员在正常 Xray 页面明确选择已有普通 VLESS 上游，用六实际字段控件修改 address/port/id/encryption/flow/level，
原 Submit 到 local → 原 Save → 同 DB/key 的新 Controller 和新 browser 六实际控件回读 → 原完整 Compile 消费保存值。
保留内部 service_uuid、原 RAW+REALITY 九字段入口与全部 builder gate、入口身份/Binding、独立 A/B、历史及 applied。
PM 独立审完整 spec/diff/provider-consumer/运行材料，亲跑本链，完成同 PR current/catalog、产品合并与 Worker/必要资源收口，才 delivered/final。

原指派全文只读 `/work/xui/.local/supervisor-vless-upstream-form-20261017/{assignment.md,dispatch.json,user-direction.md}`。
最新用户原文是“继续下一周期，结束后手动交接”；本周期结果及必要收口完成即结束，不创建 Supervisor 或追加别题。原链曾按用户“解除原链暂停，继续 #2083”恢复；随后原文“后面不用暂停, 如果是模型limit rate, 直接push继续就好”。之后收到“限流严重, 你先停下, worker恢复再说”并实际暂停，最新“已恢复, 你继续”已恢复原 PM/Worker，直属链已解除本次遗留门槛。暂停与历史限流/未知中断记录保持，后续限流由直接管理者沿原thread/目标/配置续推，不重复创建/换model或另写无限重试机制；具体标记取原消息箱。
短路径、小修改，普通技术先实读 Reference 后自主择优；无业务/fallback/兼容删除授权，无辅助 agent/VM/SSH/Core 网络矩阵需求。
旧 #1936 的 root 环境、全树打包、模型或历史操作指令不继承。只复用有效产品行为与历史证明，不唤醒 accepted Role。

## 唯一启动与完整适用 spec

Worker 完整执行 `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → `docs/core/DELIVERY.md` → 本任务；
职责/配置/并发/生命周期/通信只认 current，不以本合同、上级摘要或旧验收记录替代 spec。

- PRODUCT 完整适用章节：产品定义、Controller 运行与交付、P0、高级配置与用户身份、中心保存与节点应用、
  两层流量与限制及清零保全、中转入口身份与内部凭据、TLS allowInsecure/pinned 映射、非目标与不可违反边界。
- ARCHITECTURE：总体框架及 Controller/runtime delivery、代码组织中“Xray 配置有单一生成路径”、依赖方向。
- CONFIG_FIELDS：传输与安全分层、9.2 VLESS Outbound；高级字段本题只保留，不扩编辑范围。
- C29-F04/F06 的完整适用 current catalog，`PM16/README.md` 当前任务/领域合同与 `WEB.md` 原保存编译/表单边界；
  `workers/draft-workspace-ui.md` 完整消费行为、原九字段任务的 current 消费语义（不继承其历史操作）。
- `docs/pm/PM05/workers/vless-upstream-draft.md` 的完整普通输入/错误/provider-consumer合同，
  `c13-f06-build-vless-outbound-ir-1016.md` 内部分支合同，`docs/pm/PM06/workers/C17-F03.md` Final contract/Downstream boundary。
- 实读真实 `XrayPage`、原九字段和 Hysteria 上游 editor、共享字段 helper、typed VLESS builder/compiler、
  `drafts.PatchService/CompileFrozen/preview`、repository Save 及现 REST adapter；Go/API/schema 均只读。

## 六字段和选择合同

1. 输入仅当前 `texts.outbounds`：明确已有 `protocol=vless`、普通 `vless` 对象、现 RAW/XHTTP/WS/gRPC carrier。
   本六字段表单的 transport/security 实际 Kind 只读，相关对象形状错误仅禁当前表单并保原文本，不补齐或修理任何 arm；普通两轴仅在同源原 Basic 的 [#2099 合同](outbound-combination-form.md)明确改变，再由本表单及现 matching 表单消费。
   `service_uuid` absent/null/空串沿 typed 空来源；非空内部字符串不能由本表单编辑或转换，双来源也不能自动修复。
   非字符串内部来源不猜语义，保原文本。不能要求普通 id 非空/存在才能打开：absent/null/空 id 必须能明确 Set 恢复。
   不新增显示、写入、清除、生成内部凭据，不创建或复用 GlobalClient/ClientRef。
2. 精确六键：`vless.address` string；`port` 1..65535 无符号十进制 JSON 整数；`id` string 上游认证；
   `encryption` string；`flow` string；可选 `level` uint32 0..4294967295。
   沿现 Keep/Set/Unset：Keep 不写，Set 只写明确原值，Unset 仅删该键；取消/no-op 原文本逐字不变。
   字符串不 trim、不默认 none/443/flow，不生成或规范化 UUID；只检本次 Set 表示和数字范围，业务有效性由原 backend/Core 判断。
   `id` 使用现敏感字段隐藏 Original 摘要及 password 输入；原 JSON/Compile 显式查看保持。
3. 普通四 transport 均能维护六字段；原完整 transport/security/参数及其他所有 arm、unknown/null/false/0/presence/
   数字 token/对象数组顺序和另三组不变。局部变化可沿现 lossless stringify 重排空白，不把 local 保真冒称 typed DB 原文保真。
   不切换/新增 transport/security、不新增 TLS/REALITY/XHTTP DownloadSettings 控件、不扩大 FinalMask gate，
   不为统一重写两套 editor。原内部 RAW+REALITY 九字段流程及校验保持。
4. 新 Submit 仅回原 `editGroup/formsEditKey`。所有实际受影响新旧表单 Submit（含 no-op）相互失效、两原 REALITY
   生成 guard、相关文本/目标/Node/API/pending/Save/重读/恢复及失败保 local 均沿现机制，不新建失效框架。
5. Save 才中心持久，未 Save 的 Compile 只读旧保存值。成功/失败 Compile 均不写 Draft、身份、applied、revision 或 Task；
   失败无完整产物。完整 settings 的六值来自保存 typed 输入：id 原 string，flow 空则省略，level absent/null 省略而显式0保留。
   地址/id/encryption 的业务错误及内部 RAW+REALITY/UUID、matrix/WS+REALITY/TLS版本错误仍原 provider，
   不造 Web Core JSON/业务 validator、API/provider/schema/依赖/身份层。保存/Compile 不表示 Push/applied 或网络有效。

## 已核生产链与实现选择

`C29-F06 新六字段控件 → C29-F04 editGroup/formsEditKey → 原 PATCH typed Document → PatchService/F22 Save`
`→ 同 DB/key Get → CompileFrozen 一次冻结 Draft/Binding/Client → preview 原 VLESS carrier → BuildNodeIR`
`→ C13-F06/C13-F12 → C17-F03/C17-F01 → 原十二字段 HTTP 编译回应/json/maps/trace`。

PM 预选最小实现是独立 `OutboundVLESSUpstreamEditor` 与字段 helper，复用现 `XHTTPField`、`applyFields`、
`fieldEdits/fieldError`、`readProxyOutbounds/isObject`；Worker 可在冻结行为内自主择优，原内部入口不需要改造。
当前 id/uint32 level 已由 #2081 在 DTO/builder/compiler 承载，无后端或 types.ts 修改需要。

## 精确单写允许路径

Worker tracked 仅可写：

- `web/src/pages/XrayPage.tsx`，只接本 consumer 与受影响失效。
- 新 `web/src/features/xray/OutboundVLESSUpstreamEditor.tsx`、`outboundVLESSUpstreamFields.ts`。
- `web/src/features/xray/OutboundVLESSConnectionEditor.tsx`、`outboundVLESSConnectionFields.ts` 仅若最小实现确需，保原内部流程。
- `web/src/features/xray/xhttpFields.ts`、`InboundXMUXFields.tsx`、`outboundProxyFields.ts` 仅确需的现 helper 复用，预期只读足够。
- `web/src/styles.css` 仅本入口确需样式。
- 新 `web/tests/OutboundVLESSUpstreamEditor.component.test.mjs`；现 `OutboundVLESSConnectionEditor.component.test.mjs`、
  `XrayPage.component.test.mjs` 仅受影响证明；`web/package.json` 仅注册测试，不加依赖或改 lockfile。
- 本文件末尾「Worker 交付」段，其他任务/领域/current/catalog 由 PM 单写。

Worker ignored 仅自己 assigned `.local/vless-upstream-form/` 与正常 ignored build 输出；材料在
`/work/xui/.worktrees/worker-pm16-vless-upstream-form-2083/.local/vless-upstream-form/materials/`，
输入/运行原件在同根 `worker/`。PM 单写自己 assigned 同名根的 `source/`、`pm/`；不得写对方材料、原上级目录或 shared tracked 根。
全 Go/backend/API/types.ts/migrations/build工具与其它资料只读。确需跨范围或业务删除先带作用、证据、原因、影响沿 Worker→PM→Supervisor；
普通技术/本范围纠正自主，不把 checkpoint 当 gate。

PM 同唯一 PR 单写原指派精确文档：PM16 README/PLAN/WEB/REFERENCE_NOTES/本合同；
draft-workspace-ui 仅新 consumer、旧九字段任务仅区分旧内部范围及新链接，保原验收事实；
STATUS/ARCHITECTURE 仅本能力/本周期/剩余项；两个 catalog 仅 C29-F04/F06 的 input/output/responsibility/
called_by_or_actor/debug_event/test/paths/active_worker_task/state_contract，同文且保其它行字段/ownership/points/calls。
最新原文新增 `docs/archive/2026-10-17_USER_SUPERVISOR_CYCLE_HANDOFF.md` 逐字取原 user-direction，archive README 仅该索引。

## Reference 实读及取舍

PM 实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的
`frontend/src/pages/xray/outbounds/protocols/vless.tsx` 和 `frontend/src/lib/xray/outbound-form-adapter.ts`
vlessFromWire/vlessToWire：采用普通上游 id 与连接/协议分组，不采用默认443/none、vnext迁移、reverse/testpre/testseed 或整 wire 重建。
固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/vless.go` flat settings/uint32 level
是字段事实；真实运行矩阵沿已交 #2081，不以配置接受推网络有效。
XUI 现 Hysteria 上游及共享敏感/lossless/uint32 控件直接复用。Worker 自己实读这些源码，记录 commit/文件/hash/采用边界，不以 PM 摘要代读。

## Worker 随交材料与最小证明

Worker 随交可运行正常 production embedded SPA 材料、README/前提及参数入口，支持
`--repo <assigned tree> --input <JSON> --run <new run dir>`（及确需的 `--go`）。
允许在 assigned ignored 材料写最小 Go preparation source、browser runner/断言和 setup；用正常 migrations/repositories。
正常 `web/build-production.sh` 在 assigned 树生成 ignored binary/嵌入 SPA，不备份或复制整个项目树。
只读按需复用 `/work/xui/.local/vless-upstream/2081/worker/materials/` 的生产启动/SQLite观察/HTTP取原件思路，
不复制旧 DB/key/输入/结果，不访问 VM、运行 Core/SSH 网络或声称重验 #2081。

材料必须随交且允许 PM 原预选输入直接运行，不能用固定 Worker fixture/oracle替换 PM 值：

1. 预备新 Node/入口 GlobalClient/Binding 与非零独立 A/B/账本水位历史、保全内部 arm/其它 Node/applied/revision/task；
   准备与产品行为分列。普通目标通过正常原 JSON Save 建立已有配置，再由本六字段控件受验，不 SQL seed 普通认证/RawPatch 注入。
2. 正常页面选择普通 WS+TLS 或 gRPC+TLS 目标，六实际控件编辑→原 Submit；未 Save 原 Compile 仍旧，
   原 Save 仅目标 Draft document/version/updated_at，每次版本+1；完整原 HTTP/数据库前后快照保存。
3. 同 DB/key 新 Controller/new browser：六动作与六实际 inputValue 回读，含隐藏摘要/password 类型，原完整 Compile；
   十二字段、最终 json/config、maps/trace 与 literal 输入相符，其他产物仅允许本次字段的准确派生差异，不能只比较PASS或目标六值。
4. 同表单 Unset/空普通 id 或 encryption → 原 Save → Compile 真实失败无完整产物且零写，
   同表单显式 Set 恢复 → Save/Compile成功。只这一条真实失败/恢复，不追加故障穷举。
5. 组件定向证明另外现 carrier 也可编辑六字段/完整 stream 保留；level0/max/Unset、id absent/null/空恢复、
   内部/双来源不转换、敏感摘要、Cancel/no-op/lossless未知值/相关shape及原内部九字段保持。
   更新受影响公共页面证明全部实际表单双向 Submit/no-op 与两原生成 guard；复用现公共seam，不新造失效框架。
6. 纯 browser/Compile与进程重开全库零写；Save 仅上述三列，持久身份/Binding/独立A-B/历史/applied/revision/其它Node保持。
   按真实 migrations/完整实际 schema及全部表列行/BLOB观察，不沿旧14/22表假定；原正常polling保留并披露实际诊断或写入。
   `npm run typecheck`、正常生产构建及上述受影响组件足够，不跑全仓Go/lint/安全专项/旧Core网络矩阵。

随交原输入/hash、所有执行命令、source/hash、构建/Controller日志、完整成功失败回应、DB/schema快照、控件值、
browser trace/关键截图、完整Compile与断言、进程/端口退出结果，必要原件保全一次；secret/key不打印或进入Git/GitHub。
PM 先审完整实现/材料，再亲跑独立链；缺约定材料返同一未accepted Worker，不accepted后由 PM代开发。

## PM 独立预选输入与 oracle

派工前已封存于 PM assigned `.local/vless-upstream-form/pm/{preselected-input.json,preselected-oracle.json,controller-secret-key.txt}`，
hash入口 `source/pm-preselection-hashes.json`。input SHA256
`c1f550e45a5c5a89114c95527a1cfaa4bd5bb57813b3464611d8271b1864961b`，oracle SHA256
`41040b53c70083e2df1c3c5bcb36823fb5276557c9ec7e386c805a73556aa793`。
PM 独立 Lotus WS+TLS/uint32 max 六值、不同入口与普通认证、完整 WS 参数/TLS、另一 Camellia Node、新 DB/key；
encryption/flow仅检typed/输出，所选非空flow不冒WS网络兼容。Worker 用自己不同 gRPC+TLS/level0 输入，不能代跑 PM 验收。
PM 亲跑材料后另对 literal oracle审全回应/DB差异，正式网络消费只按未改 backend/Core的 #2081固定版本复用。

## 正式运行与收口

PM 实际 `gpt-6.1-sol/max`、never/full；Worker 初始 `gpt-6.1-sol/high`：六字段与原保存生成链已核清且有界，current 默认足够。
各用 capi 自有 HOME/CODEX_HOME/认证与已核 sudo，无辅助agent。初始配置/原请求与实际 thread/非空turn/list/readback在 PM `source/worker-*`；
首核后 status，Worker 首次真实集成 checkpoint→PM、PM scope和能力级 checkpoint→SUPERVISOR，报告后继续未阻塞工作。
消息箱 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；
标识如首段，通信完整取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，收到重要通知先 attention，处理后handle。

Worker 完整结果/材料/资源交清后 delivered 并自然final。PM 审 spec/diff/materials并独立亲验、返修、exact-head review、同PR合并，
原Issue/领域/current/catalog、Worker业务验收/真实终态/精确archive读回及必要Git/材料资源收口；全部PM-owned完成才对SUPERVISOR delivered/naturalfinal。
保留PM assigned树给Supervisor处理，不创建继任Supervisor；原c002/PM17refs-bundles/old-stack/#2056/shared资源保持。
无本题VM，全部专属进程/端口退出；保最小source/成功失败原件及未合唯一成果，不打包全树。无获准未完成债。


## PM 独立审查与生产亲验

PM16-2083 本人对完整适用 spec、原 provider/consumer、固定 Reference、产品 commit `93ceb96f` 的全部六文件 diff及五材料源/README独立审查，未改 backend/Core/API/schema/types/lockfile/build工具。实现是六键lossless局部consumer接原editGroup/formsEditKey，内部service_uuid/双来源禁转换，严格string实际Kind shape，原九字段/gates和生成链保持；所有新旧入口Submit含no-op互相失效。PM定向六字段/原九字段/公共页面24原入口及两REALITY guard均exit0；并行SSR启动曾有已有Vite WebSocket端口提示，三断言实际通过，不据此改产品或扩测试。

PM派工前预选input/oracle/key hash保持，以不同Lotus WS+TLS/uint32 max、Camellia保全Node、真实独立入口身份、新DB-key亲跑正常production embedded SPA。第一次 `pm/proof-run-01` 正常build0，材料从Worker树编译prepare.go因Go internal模块路径失败，未创建DB且无Controller进程，失败/cleanup原件保留。PM只保全一次五个最小原始source到自己assigned `source/worker-materials/`，逐文件hash与已审Worker材料相同，按Go模块前提从该位置执行，未代开发/修改随交执行材料、未复制全项目树；原Worker已在未accepted状态补齐此README运行前提、最终Worker段/manifest并正式delivered，四执行源码hash与已验成功链保持一致。

第二次 `pm/proof-run-02` 使用原封存input而非Worker fixture：普通目标先经原JSON Save建立，六实际action/value控件Submit，未Save完整Compile仍baseline；原Save后同DB-key新Controller PID/new browser profile六inputValue回读，敏感Original隐藏/password；原完整Compile五次成功，Unset id后原HTTP500无data/编译产物，原同表单显式Set恢复后完整产物与saved一致。PM自己的 `pm/audit_literal.py` 从封存literal逐项核全十二字段、最终config/json、完整WS五字段/TLS side-filter、原API/policy/routing/stats、内部RAW+REALITY、三identity maps/准确trace pointers与唯一内部不可达warning，整个结果符合oracle。成功baseline/unsaved除六settings派生差异之外与saved保持；reopened/recovered等于saved。

完整实际SQLite46schema对象、22表42行含所有列/原BLOB均核：14pure动作及第二启动/两shutdown零写；四Save仅目标Draft `document/draft_version/updated_at`变化，版本2→3→4→5→6各+1。内部ServiceUUID/原Client UUID-HY2Auth-stat及Binding、NodeA非零3210/6540/97和ClientB独立usage/高水位/贡献历史、applied/revision/历史Task-log及另一Node逐字保持。只准备内部Draft/身份/非零历史，普通认证没有SQL seed；A原完整snapshot已由真实parser/project核，B独立历史为准备前提。原polling未禁用，因准备的invalid private key真实报SSH_AUTH/ssh:no key found且在dial前退出；未称健康Node，sentinel无连接。原WS未知MaxEarlyData/EarlyDataHeaderName局部保留，typed decoder按现合同不承载，未冒DB词法保真或新增schema。

PM成功链Controller `529558/529653` 均exit0且live PID已不存在，HTTP58413释放；两个独立browser trace/控件截图、所有原HTTP及完整Compile、DB前后schema/table、commands/build/log/source/hash、失败原件与独立audit保留在PM assigned `.local/vless-upstream-form/`。截图含显式JSON认证，仅私有本地；key不入Git/GitHub。无VM/SSH/Core/Push运行，#2081网络证明按未改backend/Core复用，本题非空flow仅typed/输出，不声称WS运行兼容。

行为已亲验；同PR领域/current/catalog收口、原Worker正式delivery/验收/归档及必要Git/材料资源由PM完成后才delivered。精确merge/Role终态和最终保全路径落原Issue/PR/消息箱，PM assigned树保留由Supervisor处理，不另开文档PR或下一Supervisor。

## PM 最终材料与证据保全

PM已独立审原Worker最终 `62d71de6b7427be270ebcd88f6c449c0db163f1a` 和两次真实文档取版receipt；相对PM最新 `3be4db43` 只有Worker末段，产品及四执行材料source未变，不重跑已验矩阵。五最小source最终唯一可运行位置为PM assigned `.local/vless-upstream-form/source/worker-materials/`，README模块前提已补，参数和正常构建入口保持；安装本目录依赖后按README从此处传PM repo和owner新DB-key/input/run即可运行。

原Worker资源清单逐件核hash及退出后，408份必要成功、失败、未完整尝试和取版/环境/reference/交付原件一次移动到PM assigned `.local/vless-upstream-form/source/worker-evidence/`（约21MB），不复制全项目/旧包。原文件内容、失败历史和各次实际材料/source manifest不重写；历史 `worker/<file>` 和 `worker/run-*/<file>` 相对路径在该保全目录同形解析，`materials/<file>` 改取上述唯一五source目录。完整original→preserved/hash映射在 `source/worker-preservation.json`，原清单在 `source/worker-evidence/resource-handoff.json`；Worker历史末段的assigned路径说明原执行位置，当前材料入口以此段为准。

实际SQLite/配套WAL-SHM、私有key、完整HTTP/Compile、控件值/截图/trace、logs/commands/source/hash和最终交付均已保全；生成prepare二进制、browser profile/cache、构建tmp和可再安装的依赖不作为交接包。PM自身第一回路径失败及第二回独立成功仍在原 `pm/proof-run-01`、`pm/proof-run-02`，input/oracle/key未变。产品exact-head合并、Worker业务验收/精确archive读回和树回收由PM在本题Issue/PR/消息箱分别取证，不能从delivered或idle推导已accepted；PM全部收口后才交Supervisor，自身assigned树保留由Supervisor处理。

## Worker 交付

WORKER-PM16-2083 本人于 2026-10-17 完成本合同 v1，直属 PM16-2083。assigned detached 树 `/work/xui/.worktrees/worker-pm16-vless-upstream-form-2083` 原冻结 `d4a5f0b2a998f1858f2c0cca8bec30ee615d7ddc`；实际 capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、认证/sudo已核，原持久 thread `01a14798-db2a-7581-baf5-a7528216ad26`，首核非空 turn/list与本次新非空 turn `01a14811-4585-73c3-b053-53e4cb955b40` 均实际 `gpt-6.1-sol/high/never/full`。环境/首核在同树 `.local/vless-upstream-form/worker/{environment.json,startup-live.json,startup-list.json}`。原限流错误及两次祖先 held/恢复按消息箱真实保留，不换模型、不创建 Role、无辅助 agent。

产品 commit `93ceb96f3ce4b98e7e25b9e027eb51f8657d2ae5` 只六授权文件：独立六字段 editor/helper复用shared敏感/uint32/lossless，XrayPage原key接线、两定向组件及package测试注册。原内部九字段/helper/gates与全部 backend/API/types/schema/build工具未改；没有业务删除。`3d6c6075` 已取读并合为 `9e8ebf9e1cfac28338d423367c59e14d8960e5de`；PM发布的 `831e7175d93aa626ba5811b00d87e9f3221bbc46`（含 `eaa753fe` 与PM独立亲验）已fetch/read并合为 `900bea0bfa03c716a0e5671d08a624b91e005970`，回执原件 `worker/document-receipt.json`。本提交只填写Worker末段；PM验收及其它current/catalog仍PM单写。最终Worker提交准确hash在提交后写入 `worker/delivery.json` 的 `final_commit` 并向PM delivered，避免正文自引用提交hash；当前段所在commit即Worker末段交付提交。

Reference本人实读固定3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整普通vless表单和adapter普通arm，Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的flat VLESS/uint32源码。完整文件路径/hash与采用/拒绝边界在 `worker/reference-read.json`：普通id/六键分组与原shared控件采用，443/none默认、vnext迁移/reverse测试字段/整wire重建不采用。真实Save/Frozen Compile/provider-consumer源码已直接读，不以摘要代spec。

材料版本v1原位 `.local/vless-upstream-form/materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`，最终五source SHA256见 `worker/final-material-manifest.json`。runner/prepare/audit/setup与最终成功run记录四hash逐项一致；README只补PM已实际证明的跨assigned Go internal前提：五最小原source放调用者assigned Go module内后运行，不复制全tree、不改执行源码，故不重跑已通过生产链。Node26.8.2/npm12.2.0、Python3.12、Go1.25.0及Playwright1.55.0/Chromium已实用；setup和完整依赖/参数/正常build启动停止命令见README。

本人不同gRPC+TLS/level0 literal输入 `worker/input-1792207700032115392.json`，成功完整run为 `worker/run-1792207700032115392/`。实际命令（材料/source和输入hash、binary/hash及所有build/Controller执行argv另在run manifest/commands）：

```sh
material="$PWD/.local/vless-upstream-form/materials"
PLAYWRIGHT_BROWSERS_PATH="$material/browsers" "$material/venv/bin/python" "$material/run.py" \
  --repo "$PWD" --input "$PWD/.local/vless-upstream-form/worker/input-1792207700032115392.json" \
  --run "$PWD/.local/vless-upstream-form/worker/NEW_RUN" --go /usr/local/go/bin/go
```

该原输入的DB已存在，重执行须另选自己新DB输入和不存在run目录；PM独立封存原input直接按README及其模块内source运行，Worker未代跑或改其input/oracle/key。普通目标由原JSON Save建立；六实际控件Submit→未Save Compile完整旧值→原Save→同DB/key新Controller和新browser六action/inputValue/password/隐藏摘要回读→完整Compile，空id原Save后HTTP500无data且零写→同表单Set恢复Save/Compile准确原值，全部exit0。原十二字段完整config/json、full GRPC8/TLS、API/policy/routing/stats、内部RAW+REALITY、三identity maps及每个原trace pointer均literal核；仅六settings准确派生差异，reopened/recovered完整等于saved，原内部不可达warning精确保持。

完整实际46schema对象、22表42行全部列/原BLOB观察；14pure、两启动跨度及两shutdown零写，4Save仅目标document/draft_version/updated_at，2→3→4→5→6每次+1；另Node/全arm/service_uuid/入口UUID-HY2Auth-stat/Binding、非零独立A-B与水位贡献历史/applied/revision/旧Task-log保持。A准备用真实snapshot parser/ProjectTrafficSample及repository核3210/6540/97，B非零usage/history是独立准备；普通认证未SQL seed。正常polling保持并实际报invalid-private-key SSH_AUTH/no key found，dial前退出、sentinel零连接；准备/本地typed规范化与运行边界分别披露。

原件 `run-1792207700032115392/{result.json,cleanup.json,commands.json,source-manifest.json,material-manifest.json,input-sha.json,prepared-db.json,final-db.json,*-before.json,*-after.json,*-response.json,*-compiled.json,*-audit.json,*-controls.json,*-controls.png,*-browser-trace.zip,*-controller.log,production-build.log}` 全部保留并在 `worker/final-evidence-manifest.json` 索引/hash。曾失败 `worker/run-01/failure.txt`（材料warning错误断言）及未完整run-02/run-03命令/原件、早期通过run-1792207558263857320均保持真实界限，不冒完整PASS；PM跨树首次失败及其独立第二次成功由PM原段负责。受影响组件/HTTP模拟24原入口双向Submit/no-op和两生成guard、原九字段、typecheck均已通过，日志 `worker/{component-upstream-final.log,component-page.log,component-internal.log,typecheck-final.log}`；正常embedded production build在成功run内通过，不重跑未变矩阵。

最终run两Controller PID522626/522723均exit0且fresh已不存在，HTTP58436已fresh bind核释放，browser context/trace与sentinel均关闭，无VM/Core/SSH/Push运行或残留执行权。最小source/DB-key/成功失败原件仍保在本人assigned，交PM保全必要原件一次并修引用后由PM决定树回收；不打包/删除全tree、不碰c002/PM17/bundles/oldstack/shared。只证明控件/local/typed保存/重开/完整生成，不冒flow网络兼容、健康Node或applied；#2081未改backend/Core证据按版本复用。Worker完成本人约定结果并交commits/材料，PM独立最终review/PR2084合并、验收/archive和能力收口仍归PM；此处不冒accepted或整个PM周期完成。

交付后临时原文同步指令 `pm16-2083-worker-final-raw-sync-20261017-001` 已handled：PM仅四文档commit `3be4db43407379d0f92fb5fb3b6c37729ef0ecdb` 实际取读合入，准确merge HEAD与原停令/恢复取版记录追加在 `worker/document-receipt.json`；产品/材料源和已通过链未变、未重跑。必要各次成功/失败/未完整HTTP、DB/schema、日志/命令/source-manifest/trace等原件与可回收prepare二进制、browser profile/cache、tmp及正常build输出的精确清单在 `worker/resource-handoff.json`；本次只列清、不移动/删除。PM按原权限保全一次并修引用后处理回收，最终返回HEAD见 `worker/delivery.json`。
