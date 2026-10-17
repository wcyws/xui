# 已有 VLESS RAW+REALITY 出站连接九字段表单

本页记录原RAW+REALITY九字段及内部service_uuid保全的交付事实与仍适用行为；普通上游id/level及四carrier六字段入口由[#2083独立合同](outbound-vless-upstream-form.md)接续。该新入口不改变本页旧验收、内部凭据或RAW+REALITY/UUID gates。历史root环境/全树打包/Role操作不是新任务指令，当前执行只取新任务及DELIVERY。

## 目标与指派 v1

唯一任务 [#1936](https://github.com/wcyws/xui/issues/1936)，tracking [#5](https://github.com/wcyws/xui/issues/5)，integrating `PM16-1936` 直属稳定 `SUPERVISOR`；永久 PM05/PM06/PM16 ownership 不变。一个结果包含九字段同源表单、原 Save、同 DB/key 新 Controller/新浏览器实际控件回读、原 Compile，以及产品/必要文档/唯一 Worker/Git/完整资源收口。没有获准未完成债。

PM assigned `/work/xui/.worktrees/pm16-outbound-vless-connection-1936`，唯一产品 branch `codex/pm16-outbound-vless-connection-1936`，初始基线 `f6e8a1730ec7684b2c36d02a5d7dedd3a0f54780`。PM 先提交本合同和计划，再从该冻结 commit 分配 `/work/xui/.worktrees/worker-pm16-outbound-vless-connection-1936` detached 工作树；Worker 不创建第二条分支/PR。实际冻结 commit、thread/turn/config/首核回执只在原 Issue/tracking 和消息箱登记。

唯一正式 Worker 标识 `WORKER-PM16-1936`，直接上级 `PM16-1936`。初始 `gpt-6.1-sol/high`、never/full：难点是两个 nested 层级的明确写回和内部身份保全，真实 provider/原控件与失效机制已核、有界，适用 Worker 默认；若出现新的判断难点，由 PM 按 DELIVERY 在原会话下一 turn 决定。root 自有 HOME=/root、CODEX_HOME=/root/.codex 原服务，不复制认证、不使用辅助 agent、不唤醒 accepted。

启动完整读 [docs/README](../../../README.md) 唯一链及其规定的 USER_REQUIREMENTS/DELIVERY，再取本任务作为 Worker route。产品读 PRODUCT 的产品定义/P0/高级配置与用户身份/中心保存与节点应用/中转入口身份与内部凭据/非目标；架构读总体框架/唯一生成路径/依赖方向；字段读 CONFIG_FIELDS 的分层和 VLESS Outbound。C29-F04/F06、C13-F06/C15-F04/F08/C17-F03 的 CSV/MD 共同字段 PM 已逐字段核同文，Worker 实际取得适用合同，旧验收流水按问题读取。执行规则只引 current，不复制旧任务步骤。

消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，统一入口 `/work/xui/tools/role-mailbox/role-mailbox`、项目 `.local/role-mailbox/venv/bin/python`；操作读 [WORKFLOW 连接、通信、创建及收口](../../../core/CODEX_ROLE_WORKFLOW.md)，不得直读 DB。Worker 首次实际核 root 环境/非空 thread-turn/config/持久列表/assigned detached-HEAD/允许路径后以 status 回报理解、实际冻结版本和安排。首次真实集成发 checkpoint 给 PM，无阻塞继续；完成本人材料/记录/进程收尾后才 delivered，自然简短 final。

## 真实输入输出与依赖

原链：C29-F04 `texts.outbounds` → C29-F06 本表单 → 原 `editGroup('outbounds', text)` → 原 PATCH/typed Draft → `OutboundConfig.VLESS` → `PreviewService` 的 `outboundCarriers` → `BuildNodeIR`/C13-F06 → C17-F03 → C15-F08 协议字段及 C15-F04 `SideOutbound` 客户端 REALITY。表单没有 HTTP/DB/Compile/Push 调用，不生成最终 Core JSON。

直接只读 provider：`internal/controller/drafts/{types.go,preview.go,patch.go}`、`internal/xraymodel/outbound/vless.go`、`internal/xraymodel/security/{security.go,reality.go,vless.go,validation.go}`、`internal/xraymodel/compiler/outbounds.go` 及相关实际 NodeIR 调用。C13-F06 继续验证 RAW+REALITY、非空 encryption/合法 endpoint/canonical 内部 service UUID。C15-F04 只输出所选 side，五客户端字段原 omitempty；C15-F08 不 normalize encryption/flow。现 provider 已完整，不新增 Go/API/schema/types/renderer/调用边或第二生成来源。

| 表单分组 | 原 Draft 精确路径 | 类型 | 原 Compile 输出 |
|---|---|---|---|
| 连接/协议 | `vless.address` | string | `settings.address` |
| 连接/协议 | `vless.port` | 精确十进制整数 1..65535 | `settings.port` |
| 连接/协议 | `vless.encryption` | string | `settings.encryption` |
| 连接/协议 | `vless.flow` | string | 非空 `settings.flow` |
| 客户端 REALITY | `vless.security.Reality.Fingerprint` | string | 非空 `realitySettings.fingerprint` |
| 客户端 REALITY | `vless.security.Reality.ServerName` | string | 非空 `realitySettings.serverName` |
| 客户端 REALITY | `vless.security.Reality.PublicKey` | string | 非空 `realitySettings.publicKey` |
| 客户端 REALITY | `vless.security.Reality.ShortID` | string | 非空 `realitySettings.shortId` |
| 客户端 REALITY | `vless.security.Reality.SpiderX` | string | 非空 `realitySettings.spiderX` |

输入仅为当前同一份 local outbounds 文本。用户明确选已有 `protocol=vless`、`vless` 普通对象、`vless.transport` 普通对象且 `Kind=raw`、`vless.security` 普通对象且 `Kind=reality`、`Reality` 普通对象。其他协议/Kind 保原 JSON，不切换、不补 matching 对象。相关 root/选中对象坏 shape 保原 JSON 并禁本表单，不扫描/修复无关 arm 或其他高级配置。

## 完整交互与状态合同

- 九成员分别 Keep/Set/Unset，初始全 Keep。Keep 完全不写；Set 写明确原 string 或原 port 控件精确数字；Unset 仅删所选键。空串、空白、未知值保持，不 trim/seed/normalize；encryption/flow 仍属于协议，客户端 ShortID 为单 string，独立于服务端 ShortIDs 列表。
- 使用连接参数/客户端安全分组和现有普通控件。身份 `id/tag/protocol/send_through/dependency_outbound_id`、实际 transport/security Kind 只读显示。`service_uuid` 不新增显示、编辑、生成、选择 Client 或摘要入口；只说明系统内部凭据保持。PublicKey/ShortID 不附生成按钮，不调用入站配对或服务端 ShortID API。
- 未编辑的 unknown/presence/null/false/0/数字 token、其他字段/对象/出站/组/顺序保持。原 RAW、服务端 Reality `Target/ServerNames/PrivateKey/ShortIDs`、FinalMask/Sockopt/XMUX/Mux 和其他协议 arm 不写。本表单只回写明确差异；Cancel/no-op 返回原文本逐字不变，动作切换与折叠保编辑。
- Set 只检本次表示/port 范围，业务组合、endpoint/encryption 和 REALITY 公钥/指纹等运行含义分别交原 provider/Core，不新增 Web 业务 validator/错误码或静默修复。空 encryption 可以 Submit/Save，但原 Compile 必须真实失败且无产物，用户显式修正才恢复。Compile 本身不证明 Core 接受公钥、指纹或网络有效。
- Submit 只进入原 `editGroup`，纳入原 `formsEditKey`；十六原表单加本表单的 Submit（含 no-op）双向失效，保原两生成请求 guard。相关 text/target/Node/API/pending/Save/重读/恢复边界保持；core/raw 的原独立编辑与 JSON/history/restore/Diff 保留。Save 失败保已提交 local，原显式 Save 才持久、Compile 只读已保存值、原显式 Push 才应用。无自动 Save/Push、探测、retry/polling 改动。
- local 词法保真与原 typed DB 的零值/unknown 剔除/null 归零分开。五 REALITY string 原 omitempty，空值不自动回填 chrome 或 `/`；port/encryption 的原 typed 非 omitempty、flow 的省略按 provider 原行为，不称 DB 原文保真。

## 精确允许路径与单写者

Worker 产品：

- `web/src/pages/XrayPage.tsx`。
- 新 `web/src/features/xray/OutboundVLESSConnectionEditor.tsx`、`web/src/features/xray/outboundVLESSConnectionFields.ts`。
- 现 `web/src/features/xray/{outboundProxyFields.ts,xhttpFields.ts,InboundXMUXFields.tsx}` 仅必要解析/控件复用；`web/src/styles.css` 仅本表单。
- 新 `web/tests/OutboundVLESSConnectionEditor.component.test.mjs`、现 `web/tests/XrayPage.component.test.mjs` 及实际受影响既有字段组件测试；`web/package.json` 仅注册测试，不添依赖/lockfile。
- 本任务末 `Worker 本人证据` 段；其余 tracked 文档 PM 单写。证明 source/inputs/logs 只写 Worker assigned `.local/outbound-vless-connection/` 和正常 ignored build 产物。

PM 单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/outbound-vless-connection-form.md}`；`workers/draft-workspace-ui.md` 仅本 consumer；`docs/core/{STATUS.md,ARCHITECTURE.md}` 仅本能力/当前协调/剩余边界；`docs/catalog/{active_function_ownership.csv,FUNCTION_CONTRACTS.md}` 仅 C29-F04/F06 的 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract，共同字段同文。owner/points/edges/其他行不变。PM 证明只在自己 assigned `.local/outbound-vless-connection/`。

所有 Go/backend/API/types.ts 和其他实现只读。项目 tracked 写入只在各自 assigned 树；原 shared assignment 只读。冲突键：`XrayPage local.outbounds/formsEditKey`、原通用字段控件、上述 current 和 catalog 两行。独立 #1932/#1934/#1882 等保持原 owner，不接管。无业务/fallback/兼容删除授权。

## Worker 随交材料与 PM 亲验

Worker 随结果交可在 PM 集成树运行的 source：`.local/outbound-vless-connection/source/` 内 `run.py`、browser、seed、全库/schema snapshot、明确九字段 input 及 README/env/资源入口（按实际最小所需，不为数量造文件）。固定 PM 入口：

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-vless-connection/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-vless-connection/run/pm-01"
```

默认必须运行原 `web/build-production.sh` normal production embedded SPA，不默认 skip-build 或改 composition。可只读复用 `/work/xui/.local/supervisor-outbound-mux-20261008/pm-final/source/` 的准备/snapshot方式；只移取必要 source，不拷旧数据库、日志、成果包、认证或重验旧矩阵。本题重新准备合法已有 VLESS RAW+REALITY 和不同于普通 Client 的系统内部凭据；九个控件各改变值，同一原 Save。

PM 独立审完整 diff/真实 provider-consumer 及 source 的输入/断言，随后在本人集成树亲跑一次：

1. 当前生产 migrations、新 SQLite、持久 SecretCodec，normal production executable 嵌入 SPA；明确准备 Node/Core/API/身份/Binding/endpoint，准备独立非零 Node A/Client B policy、非零 usage/raw/contribution/history、另 Node/Draft 和历史/applied。normal polling 保持，复用 unusable encrypted SSH key/TCP sentinel 隔离并披露，不用 fake provider。
2. 纯打开、Cancel/no-op、Submit/Compile 全 schema/表快照零写；九实际控件编辑→Submit→原 Save 仅目标 Draft Document/version/updated_at，version 恰 +1；created_at/applied、其他 Node/Draft、身份/Binding/A-B 和全部非零账本历史不变。
3. 关闭原 Controller/浏览器，使用同 DB/key 的新 Controller 和新 browser profile；九个实际控件通过 inputValue 全部回读（不能只读 textarea/GET/标签）。原 Compile 按 tag 核四协议/五客户端 REALITY 原层级和内部 id 不变，服务端四字段不输出；其他完整 compiled/maps/trace 只允许本题明确字段差异。
4. 一次通过本表单将 encryption 设空、Save 后原 Compile 真实失败无产物；同表单显式修正并 Save/Compile 恢复。全表每次 Save 只变本题 Draft，每次 version 恰 +1。全部尝试、输入、实际结果和 source hash 保留，不用 PASS 文本替代观察。

公共组件只证明本次九字段层级/已有目标/动作/保真/无内部凭据新增入口/Cancel-noop/相关 shape，以及页面所有旧新表单双向 no-op 失效和原生成隔离；HTTP 模拟与上述 production 证据明确分开。typecheck、normal build 与实际受影响组件足够，旧 TLS/Auth/Mux/SSH/VM/网络矩阵不重跑，无全量测试工程。

不声明完整 Relay 创建、VLESS 其他 transport/FinalMask/flow runtime、WARP/Profile、创建删除复制、Core 网络有效、Push 或部署。材料/调用/输入前提有误时，Worker 以反证说明原假设、实际代码/输出、影响和最小调整；普通技术由 PM 原位修订，跨目标/ownership 经 Supervisor，关键业务或未授权删除才沿 PM→Supervisor 请用户。

## Reference 与自然完成边界

PM 已实际读取 fixed Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go` REALITYConfig/Build 客户端分支；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/security/reality.tsx`、`protocols/vless.tsx`、`OutboundFormModal.tsx` 安全/flow 接线及 `frontend/src/lib/xray/outbound-form-adapter.ts` vlessFromWire/vlessToWire。原 XUI provider/控件也已实际读取，取舍见 [本领域 Reference](../REFERENCE_NOTES.md#已有-vless-rawreality-出站连接九字段-1936)。Worker 自己实读适用固定源码，写本人采用/拒绝依据，不继承 PM/Supervisor 回执。共享 3x-ui Git 只读核 SHA 可用单次 `git -c safe.directory=/work/xui/reference_projects/MHSanaei__3x-ui -C ...`，不改共享 checkout。

采用连接/客户端 REALITY 分组和单 ShortID；拒绝普通 UUID/Client 编辑、协议/Kind 切换、443/none/chrome/`/` 回填、完整 wire 重建、reverse/testseed/mldsa、新 password 别名及密钥/ShortID 生成，不复制外部源码。

PM 负责必要 current/catalog 与产品同一 PR、小步验证提交、独立完整 diff/材料审查和亲验、exact-head review/唯一产品合并、Issue/tracking、Worker 最新自然终态及 `close` 验收归档读回、完整资源校验和正常 Git 回收。整个能力及本人尾项闭合才 delivered，自身完整树留 Supervisor。资源按 [GITHUB](../../../core/GITHUB.md#资源保全与引用) 在 shared `.local/role-resources/<threadId>/` 完整保全一次（完整含 ignored 项目树、linked Git 管理目录、HEAD 祖先历史和原要求外部/native入口），上级核 hash 引用子包；不逐层嵌套 tar、不推广 preserve、不重打旧完整包。保全未齐/脏树/在途写入保原树，不 force 回收。

Zcode：九字段共用同 local/formsEditKey/持久 consumer，是当前 Codex 必需的内聚结果；无划算的独立产品包，不拆 mock/fixture/成熟 provider 填队列或等待外部。PM 按 current Zcode 职责 fresh 核公开队列，Worker 不读/管理/等待它。

## Worker 本人证据

唯一 Worker `WORKER-PM16-1936` 在 assigned detached 冻结 `50f9930f64de5d4a6c184808afb7cd243d08ce67` 上执行 v1；首核真实 thread `01a11adf-ae34-7e91-9ed4-a8a4355f01d9`、非空 turn `01a11adf-af41-7ec0-a55f-dafcff954456`，持久列表可见，实际 `gpt-6.1-sol/high`、`never/danger-full-access`。root 自有 HOME/CODEX_HOME 与原 App Server 0.161.0 socket 保持，首次 status 已报告 PM。初始默认适用于两个 nested 层级的明确写回及内部身份保全；未升档、未创建分支/PR/辅助 agent。实际元数据与 allowlist 核验入口 `.local/outbound-vless-connection/startup.json`。

本人实际读取固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go` REALITYConfig/Build 客户端分支：Fingerprint/Core 校验、PublicKey（含参考新 Password 别名）、单 ShortId、SpiderX 默认与解释属于 Core。本人亦实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `security/reality.tsx`、`protocols/vless.tsx`、`OutboundFormModal.tsx` security/flow 接线及 `outbound-form-adapter.ts` vlessFromWire/vlessToWire。采用连接/客户端 REALITY 分组和单 ShortID；拒绝普通 UUID/Client 编辑、Kind 切换、443/none/chrome/`/` 回填、整 wire 重建、reverse/testseed/mldsa、Password 别名及生成。不是继承上级阅读回执，也没有复制外部产品源码。

真实产品新增 `OutboundVLESSConnectionEditor` 和 `outboundVLESSConnectionFields`，复用原 lossless parser/applyFields/XHTTPField；C29-F04 同 texts.outbounds 经原 editGroup/formsEditKey 纳入十七表单失效。只写四协议成员与 Reality 五客户端成员；service_uuid 无新增显示/编辑/生成入口，RAW/服务端四成员/高级配置和其他 arms 保持。本人实读原 typed Draft/patch/preview.outboundCarriers、VLESS builder/security validation/side renderer/CompileOutbounds 链，未修改 Go/API/types/schema/依赖或业务/fallback。产品提交 `07f8741696312351d3148c5343fb00a5368fefb5`，后续提交仅本人证据。

公共验证与生产证据分列：

- `npm --prefix web run test:outbound-vless-connection`：九字段、Keep/Set/Unset、empty/unknown/whitespace、presence/数字 token、取消/no-op/相关坏 shape/目标-text-pending 失效、无内部凭据新增入口通过。
- `node web/tests/XrayPage.component.test.mjs`：本表单与十六原表单双向 no-op 失效、两旧生成 guard、原 Save 失败保 local、related text/Node/API/pending/Save/重读/恢复及 core/raw 独立编辑通过；HTTP 模拟。`npm --prefix web run typecheck`、`git diff --check` 通过，既有共享控件未改，未重跑旧网络矩阵。日志在本人 `.local/outbound-vless-connection/{vless-component,xray-component,typecheck}.log`。
- production `run/worker-03` 以产品提交 `07f87416` 默认运行原 normal build-production.sh/嵌入 SPA、生产 14 migrations/新 SQLite/持久 SecretCodec。九控件原 Submit/Save，同 DB/key 新 Controller、新 profile 九个实际 inputValue 回读/原 Compile 通过；按 tag 核四协议/五客户端 REALITY 层级、内部 id 保全及服务端四成员过滤。完整 compiled/config/maps/trace 仅九明确字段差异。空 encryption 原 Save 后 Compile HTTP500/error、无 data/UI 产物；同表单显式修正后 Save/Compile 恢复。
- 12 次浏览器 pure 操作与两次正常 shutdown 全 schema/14 表零写；3 Save 每次只改目标 Draft Document/version/updated_at，version 恰 +1，created_at/applied/其他 Node/Draft/arms、两 Client/Binding、独立非零 A/B policy、非零 usage/contribution/raw watermark 与历史保持。准备值及全部观察在 `seed-input.json`、`form-input.json`、schema/全表 snapshots、原响应/HTTP/实际控件读回/截图/日志；不是只交 PASS。

第一次真实集成 checkpoint `860` 已报告且继续。`run/worker-01` 原材料假设 baseline flow 键存在，真实 `Flow json:"flow,omitempty"` 将空值省略，Save 已发生但 snapshot KeyError；失败 source/输入/日志/快照/cleanup 原样保留。PM 指令 `pm16-1936-presence-fix-001` 已 handled：仅比较 copy 的九键恢复 baseline 存在性和值，有键恢复原值，无键移除，不用 get/default 补键、不扩大差异。`worker-02` 完整生产已通过；`worker-03` 在产品提交上收紧逐次 Save 的 encryption 精确值与 raw watermark 断言、记录 source hashes 后再次正常生产通过。公共测试准备中修正了 deferred generator 的 act 等待写法与 fixture 声明位置；仅测试材料问题，最终同原组件验证通过。

随交可运行 source 在本人 assigned `.local/outbound-vless-connection/source/`（run.py/browser.mjs/seed.go/snapshot.py/form-input.json/README.md/env.sh/inventory.py）；各次 run 固定 source，最终 `source-sha256.json` 与 `artifact-sha256.json` 可核 hash。PM 移取 source 后在其集成树亲跑：

```sh
/work/xui/.local/role-mailbox/venv/bin/python .local/outbound-vless-connection/source/run.py --repo "$PWD" --run-root "$PWD/.local/outbound-vless-connection/run/pm-01"
```

准备前提：显式 Node/Core/API/入站/不同于普通 Client 的内部 UUID/Binding/endpoint；normal polling 原样，真实 SecretCodec 加密的无效 SSH 私钥在 dial 前失败，TCP sentinel 零连接。Chrome 来自 `/opt/google/chrome`、Playwright 1.58.2 仅用于生产浏览器脚本，依赖/cache/tmp 入本人 ignored 资源目录；早期 `npm ci --no-audit --no-fund` 使用 root 默认 npm cache，后续生产全部指定项目 cache。不存在认证移取。local 词法保真不称 typed DB 原文保真；flow 及五 REALITY 空值沿原省略，port/encryption 沿原 typed 零值，不补默认。`none.edited`/`authored-flow` 明确测试原样输出，不声明 Core 可运行。没有 Core/网络/Push/部署证明或完整 Relay 创建声明。

本人两轮成功运行与首轮失败 Controller 均自然退出0，浏览器均关闭；最新 `run/worker-03/cleanup.json` 记录两实际 PID 全停/SSH 零连接。全部资源留在 assigned 完整树及 ignored `.local/outbound-vless-connection/`，独立审查/亲跑/accept/close/稳定完整保全与 Git 回收由 PM 继续，本人不提前声明 accepted 或最终产品交付。

## PM 独立验收与交付

PM 本人已独立完整审查冻结至 Worker 最终提交的七个精确允许路径、原共享控件与 editGroup/formsEditKey 接线、typed Draft/preview.outboundCarriers/BuildNodeIR/VLESS builder/SideOutbound renderer/Compile 链和全部八个随交源文件及真实输入断言；无 findings，无 Go/API/schema/依赖或业务删除。213 个原材料产物及最终源文件 hash 逐一核对；仅八个源文件移入本人 assigned `.local/outbound-vless-connection/source/`，没有复制 Worker DB/输出/包/认证。第一次 flow,omitempty 材料反证及限定存在性比较纠正如实保留，未补默认或扩大九字段差异。

本人在顺序集成产品/证据提交后的树以本题默认命令亲跑 `run/pm-01`：原 normal build-production.sh/嵌入 SPA、生产 14 migrations/新 SQLite/持久 SecretCodec；九字段实际控件改变值、原 Submit/Save，同 DB/key 新 Controller/新 persistent browser profile 全九 `inputValue` 回读一致，原 Compile 按 tag 检查四协议 settings/五客户端 realitySettings、内部 id 保全及服务端四成员过滤通过。完整 config/json/maps/trace 仅九字段差异；空 encryption Save 后原 Compile HTTP500 INTERNAL_ERROR/无 data/UI 产物，同表单显式纠正 Save/Compile 恢复。

PM 另核全部原始快照，12 次浏览器 pure 与两次 shutdown 全 schema/14 表零写，三次 Save 仅目标 Draft 的 Document/version/updated_at，版本 2→3→4→5；第一次 Document 恰九路径差异，后两次仅 encryption。两 Node/Draft、内部身份/两普通 Client/Binding、独立非零 A/B policies/usage/contribution/raw watermark/Task-revision-applied 历史、RAW/服务端 REALITY/FinalMask/Sockopt/XMUX/Mux 及其他 arms 保持。本人 `pm-independent-observations.json` 记录精确变化；实际输入/原 Save-Compile响应/HTTP/控件读回/全表 snapshots/截图/build与Controller日志在 `run/pm-01`，source/产物 hashes 在同资源入口。

本人亲跑 `npm --prefix web run test:outbound-vless-connection`、`node web/tests/XrayPage.component.test.mjs` 和 `npm --prefix web run typecheck` 均 exit0：九成员 lossless/动作/相关坏 shape/Cancel-noop，以及十七表单双向 no-op、两原生成 guard、原 related text/Node/API/pending/Save/reload/restore/失败保 local 通过。组件验证为 HTTP 模拟，与上述真实生产证明分列；共享 helper 未改，未重跑旧网络矩阵。

准备和证明边界沿随交 source/README：显式已有 RAW+REALITY/入站/Core/API/internal UUID/Binding/非零政策账本历史；normal polling 原样，真实 SecretCodec 加密的故意无效 SSH 私钥在 TCP 前失败，sentinel 零连接，不称健康 polling/Node 部署。`none.edited`/`authored-flow` 只证 XUI 作者值，不称 Core 兼容；local 词法、typed DB 零值/null/unknown 和原 omitempty 分开，无 defaults、Core/REALITY 网络/Push/完整 Relay 创建或其他臂证明。本人两 Controller 自然退出0、浏览器关闭、SSH sentinel 停止，cleanup 有实际 PID/观察。

PM 本人完整验收材料入口 `.local/outbound-vless-connection/pm-acceptance.md`、`pm-fixed-review.json`、`source-transfer.json`、`pm-independent-observations.json` 和 `run/pm-01/summary.json`；产品与必要 current/catalog 同唯一 PR。精确 PR/Role 自然终态、close 验收-fresh归档、完整 shared 稳定子包/native/外部引用与正常 Git 回收只取 [#1936](https://github.com/wcyws/xui/issues/1936)/[tracking#5](https://github.com/wcyws/xui/issues/5) 和原消息箱；全部目标及本人尾项闭合才 delivered，自身完整树留 Supervisor，不为最终 SHA 另开文档 PR。
