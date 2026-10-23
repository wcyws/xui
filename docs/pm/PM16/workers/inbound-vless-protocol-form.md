# 原 Basic 的已有 VLESS 协议参数编辑 — #1953

合同 v1，2026-10-08。integrating `PM16-1953` 直属 `SUPERVISOR`，任务 [#1953](https://github.com/wcyws/xui/issues/1953)，tracking [#5](https://github.com/wcyws/xui/issues/5)，周期 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6063746794)。唯一产品分支 `codex/pm16-inbound-vless-protocol-1953`，启动 clean 基线 `9fa8ea0b4171a28389be31fcb1534b6af017c281`。

PM assigned `/work/xui/.worktrees/pm16-inbound-vless-protocol-1953`；唯一正式 `WORKER-PM16-1953` assigned `/work/xui/.worktrees/worker-pm16-inbound-vless-protocol-1953`，由含本合同的冻结提交分配 detached 树，不建第二分支/PR。PM 实际 `gpt-6.1-sol/max`；Worker 初始 `gpt-6.1-sol/high`、never/full、root 自有 HOME=/root/CODEX_HOME=/root/.codex 原服务。主要难点是原 Basic 行为、lossless 局部编辑与中心身份投影，现 provider/控件和证明入口已闭合，默认 Worker 档适用；后续仅按 DELIVERY 原 thread 新 turn 升档。精确创建请求/非空 turn/实际配置/持久列表及版本在本题 Issue 启动回执与 PM `.local/inbound-vless-protocol-form/pm/worker-{request,created,live,list}.json`。

## 可验收结果与唯一来源

在原 `InboundBasicEditor` 的已有目标/打开/取消/Submit 入口内，给 VLESS 增加清楚的协议参数组，编辑原 `protocol_config.decryption`、`protocol_config.flow`；和原四基础字段一次 Submit 回同一 local Draft。原 Save 后同 DB/key 新 Controller/新 browser 实际控件回读，再由原 Compile 消费两字段与真实中心身份。新建但尚未 Save 的 local VLESS 也可进入原 Basic。仅交这两个现 provider 支持的成员，不称完整协议或组合编辑器。后继完整协议/组合、Profile/Relay/WARP 与网络应用仍归原 owner，无获准未完债。

shared [Supervisor assignment](/work/xui/.local/supervisor-inbound-vless-protocol-20261008/assignment.md) 只读，是本轮目标/范围来源；不得据其摘要或旧任务恢复旧全树保全/网络矩阵。

启动完整读 assigned [docs/README](../../../README.md) → USER_REQUIREMENTS/DELIVERY → 本任务；PM16 README 当前本题、PLAN、WEB 的 Typed Draft workspace/Production executable。完整适用 PRODUCT 产品定义/P0/高级身份/中心保存与应用/中转内部凭据/非目标与不可违反边界；ARCHITECTURE 总体/唯一 Xray 生成链/依赖方向。catalog 完整 C29-F04/F05 与直接 C12-F09/C17-F02，CSV 与 FUNCTION_CONTRACTS 镜像同文核后读一次，原 calls/edges/永久 owner 保持。已交历史只取原 Basic 有效行为与旧 source 入口，不执行旧派遣/保全指令。Role/模型/生命周期只认 DELIVERY，动作取 WORKFLOW；Worker 不读/管理/等待 Zcode。

## 实际 provider / consumer 与完整输入输出

当前 `XrayPage.texts.inbounds/outbounds` → C29-F05 原 `InboundBasicEditor` → 原 C29-F04 `editGroup/formsEditKey` → 原 `patchDraft`/Save → PM17 `InboundConfig.ProtocolConfig(json.RawMessage)`/SQLite → 新 Controller GET → `preview.projectInbound` 原样透传协议 payload，并按 Enabled/InboundIDs 投影真实 PM04 GlobalClient → BuildNodeIR/C12-F09 → C17-F02 `renderProtocol` → `settings.decryption` 和每个实际绑定用户 `settings.clients[].flow`。UUID、CoreEmail、stat/maps 始终取现中心身份链；入站 flow 是该入站实际绑定用户的共同协议参数，不是身份或 Binding setter。Compile 是保存配置的预览，显式 Push 才应用。

PM 已亲读原 Basic/转换器、共享 XHTTPField/fieldEdits/applyFields、XrayPage 原失效链、Draft types/preview、VLESS builder/parseVLESSProtocolConfig、Compiler renderProtocol/RenderVLESSEncryption。当前 builder 只接受 protocol_config 普通对象中 decryption/flow 两个 string；unknown/null/非 string/非对象由原 Compile 真错误处理。缺省/空 string 可被原 renderer 省略，renderer 不规范化也不完整校验 Core 支持性。不以空 decryption/未知 flow 必然 Compile 失败冻结错误前提，不把成功 Compile 称 Core 合法性。

输入来自当前 local 文本，不从旧 GET 重建目标。不切协议/transport/security 或任何组合，不新增并列目标选择器。id/protocol 和 transport/security 实际值只读，保持原缺省/null/非法表示的真实显示，不自动补形状。原 tag/listen/port/default_outbound_id 四字段及候选/missing/port 规则、Hysteria2 行为照旧。

- 仅目标 `protocol=vless` 且 `protocol_config` 为普通对象（非 null/数组/lossless number）显示可编辑协议组。其他形状/absent 原 JSON 保持，组明确不可编辑；原基础四字段仍可用，不自动创建对象，不让新增组阻止原 Basic Submit。
- 两个 string 成员复用现 `XHTTPField`/`FieldEdits` Keep/Set/Unset。默认 Keep 完全不写，保 absent/null/unknown/数字 token/空/空白；Set 写用户明确原 string，含空或空白，已有非 string/null 可经 Set 显式替换；Unset 只移除该成员，保其他键。无 trim、seed、自动 none、规范化、扫描或新增校验服务。显式 X25519 生成的当前增量由 [#2174](vless-encryption-generation.md)冻结：只调用原 keypair API，将原 decryption 待提交项设为 Set；未点击保持本段手填行为。#2174新随机链的交付状态只取其原任务，#1953历史证明不扩张。原非法/未知其他键不得被偷偷清理。
- decryption 可能含敏感材料，按现敏感控件隐藏原摘要并用 password 输入，不进日志或公开证据。原 JSON/Compile 显式查看继续按原行为；证明只用披露的 synthetic 值。flow 可提示空/xtls-rprx-vision，保其他原 string，不强制枚举；简短说明用于该入站实际绑定用户。不能编辑 UUID/HY2Auth/stat/Binding，不能把 decryption 当 security.Kind 或普通 Client 凭据。
- 同一次原 Submit 应用目标基础与协议明确差异，保目标其他全部键/高级 arms、其他入站/顺序/presence/全部数值 token 和其他三组文本。若无实际差异，返回原文本逐字保持；取消零写。协议 Set 相同原 string、Unset 原 absent 均不制造差异。
- 原 `editGroup/formsEditKey`、target/text/Node/API/pending/Save/重读/恢复与两 REALITY 生成 guard 直接复用，包括相关其他表单的 no-op Submit；不另造全局失效机制。core/raw 仍独立，Save 失败保已提交 local；Submit 无 HTTP，原 Save 才持久，Validate/Compile 只读保存值，原显式 Push 才应用。
- 原错误/缺引用/后端 Result 继续如实显示，无新业务错误码、组合/IP/Core validator 或假成功。必要错误证据只取一条实际 null 协议成员失败和同表单 Set/Unset 恢复；不追加完整失败矩阵。

## 单写者与精确允许路径

Worker 产品路径：

```
web/src/features/xray/InboundBasicEditor.tsx
web/src/features/xray/inboundBasicFields.ts
web/src/features/xray/inboundVLESSFields.ts       # 确需分离这两个成员时可新增
web/tests/InboundBasicEditor.component.test.mjs
web/tests/XrayPage.component.test.mjs
web/src/styles.css                             # 确需本组样式时
web/package.json                               # 仅必要检查注册，不改依赖
web/src/pages/XrayPage.tsx                      # 仅原入口接线实际必需，不重设失效链
```

`xhttpFields`/`InboundXMUXFields`、创建和其他表单只读复用；全部 Go/API/schema/migrations/ClientsPage/lockfile/其他 tracked 路径只读，无业务/fallback/兼容代码删除授权。Worker 只在本文件末 `Worker 本人证据` 追加实现/Reference/可运行材料证据，不改 PM 合同正文/其他 tracked 文档，不管 PR/tracking。实现/临时 source/实际结果/缓存只在自己 assigned `.local/inbound-vless-protocol-form/`，正常构建的本人 ignored 产物允许；不得写 shared/他人树。普通技术自主；需要其他路径先向 PM 给反证、文件与原因，跨 owner/业务删除/用户裁决沿 PM→Supervisor。

PM 单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md}`、本合同正文，`workers/inbound-basic-form.md`/`workers/draft-workspace-ui.md` 仅本 consumer 与剩余边界必要同步；`docs/core/{STATUS.md,ARCHITECTURE.md}` 仅本能力事实/当前协调/剩余边界；`docs/catalog/{active_function_ownership.csv,FUNCTION_CONTRACTS.md}` 仅 C29-F04/F05 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract 同文增量。永久 owner/points/calls/edges 不变；产品与必要 current 同唯一 PR。

## Reference 本人实读

PM 本人于 2026-10-08 核真实 HEAD 并实际读：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整 `frontend/src/pages/inbounds/form/protocols/vless.tsx`；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/vless.go` inbound Build 至 decryption/fallback 边界。共享 checkout `/work/xui/reference_projects/{MHSanaei__3x-ui,Xray-core}` 只读；逐文件 digest 记 PM local `reference-read.json`，取舍见 [Reference](../REFERENCE_NOTES.md#原-basic-已有-vless-协议参数-1953)。

采用明确协议分组/decryption 编辑及 protocol 与 transport/security 分离；拒绝面板 encryption 副本、新生成 API/default none/testseed、协议重建、普通用户 UUID 控件。#1953当时未实现生成；后继[#2174](vless-encryption-generation.md)仅复用已有 keypair provider，原历史验收保持。Core 将服务端 decryption 与实际 client.flow 分开，按版本解释支持性；XUI 当前字段/身份投影/renderer 省略合同优先。Worker 必须自己实读适用源码并追加采用/拒绝理由，不冒用 PM/Supervisor 回执，不复制外部业务代码。

## Worker 随交材料与 PM 最小亲验

Worker 负责实现、接线和以下可运行材料，PM 在接受前独立审完整 diff、真实 provider/consumer 和所有 source 的实际输入/断言，并在本人 assigned 新 run-root 亲跑关键链，不能仅接受 PASS 文本，也不另做验证专项。

1. 已约定公共边界：原 `InboundBasicEditor` 和实际 `XrayPage` 组件。最小 RED→GREEN 先证两协议字段同原基础 Submit 写回，再按实际缺口补 Keep/Set/Unset、取消/no-op、presence/数值 token/unknown 保持、非对象协议不阻基础、HY2 保持；新增字段经原共享失效/Save 失败保 local，定向证明本次受影响的旧生成 guard。不用重写二十入口全部旧字段或穷举旧错误。tests/typecheck、正常 `web/build-production.sh` 必须通过；HTTP 模拟仅证明 local/lifetime/consumer。
2. 唯一源入口 `.local/inbound-vless-protocol-form/source/README.md`，包含 `run.py`、实际浏览器输入/脚本、必要 seed/全表 snapshot 适配；原始输入和 expected/断言分开，不调用新产品 helper 重算期望，不使用 textarea/direct DB 写本题目标修改冒充 UI。可以只读复用稳定 `/work/xui/.local/role-resources/01a11bea-2d67-7523-9d27-766315ecff40/README.md`、`task-evidence/source/README.md` 及其父 runner/snapshot。只新增本题必要输入/断言/runner 适配，不复制/解包旧全包，不重验创建或网络矩阵。
3. 正常 production embedded SPA、当前 migrations、新 SQLite 与持久 SecretCodec key，准备已有 VLESS/两个已绑定 GlobalClient、旁边 HY2/旧对象/其他 NodeDraft、内部出站 service_uuid、独立非零 A/B 政策及非零账本历史、原 Task/revision/applied；这是预备输入，非本产品的新建/Binding 能力证明。normal polling 继续，使用原无效加密 SSH key/TCP sentinel 隔离并披露限制。
4. 浏览器原 Basic 一次共同基础字段和 decryption/flow 实际控件编辑 → 原 Submit → 原 Save；同 DB/key 启动新 Controller、使用 fresh browser/profile，从原 Basic 两 actual value 控件回读（可明确切 Set 显示原值但不 Submit）；原 Compile 核 settings.decryption 和两个实际绑定 Client.flow，UUID/CoreEmail/stat/maps/Bindings 保持。允许目标必要 config/fingerprint/trace 派生变化，其他产物按 stable ID/实际语义比对。
5. 再一次显式 Set flow 空 string 或 Unset，原 Save/Compile 核每个实际 client 的 flow 省略；必要时另一动作由公共组件证明即可。仅取一条实际 null 协议成员 Save 后原 Compile HTTP500/无产物，同 Basic 显式 Set/Unset、Save 恢复；不期待错误 decryption 的 Core 业务值被 XUI Compile 拒绝。
6. 复用原全 schema/all-table 快照：打开/取消/Submit/回读/Compile/正常进程退出零写，每个 Save 仅目标 Document/version/update time、version 精确 +1，created/applied/身份/Bindings/独立非零 A-B 历史/其他 NodeDraft/Task/revision 全行保持。全 typed expected Document 按原 provider 规范化，比对 original raw protocol JSON 与 local token 保真分别表述；renderer 空 string 省略单独断言。保留实际输入、source/build hashes、HTTP/Compile、实际控件回读、全表 checks、进程退出/cleanup 与精简交接证据。

执行示例由 Worker README 给出项目 venv/python 命令，run-root 各自在 assigned `.local/inbound-vless-protocol-form/run/{worker-01,pm-01}`。PM 的 production run 可使用 Worker 随交 source，独立性来自 source 审查、亲跑与判断。正常 build 产物无需重复跑单独构建；产品代码未变且只有必要文档更新不再重跑。证明只覆盖 UI/local/中心持久/原 Compile，不声明 Core 合法性、网络/SSH/Push、TLS/旧协议全矩阵或 C12-F01。

## 通信与完整结束条件

本人 `PM16-1953`，直属 `SUPERVISOR`；Worker `WORKER-PM16-1953` 直属本人。统一 `/work/xui/tools/role-mailbox/role-mailbox`，唯一 DB `/work/xui/.local/role-mailbox/state.sqlite3` 与项目 venv/python；通信取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，默认 inbox/outbox=current，历史显式 --all，不直读 DB。首次核本人真实非空 thread/turn/config/root 环境、assigned detached/HEAD、持久列表和原合同版本，写 STARTED/report status 给 PM。首次真实集成 checkpoint 非审批，继续；完整实现/材料/小步连续 commits、source/验证/限制已交才 delivered 后立即自然 final，不等待 accept 或自归档。

PM 冻结并提交完整合同后创建唯一正式 Worker，无辅助 agent。PM 能力集成 checkpoint 无阻塞继续，负责独立 exact-head 验收/唯一产品及必要 current PR 合并、Issue/#5 同步、Worker 最新自然 final/completed/error=null 与无在途输入 → close/精确 fresh archive 读回、远端 head 与干净 detached 树正常回收、必要 source/实际输入结果/交接证据一次稳定引用。只保必要资源，不恢复全树/ignored/Gitadmin/全部历史；旧 accepted/指定资源不唤醒重验、不接管独立治理。全部 PM-owned 尾项完成才 delivered 并立即自然 final，PM 原树/本地唯一分支留 Supervisor 处理。

Zcode 本轮 fresh 四公开队列空；两字段/原 Basic/同 local/Save/中心投影是本题一个紧密结果，无划算的独立旁包，不造 mock/fixture 填队列，不阻塞主线。

## Worker 本人证据

仅正式 Worker 在此末追加本人实际实现、Reference、连续 commits、必要 RED/GREEN/typecheck/production 结果、唯一可运行材料和限制。

### WORKER-PM16-1953 本人实现与随交证据（2026-10-09）

本人 root 原服务，thread `01a11c41-6f51-77c3-a071-c101e002ef25`、非空首 turn `01a11c41-701b-7d91-959f-2ac6d54d16cd`；live 与持久列表核 Sol/high、never/full、assigned clean detached `6ddfed02a3975c5effea55e71ca49f575ca188aa`。合同 v1 与适用 current/catalog 镜像实际核读；STARTED/runtime/config/Reference 证据在本人 `.local/inbound-vless-protocol-form/`。服务全局默认与实际 thread 配置分别记录，没有改模型或另建 Role/分支/PR。

原 Basic 现有目标/打开/取消/Submit 中增加 VLESS 协议组，复用 XHTTPField/FieldEdits/applyFields；decryption 隐藏原摘要、password 输入，flow 仅提示共同绑定用户语义。两个 string 与原四基础字段一次局部 lossless Submit；id/protocol/实际 Kind 只读。Keep、同值 Set、absent Unset/no-op 保原文；明确 Set 含空白/空值与原 null/非 string 替换、Unset 仅删所选键，其他键/presence/数字 token/对象/其他入站保持。非对象协议配置组明确不可编辑，原基础字段仍可用；HY2 保持。原 XrayPage 接线/失效机制直接复用，无 Go/API/schema/依赖/样式/第二选择器变更。

连续提交：`265d0d1ccaa7165d03a7f0256894c69fda520521` 原共同 Submit 产品与 tracer test；`011b926b5a74e4d952edb3adc0b33fc988e85870` 保持/动作/原 workspace 失效；`06d0b3e88ac10b827e6bec22970404b16b45fa74` 未 Save 的新 VLESS 从原 Basic 编辑。产品四路径是两个 Basic 文件和两个既定公共组件测试。本人首次真实 RED：`RED-01.log`，基线缺 `decryption action` 控件；其后 GREEN-01/GREEN-02、XrayPage-05、typecheck-01 与正常 production build 均通过。新字段共同原 REST Save/模拟失败保 local、相关其他表单 no-op 双向失效、两旧生成 guard、core/raw 独立、Node/API/pending/重读恢复的证据为 HTTP 模拟，未冒称生产持久或 Core 证明。

本人实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 完整 `frontend/src/pages/inbounds/form/protocols/vless.tsx`、Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `infra/conf/vless.go` inbound Build 至 decryption/fallback 边界，逐文件 SHA256 在 `reference-read.json`。采用清楚协议分组及服务端 decryption/实际 client.flow 的区分；拒绝面板 encryption 副本、生成 API/testseed/default none、协议重建和普通 UUID 控件。现 XUI string provider/中心投影/renderer 省略优先，不复制外部业务代码，也不把 Compile 成功等同 Core 合法性。

唯一可运行材料：[source/README](/work/xui/.worktrees/worker-pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/source/README.md)，项目 venv Python `source/run.py --repo "$PWD" --run-root "$PWD/.local/inbound-vless-protocol-form/run/pm-01"`；PM 从本人 assigned 新 run-root 亲跑。稳定 #1951 seed 与 #1946 parent runner/全表 snapshot 只读适配并记精确 hashes，无旧包/树恢复或旧创建/网络矩阵。实际输入 `form-input.json` 与独立 literal `expected.json` 分开；每 Save 先将完整 UI local 与原 Document+独立 expected 比较，再用原 typed decoder 规范化 expected，没有用新产品 helper 重算期望。

本人成功 production [worker-04/summary.json](/work/xui/.worktrees/worker-pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/run/worker-04/summary.json)：正常 `web/build-production.sh` embedded SPA、14 migrations/新 SQLite/持久 SecretCodec key、两个 normal Controller 与两个 fresh browser profile。两协议字段及原四字段实际控件一次 Submit/原 Save；同 DB/key 新 Controller/新 browser 六个实际值回读，两协议控件显式切 Set 回读后 Cancel 不 Submit。完整十二字段 Compile 比较通过，两个实际绑定 GlobalClient 的 UUID/CoreEmail/stat、identity/outbound maps 与中心 Binding 行不变；compiled inbound binding Tag 跟随明确改名，目标 decryption 与两个 client.flow 按原 provider 消费，旧 HY2/其他完整产物/trace 保持。原明确 default ID 输出新 route 与唯一实际 reachability finding 派生变化按独立 expected 断言。

另一次原 Basic 显式 Set flow 空 string→原 Save/Compile，每个实际 client.flow 省略；仅一条 negative null 通过原 JSON 编辑器显式输入并 Save，原 Compile HTTP500/INTERNAL_ERROR、无产物，原 Basic flow Unset/Save 恢复与空 flow 完整产物相同。此 negative JSON 输入单列，不冒充新增 string 控件的成功编辑。首轮准备的非 matching TLS arm 被原 Compiler 拒绝；后续错误面板 selector 探针修正，均仅材料开发，原产品没有为探针改行为；成功可运行 source 已完整交齐。

20 browser stages 中 16 pure 全 schema/14 表零写，4 Save 各只改目标 Document/version/update time 且 version 精确 +1；两个正常 shutdown 另各全表零写。created/applied/原身份四 Binding/独立非零 A-B 政策与贡献水位及 cycle/lifetime 历史/其他 NodeDraft/Task/revision 全行保持。实际 HTTP/Compile/输入/expected/全表 checks/实际控件回读/source-build hashes 与进程退出结果均在成功 run；两个 Controller 正常 exit0、sentinel 零 TCP。normal polling 保持，encrypted invalid prepared SSH key 是隔离前提，不是通用网络结论。

仅证明 UI/local/中心持久/原 Compile 消费；local token 保真、typed DB 规范化与 renderer 空值省略分别说明，不称完整协议/组合/Core 支持性/网络 SSH-Push/节点应用或 C12-F01。本人无获准未完债、无业务代码删除，PM-owned current/catalog/PR/独立验收合并与生命周期尾项由 PM 原链继续。必要 source/真实输入结果留本人 local；可重建 DB/key/binary/cache/profile 和重复 source 正常清理，交付/保留入口见本人 local `DELIVERY.md`。


## PM 独立验收与交付

integrating `PM16-1953` 本人独立审 Worker 四笔完整 diff 与全部实际 provider/consumer，集成后 product/test head `df92f633b3203806927a234cab82b464aef723fc`。只改两份 Basic 产品文件/两公共组件测试；原 XrayPage/共享字段/Go/API/schema/依赖/身份只读，原四字段和 HY2 保持。本人已独立运行 Basic/XrayPage/typecheck，最后未保存 local VLESS 从原 Basic 编辑的新增公共用例也通过。HTTP 模拟仅证明 local/Save 失败保输入与原 lifetime/no-op/生成 guard，不冒称生产持久。

本人完整读随交 README/run.py/snapshot.py/browser.mjs/form-input.json/expected.json、实际生成 seed.go及已核固定 parent runner/全表 oracle；逐文件 hash核实际 Worker执行source和稳定 parent一致。expected literal独立于 authored input/新产品 helper，完整 UI local 先与原 Document+独立 expected比对，才用原 typed decoder规范化存储期望；seed/normalize不写本题成功目标编辑。准备已有 VLESS/HY2、两真实 GlobalClient/四 Binding、独立非零 A-B 政策/贡献水位和 cycle/lifetime 历史、其他 Draft/Task/revision/applied及内部出站 service_uuid明确单列；normalpolling保留，encrypted invalid SSH key/sentinel是隔离前提。

本人在 assigned 新 `run/pm-01` 亲跑默认 unchanged `web/build-production.sh`，正常嵌入 SPA/14 migrations/新 SQLite与持久key、两个 normal Controller和两个 fresh browser/profile全部通过，构建和两进程正常 exit0。原 Basic实际四基础字段+两协议控件共同 Submit/原 Save；同 DB/key新 Controller/new browser从六 actual value控件回读一致，decryption显式切 Set回读后 Cancel，隐藏摘要/password保持。完整十二字段 Compile产物与保存前 baseline逐项比较，目标协议和明确 tag/listen/port/default路由及唯一 reachability finding允许派生变化；两真实UUID/CoreEmail/stat/identity-outbound maps与trace、旧 HY2/其他完整 config-json保持。unsaved Compile仍等于旧产物。

原 Basic显式 Set flow空 string再 Save/Compile，每个实际 client.flow省略；唯一 negative flow:null由原 JSON编辑器明确输入（string控件不能写null，不作为成功表单编辑证明），Save后原 Compile500/INTERNAL_ERROR/无产物；同 Basic flow Unset/Save恢复与空flow完整产物相同。local token/presence保真由公共组件证明，typed DB规范化和renderer省略分别说明，不称XUI Compile已校验Core支持性。

本人复用并独立复核20 browser阶段的全部schema/14表快照：16 pure零写，4 Save只目标 Document/version/update time且version各+1；另两正常shutdown全表零写。created/applied/原身份与四 Binding/独立非零 A-B政策账本历史/其他NodeDraft-Node/Task/revision所有行保持。完整输入/HTTP/Compile/实际控件/全表 checks/source-build hashes/exit与cleanup保留；无Core/网络/SSH-Push/完整协议组合/C12-F01声明，无获准未完债或业务删除。

本人证据入口：

- [可运行source/README](/work/xui/.worktrees/pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/source/README.md)，项目venv Python `source/run.py --repo "$PWD" --run-root "$PWD/.local/inbound-vless-protocol-form/run/pm-01"`；重跑须选新的run-root。六份canonical source仅保一份。
- [PM生产实际结果](/work/xui/.worktrees/pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/run/pm-01/summary.json)、[独立判断](/work/xui/.worktrees/pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/pm/production-review.json)、[完整source输入审查](/work/xui/.worktrees/pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/pm/source-review.json)。
- [Worker必要最终材料](/work/xui/.worktrees/pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/worker-evidence/DELIVERY.md)、[原实际运行结果](/work/xui/.worktrees/pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/worker-evidence/run/worker-04/summary.json)、[源与保全路由](/work/xui/.worktrees/pm16-inbound-vless-protocol-1953/.local/inbound-vless-protocol-form/worker-evidence/SOURCE_ROUTE.json)。原Worker路径在正常干净树回收后沿此入口读取，不另备份全树/ignored/Gitadmin/历史。

产品及必要current/catalog同 [唯一PR #1954](https://github.com/wcyws/xui/pull/1954)。最终exact head/merge、Issue/#5、Worker自然completed/error=null→close/fresh精确archive及Git/必要资源收口只取原任务Issue/消息箱终包；不在产品commit预写未来终态或为最终SHA另建文档PR。全部PM-owned尾项完成才delivered并立即自然final，PM原树/本地分支留Supervisor。

## 原 Basic 已有 VLESS 组合 consumer #1955

[#1955](inbound-combination-form.md)在原 Basic 目标/对话框/Submit 内增加 transport/security 显式组合，与原基础和协议字段共同回同 local；最终未改组完全保持，实际改变组才清已知 typed arms 并建唯一空 matching arm，unknown/另一侧/协议/高级字段保持。WS+REALITY仅本次实际改变时阻止并保选择供显式纠正，坏组保基础/协议可用，警告不回显敏感参数。现 matching 专用表单补齐后，原 Save/同 DB-key 新 Controller/new browser 实际 Kind/字段控件回读/原 Compile 中心身份保持；原失效/两生成 guard、Save 失败保 local、保存前 Compile 读旧不变。完整本题合同/随交 source/PM 亲验及边界取新任务，旧协议/创建/基础/网络验收不扩；id/protocol/身份 Binding/出站内部 service_uuid/provider 保持，完整协议转换/Relay/Profile/网络 Push仍后继。
