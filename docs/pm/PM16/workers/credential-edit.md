# 正常 Nodes 已有凭据编辑与管理前提失效（#2005）

## 执行关系与版本

冻结 v1，2026-10-11。唯一任务 [#2005](https://github.com/wcyws/xui/issues/2005)，永久 [PM16 tracking #5](https://github.com/wcyws/xui/issues/5)，唯一产品分支 `codex/pm16-credential-edit`、一个产品 PR；产品基线 `bcb08e0441df4aa4f698aeb871d8a6800d2d0dd1`。Integrating `PM16-2005` 直属稳定 `SUPERVISOR`；PM assigned `/work/xui/.worktrees/pm16-credential-edit`，正式 thread `01a1296c-d7bc-7873-9860-1d0e88c8cd85`，实际 `gpt-6.1-sol/max`、never/full、自有 capi。

唯一正式 `WORKER-PM16-2005` 直属 PM16-2005。PM 提交推送本合同后分配 `/work/xui/.worktrees/worker-pm16-credential-edit-2005`，detached 于合同提交。初始 `gpt-6.1-sol/high`、never/full、自有 capi：真实 PATCH/安全四字段/同 ID 后端失效及原组件路径已清楚，主要难点是写入专用字段和局部管理状态；默认档适用。实际 thread/非空 turn/config/materialization、唯一 request/result 与回执只取原 Issue/消息箱及 PM `.local/credential-edit/worker/`。必要升档按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)沿原 thread 的自然新 turn，不重建。

本轮结束条件是完整网页维护结果、PM 独立亲验、全部适用同 PR 文档、唯一 Issue/PR、Worker/Git/必要资源闭合；合理返修沿本任务，独立新目标留后继。无获准未完成债。上位来源是 `/work/xui/.local/supervisor-credential-edit-20261011/assignment.md`，SHA256 `4daa5eebdb70de853fbbf5ca1e0915665664a9b2d1f3f51ecc3662c14341c9b6`，以及同目录完整 intake/cycle-publication/path-audit；[公开周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6105812841)。

## 启动与直接依赖

Worker 从本人 assigned [docs/README](../../../README.md)唯一链完整读 USER_REQUIREMENTS/DELIVERY，以本文件为 route。首 turn 核本人真实非空 thread/turn/model/effort/never/full、uid/HOME/CODEX_HOME/auth/config owner-mode、socket 实际 target/现有 daemon/sudo、assigned/detached/HEAD；完整持久 global/cwd archived/unarchived 分页。证据只写本人 `.local/credential-edit/identity/`，给 PM 普通 status 说明实际取得版本、provider 和已交证明边界、剩余项/单写者/下一原授权。

