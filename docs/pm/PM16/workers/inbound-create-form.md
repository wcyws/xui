# 两种 P0 入站本地创建接现表单、Binding 与原保存编译 — #1951

## 目标、职责与版本

合同 v1，产品起点 `06afca8396327dbe5dcb2b9ef04f78a6da1a8853`。任务 [#1951](https://github.com/wcyws/xui/issues/1951)，tracking [#5](https://github.com/wcyws/xui/issues/5)。唯一产品 branch `codex/pm16-inbound-create-1951`，产品与必要 current/catalog 同一 PR。

integrating PM `PM16-1951` 直属 `SUPERVISOR`，PM assigned `/work/xui/.worktrees/pm16-inbound-create-1951`。唯一正式 Worker `WORKER-PM16-1951` 直属本 PM；PM 提交完整冻结合同后分配 `/work/xui/.worktrees/worker-pm16-inbound-create-1951` **detached** 工作树，起点为包含本文件的冻结提交，不另建分支/PR。准确冻结 SHA、thread/turn/config/持久列表以原 Issue 启动回执及 PM `.local/inbound-create-form/worker-created.json` 为证。初始 Worker `gpt-6.1-sol/high`、never/full：provider 已有、范围与共享失效合同已核清，普通同源 consumer 和最小生产材料适用默认档；新 turn 的难点按 DELIVERY 原链升档，不能中断重建。PM 实际 `gpt-6.1-sol/max`，自有 root HOME=/root、CODEX_HOME=/root/.codex 原服务，不复制认证，不用辅助 agent。

可验收结果是空或已有 local inbounds 上新增 VLESS/Hysteria2 → 现基础/对应传输/安全/高级表单补齐 → 原 Save → 同 DB/key 新 Controller/new browser 真实回读 → 现 Client 页面显式关联已有 GlobalClient → 原 Compile 消费真实身份、统计映射及明确默认路由。仅本地新增和中心持久/编译消费，不表示应用；没有获准未完成债。PM 独立亲验、唯一产品验收合并及必要 current/Issue/Worker/Git/资源尾项全部闭合后 delivered，立即自然 final；PM 原树留 Supervisor。本周期之后不追加非紧密目标。

## current 来源与真实依赖

Worker 启动完整读 [docs/README](../../../README.md) → USER_REQUIREMENTS/DELIVERY → 本任务及 PM16 README 当前能力/领域合同。PRODUCT 完整适用章节：产品定义、P0、高级配置与用户身份、中心保存与节点应用、中转入口身份与内部凭据、非目标/不可违反边界。ARCHITECTURE：总体框架、Xray 配置有单一生成路径、依赖方向。WEB：Typed Draft workspace、Client identity/Binding workspace、Production executable 与两个现生成 consumer。已读未变复用，WORKFLOW 按创建/通信/收口动作取资料；Worker 不读/管理/等待 Zcode。

完整 C29-F04/F05 CSV 及 MD 的相同合同正文核同文后读一次；本任务精确输入覆盖旧“只选已有对象”的本新增 consumer 子集，其他既有合同继续适用。直接 provider 合同：C02-F17/F18/F19/F20/F30；C10-F01/F02/F05/F06、C01-F21/F22、C09-F04/C01-F16/F17/F18；C11-F04、C12-F08/F09/F10、C17-F01/F02/F04。PM 已亲读实际源码并核 C29 两行镜像；只读 provider 的既有文字差异记录 `.local/inbound-create-form/catalog-mirror-start.json`，不扩大 catalog 写权限。

真实链：XrayPage texts.inbounds → 新 editor → 原 editGroup/formsEditKey → C29-F04 PATCH → PM17 typed Document.Inbounds；现 ClientsPage.BindingEditor 从已保存 Draft 选择稳定 ID、调用 assignClient → PM04 单个 NodeClientBinding；readPreviewSnapshot/projectInbound 按 Enabled/InboundIDs 投影同次 GlobalClient → BuildNodeIR/两 P0 builder → CompileNode/C17-F02/minimal routing。Document.InboundConfig **没有 ClientRefs**。所有 provider、ClientsPage/API、Go 都只读复用。

必要源码：`web/src/pages/XrayPage.tsx`、`web/src/pages/ClientsPage.tsx` 的 BindingEditor、现 `OutboundCreateEditor/outboundCreateFields`、`inboundBasicFields/InboundBasicEditor`、`xhttpFields` 与对应 transport/security/advanced editor；`internal/controller/drafts/{types,document,patch,preview,frozen_compilation,validate}.go`、`internal/xraymodel/inbound/{inbound,vless,hysteria2}.go`、`transport/transport.go`、`security/{security,vless}.go`、`compiler/{inbounds,minimal_routing}.go` 的直接适用路径。

## 产品行为和冻结边界


1. 显式新建只向同一当前local inbounds数组尾部追加一个目标。用户选择VLESS/Hysteria2、非空原tag、明确port整数1..65535；可选择listen/default_outbound_id或留给原基础表单显式编辑。没有随机/隐式端口、tag，不trim或自动去重。node-scoped稳定ID采用与已交outbound同类本地首个空闲inbound-n即可，既有所有ID参与排重，正常HTTP/LAN可用；它不是凭据。不改已有对象/顺序/arms/unknown/null/presence/大整数token。仅打开/取消不写local，新增后明确“未保存，需补齐配置并单独保存/关联用户”。
2. VLESS提供已支持raw/xhttp/ws/grpc transport与none/tls/reality security显式选择，WS+REALITY不作为可提交组合；按现ValidateInboundCombination，不复制扩展业务校验器、不改已有对象。只给所选matching arm最小可编辑结构：Raw/XHTTP/WS/GRPC空对象，TLS/Reality空对象，none无虚构arm；具体确需最低成员由PM核真实provider/Reference后冻结，不seed无需求运行参数。VLESS `protocol_config.decryption`明确由用户输入（提示可填none，不能混为security none或UUID），可显式输入现支持flow；无需生成加密材料或扩协议合同。若省略可选flow保持省略。原Compile与Core验证边界照实区分，不宣称任意decryption/flow网络可用。
3. Hysteria2创建明确 `protocol_config.version=2`、transport.Kind=hysteria/Hysteria.Version=2、security.Kind=tls/TLS最小空对象，固定组合向用户清楚展示；timeout/masquerade/证书等由现表单输入，不seed认证、mask、证书、路径或其他运行默认。生成私钥/ShortID仍仅通过现REALITY显式按钮；没有新增自动生成、target扫描、ACME/文件分发或网络探测。
4. 新对象添加即可被现基础/对应transport/security/advanced表单选择和编辑。VLESS RAW无额外字段，其他matching对象接现控件；初始无用户是诚实的未完成配置，明确保存后在现Client页面选global Client/新入站ID、保存Binding，再回工作区Compile。不自动创建Client/Binding或改其他已有Binding；只读/链接复用现正常路由，不造第二身份编辑器。已有ClientsPage无需产品改动；若发现实际consumer缺失先给精确反证，不以测试seed新对象或直接DB补写冒充闭合。
5. 新入口复用原formsEditKey/editGroup，与已有所有入口双向失效；含no-op Submit、Save/重读/恢复、Node/API/pending、两REALITY生成guard，不让旧快照覆盖新增/反向覆盖新编辑。原Save失败保local、Compile只读已保存值、显式Push应用保持。仅本地新建/原表单提交不HTTP或写库，不自动Save/Compile/Push、不新增polling/重试/架构层。
6. 不自动改路由/其他inbound/outbound/core/raw_patch。default_outbound_id仅用户明确选当前local真实outbound ID；不猜缺引用，重复tag/port等沿原Validate/Compile真实问题，用户现表单明确纠正。现VLESS出站service_uuid/RAW+REALITY、Relay、全局Client身份、独立A-B策略/非零账本历史、其他Draft/Node/history/applied保持。新增入站及明确Binding带来的合法compiled/maps/trace变化按稳定ID/语义核，不预设所有输出字节不变。
7. 不删除业务/fallback/兼容代码，无Go/API/schema/dependency变化；无复制/删除/协议转换/Profile/Relay/WARP或Core网络/SSH/Push证明要求。证明边界仅新增UI→中心持久/身份关联→原Compile，无获准未完债。普通技术由PM沿Reference自主，关键业务/权限冲突或未授权删除经原链请用户。

## 精确路径与单写者

Worker产品：新 `web/src/features/xray/InboundCreateEditor.tsx`、`inboundCreateFields.ts`；`web/src/pages/XrayPage.tsx`仅本入口挂载/同源失效/必要现Client导航；`web/src/styles.css`仅该入口；新 `web/tests/InboundCreateEditor.component.test.mjs`、受影响 `web/tests/XrayPage.component.test.mjs`；`web/package.json`仅确需检查注册，不改依赖/lockfile。既有xhttpFields/inboundBasicFields/所有现协议表单、ClientsPage/API、全部Go只读复用。实际必要最小复用被阻挡时，PM向Supervisor给文件/原因，获原位增量后再改，不静默扩路径。

PM单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/inbound-create-form.md}`；`workers/draft-workspace-ui.md`只本consumer/剩余边界。全局 `docs/core/{STATUS.md,ARCHITECTURE.md}`仅本能力/必要当前协调/剩余边界；`docs/catalog/active_function_ownership.csv`及同文镜像 `FUNCTION_CONTRACTS.md`仅C29-F04/F05两行input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract及必要字段同步，永久owner/points保持。新入口是现组件本地consumer，无新Go函数调用边，不改active_call_edges或C12-F01。产品与必要current同唯一产品PR；不为最终SHA另起文档PR。Worker仅在任务文档末追加本任务证据，不写PM正文/catalog。

临时可运行source/输入结果均在各自assigned `.local/inbound-create-form/`；共享合同、XrayPage.local.inbounds/formsEditKey、C29-F04/F05由本PM集成单写，独立维护与全部指定保全不动。上级只读下级短包，Supervisor不读Worker未提交实现。

## 最小交付与PM独立亲验

PM在本人树完整读当前相关行为、C29-F04/F05及直接provider适用合同，冻结新对象shape/显式输入/已支持选择/失效和材料，提交后创建唯一正式Worker。Worker同时交本结果必要可运行source、命令、实际输入与结果。可只读引用稳定 `.local/role-resources/01a11b95-f22f-7072-986f-a0c3124c7394/` 父README/task-evidence/DELIVERY/source入口，按实际最小适配；不复制解包重打旧包，不重验已交全字段/旧网络矩阵。

- 公共组件证明空/已有列表新增、取消、所选结构/稳定唯一ID/lossless，VLESS四transport及适用security选择/HY2固定组合，新旧入口失效和真正受影响生成guard；typecheck、normal production build、实际受影响组件。不要穷举旧字段或新增理论错误矩阵。
- PM独立审完整diff和真实provider/consumer，核Worker source真实输入/断言，然后本人normalproduction embedded SPA/当前14 migrations/新SQLite/持久SecretCodec亲跑：两P0均从新入口创建而非JSON seed，经现表单补齐→原Save→同DB-key新Controller/newbrowser实际新ID/tag/protocol/选择及必要控件回读→现Client页面将已有GlobalClient明确绑定新入站→原Compile核真实协议身份/统计映射与路由。VLESS四transport创建可在同一环境集中验证，至少涵盖none/TLS/REALITY消费，不穷举所有组合；两P0关联均需证明。至少一个从空inbounds开始，至少一个在旧对象/unknown/大数旁追加。
- 同local新出站可由现入口创建或使用已保存对象，原入站基础表单明确选择其ID，Compile消费新tag。重复tag或port一次原真实Validate/Compile失败，经原表单显式纠正恢复即可；不追加SQL500/网络/旧协议全矩阵。
- 打开/取消/本地新增与编辑/Compile对中心库零写；每Save仅目标Draft Document/version/time且+1。独立显式Binding Save只产生其本来获准的关系变化，不能把它算Draft Save或声称全表无变化；身份凭据/统计ID/独立A-B政策非零账本历史/其他DraftNode/Task/history/applied保持。复用现全表快照，无新审计框架。prepared Node/Client/证书输入、正常polling隔离、HTTP模拟与production、local词法与typed DB/renderer规范化分列。

充分证据即收口，不按旧任务历史清单增验。PM负责唯一产品PR验收合并、Issue/#5/current/必要同步、唯一Worker自然终态close/精确archive读回及正常Git/必要资源回收；整个结果和PM-owned尾项完成才delivered并立即自然final。PM原树留Supervisor处理，不只到PR Ready。资源按现GITHUB只保指定资源、未提交成果与必要source/实际输入结果/交接证据一次稳定引用；取消的全树ignored/Gitadmin历史备份不恢复，accepted不唤醒。

## 已核定的最小创建结构与交互

新增入口与空列表可用；协议、tag、port 明确输入，VLESS 的 transport/security 也必须明确选择。新入口不需要 outbounds 候选参数：listen/default_outbound_id 由原基础表单显式编辑，创建时省略。tag 非空原字符串，不 trim/自动命名/去重；port 为十进制整数 1..65535，不随机。VLESS decryption 为用户明确输入的非空原字符串，提示可填 `none`，不预填；optional flow 输入为空则省略，非空原样写入，可提示 pinned Core 当前 `xtls-rprx-vision`，不在 Web 验证其网络兼容。切换本次新建选项只决定最终所选新对象，绝不转换旧对象。Hysteria2 清楚显示固定 transport/security/版本，不提供不受支持的选择。

以下是最终 Add 时的结构模板，ID 是当前全部既有对象中首个未占用 `inbound-n`（node-scoped stable reference、HTTP/LAN 可用，不是凭据）；tag/port/decryption/可选 flow 均来自实际 UI 输入：

```json
{
  "id": "inbound-n", "tag": "user-input", "protocol": "vless", "port": 12345,
  "protocol_config": {"decryption": "user-input"},
  "transport": {"Kind": "raw", "Raw": {}},
  "security": {"Kind": "none"}
}
```

VLESS matching arm 对照：raw→Raw `{}`；xhttp→XHTTP `{}`；ws→WS `{}`；grpc→GRPC `{}`。security none 仅 Kind；tls→TLS `{}`；reality→Reality `{}`。WS+REALITY 不可 Add，其他选择沿当前 ValidateInboundCombination；不给未选 arm/null、Mode=auto、timeout60、证书/密钥/端口默认或 Client 数据。可选 flow 非空时只增加 `protocol_config.flow`。

```json
{
  "id": "inbound-n", "tag": "user-input", "protocol": "hysteria2", "port": 12345,
  "protocol_config": {"version": 2},
  "transport": {"Kind": "hysteria", "Hysteria": {"Version": 2}},
  "security": {"Kind": "tls", "TLS": {}}
}
```

原 empty arm 已可被现 editor 选择/编辑，RAW 没有额外字段；未知/null/大数/其他 arm 保真只针对既有 local 对象，正常 typed Save 的规范化与 renderer 派生另列。创建只调用原 editGroup；新建与全部旧入口 Submit（含 no-op）相互失效，两个原生成 guard 在共享重挂载/pending 中复用。取消原文本逐字保持。提示新增未保存、补齐配置、单独 Save、在 `/clients` 明确已有 Client/Node/新 ID 并保存 Binding、回原 Xray Compile；必要导航只 Link 原路由，不新建身份编辑器。

## Reference 本人实读与取舍

PM 已实读且逐文件核 fixed commit 同字节，证据 `.local/inbound-create-form/reference-read.json`。Worker 必须自行实读，不引用 PM/Supervisor 阅读回执：

- `/work/xui/reference_projects/MHSanaei__3x-ui` @ `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/inbounds/form/InboundFormModal.tsx` 的 buildAddModeValues/newStreamSlice、protocol watch、saveValues，以及 `frontend/src/lib/xray/inbound-defaults.ts` 的 VLESS/HY2 factories/clients。采用显式新增、协议/transport/security 分层和现表单；拒绝随机端口/自动tag/用户凭据、运行默认、HY2 自动 mask/cert、最终 wire/API 保存。
- `/work/xui/reference_projects/Xray-core` @ `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/vless.go` 完整 inbound Build，`infra/conf/hysteria.go` server Build。decryption 与客户 UUID 独立，flow 原协议字段；Core 接受性不由 XUI typed Compile 全面校验，诚实保持边界。HY2 两处版本固定2，认证取中心已有 Client/Binding。

共享 checkout 只读；必要 git 信任可用单命令 `git -c safe.directory=<exact-reference-path>`，不改共享 checkout 或用户配置。外部源码不复制进产品。

## Worker 可运行材料与 PM 亲验安排

各自 assigned `.local/inbound-create-form/source/` 放本结果必要入口/明确 form-input/结果。稳定父入口 `/work/xui/.local/role-resources/01a11b95-f22f-7072-986f-a0c3124c7394/README.md` → task-evidence/DELIVERY.md/source/README.md；只读引用并按本题最小适配，禁止复制解包旧完整资源或重验旧矩阵。允许 `.local` 内必要 Go seed/normalizer、Python runner/snapshot、Playwright browser 和明确 UI 输入；不改任何 tracked Go。已有全表快照入口复用，不新建审计框架。

生产 source 默认运行原 `web/build-production.sh`、现14 migrations、真正新 SQLite 和持久 SecretCodec；新 run-root（Worker与PM各自），同 DB/key 两个 Controller 和全新 browser profile；环境/缓存/临时文件只 assigned，Chrome 可复用已有安装。源和输入需要足以复验，无交付后才由 PM 重建大量证明入口。

最小集中案例：空 Node 的 VLESS RAW/none；另 Node 在旧对象/unknown/null/大数旁追加 VLESS XHTTP/TLS、WS/none、gRPC/REALITY 和 HY2/Hysteria/TLS。所有新对象 **只从新 UI** 建立，实际端口/tag/decryption 与至少一个明确 flow 来自控件；XHTTP/WS/gRPC/TLS/REALITY/Hysteria 的必要值由现表单输入，不以 JSON seed 或 DB补写新对象完成结果。证书路径/合法REALITY key/已有GlobalClient/Node/Core/API/旧outbound都是披露的准备输入；原REALITY显式按钮可使用，不另加自动生成。现基础表单明确选择 local 已有/现入口创建 outbound ID，Compile 输出实际 tag。至少一个新 VLESS 和新 HY2 在 Save→同库新 Controller/new browser 实际回读后，由现 `/clients` 显式勾选稳定 ID并单独 Save Binding，再回原 Compile。

回读必须观察新 ID/tag/protocol/transport/security 和实际必要值控件；不能只检查 textarea/API 返回或重编译。Compile 实际身份 UUID/HY2Auth/CoreEmail/stat/maps/trace/路由及其他未受影响产物按稳定ID核；重复tag或port一次原Validate失败/Compile无产物，经原基础表单纠正/Save恢复。其他旧协议全字段/网络/Core/SSH/SQL500矩阵不重做。

完整全表快照约束见上方最小交付：纯local操作/Compile零写；Save仅目标Document/version/updated_at且+1；Binding Save单独只获准关系变化（原CreatedAt保持，providerUpdatedAt），禁止误算全库无变化或Draft Save。既有identity/stat/credential、其他Binding、独立非零A-B政策账本history、其他DraftNode/Task/revision/applied保留。source 分列 HTTP模拟与production、local lossless/typedDB/renderer、正常polling的预备无效SSH key隔离；不声称普遍零polling网络或已应用。

普通组件只证明空/已有新增、取消/最小匹配结构、ID/lossless、四transport/适用security/HY2固定组合及新旧失效、真正受影响两生成guard；原Save失败保local用已有公共seam即可。运行 typecheck、normal build和实际受影响两组件；无需新私有helper/call-count测试。Worker 首次真实集成证据 report checkpoint，成果完成后小步提交/追加证据，交最终commit和source/实际结果，以 delivered后自然final；不创建PR、不合并、不写PM正文/catalog。

## 通信与交付

统一 `/work/xui/tools/role-mailbox/role-mailbox` 与 `/work/xui/.local/role-mailbox/venv/bin/python`；DB `/work/xui/.local/role-mailbox/state.sqlite3` 不直读。本人 `WORKER-PM16-1951`/上级 `PM16-1951`，只联系直接上级；inbox/outbox 默认=current、追溯--all，操作仅见 [WORKFLOW通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次核真实非空thread/turn/config/权限、自有root、assigned detached/冻结HEAD/精确allowlist/持久列表后 report status，说明来源理解/证明边界/下一步；路径受阻、范围/合同冲突给精确反证由PM原链处理，不向用户提问。没有冲突就继续，不等 checkpoint 审批。

PM单写合同正文/README/PLAN/WEB/REFERENCE/必要current/catalog，Worker仅以下方证据节末追加本人事实，不改既有正文；PM独立完整diff/真实provider/source输入断言及normalproduction亲跑，完成唯一产品PR/Issue/#5/Worker自然终态close+archive读回/Git/必要资源收口后才最终交付。所有临时source/结果只各自assigned，PM原树留Supervisor，独立维护与全部保全树/ref不动。

## Worker evidence (append only)

正式 Worker 的实际实现与生产证据如下；PM 独立亲验见后文，精确角色/Git 收口取原 Issue 和消息箱。

### WORKER-PM16-1951 — 2026-10-08 implementation and production evidence

- 本人原 thread `01a11bf5-83b0-7912-b0f8-15071890d455`，assigned detached 冻结 `cdf62285c0696988ddd121eb23af971c7ed137ca`；root 原 HOME/CODEX_HOME/AppServer、Sol/high、never/full及非空 turn/持久列表实核。完整启动链/合同v1、适用current/catalog/provider和两指定fixed Reference本人实读；没有辅助agent/分支/PR/他人树操作。初始 `status` 和首次真实集成 `checkpoint` 已沿统一 role-mailbox 直属 PM16-1951 报告。
- 产品小步提交 `73bf289a2952486c4353b25868e296964f8f8112`：仅新增 InboundCreateEditor/inboundCreateFields、XrayPage同源挂载/原Clients导航、两指定公共组件测试。最小matching arms、显式tag/port/VLESS decryption/optional flow、四transport/三security适用选择及HY2固定2/TLS；首空闲node-scoped ID和lossless旧对象保真。原editGroup/formsEditKey接全部旧入口双向no-op失效及两生成guard；不改provider/Go/API/schema/依赖/业务fallback，不放ClientRefs入Document。
- 实际受影响两组件和 `npm --prefix web run typecheck` 通过，`git diff --check` 通过。组件HTTP为模拟；生产证据另列。日志位于本人 assigned `.local/inbound-create-form/{inbound-component,workspace-component,typecheck}.log`。
- 必要可运行source、明确UI输入、复验命令与证明边界一起交：本人 `.local/inbound-create-form/DELIVERY.md` → `source/README.md` → run.py/snapshot.py/seed.go/browser.mjs/form-input.json。只读复用指定稳定父入口的runner/全表快照，记录parent/source/product hashes；没有复制解包重打旧完整包，没有重验旧网络/全字段矩阵。PM从自身assigned树/新run-root运行同材料，无需验收后另建大型入口。
- 完整成功结果 `.local/inbound-create-form/run/worker-02/summary.json` 对应产品HEAD `73bf289a2952486c4353b25868e296964f8f8112`：原normalproduction build、现14 migrations、新SQLite、持久key、同库两个正常Controller与两个全新browser profile。空Node实际新增VLESS RAW/none；已有Node在旧local unknown/null/大数旁实际新增XHTTP/TLS、WS/none、gRPC/REALITY（明确flow）、HY2/Hysteria/TLS。所有新对象均来自新UI、必要配置和路由均原实际控件输入、原Save/Compile成功；typed Save规范化与local词法保真分列。
- 第二Controller/newbrowser实际控件回读五个Basic和七个对应transport/security，共十二记录；新ID/tag/protocol/选择、必要值、证书路径和REALITY私钥实核。随后现Client列表明确选已有client-a-1951、现Node选择/新入站checkbox，原独立Save Binding，再原Compile验证真实UUID/HY2Auth/CoreEmail、binding/identity maps、全部trace指针及显式稳定ID默认路由消费。旧出站service_uuid/RAW-REALITY及旧compiled内容保留，仅新增及合法指针位移按稳定ID核。重复tag经原Save→Validate false→Compile无产物，原Basic纠正/Save恢复。
- 全schema/全表40个阶段比较通过：34 pure全部行不变；4次Draft Save仅目标Document/version/provider时间且+1，完整typed期望相等；2次独立Binding Save仅原目标关系获准selection/enabled/provider时间，CreatedAt及其他行保持。原identity/stat/credential、其他Binding、独立非零A-B政策/正B lifetime-cycle贡献历史、其他Node/Draft/Task/revision/applied不变；两次Controller关闭比较也通过。准备输入和正常polling下预备无效加密SSH key隔离披露，独立sentinel零SSH连接，两Controller均正常停止。
- `worker-01`保留为首次未完成集成：旧client trace合法位置偏移未进入source完整产物比较归一；修正断言后fresh `worker-02`完整通过，无产品修正。不以首次失败或组件模拟冒充生产完成。结果仅证明新增UI→中心持久/实际控件→显式已有Client Binding→原Compile/路由，不声称Core/网络/SSH/Push/已应用。Worker原范围实现和可运行材料无剩余债；PM独立验收/唯一产品PR及尾项仍由PM执行。
- 定向续令 `pm16-1951-lifetime-assertions-01` 已原role显式handled回执：原Node/API/pending三段分别补新入口dialog关闭断言，pending补Add inbound disabled。仅公共seam四行测试，产品不变，不扩旧矩阵；受影响XrayPage组件重跑通过，日志 `.local/inbound-create-form/workspace-lifetime-component.log`。上述production的产品source不变，无需重复生产运行。

## PM 独立验收与交付

PM 本人完整审产品与最终两组件 diff、精确 allowlist、前述真实 provider/consumer，以及 Worker 六份 source 的实际控件输入、完整期望与全表断言。产品 `73bf289a` 集成为 `617b5c12`，末尾证据和定向生命周期断言分别集成为 `3b7ae6c9`、`ab1a8bde`；无产品返修、未授权路径或业务删除。PM 自身 typecheck、新建组件和最终 XrayPage 组件通过；二十入口含 no-op 相互失效、Node/API/pending/Save/重读/恢复、两旧生成 guard 和 Save 失败保 local 为公共 HTTP 模拟证明。

本人在产品 HEAD `ab1a8bdec78d2d506ec2633dd4092caa3ec8f87f`，使用同六份材料、本人 assigned 新 `.local/inbound-create-form/run/pm-01`，亲跑默认原 `web/build-production.sh` 嵌入 SPA、现14 migrations、新 SQLite、持久 SecretCodec key、同库两个正常 Controller 和两个新 browser profile。source 及指定稳定父 runner/snapshot hashes 与 Worker 成功材料相同，审读记录 `.local/inbound-create-form/pm-source-audit.json`，运行结果 `run/pm-01/summary.json`；普通文档/catalog 同步不改上述产品源，不重跑未变产品。

实际通过：空 Node 的 VLESS RAW/none，以及已有旧对象/unknown/null/大数 local token 旁的 XHTTP/TLS、WS/none、gRPC/REALITY（用户显式 flow）和 HY2/Hysteria/TLS，全部由新 UI 创建，必要值及默认出站由现表单输入。4 次原 Draft Save 后同 DB/key 新 Controller/new browser 回读五个 Basic、七个对应 transport/security 的十二实际控件记录；协议/Kind、必要值、证书路径和隐藏 REALITY key 控件均实核。现 Client 页面明确选已有 client-a-1951 和两 Node，勾选五个新稳定 ID、原 Save Binding 两次，再由原 Compile 输出真实 UUID/HY2Auth/CoreEmail/统计身份 maps、全部 trace 指针和显式路由 tag；旧内部出站及原完整产物只允许已核新增/合法指针位移。一次重复 tag 沿原 Save→Validate false→Compile HTTP500/无产物，原 Basic 纠正/Save 恢复。

40 个 browser 全 schema/14 表比较：34 pure 全部行零写，4 Draft Save 仅目标 Document/version/provider UpdatedAt 且版本各+1/完整 typed 期望一致，2 独立 Binding Save 仅目标原关系 InboundIDs/Enabled/UpdatedAt，CreatedAt 与全部其他行保持。原 Client/stat/credential、其他 Binding、独立非零 A/B 政策及正 lifetime/cycle 贡献历史、其他 Node/Draft/Task/revision/applied 保持。两次 shutdown 比较通过，两 Controller 正常退出、sentinel 无 SSH 连接。

必要可运行材料、明确 UI 输入和本人实际结果的唯一入口为 PM assigned `.local/inbound-create-form/DELIVERY.md` → `source/README.md`；Worker 原材料按 source hash 引用，不复制旧完整包。prepared Node/GlobalClient/旧配置/证书/合法 synthetic REALITY key 和正常 polling 下预备无效加密 SSH key 隔离已披露；local 词法、typed DB 规范化、renderer 派生以及 HTTP 模拟与 production 分列。证明止于 UI/中心持久/显式 Binding/原 Compile，不表示 Core/网络/SSH/Push/应用或 C12-F01 实现，无获准未完债。产品与必要 current/catalog 同唯一 PR；精确 PR、Worker 自然终态 close/精确归档读回、Issue/#5、Git 和必要资源事实仅取原任务与消息箱，PM 全尾项完成才 delivered，PM 原树留 Supervisor。

## 后继同节点入站配置复制 consumer #1959

[复制合同](inbound-copy-form.md)复用本题既有首空闲node-scoped ID/显式tag-port表示、现表单/原Save与独立已有身份Binding生产链，完整已有源只改id/tag/port尾追加；本旧创建合同及已交证明不扩。副本初始无用户，现Clients明确增加新IDs并保源关联后原Compile；不自动复制身份/凭据/Binding/流量或重写引用，不计C08-F06/C12-F01/跨节点/Core网络Push。必要source只读从本题稳定资源入口引用，不重做旧矩阵。
