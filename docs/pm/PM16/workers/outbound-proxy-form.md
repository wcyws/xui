# 已有 SOCKS5 / HTTP 出站五字段表单 — #1903

## 结果、版本与责任

合同 v1，产品源基线 `4e38344cc95dc955e10e3966c6bac77036c01c07`。integrating `PM16-1903` 直属稳定 `SUPERVISOR`，任务 [#1903](https://github.com/wcyws/xui/issues/1903)，tracking [#5](https://github.com/wcyws/xui/issues/5)，[本届有限周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6036825695)。唯一产品 branch `codex/pm16-outbound-proxy-form-1903`；唯一正式 Worker `WORKER-PM16-1903` 直属 `PM16-1903`，不建第二产品分支/PR，不用辅助 agent。

可验收结果：用户明确选择当前 local Draft 已有 `protocol=socks` 或 `http` 出站，以实际控件编辑其 `address/port/username/password/user_level`，经原 Submit/local → Save → 同 SQLite 同 key 新 Controller 进程、新浏览器页面实际控件重读 → Compile。两协议共享单上游/可选成对认证与保存消费链，合为一个结果；不计完整 OutboundEditor、创建流程或代理网络效果。

PM assigned `/work/xui/.worktrees/pm16-outbound-proxy-form-1903`。Worker assigned `/work/xui/.worktrees/worker-pm16-outbound-proxy-form-1903`，由 PM 从含本合同的提交创建 **detached** 工作树，返回连续已验证 commits。冻结提交、实际 thread/非空 turn/config/列表及原创建 request/result 取 #1903 和 PM `.local/outbound-proxy-form/`。Worker 初始选 `gpt-6.1-sol/high`、never/full：现 DTO/provider、lossless 字段控件和失效机制完整，有界实现复用成熟局部机制，主要难点是双向表单失效与持久回读材料，默认档适用。后续只在原自然新 turn 按 DELIVERY 决定升档。

PM 单写全部本题 tracked 文档/current/catalog，负责独立判断、亲验、唯一产品 PR 合并、Worker 验收归档及全部新资源保全回收。Worker 只写下方产品 allowlist 与自有本题可运行材料。目标及必要尾项全闭合才 PM delivered/自然 final，PM 原树交 Supervisor 保全回收；不追加其他协议、Profile、创建删除或运行效果延长本届。

## 启动与事实来源

从 assigned [docs/README 唯一链](../../../README.md)完整 USER_REQUIREMENTS/DELIVERY → 本任务；读取 PM16 本能力 [README](../README.md)、[PLAN](../PLAN.md)、[WEB Typed Draft workspace](../WEB.md#typed-draft-workspace)及 [Reference](../REFERENCE_NOTES.md#已有-socks5--http-出站五字段表单-1903)。PRODUCT 读取产品定义/P0、高级配置与用户身份、中心保存与节点应用、非目标/不可违反边界；ARCHITECTURE 读取总体框架、单一生成路径、依赖方向；CONFIG_FIELDS 9.2 SOCKS5/HTTP。完整适用 C29-F04/F06、C13-F09/F10、C17-F03，及原 GET/PATCH/Compile 的 C02-F17/F18/F20、C10-F02/F06 合同沿 catalog 定位。CSV/MD 同义处读一次，不以旧任务的历史测试矩阵当本题要求。

直接 provider 合同：PM05 [SOCKS](../../PM05/workers/c13-f09-build-socks-outbound-ir-942.md)与 [HTTP](../../PM05/workers/c13-f10-build-http-outbound-ir-945.md)；原 [Draft workspace](draft-workspace-ui.md#完整消费行为)的 Save/Compile 语义保持。创建/通信/归档按 WORKFLOW 对应动作，Git 提交/产品 PR/资源收口按 GITHUB。Worker 不读、管理或等待 Zcode。

通信统一 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；RPC/管理脚本只用 `/work/xui/.local/role-mailbox/venv/bin/python`。本人/上级标识如上，首次核 root 自有 HOME/CODEX_HOME/原服务、实际持久 thread/非空 turn、model/effort/never-full、assigned detached/HEAD 与独立列表后 status 回 PM，说明理解与下一动作。首次真实集成 checkpoint 回 PM；反证原链 decision。收到重要事件先 attention，逐条 handle；没有阻塞继续，不等阶段审批。只等下级时自然结束 turn，不挂 wait。不得读取 role-mailbox DB，不复制任何其他用户认证或调查已搁置的桌面显示。

## 真实输入输出与调用链

当前 `web/src/api/types.ts` 的 DraftSocksConfig/DraftHTTPConfig → XrayPage 同一 `texts.outbounds` → C29-F06 新 OutboundProxyEditor → 原 `editGroup('outbounds', text)` → C02-F18/C10-F02 原 typed Save → `drafts.OutboundConfig.{Socks,HTTP}` → 同库 GET/CompileFrozen → `preview.go` outboundCarriers → C11-F04 → C13-F09/F10 → C17-F03 原 renderSocksSettings/renderHTTPSettings → backend 最终 JSON。Web 不直接调用 Go builder/renderer，不生成另一份最终 Xray JSON。

| 成员 | 本地表单 Set 输入 | 原保存与编译含义 |
|---|---|---|
| `address` | 原样 string，不 trim/规范化/代填 | 原 builder 要非空且无首尾空白；编译输出 `address` |
| `port` | 无符号十进制 JSON 整数，1..65535 | 原 Go int；编译输出 `port` |
| `username` | 原样 string | 与 password 同时为空或同时提供；有认证时编译输出 `user` |
| `password` | 原样 string，默认 password 控件/原值摘要隐藏 | 有认证时编译输出 `pass`；不进入日志/公开截图/评论 |
| `user_level` | 无符号十进制 JSON 整数，0..4294967295 | 原 uint32，编译输出 `level`；不经浮点转换/默认 seed |

上游 username/password 不是 PM04 全局身份。原 HTTP 仅 TCP，SOCKS runtime/UDP 由现 Core 配置决定。本题不加 headers/Email/servers-users 数组别名、TLS/UDP 开关。

## 完整普通交互与状态合同

1. 明确已有目标选择，初始不自动选；列表只含当前 local `socks/http`，标签显示真实 id/tag/protocol。打开时取当前完整 local 文本与所选 index，协议臂必须为普通对象；坏 JSON/列表/目标臂 shape 保原 JSON 并显示不能编辑，不静默修复或将 absent/null 臂变为默认对象。字段原值可 absent/null/empty/0，Keep 原样保留；不能凭未编辑字段造输入失败或默认值。
2. 只读 id/tag/protocol、send_through/dependency_outbound_id。上游 address/port 独立分组，认证 username/password 与 user_level 独立分组；复用现 XHTTPField/FieldEdits/LosslessNumber 普通控件。全五字段默认 Keep；Set 只写该成员的明确值，Unset 只移除该键。动作或折叠切换保当前编辑；不自动清配对字段，不 trim/seed/剪空值。port 与 user_level 只校验本输入表示和上述范围，地址/认证业务错误交原 backend；Save 成功不冒充配置有效。
3. 只修改 `outbounds[index].socks` 或 `.http` 的明确差异，保未编辑成员、未知子树、对象/出站顺序、数值 token、absent/null/empty/0、其他协议臂及其他三个文本组。Cancel 和 no-op 返回原 local 原文，不重排/重建完整载体。局部 lossless 值/token 保真与原 typed 持久解码分开：unknown 字段原后端忽略，address/port/user_level 的 absent/null 读回为 Go 零值，空 username/password 按原 omitempty 省略；不声称 DB 逐字保真。
4. Submit 仅调用原 `editGroup('outbounds', ...)`，清旧 validation/preview/Diff，无 HTTP/持久/应用。复用 XrayPage 现 remount/edit key：inbounds/outbounds 手改及任一新旧表单 Submit **含 no-op** 使新旧表单相互失效；自有目标切换关闭旧编辑，Node/API remount、pending/Save/重读/恢复也使旧编辑不能覆盖新状态。沿现机制扩至新 consumer，不建另一状态框架；原 core/raw 独立编辑与清旧结果保持。
5. 原 Save 只送 changed groups，失败保已提交 local 文本；成功返回真实 Draft/version/time。GET/Compile 读取后端保存内容，只有用户原显式 Push 才应用。保全部原入站表单与默认出站选择、四组 JSON、history/restore/Diff/只读区域；不自动 Save/Push、重试、轮询或探测上游。取消/Submit/已有 Draft 读取/Compile 不新增持久副作用。

无本题未完成债或业务/fallback/兼容代码删除授权。不得创建/删除/复制/重排出站、切协议、自动改默认路由，不扩其他协议、Profile、backend/validator/renderer/DB schema/Node/Core/SSH、PM04 身份 Binding/A-B/账本历史。旧 accepted Role 不唤醒，旧 fixture/VM 不运行；独立 owner/指定保全不接管。

## 精确写入路径与冲突

Worker tracked 产品允许：

- `web/src/pages/XrayPage.tsx`；
- 新 `web/src/features/xray/OutboundProxyEditor.tsx`、`outboundProxyFields.ts`；
- `web/src/features/xray/{xhttpFields.ts,InboundXMUXFields.tsx,inboundBasicFields.ts}`仅确需复用导出/控件且不改变原行为；
- `web/src/styles.css`仅新表单确需样式；
- `web/tests/OutboundProxyEditor.component.test.mjs`、`XrayPage.component.test.mjs`及实际受影响上述共用控件的现测试；
- `web/package.json`仅注册本题测试，无依赖/lockfile 变化。

PM tracked 文档允许：PM16 README/PLAN/WEB/REFERENCE_NOTES/本任务；draft-workspace-ui 仅本直接 consumer；STATUS/ARCHITECTURE 仅本能力、当前协调与剩余边界；active_function_ownership.csv/FUNCTION_CONTRACTS 仅 C29-F04/F06 指派列，active_call_edges 仅真实 C29-F04→F06 直接边及双方同步。完整 F06 目标和永久 owner/点数不变，不造 Web→Go builder 直接边。其他 tracked 只读；必要同题子组件/测试命名或扩路径先给 PM 直接依据。

conflict keys：`web.XrayPage.local-edit/invalidation`、`web.OutboundProxyEditor`、本题上述共用导出、C29-F04/F06 合同与唯一直接 edge。全部文档 PM 单写。Worker 实现方法自主；授权/产品/ownership冲突沿 Worker→PM→Supervisor，普通技术先读固定 Reference。

## Worker 随交材料与 PM 最小亲验

Worker 在自有 `.local/outbound-proxy-form/` 随实现交 **可重复运行且输出到调用者本题新 run** 的入口、输入、实际命令与说明：正常 `web/build-production.sh` executable/embedded SPA、生产 migrations、新 SQLite/同一 secret key、真实 repositories/services 预备 Node/Draft/Core/API/必要身份和 Binding/策略历史；浏览器驱动实际本题五字段与原 Save/Compile。PM 可使用同一入口，独立读输入/断言后在 PM assigned 的全新 run 亲跑，不以 Worker PASS 替代。

运行入口接受 repo/run/binary 明确路径，依赖和所需安装命令写清。seed/snapshot/helper/浏览器脚本、成功失败 attempt、日志/trace/DB/key/binary/cache/TMP/XDG 都留本题 local；正常 build 生成的原 ignored node_modules/dist/嵌入 staging/binary/tsbuildinfo 也完整列清并保留，不漏掉本题新材料。不得改生产代码去禁 normal polling；若用不可用 SSH key 在原解析阶段拒绝连接，明示这是预备环境，TCP sentinel 的零连接仅适用于该条件。无需 SSH/VM/Core runtime，任何受题材料均不来自旧运行树/包。

足够的最小证明：

1. 公共组件五字段表达/范围错误/隐藏密码、Cancel/no-op/坏 shape、未编辑 unknown/presence/精确数值 token保持；实际 XrayPage seam 新旧全部表单双向 Submit 含 no-op 失效、相关文本/Node/API/pending 与 Save/重读/恢复。沿受影响公共行为测试，不测私有 helper/call-count；typecheck 和正常 production build。
2. 新 production executable/嵌入 SPA/现 migrations/新 SQLite：两协议全部五字段实际控件输入 → 原 Submit/Save → 停原 Controller、同 DB 同 key 起新进程及新浏览器 profile/page → 打开新表单逐个实际控件回读 → 原 Compile 最终 JSON 的 address/port/level/user/pass 精确反映输入。同时涵盖无认证及成对认证；无认证输出保 address/port/level 且不造 user/pass。
3. 一次真实不成对认证经同表单 Submit/Save，原 Validate/Compile 的失败与零假产物可见；在同表单纠正、原 Save/Compile 恢复。无需重复两协议错误穷举、SQL500/TLS/REALITY/SSH/旧 VM 矩阵。
4. 严格只在本题新业务 SQLite 对照材料观察持久边界：Cancel/no-op/Submit/已有 Draft 读取/Compile 全表零写，Save 仅目标 Draft Document/version/time；schema、创建时间/applied、身份 Binding/A-B/策略账本/Task/revision/history 保持。披露 seed 与 normal polling/environment 隔离，不读 role-mailbox DB，不另建验证台账。原显式 Push 存在且未被隐式触发，不声称证明上游真实代理认证/转发。

Worker 验证一段提交一段，真实集成 checkpoint 回 PM，完整结果 delivered/自然 final 后由 PM 独立读全部 diff/provider-consumer/材料并亲验，再能力 checkpoint → 唯一产品/必要文档 PR → exact-head 验收合并 → Issue/tracking/Worker accept/自然终态/archive 原 cwd 列表 → 全资源保全/干净 detached 树回收。失败前步阻断依赖动作，材料缺口在原未验收 Worker 修正，不先 accept 再开发证明入口。

每个新 source/run/DB/binary/bundle/成功失败/cache/ignored/raw symlink/空目录均列原相对路径、type、size、SHA256（symlink 按原 link 字节，不跟随）和必要资源映射；保全完整 Git history/bundle 与生成项后再正常回收，不能清失败 attempt 或遗漏新 ignored。Worker 由 PM 保全收口；PM 树自然 final 后留 Supervisor 完整保全回收，共享 `/work/xui` 和指定旧资源永不回收。

## 实际 Reference 与剩余边界

PM 固定源码实读/字节同 commit核验见 [Reference](../REFERENCE_NOTES.md#已有-socks5--http-出站五字段表单-1903)及 `.local/outbound-proxy-form/reference-read.json`。Worker 自己实读适用 client Build、面板相应字段/初始化取消提交链；采用单上游与可选认证组织，拒绝兼容别名/default seed/自动网络安全写入/依赖和新协议。XUI typed DTO 优先，Web 不复制面板业务代码。

本任务留 Codex 主线：同页失效与持久消费需共同验证，无可隔离低成本包，不拆 mock/fixture/文档填 Zcode 队列；2026-10-07 fresh 四公开队列为空只表示本次观察。其余完整出站编辑、创建删除复制、其他协议/transport/security/Profile与实际代理网络效果保留后继，永久 owner 不变。

## PM 独立验收与交付

2026-10-07，Worker 唯一实现 `ed21db4f1962cce4fcd5afb40bb970341233e9a0` 已集成为 PM 产品提交 `3fef87012282ee7775f1f69560e58acd54973e63`。PM 独立读完整八路径 diff、真实 DTO/provider/consumer、可运行入口全部输入和断言；新增消费者确实只回原 `editGroup`，没有 backend/API/schema/原业务删除。新表单、XrayPage 和受影响 XHTTP 公共交互测试通过，正常 `web/build-production.sh` 的 typecheck、production bundle 与嵌入 executable 通过。

PM 自有 `.local/outbound-proxy-form/pm-run-01/` 是全新运行；从独立核验字节的 `source/` 执行 `run.py --repo <PM assigned> --run <PM 新目录> --binary <PM 本题 binary> --build`，使用正常 embedded SPA、14 migrations、新业务 SQLite 和新 secret key。两协议实际控件全部五字段经 Submit/原 Save 保存，包含 port 65535、user_level 4294967295、成对认证和 HTTP 空认证；原 Compile 精确输出 address/port/level，认证时 user/pass，空认证时省略 user/pass。一次真实 SOCKS 不成对认证 Save 后原 Validate 返回 valid=false、Compile 失败且无产物/preview，同表单纠正后原 Save/Compile 恢复。随后停止第一 Controller，以同 DB/key 启新进程及新浏览器 profile/page，打开每个目标，十个实际输入控件全部回读相符并再次 Compile；两个 Controller 均正常 exit0。

一致快照覆盖全部14表/31 schema对象：Cancel/no-op/Submit/已有 Draft GET/实际控件回读/Validate/Compile 零写；每次原 Save 只改目标 Draft Document/version/time，其他 Document 组/出站臂、创建时间/applied、身份 Binding/A-B/非零账本、Task/revision/history 保持，schema 不变。真实请求记录无隐式 Push。原 typed 保存剔除 unknown、scalar 零值和空认证 omitempty 与 local lossless token/presence 保真分别表述，不声称 DB 原文保真。

预备 Node/Core/API、身份/Binding/策略/非零账本/历史 applied/Task 明示在可运行 seed；它们不代表实际 Push/Bootstrap。normal polling 未改，AES-GCM 编码的预备不可解析 SSH key 在原解析阶段拒绝，sentinel 零 Node TCP 只限此前提。浏览器以 pinned Node22/Playwright/Chromium 运行，root 仅为该进程补既有 /work group 以通过 ugacl 遍历，无持久账号/权限/认证改动。私有 test credential/DB/raw Compile 只留本题 local，截图仅截新表单区域。本结果只证明新 UI、持久和原编译消费；不计真实上游认证转发或旧入站/SSH/VM矩阵。

亲验原始来源：PM `pm-run-01/{run-result,first-browser-result,second-browser-result,migrations}.json`、`snapshots/`、`logs/`、`source/`、`reopened-form.png` 与 `pm-checks/results.json`；Worker 的 `delivery.md`、`run-03/`、失败 attempts、资源清单及完整 Git bundle 均由 PM 保全。精确 PR/head 验收、merge、Worker accept/自然终态/archive 和资源原路径/size/digest/回收事实落 [#1903](https://github.com/wcyws/xui/issues/1903) 与 [#5](https://github.com/wcyws/xui/issues/5)终包，本正文不预写未来生命周期事实。