通信统一 `/work/xui/tools/role-mailbox/role-mailbox`，共享 venv/唯一箱 `/work/xui/.local/role-mailbox/{venv,state.sqlite3}`；读 [通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，Git 动作读 [GITHUB](../../../core/GITHUB.md)。首次真实集成时给 PM checkpoint，继续授权工作；checkpoint 不是审批。Worker 不使用辅助 agent，不读取/管理/等待 Zcode。关键业务/越权/未授权业务删除给出具体影响沿 Worker→PM→Supervisor，普通文件内实现与证据组织自主。

实现前本人完整读本合同及 PM16 README 当前任务/领域合同、PLAN、WEB 的 API/Node 编辑/onboarding/债/正常 build，REFERENCE_NOTES 本题；PM02 README 当前合同/状态、[node-onboarding](../../PM02/workers/node-onboarding.md#4-同源信任旧数据并发与旧连接)的现管理/信任边界、[#2003 原完整 task](../../PM02/workers/credential-invalidation.md)。旧 1817/2001/2003 只理解未改 provider 和证明限制，不恢复历史派工或重跑 accepted 矩阵。

PRODUCT 读产品定义/Controller运行/P0/中心保存与身份/A-B/Node修改/非目标与不可违反边界；ARCHITECTURE 读总体/Controller process/共享内核/垂直包/依赖方向。由 [catalog](../../../catalog/README.md)完整读 C29-F02、C02-F71、C02-F74 及直接 Get/Update/Encode/Mask/List 的适用合同，API 读 Credential 与 Nodes 管理输入。源码本人核 NodesPage/NodeOnboarding/NodeEdit、ApiClient/types/rest/mock/unavailable/index、credential handler/updater/view/codec/repo、真实 root/router 与原认证 consumer。

完整链：正常嵌入 SPA 的 Nodes editor → same-origin `ApiClient.updateCredential` → 原 C02-F74/C04-F02/codec/SQLite → 原安全四字段及真实 list → 相关管理 UI 前提失效 → 用户原显式 fresh SSH 消费新持久认证。后端 #2003 的提交后精确 Node 映射/C00-F08/shared Close/下一正常 Run 新认证、注册解除及 PM 独立矩阵已交，按当前未改版本复用；本题不修改该链，SSHTest 的主动 Close 只证明新认证消费。

## 完整行为合同

1. **目标与输入。** 正常 `/nodes` 明确选择已读取的安全凭据，显示目标 name/type/exact ID，再打开局部 editor。原创建入口保留。安全 view 仍恰 `id/name/type/updated_at`；编辑 name/type 从所选安全值进入本地副本。用户名和 secret 是用户可选的新替换值，初始为空，说明留空保持；不回显/读取旧 username/secret/ciphertext，不用掩码、默认 root 或 storage 推测旧值。type 仅 `password/private_key`，不加 passphrase/类型。
2. **只保存明确变化。** `CredentialUpdatePatch` 仅可选 name/type/username/secret，name/type 只发相对本次安全基线的变化，非空 username/secret 替换按原 UTF-8 原样发；空替换省略。无 Trim/Base64/拆分/默认值；输入的空白原字节留给既有 provider 判断。无变化不发 PATCH，保存前 Cancel 零写。每次 Save 仅一次 `PATCH /api/v1/credentials/{encodeURIComponent(exactID)}`，不改后端 null/absent/未知字段/空值/错误规则，不调用创建或另一目标接口。
3. **持久结果与安全错误。** 成功核 exact ID 与原四字段，清本地替换输入，更新所选目标并真实 list 重读；list 失败与已保存成功分开，保明确目标并提供原显式重读，不谎称保存失败。重读不自动选择另一凭据。保存失败保本次全部输入，安全 code/request_id 分别显示；网络/非法回包等未知结果说明可能已保存，不自动重放或称未写入。秘密只在本次控件/显式请求内存，成功、取消、换目标/API、卸载时清除，不进入 URL/log/storage/Task/持久前端 cache。
4. **局部状态与迟到隔离。** 沿现 request token/组件状态隔离 list/Save。目标切换、显式凭据重读、Cancel、API换源、卸载结束本次 editor 并清替换秘密；迟到旧读/旧 Save 不能恢复旧 editor 或写进新目标/API。显式重读重新取得本源安全值后由用户再打开，失败不消费旧来源。原 Node 列表刷新仅作用其原状态，不能整页 remount 清独立 A、历史或另一入口。原已接受 Task 的 ID/原 Node 关联保持。
5. **管理互斥及认证前提。** 本次 editor 与当前关联 Node 的 SSH test/host-key confirm/Bootstrap 在途互斥；进入编辑后阻止关联管理新动作，相关管理在途禁止进入该 editor。与已有 NodeEdit 的必要共享凭据/目标接线局部互斥，禁止同一状态被两 editor 同时写。明确 type 变化、非空 username 或 secret 替换属于 UI 可知的认证编辑；safe view 无旧 username，不能假称可判断其相等。认证保存成功或可能已提交的未知结果后，当前管理 Node 的 credentialId 与 exact ID 相同才清旧 SSH test/challenge/安装前提，用户通过原入口显式再测；name-only 成功及真实明确保存失败保原有效管理输入。原 Task 保原目标关联，不称撤销已发命令。保存/取消/刷新均不自动 SSH/confirm/bootstrap/Compile/Push。
6. **后端与独立状态保持。** 后端按 #2003 实际 type/username 变化或显式非空 secret 保存才失效，同 secret 仍失效；name-only/保存失败不失效，提交后 list/close 失败仍 saved 并保真实安全 warning。Web 不从 HTTP 成功称所有旧连接已关或 Node 已运行新配置。仅目标 credential 本次明确字段/UpdatedAt 可变；ID/CreatedAt、其他 credential、全部 Node metadata/host trust、Draft/version/Revision/applied、Client/Binding、独立 A/B/history/账本水位、Task/snapshot/template 与全 schema 保持。原 polling 保留，实际独立采样写入须按原行为分列。

## Reference：各自本人实读

共享只读 `reference_projects/1panel-20260912`，clean HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923`。各自核 commit/clean/hash 并本人读 `frontend/src/views/terminal/host/operate/index.vue` 全文（SHA256 `16d9b87bec791a641a641bdfebab6ee3af02a4ee065f9faed1687f0295b39091`）、`host/index.vue` 的 onOpenDialog/明确 edit actor（全文 hash `cead870f8c55b978912361e68524e2f2bc31de7000d7d2ad4453dc63c5141b32`）、`frontend/src/api/modules/terminal.ts` 全文（`7bc50a290a40b68ca62abfe8ffb58cd45ecc4b995e6292d027699c78f297db02`）。仅允许该单路径 `git -c safe.directory=...`，不改全局配置/参考源码。

采用 persisted 明确目标/本地副本/显式保存与刷新、认证变动清旧测试结论；XUI 安全 view/可选 PATCH 优先，拒绝 row 秘密回读、Base64 wire、默认 root、保存前 test 门槛及 host/credential 混合拓扑。上级回执不替代本人阅读；Worker 交自己的 hash/取舍入口。

## 允许路径与文档单写者

Worker 最多14个 tracked 路径，未用不制造变更：

- `web/src/pages/NodesPage.tsx`
- `web/src/features/nodes/NodeOnboarding.tsx`
- `web/src/features/nodes/CredentialEdit.tsx`（新）
- `web/src/features/nodes/NodeEdit.tsx`（仅本题共享安全凭据刷新/互斥必要接线）
- `web/src/api/types.ts`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/index.ts`
- `web/src/api/credential-update.test.ts`（新）
- `web/tests/CredentialEdit.component.test.mjs`（新，含本题 REST 入口）
- `web/tests/NodesPage.component.test.mjs`（只受影响实际入口）
- 本文件（PM 先冻结；Worker 只写下方交付记录）

各自 assigned `.local/credential-edit/` 可放本题新 literal/预先 oracle/proof source/新 DB-key/结果/cache。Worker 最小随交入口取该目录 `source/README.md`、`run.py`、`seed.go`、`snapshot.py`、`browser.mjs` 及必要薄本地 SSH/凭据解码源；具体文件内组织自主。无 Go 业务/schema/migration/package/依赖变更或业务删除授权；额外必要 tracked 路径/责任变化沿原链给具体影响。

PM 单写13个 current/catalog，与产品同 PR：PM16 README/PLAN/WEB/REFERENCE_NOTES、PM02 README/node-onboarding、core STATUS/ARCHITECTURE/DELIVERY_STAGES、catalog API_COMMANDS/active_function_ownership.csv/FUNCTION_CONTRACTS.md/active_call_edges.csv。本文件是本结果唯一冻结落点；README/PLAN 原位替换旧 #2001 活动指派，旧有效证明仍直达。WEB/PM02/onboarding 只修正当前缺口与转接，1817/2001/2003 旧证明范围保持；STATUS 只本能力/主链缺口，协调/协作保全不改。普通文档差异由 PM 在本题修复。

catalog 只 C29-F02 responsibility/input/output/state_contract/debug_event/test/paths/active_worker_task/calls 九格及 C02-F74 called_by_or_actor 一格，最多10 cells；唯一新增 C29-F02→C02-F74，F71 不重复。两完整 MD 同 CSV、含 Paths/task；534 身份/owner/points/name/其他 cells、532 其他 MD 块及950原 edges/raw 保持。C29 旧“secret只创建”原位调整为创建/本题替换请求内存，C02-F74 原后端合同及证明不改。

## 随交材料与 PM 独立亲验

Worker 随实现交完整可运行 source、准确命令/前提/输入/oracle/结果与限制，支持 PM 自己不同新 literal/fresh DB-key；不能只给 PASS、compile-only marker 或 fixture HTTP。薄复用原 Node 编辑 source 的正常 build/browser/全表 snapshot 模式：`/work/xui/.local/role-resources/01a128ef-2e2c-7512-aca7-1ff03efef2c5/task-evidence/source/README.md`。只复制需适配的最小源到本题 `.local` 并留来源 hash，旧 DB/key/binary/材料不改、不重包。#2003 原独立材料只在 `/work/xui/.local/role-resources/01a12930-c5e3-7da2-a47a-5835846d223a/task-evidence/`，本题不重跑缓存/late-generation 矩阵。

PM 在派工前固定自己的新 literal 与 credential presence oracle 于 `.local/credential-edit/pm-proof/`；Worker 保留原 bytes，可由自己不同输入运行同 source。oracle 只由预先明确输入计算，不能读取实际 Save 结果构造 expected，也不 SQL 预置更新后结果。允许预备现存 Node/加密 credential/原 host trust 及独立非零各表状态；fixture 历史 revision/applied/Task 只保全载体，不作 Compile/远程 Bootstrap 证明。原始 secret/DB-key/raw0600，不输出公开材料。

必须交且 PM 本人亲跑：

1. 正常 `web/build-production.sh` 嵌入 SPA/唯一 Controller executable/原 HTTP/真实迁移 SQLite，页面明确已有 credential；Cancel/no-change 零 PATCH/零写，name-only 真 Save 与安全列表更新。
2. 同对象明确新 username/原 password bytes 真 Save，password/private_key 选择及相应新秘密原 bytes 进入原持久认证；只本次 presence 字段/time 改变。同 DB-key 新 Controller/新 browser 通过实际安全选择/editor 控件回读名称/type/ID，username/secret 仍空且安全 HTTP 四字段。
3. 对本题受控真实本地 SSH 目标，经原显式 fresh SSH 最小证明新 username/password/private-key 可认证及原 command 成功，原 host trust 保持。可用现 x/crypto SSH 薄测试服务器/设施，正常 polling 不关闭；实际采样请求/诊断与独立写入分列，不将 SSHTest 主动 Close 冒作 #2003 缓存失效证明。无自动安装/Compile/Push。
4. 至少一个真实 SQLite UPDATE 后 abort 保存失败/安全 code-request_id/保输入/全表零 partial，再由用户原 Save 明确恢复。仅新 DB 内临时故障 trigger，清除后完整原 schema 比较保持，不能改生产 schema。每个阶段对照全部15个非空业务表/完整 schema、其他 credential/Node/trust、独立 Draft/身份/A-B/history/水位/Task/snapshot/template；按请求字段给允许变化，不关闭组件/polling冒纯读证明。
5. 本题 focused 公共 component/REST 直接证明关联旧 test/challenge/安装前提失效、name-only 保留、在途互斥、unknown 可能提交保输入、明确失败保前提、原 Task 关联及无保存自动管理请求；target/API/重读/Cancel/unmount 的迟到 Save/list 隔离、独立 A/历史保持。fixture 管理结果只证明 UI 交互。

合理受影响 REST/Nodes/CredentialEdit/NodeEdit/Clone/A/traffic/reset、TypeScript、正常 Web+Controller build 即可；未改领域 leaf 不追加测试，不重跑旧产品矩阵。PM 独立完整读 fixed diff/provider/每个 proof 输入断言与全部 source 后亲跑关键链，不接受自报 PASS。必要材料缺失或错误前提交原未 accepted Worker 补齐，不能先 accepted 后长期自建证明。

Worker 收完临时 HTTP/SSH/browser 进程、必要记录和 source manifest 后报 delivered，立即自然 final。PM 独立验收后同唯一 PR 合产品/全部适用文档，关闭2005/同步永久5，核 Worker 最新自然 final/completed/error=null、accepted/精确 archive、必要 source→stable bytes-hash及树/Git/资源闭合后才给 Supervisor delivered/立即自然 final。PM clean assigned/已合 branch/必要材料留 Supervisor 收口；Supervisor 不终验产品或管理 Worker。

旧 accepted/1498/STATUS十heads/c002/PM17/old-stack/native/managed/role-probe/shared.local、两历史 accepted 未确认与 paused 保全，不 reconcile/重发/越级调查。Zcode 本题凭据/生命周期同 consumer 内聚、无划算隔离旁包，五公开标签已核空，不造队列或等待292；持续自动授权与原自然边界保持。

## Worker 交付记录

Worker `WORKER-PM16-2005` 在原 assigned detached 完成实现与随交证明，待 PM 独立亲验；不宣称 accepted/merge。产品固定提交为 `b83b956d`（可选 PATCH/editor）、`5804a106b442ee5893adf746900de8cfba2ca9d2`（真实多行原文本及保存后明确目标）、`ad70150fc44c55b890068ab32e8aa7a96737819b`（真实 Save settle 前 exactID/source 管理锁、safe list 消费 guard、精确 Task/迟到断言）。未用 NodesPage/NodeEdit 许可路径不制造改动；Worker 仅11产品路径及本交付节，无 Go/schema/package 变更。PM 的12个 current/catalog 实际提交 `4f80231df37819d92fa6984a03c6fb940f317938` 已本人 fetch/read/integrate 为 `9d4387666bff729633347fb5f07605cb17c1b374`，无范围变化，PM 单写字节保持。

本人原启动/身份/完整持久分页和实际 Reference 阅读/hash/取舍在 assigned `.local/credential-edit/identity/{live.json,turn-context.json,environment.json,reference.json,understanding.md,current-sync.md}`；当前 task 写本节前完整冻结 hash 恰 `17f4850557e32918455db1d718bb52b6979151c797b1faf86b3affe9781553ca`，本节外原 bytes 不改。本人 PM16/PM02 适用 current、完整 #2003 task/provider 与指定1Panel源码已实读；#2003 cache/Close/generation accepted 原证明按未改版本复用，无重跑/重包。原普通status、真实首次集成 checkpoint 及所有本题临时指令 handled 回执在唯一消息箱（最新1125）。

最小可运行材料入口是 assigned `.local/credential-edit/source/README.md`，准确 source/input/keys/proof SHA256 及角色/版本/资源终态在 `.local/credential-edit/delivery-manifest.json`。source 包含 README/run.py/seed.go/snapshot.py/browser.mjs/oracle.py/auth.go/ssh.go、来源 hashes、Worker 独立 input/expected/SSH keys；只复制本题必要薄源，不复制旧 DB/key/binary。README 给 Worker 已执行与 PM 可直接执行命令、环境、全部 source 作用、输入/阶段/presence oracle、失败 attempt 和限制。PM revision03/input/expected/oracle/keys 原 bytes 全部只读；源已只读核其 oracle，Worker 未运行 PM seed/Save/SSH。Worker 独立 literal `worker2005-新-6b58f94b` 和新 SSH keys；每次 run-root 新随机 DB-key。

最终实际命令（cwd 本 Worker assigned）：`python3 .local/credential-edit/source/run.py --repo "$PWD" --input "$PWD/.local/credential-edit/source/worker-input.json" --expected "$PWD/.local/credential-edit/source/worker-expected.json" --run-root "$PWD/.local/credential-edit/worker-final"`。正常 `web/build-production.sh` 原 embedded SPA/Controller/HTTP/真实迁移 SQLite，18条实际结果在 `worker-final/summary.json`：明确已有安全目标、Cancel/no-change零写、name-only、UTF-8/LF password 与 private_key真实控件→原PATCH持久、原显式SSH最小认证/commands、AFTER UPDATE真实abort零partial且安全code/request_id/保输入、移除trigger后原Save明确恢复、同DB-key新Controller/browser实际安全控件和空替换字段。每阶段全部15非空表/完整schema，仅本次presence字段及UpdatedAt可变；最终及reopen完整schema直接精确比seeded。初次7 nonGET、reopen0，无自动SSH/confirm/Bootstrap/Compile/Push。

受影响 focused REST/CredentialEdit/NodesPage/NodeEdit+Clone/traffic/reset/PolicyEntry及TS全部通过，准确命令/exit在 `proof/focused-final.json`、`focused-final.log`。实际NodesPage断言旧Task恰原ID/node_id、name-only保安装输入、auth success/unknown清test/challenge/安装前提、明确failure保输入/前提、unrelated credential不失效、pending/failed list不创建、Cancel/重读/共享目标切换后PATCH settle前仍管理互斥、late结果不恢复editor/写旧safe target、API A→B→A旧callback不影响新源、独立A/历史不整页remount；fixture只证UI交互。

所有 attempt 临时HTTP/SSH/browser已停止且已核实际PID不存在。最终SSH/两Controller returncode0，browser/context已正常关闭，DB integrity=ok及WAL checkpoint完成，见 `worker-final/{cleanup.json,*-exit.json,database-close.json}`、manifest。正常polling未关，`sampling.json` 分列4个实际xnode请求/exit127和原采样诊断，独立表实测0写；受控目标没有真实xnode runtime，不冒生产纯读证明。SSHTest主动Close只证认证消费，不冒缓存失效；历史Task/revision/applied只是保全哨兵，不冒远程Bootstrap/Compile。早期失败attempt及原因在README/原failure.json保留，最终以worker-final固定hash为准。raw/秘密/DB-key材料0600；cache/tmp/deps及本题新可复跑材料留assigned供PM，不改任何PM bytes或保全旧资源。

## PM 独立验收与交付

PM16-2005 已独立验收本题完整产品与全部适用文档。本人完整读固定产品 `ad70150fc44c55b890068ab32e8aa7a96737819b`（含前两产品提交）、真实 provider/root、全部可运行 source/每个输入断言，核 Worker 最终交付记录 `b093e5cb645da38f639fe82fcc81cdeda76f41ee` 只写授权的 Worker 交付节。Worker manifest SHA256 `90638ea63b0e33d1ce84002dc912cec1f48d21045bd42d9f06500da4edbd541d` 的129项全部实际核原bytes/hash，九份执行源与 PM 亲跑版逐字相同；两者都核预先 input→oracle，不从实际 Save 构造 expected。具体判断、返修闭环、源取版与结果在 PM assigned `.local/credential-edit/review/`，不以 Worker PASS 或自然终态代产品验收。

本人预先 literal `pm16-2005-独立-fb0fd149`、encoded exact credential/Node ID、两独立 Document/Client/Binding/非零策略账本水位/历史Task-revision-applied等原状态保全载体，与 Worker 输入不同。未执行前修订记录解释 provider 原 name/username/id 首尾空白规则和 Document UIOnlyFields 原 string 类型；最初 input/oracle保持原bytes，不改生产输入规则、不 Trim。最终 revision03 input SHA256 `10453213cda1e1a00dd703639d65ebf3c880220881bf0059c8045402906cae23`、expected `8cd2a9c90d17d085b2d9bcc25bf1264aac403563727e373bcbc9946dfe60c71e`、原 oracle `2841e98235c6c4ad9b6920d34f001ecb15041c0507e2b3b886490e3e170ef136` 已在亲跑前核，Worker 未代 PM seed/Save/SSH。

准确已执行命令（PM assigned cwd）：`python3 .local/credential-edit/source/run.py --repo /work/xui/.worktrees/pm16-credential-edit --input /work/xui/.worktrees/pm16-credential-edit/.local/credential-edit/pm-proof/revision-03/input.json --expected /work/xui/.worktrees/pm16-credential-edit/.local/credential-edit/pm-proof/revision-03/expected.json --run-root /work/xui/.worktrees/pm16-credential-edit/.local/credential-edit/pm-run-final`，exit0。执行产品集成 HEAD `eb5723d1a845116a20f9f3b58d624f55825f28e7`，正常原 `web/build-production.sh` 的 embedded SPA/Controller（SHA256 `07d97a0184d9f0ba2e0d7ad926b24dd926c27608e8bd5ffdcc0c57501d5a132e`），新32-byte DB-key（只公开hash `5c8af51ecef69dc679b57459be26a5bab8a7989cad4e8a27f8f2c7a5829cb233`）、真实迁移SQLite，Chrome142/Playwright1.58.2。亲跑后只整合同版 Worker 交付节和本轮文档，产品bytes不变，不重跑已过的未变链。

`pm-run-final/summary.json` 18条实际结果通过。14次阶段snapshot/full-schema比较涵盖正常页面已有安全目标、Cancel/no-change零PATCH零写、name-only/原UTF-8新用户名与含LF及首尾空白的password/private_key选择和原完整OpenSSH key四次成功Save、真实AFTER UPDATE abort失败保输入/安全code-request_id/全表零partial、移除故障trigger后用户原Save明确恢复、同DB-key新Controller/新browser通过实际safe selector/editor回读两对象且username/secret为空；另两原显式SSH真实新认证消费和两seeded→final/reopen完整schema相等。初次14请求中4成功PATCH+1真500PATCH+2显式SSH POST共7 nonGET，reopen3 GET/零mutation；原GET与成功PATCH安全data恰四字段。原repo/codec/AuthResolver每stage核原username/secretbytes，真实SSH日志核新password/private_key用户名及各 `true/uname/cat /etc/os-release` command exit0。仅目标本次presence字段/UpdatedAt变化，ID/CreatedAt/其余credential、3 Node metadata/原trust、所有独立非零业务状态与全部15非空表保持，最终完整原schema无故障trigger且直接精确比seeded。

PM本人八组受影响入口实际命令与exit0见 `review/pm-focused.json`/`pm-focused.log`：`node web/tests/{CredentialEdit,NodesPage,NodeEdit,NodeTrafficPanel,NodeResetPanel,PolicyEntryPage}.component.test.mjs`（各文件单独执行）、`node web/tests/restApiClient.contract.test.mjs`、`npm --prefix web run typecheck`。REST原exactID/可选四字段/原UTF-8与非法回包unknown由运行入口覆盖；实际NodesPage组件断言管理在途/editor/NodeEdit局部互斥、Cancel/重读/隐藏旧editor后真实PATCH settle前仍锁、迟到success/unknown仅清当前精确关联Node旧test/challenge/安装前提、name-only和明确failure保输入/前提、API A→B→A旧callback隔离、pending/failed安全list不消费、已保存目标与list失败分列、原Task精确id/node_id关联及独立A/历史不整页remount。旧NodeEdit/Clone/A/traffic/reset入口保持，正常build已实际执行；未改领域leaf及#2003缓存/late-generation矩阵未追加重验。

证明限制：#2003的19原producer/provider/consumer关键文件逐项比基线未改，其提交后映射/shared Close/下一正常Run/注册解除与原PM独立证明按版本复用；本题SSHTest主动Close仅新认证消费。受控SSH给最小命令响应，不证明真实OS/远程Bootstrap/Core；历史Task/revision/applied是保全哨兵，组件管理HTTP是交互fixture。原polling一直开启，4个实际xnode snapshot请求exit127/原诊断与实测独立0写入分列在 `sampling.json`，不能推真实生产采样不写。新正常亲跑全部Controller/SSH/browser已结束，3进程exit0且实际PID不存在，DB integrity=ok/WAL checkpoint完成；raw秘密0600，三执行产物0700。

全部13适用current/catalog原位整理，与产品同 [唯一 PR #2006](https://github.com/wcyws/xui/pull/2006)；审查以534完整身份/仅10 cells/两完整MD含Paths-task/532其余MD/950原edges raw+唯一C29-F02→C02-F74/STATUS协调协作保全字节为准，范围audit通过。旧#1817/#2001/#2003有效合同与唯一证明入口保持，当前不再列本题待实现；无Go/schema/migration/依赖或业务删除变化。精确merge/Issue2005关闭/永久5保持OPEN、Worker原latest自然final/completed/error=null与accepted/精确archive、必要source→stable及树/Git闭合回执只落原Issue/消息箱，不预写终态。

Worker必要材料已原bytes-hash核到 `/work/xui/.local/role-resources/01a12977-5301-7100-8ab5-5a2ad76d1807/task-evidence/`，`stable-manifest.json` SHA256 `7834ba2a9a89ba4580bea876e860ebcf471b688bb750559bf5702165a7d1f05d`；含原129项必要source/input/新keys/正常binary/DB-key/DB/完整final raw、身份及失败attempt的failure/cleanup/exit元数据，未重包旧accepted资源/失败DB-key-binary/项目树/ignored依赖cache/Git管理目录。原absolute路径→stable映射及重跑副本定位见该入口README，原input/expected不改。PM本人亲验、固定review与交付短包保留本人assigned `.local/credential-edit/` 供Supervisor按原入口收口；PM本人clean assigned和唯一已合branch留原Supervisor，不管理上级生命周期。
