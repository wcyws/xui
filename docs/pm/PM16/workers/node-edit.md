# 正常 Nodes 已有 Node 元数据编辑 #2001

## 冻结合同 v1 与正式执行链

唯一任务 [#2001](https://github.com/wcyws/xui/issues/2001)，tracking [#5](https://github.com/wcyws/xui/issues/5)，首次周期 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6104886446)。完整授权只取 `/work/xui/.local/supervisor-node-edit-20261011/assignment.md`（SHA256 `34dc9fbabf7002bf0d400c73e18b054d70141c557fe6ca49b7512727e6dc5e1c`），并读同目录 intake、cycle-publication、path-audit 和 public-dedup 的统计/相关对象。基线 `429688a31ea2e95146294abcd02eef53f2e0fd9f`。

integrating `PM16-2001` 直属稳定 `SUPERVISOR`，assigned `/work/xui/.worktrees/pm16-node-edit`，唯一产品 branch `codex/pm16-node-edit`。PM 初始 Sol/max、never/full，自有 capi HOME/CODEX_HOME/认证；原四字段 provider/DTO/管理 key 已明确，使用默认 PM 档。唯一正式 `WORKER-PM16-2001` 在 `/work/xui/.worktrees/worker-pm16-node-edit-2001` 的冻结提交 detached 树实施，默认 Sol/high、never/full，不另建分支/PR，不用辅助 agent。实际启动/固定版本后录，不预写完成。

PM 先冻结本文件与必要 current、提交推送，再分配树，用 role-mailbox 一次 create 保存唯一 request/result；unknown 只核原 ID。双方从本人 assigned docs/README 唯一链 → USER_REQUIREMENTS → DELIVERY → 自己 Role route 启动，完整读适用职责、文档三步、生命周期与 CODEX_ROLE_WORKFLOW 对应章节。首 turn 核真实非空 thread/turn、model/effort/never/full、uid/HOME/CODEX_HOME/auth/socket owner/mode/sudo、cwd/HEAD/branch、global/cwd archived/unarchived 完整持久分页及 Issue/允许路径，不回显 secret。Worker 向 PM 报实际版本取得回执；PM 向 Supervisor 报来源理解、已交证明边界、剩余项/写者/下一授权。checkpoint 不是审批。

## 适用来源与 Reference

本人完整读 PRODUCT 的 Node 修改、中心保存/应用、身份、独立 A/B/非目标及 ARCHITECTURE 总体/依赖；完整 C29-F02、C02-F11、C03-F02 CSV/MD/API 合同，原 PM02 `workers/{C02-F11,C03-F02}.md` 与 `node-onboarding.md` 的现有效 provider/信任/管理结果边界。旧 onboarding 只取相关合同，不执行旧 bootstrap/network/migration 矩阵；旧 #1999/更早 accepted 不唤醒、不重验。

实际读 `internal/controller/nodes/update.go`、`store/nodes/{repository,update,host_key}.go` 适用实现、`httpapi/nodes/handler.go` Update request/result、`httpapi/router.go` 现 PATCH 注册、`app/controller.go` 正常 composition；Web ApiClient/types/rest、NodeOnboarding/PersistedNodeManagement、NodesPage/useNodes/useAsync、NodeClone 及受影响测试。不仅据 DTO 推断管理状态。

PM/Worker 各自本人实读 clean `/work/xui/reference_projects/remnawave__backend` HEAD `b22970cc88481a7e278b5767721672a18f8b2ada`：`src/modules/nodes/nodes.service.ts` 完整 updateNode、`repositories/nodes.repository.ts` findByUUID/update、`dtos/update-node.dto.ts`。采用明确已存在对象与 presence 更新；拒绝 trim/Profile 成员替换/流量/自动 startNode/cache/events。XUI 原四字段与独立 trust/pool 合同优先，不复制外部代码、不改共享 Reference、不借上级回执。

## 产品行为与闭环

正常 Nodes 用真实列表明确选一个已有 Node，再打开编辑。名称/SSH 地址/端口/已有凭据分别消费 alias/host/ssh_port/credential_id；凭据只取安全列表标识/名称/类型，不取 secret、不创建或复制凭据。普通布局/组件组织按现代码自主最小实现。

1. 打开显示当前持久值；必要非空/端口整数范围沿 provider，不 trim/猜地址，不用创建接口 port/credential 别名。比较实际值，只提交变化字段，无变化不发空 PATCH。
2. 显式保存才一次 `PATCH /api/v1/nodes/{encodeURIComponent(exactID)}`；原大写完整 persisted Node 七字段 `ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt`，准确核 ID 和 code/request_id。成功消费真实结果并读真实列表，使原管理目标采用已保存值；失败保输入并分别展示安全 code/request_id，网络未知不自动重发。
3. Cancel 只取消本地编辑。目标切换/重读/API-client 变化/卸载/新编辑隔离旧 Save 和安全凭据响应，不让迟到结果覆盖新目标/输入；不声称已发服务器请求撤销，后续明确重读以存储为准。
4. 同目标在途 SSH/确认/Bootstrap 时不能进入新编辑；编辑期间不能启动同目标新管理动作或同时按旧资料提交安装。沿现局部 busy 最小协调，不建全局状态层。连接字段保存以原 ID/host/port/credential key 重建管理，旧 SSH/challenge/安装输入失效；alias-only 沿原连接 key，不自造连接变化。
5. 原 accepted Task 保原 Node/Task 关联，不伪称取消/迁移/完成/applied；只读旧 Task 不等于新管理动作。原创建/Clone、独立 A/traffic/reset、列表、显式 SSH→独立 trust 确认→再次测试→明确安装流程保持。

原 NodeUpdater Get→presence merge→Repository.Update→连接字段实际变化后 CloseConnection 原样保持。host/port 变更，原 repo 事务只把既有目标 trust confirmed=false、trust_version+1；旧 endpoint/key/指纹/时间保留给显式确认链。credentialID 只清 pool，不改 host trust；alias-only 不清连接/改 trust。CloseConnection 失败仍返回持久成功，不加事务/CAS/cache/回滚/backend机制。

只目标 Node 四字段的变化值及 updated_at 改变，ID/created_at/其他 Node 保持。除 trust 上述两字段，全部 15 表/schema、Draft/version/applied/revision、Client/Binding、独立 A/B 政策/账本/水位、Task/snapshot、templates/credentials 内容保持。保存不自动 SSH/confirm/bootstrap/Compile/Push/Core；原 polling 保持，fixture 隔离不证明生产不能独立写。

闭环：真实 Node/安全 credentials→editor/ApiClient→原 C02-F11→C03-F02→C01-F07/F08/C05-F03→原 DB Node/trust→真实列表/原管理目标→同 DB/key 新 Controller/browser 控件回读。唯一新增直接边 C29-F02→C02-F11。

## 精确允许路径

Worker 最多 14 tracked 路径，未用不制造变化：

1. `web/src/api/types.ts`
2. `web/src/api/ApiClient.ts`
3. `web/src/api/index.ts`
4. `web/src/api/restApiClient.ts`
5. `web/src/api/mockApiClient.ts`
6. `web/src/api/unavailableApiClient.ts`
7. `web/src/api/node-update.test.ts`（新）
8. `web/src/features/nodes/NodeEdit.tsx`（新）
9. `web/src/features/nodes/NodeOnboarding.tsx`
10. `web/src/pages/NodesPage.tsx`
11. `web/tests/NodeEdit.component.test.mjs`（新）
12. `web/tests/NodesPage.component.test.mjs`
13. `web/src/styles.css`（确需）
14. 本文件（PM 冻结正文；Worker 只写本人交付记录）

PM 单写 12 current/catalog：`docs/pm/PM16/{README,PLAN,WEB,REFERENCE_NOTES}.md`、`docs/pm/PM02/README.md`、`docs/core/{STATUS,ARCHITECTURE,DELIVERY_STAGES}.md`、`docs/catalog/{API_COMMANDS.md,active_function_ownership.csv,FUNCTION_CONTRACTS.md,active_call_edges.csv}`，同唯一产品 PR；原位替换本题失效 current/能力缺口，保有效旧合同和唯一证据。STATUS 协作/保全原字节保持，其它 Node CRUD/同 ID 凭据内容事件链不冒报完成。

catalog 只 C29-F02 responsibility/input/output/state_contract/debug_event/test/paths/active_worker_task/calls 九格、C02-F11 called_by_or_actor 一格，共 10 cells。C29 calls 保原值追加 C02-F11，C02 caller 保 C02-F01 追加 C29-F02；只增双方 module/activePM 准确的一条 C29-F02→C02-F11 edge。MD 同文，C29 完整块含 Paths/Worker task；C02-F11 补 CSV 既有 `internal/controller/httpapi`/`C02-F11` 两项，不改该两 CSV 格。534 身份/owner/points/name/actor/其它 cells、532 其它 MD 块、原 edges 保持。

各自 assigned `.local/node-edit/source/` 只放本题 source/输入/oracle/结果/必要 provenance；正常 ignored build、DB-key/缓存在本人 `.local/node-edit/`。不改 Go/provider/HTTP/schema/package/依赖，无业务代码删除授权。额外必要路径或关键冲突给具体证据沿 Worker→PM→Supervisor，普通最小实现自主。

## 预先输入、独立 oracle 与随交 source

PM 冻结前已独立 authored 两个不同新 literal 与 oracle，不由运行后结果反推 expected，原件在 PM assigned `.local/node-edit/source/`：

| 原件 | SHA256 |
|---|---|
| `worker-input.json`，literal worker-node-edit-2001 | `f716dd55bccb510d74db7fae1d22294e1c1e09046a0fcae6ff7eda9ed952f1f9` |
| `pm-input.json`，literal pm-node-edit-2001 | `83bb821a87f4c3bdd2b0da3d492f77f866d4347e57a98f1ea58a22548d04ff41` |
| `oracle.py`，仅据原值与明确动作计算 | `be7db25171685b655b253ac361905c59b2a58edaf33d38fdd5f17bcaaac42549` |
| `worker-expected.json` | `66efb5771b42971d3f1141b6ad4046c02c1e3ed381e34a37944832ccd9af46b4` |
| `pm-expected.json` | `5c8f1744b84e36b453a45ce2a0d266a6cc75a1b858654b0b1aac670b774eab26` |

输入含特殊字符 exact Node ID、三个 Node/两个原凭据/两原 trust（含超 JS safe integer version）、原文档/身份/Binding/独立非零 A-B/水位/历史 Draft-applied-revision/Task/snapshot 哨兵。可 seed 原值，不能 seed 修改结果。Cancel、alias-only、credentialID-only、host/port/credentialID 三次 Save 各有预先 expected；credential-only 独立证明 trust 不变。其它完整行/列/schema 用 seed 后动作前 snapshot 比较，不从动作后推 expected。

Worker 随交 `.local/node-edit/source/{README.md,run.py,seed.go,snapshot.py,browser.mjs}` 和所用输入/预先 expected/oracle/provenance；browser 可最小放 runner 内，但给完整单入口/实际 source 清单，不另建实验室。参考 `/work/xui/.local/role-resources/01a128a0-109c-71f3-b82d-144b33f43299/task-evidence/source/` 的 normal Controller/embeddedSPA/SQLite run/seed/snapshot 与明确 parent，只引用实际采用原件/hash，不恢复旧 checkout、重包旧证据、执行旧删除/onboarding 矩阵。

另一授权 checkout 必须可执行：

```sh
python3 .local/node-edit/source/run.py --repo "$PWD" --input .local/node-edit/source/worker-input.json --expected .local/node-edit/source/worker-expected.json --run-root .local/node-edit/worker-run
```

PM 独立读 fixed diff/provider/每个实际 source/输入/断言，再在本人 assigned 以 pm-input/pm-expected 和全新 `.local/node-edit/pm-run` 亲跑同入口。双方各有 fresh SQLite/persistent key/正常 production binary/browser；不拿 Worker PASS 代替。必要依赖/build/playwright/caches 只在各自环境/assigned，不改 auth/HOME/CODEX_HOME。

真实页面 Save 发原 PATCH，不用 API 直写/SQL 代替 UI。逐次核 presence、七字段大写回包、真实列表/管理 heading与连接资料。Cancel/no-change 零请求零写；alias-only 保连接/trust，credential-only 保 trust，host/port 后只目标 trust 两列。每个 pure/Save/两启动跨度/两 shutdown 比完整 15 表/schema 与固定独立状态。第二正常 Controller/新 browser 同 DB/key，从真实 editor 控件回读新值、其他 Node 原值与原管理目标。历史 immutable/applied/Task 哨兵仅准备产生，保存场景不调用 Compile/SSH/bootstrap/Push。

REST/组件核 presence/no-change/exact ID、Cancel/切换/重读/API/卸载/迟到 Save与安全凭据结果、失败输入保持且 code/request_id 分别可见。原公共 Nodes 管理证明旧 SSH/challenge 失效/Task 原关联；受影响 Nodes/Clone/A/traffic/reset、TS/normalbuild 足够。管理 HTTP fixture 与真实 Save 分列。原 polling 不改，无效私钥隔离不推出生产不写；不新增 Core/SSH网络/Bootstrap/Push/Compile、全仓 Go/SQLfault/旧 pool 完整矩阵。

## 验收、自然边界与保全

Worker 交固定 clean commits、实际 Reference/版本回执、可运行 source/输入/expected/结果/hash、检查/限制，只写本人交付记录，不替 PM 判 accepted；合理返修留原未 accepted Worker，不另派 Role/分支/PR。

PM 独立审查/亲跑和全部适用 current/catalog 同 PR 验收合并；唯一 PR 已合、Issue关闭/#5同步、Worker最新自然 final/completed/error=null/accepted/精确 archive、必要 source/input/oracle/results/原 DB-key/normalbinary stable bytes-hash及 Worker树/Git/临时资源闭合后才向 Supervisor delivered 并立即自然 final。PM clean assigned/已合 branch/必要材料留 Supervisor；不 accepted 后长期补证明，不备份 checkout/Gitadmin/cache或累计旧包。

自然规划/收口核 Zcode 本职/准入/公开状态，同页面方法/目标/管理失效共同交付，当前五标签空，无划算独立旁包，不造队列/等292。STATUS/1498/十 heads/两历史 accepted 未确认/paused/c002/PM17/old-stack/native/managed/role-probe/shared.local 及 #1999/更早 DB-key/binary 保留，不 reconcile/重发/越级调查。本能力与子链闭合即自然边界，独立新功能留继任。

## Worker 交付记录

### 当前返修交付（原 delivered1099 未 accepted）

按 PM 原指令 `pm16-2001-api-origin-fix-001` 继续原唯一 Worker。本人完整核当前 diff 与真实状态边界，并已 handled 回执；同 thread `01a128fd-c555-7202-9dcc-a240b6ad2735`、当前非空 turn `01a1290b-828f-73b2-b50c-7ea446970199`，fresh live gpt-6.1-sol/high，原 never/full/assigned detached 与 14 路径授权不变。压缩恢复按 DELIVERY 短查，未换任。当前 fixed product `3cd5f8f2acdf8b33b1e0370d64eb2afe5ea6beb2` 接续原 `6e3dd31b`/Worker记录 `714801b7`，只修改原 NodesPage/NodeOnboarding/NodesPage 公共测试三路径，共仍 13/14；不写 PM12current/catalog。

修复真实缺项：原列表副本在 API 换源 pending/failed 时仍提供旧 API Node，旧测试仅立即成功替换未覆盖此边界。现在列表成功结果携真实 client 来源，页面换源同步清旧 targets，只当前 API 结果可进入列表；同 API 显式刷新仍保原列表/管理连接与 alias-only 安装输入。只 Clone consumer 在 API 换源局部 key 重置，旧源/凭据选择不能跨 API 使用；没有全页面 key 刷新、没有修改 hooks/provider。NodeOnboarding 换源清目标选择，安全凭据清原选项/选择并重新 loading，忽略原 API 迟到读取；管理 effect 同时清 SSH/challenge 与 release/core/version/api 安装前提。accepted Task 保原 ID/Node 关联；未扩整旧创建事件或管理矩阵。

本人原公共 NodesPage 入口验证：A 选目标/旧 challenge/安装输入/Clone 输入，同 API deferred Refresh 仍保管理；换 B 且 list pending 时旧 Node 编辑/管理消失、Clone 禁用、两凭据 consumer 无旧选项；迟到 A list 不恢复目标；B list failed 后仍无旧目标，显式刷新取得 B 自己成功列表才可选择，B 自己 safe credentials loading 完成才 Save，唯一 B Save 使用 B 列表 Node；另 API 换源前成功 SSH/安装输入失效，原 accepted Task ID/Node 关联仍在。组件/REST fixture 只证明交互，不称真实远程管理。当前 `NodesPage.component`、`NodeEdit.component`（含原 Clone REST/component）、TS 全 exit0；未变的 A/traffic/reset 原模块检查复用原固定版本，明确未重跑。命令/输出/hash 在 `.local/node-edit/checks.json`。

本人当前 fixed product freshDB-key 正常亲跑：

```sh
python3 .local/node-edit/source/run.py --repo "$PWD" --input .local/node-edit/source/worker-input.json --expected .local/node-edit/source/worker-expected.json --run-root .local/node-edit/worker-repair-final
```

`worker-repair-final/build-inputs.json`/`summary.json` 记录真实 `3cd5f8f2`：预先 worker literal/expected/oracle 不变，11 browser checks、Cancel/nochange 零 PATCH、alias-only/credential-only/host-port-credential 三真实 Save，准确 presence/exact encodedID/原大写7字段/code-request_id、真实列表/管理目标和同DB-key新Controller/newbrowser三Node控件回读。全部15表/schema及原独立状态逐 pure/Save/两启动/两shutdown比较；仅合同允许 Node/trust 字段改变；两正常 Controller exit0、两 browser关闭，normalbuild exit0。没有新 SSH网络/confirm/Bootstrap/Compile/Push/Core，fixture polling 隔离与历史哨兵限制同下文。

11 source 完全沿下文清单/每件 SHA256，未改6薄适配或预先5原件；`source-sha256.json` SHA256 `695dd357b3499f779c5cc347b2f37af82a174f116bb04b572ce9f24e4f0616f2`。最新90实际结果/原DB-key-normalbinary `results-sha256.json` SHA256 `7a48139ef582c04c33c63b91db12e8d4fab6e783b3fa0aa586332dabdf0df841`，全部进程停止后两次bytes-hash一致。原 `worker-final` 与 `previous-results-sha256.json`（SHA256 `0476a75734f4aba45eb55b51fb0735c7a624d3b45c1927c535c5b0c41547ac7c`）保原引用，不能证明新 fixed。最新版本/材料/命令/限制与最后 Worker文档commit取 `.local/node-edit/DELIVERY.md`。PM独立审新diff/每source与输入断言、另pm literal/freshDB-key亲跑、同PR12current/catalog/merge与本人自然completed/error=null后accept/archive及资源闭合仍由PM完成。

### 首次交付历史记录（原 fixed6e3dd31b，不证明本次返修）

唯一正式 WORKER-PM16-2001 本人完成有界实现，直属 PM16-2001，无辅助 agent/下级/额外 branch/PR。产品 fixed commit `6e3dd31b17d433e80a6bf597782a18f1d5687425`，12 个代码/测试路径；加本 Worker 记录共 13/14，styles 未用。assigned detached 起始 `259a91c3`；PM 单写文档 `3837a1e5` 已 fetch、本人读相关完整正文/三合同并安全整合为 `d816f95c`，不是 Worker 自行编写的 PM 文档。独立验收/合并/accepted 仍归 PM，本记录不代作判断。

首 turn 本人亲核 thread `01a128fd-c555-7202-9dcc-a240b6ad2735` / 非空 turn `01a128fd-c61f-70f3-ac32-839b76ea6952`，实际 gpt-6.1-sol/high、never/danger-full-access，capi uid1002、自有 `/home/capi` 与 CODEX_HOME、auth600/socket600 属主1002、sudo可用。完整持久 global 未归档4/归档747（1/8页）、assigned cwd 未归档1/归档0；本人仅未归档列表可见。Issue2001 OPEN与首次周期6104886446本人核实。来源/运行原结果在 assigned `.local/node-edit/intake/{runtime,thread,source-read}.json` 与四份分页精简结果，不回显 secret。

本人沿 README→USER_REQUIREMENTS→DELIVERY→本 task 完整读取职责、文档三步/生命周期/通信、assignment/intake/cycle/path-audit/public-dedup统计与相关对象；适用 PRODUCT Node修改/中心保存/身份/独立A-B/非目标、ARCHITECTURE总体依赖，C29-F02/C02-F11/C03-F02完整CSV/MD/API与PM02有效更新、node-onboarding trust/管理合同。本人读真实 NodeUpdater/Get-merge-Update-close、Repository/update/host-key、PATCH handler/router/root、ApiClient/types/rest、NodeOnboarding管理key、NodeClone/useNodes/useAsync；不执行旧历史矩阵、不唤醒accepted。

Reference 本人实读 clean remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `nodes.service.ts`完整 updateNode、repository findByUUID/update与 update DTO。采用明确已有对象/presence，拒绝trim/Profile替换/流量/自动startNode/cache/events；没有复制外部代码。完整三文件hash/本人范围与原provider hash在 `intake/source-read.json`，不借上级回执。

实现：正常 Nodes 明确选择管理目标后打开 NodeEdit，只读安全既有凭据；按实际值发送变化四字段，无变化禁 Save/零PATCH。REST使用 exact encodeURIComponent ID与原大写完整七字段结果，目标错拒绝；失败保输入/code/request_id，无自动重发。成功真实结果更新原列表/管理目标并重读；刷新保留管理组件，alias-only沿原连接key，连接字段重建清旧SSH/challenge/安装输入。同目标管理在途禁编辑，编辑禁新管理；旧Task原关联保持。Cancel/目标/刷新/API/卸载隔离迟到Save/凭据，取消不称撤销服务器写。mock/unavailable诚实不可用，Go/provider/schema/package/依赖及独立A/traffic/reset/polling保持。

本人 fixed product 亲跑命令（PM用不同预先input/expected及全新run-root）：

```sh
python3 .local/node-edit/source/run.py --repo "$PWD" --input .local/node-edit/source/worker-input.json --expected .local/node-edit/source/worker-expected.json --run-root .local/node-edit/worker-final
```

正常生产结果：`worker-final/summary.json` 11项检查（8 pure、3 Save），Cancel/nochange零PATCH；alias-only/credential-only/host-port-credential三次页面真实Save，exact URL/presence/七大写字段/common request_id，真实列表/管理heading和控件。全部15表/schema逐阶段完整比较，另两Node与ID/created_at、Draft/version/applied/revision、Client/Binding、非零A-B/账本/水位、Task/snapshot/templates/凭据内容保持；host-port仅目标trust confirmed=0/version+1，credential-only trust不变。两启动跨度/两shutdown各零写；同DB/key新Controller/newbrowser实际三Node控件回读，两Controller退出0、两browser关闭。

公共检查均exit0：NodeEdit REST/component（含原Clone REST/component）、NodesPage原创建/SSH-confirm-retest/手动Task及新busy/alias保持/连接失效/原Task关联/实际Refresh/API迟到隔离、NodeTrafficPanel、NodeResetPanel、PolicyEntryPage、TS；正常production build在final runner exit0。记录 `checks.json` 指向完整命令日志与hash。探索的前置环境/seed接线错误已阻断并修正（Go PATH、原Draft GetOrCreate），未以失败记完成；曾有一个未退出的旧测试调用已终止，最终检查进程正常完成。

随交 source 共11原件，完整用途/输入/预先断言/命令/限制见 `.local/node-edit/source/README.md`；只所用parent原件hash见 `parent-sha256.json`，只引用不恢复旧树。全部source SHA256如下：

| source | SHA256 |
|---|---|
| `README.md` | `e3e1ae540e297b04b3dd7a9f509398fdfa962b806d754228d72aa71d51e256d0` |
| `browser.mjs` | `d3ecc968022feac4f5ff9a5d7665cffe445b834b4f8c88cf89e57ba12e80c000` |
| `oracle.py` | `be7db25171685b655b253ac361905c59b2a58edaf33d38fdd5f17bcaaac42549` |
| `parent-sha256.json` | `d45fe9720aec8c0029bdfa311a4e5398aa57533578d0b9dfe5dae7272641ce0b` |
| `pm-expected.json` | `5c8f1744b84e36b453a45ce2a0d266a6cc75a1b858654b0b1aac670b774eab26` |
| `pm-input.json` | `83bb821a87f4c3bdd2b0da3d492f77f866d4347e57a98f1ea58a22548d04ff41` |
| `run.py` | `e429c249e2570bfd70c66585d511e9ae1e2e859fad64da3ac5b1d1a45daf15fa` |
| `seed.go` | `ebb44e95fbc192f236dc9542e275b984b28f8c539f88bcce81a1aebfd66af223` |
| `snapshot.py` | `536ed14f04b8cc4b90e74283d93fc6a99ca8e323e67b8c026037c775f2ab886d` |
| `worker-expected.json` | `66efb5771b42971d3f1141b6ad4046c02c1e3ed381e34a37944832ccd9af46b4` |
| `worker-input.json` | `f716dd55bccb510d74db7fae1d22294e1c1e09046a0fcae6ff7eda9ed952f1f9` |

实际source稳定manifest `source-sha256.json` SHA256 `695dd357b3499f779c5cc347b2f37af82a174f116bb04b572ce9f24e4f0616f2`；final 90结果/DB/key/normalbinary稳定manifest `results-sha256.json` SHA256 `0476a75734f4aba45eb55b51fb0735c7a624d3b45c1927c535c5b0c41547ac7c`，两次bytes读取相等。实际HTTP/input/readbacks/完整snapshots/build-browser-controller命令和exit/cleanup原件均列入；不备份全树/Gitadmin/cache。最终材料映射与Git精确提交取 `.local/node-edit/DELIVERY.md`，PM协调资源最终闭合。

证明限制：正常Save仅中心Node元数据/trust持久变化；原管理HTTP成功/challenge/Task只是组件fixture，未执行新SSH网络/confirm/Bootstrap/Compile/Push/Core。历史revision/applied/Task仅保全哨兵，不称编译/应用。原encrypted deliberately-invalid private keys隔离polling TCP，仅本fixture15表零额外写，不推生产不能独立写。无获准未完成实现债；PM独立审每个source/输入/断言、不同literal/freshDB-key亲验和12current/catalog同PR/merge/accept/archive仍待其本人完成。

## PM 独立验收与交付

PM16-2001 本人完成产品独立验收。完整审原13允许路径 fixed diff、实际 NodeUpdater/repository/PATCH handler/router/normal composition 与 Reference；返修三路径/公共断言和 Worker记录本人完整审，11 source/每个输入/预先 oracle/断言本人读，不把 Worker PASS 当结论。修订 source/provider/Reference 未变且本人重新核字节；当前 Worker产品 `3cd5f8f2acdf8b33b1e0370d64eb2afe5ea6beb2`、记录 `3da4e4f061043215b2f1d2ab89c091f43d5c4f2b` 已安全整合，本人亲验代码 HEAD `db0109db29d0beacccae683cfc6ba29306f55654`。PM12current/catalog由本人单写，不改永久owner/后端/机制。

本人以冻结前 pm literal/expected 和 fresh DB-key 运行原单入口：

```sh
python3 .local/node-edit/source/run.py --repo "$PWD" --input .local/node-edit/source/pm-input.json --expected .local/node-edit/source/pm-expected.json --run-root .local/node-edit/pm-run
```

实际正常 production embedded SPA/Controller/SQLite/Chrome：11 browser checks（8pure+3Save），Cancel四输入/no-change零PATCH零写；alias Save仅alias/time，credential-only仅credential_id/time且全部trust字节不变，host/port/credential Save仅三变化字段/time及目标trust confirmed=0/version+1。原ID/created_at、旧trust endpoint/key/fingerprint/time与另两Node完整保全。每次页面PATCH准确encoded原ID/变化presence/HTTP200/common request_id/原大写完整七字段，真实列表/管理heading/editor控件读回；同DB/key新Controller、新browser从控件读回三Node，未以seed改后结果/API直写代替UI。

本人另审实际HTTP、controls及逐阶段完整snapshots，8pure、3Save和四个启动/关闭跨度均比较完整15表/schema/allrows/BLOB；原Draft/version/applied/revision、Client/Binding、非零独立A/B/账本/水位、Task/snapshot/templates/credentials保持。PM key SHA256 `4ae98f7047a0c20d8b4614a9bf3827a03b6619a9d80d885134508b2447eac678` 与 Worker新key `047988e7928b0fac35a45e925b5fe3845dd64cbd580ba141a8c46df68b92d6fd` 不同；两正常Controller均exit0，两browser/context关闭，normalbuild通过。

本人亲跑 `NodeEdit.component`（含REST与原Clone REST/component）、`NodesPage.component`、`NodeTrafficPanel.component`、`NodeResetPanel.component`、`PolicyEntryPage.component`、TS全部exit0。分别核presence/nochange/精确ID、取消/切换/重读/API/卸载迟到Save/凭据、失败保input且code/request_id分别可见；原创建/SSH-challenge-confirm-retest、同目标busy、alias管理输入保持/连接保存清旧前提/旧Task原关联。本人原API反例修订后pending/failed旧目标不可选/编辑，B.update零调用；公共入口还核迟到A不恢复、新B自己的list/credentials后Save，以及SSH/challenge/安装输入API换源失效。并行Vite组件harness有port-in-use诊断但全部断言/进程正常0，未改生产provider或端口机制。

必要材料已从本人/Worker assigned逐件转存并两次byte/hash核实：

| owner | 唯一稳定入口 | 必要材料与manifest |
|---|---|---|
| PM | `/work/xui/.local/role-resources/01a128ef-2e2c-7512-aca7-1ff03efef2c5/task-evidence/` | `source/`11原件、`pm-run/`实际输入/HTTP/controls/15表snapshots/命令exit/原DB-key-binary，`pm-fixed-review-final.json`/`pm-result-review.json`/`pm-checks.json`与首turn/唯一request-result/直接回执；`stable-sha256.json`逐件核hash |
| Worker | `/work/xui/.local/role-resources/01a128fd-c555-7202-9dcc-a240b6ad2735/task-evidence/` | `source/`11原件、`worker-repair-final/`90实际结果/原DB-key-binary、当前DELIVERY/checks/pathaudit/intake/source与result manifests；当前source695dd357、results7a48139e、deliverya0929834均本人两次核hash，旧首次结果只保小历史引用 |

稳定材料清单/原件映射只取各 `preservation-map.json`/`stable-sha256.json`；不保存完整checkout/Gitadmin/cache/deps或失败尝试树。材料可由另授权checkout采用同source/新run-root运行；父source仅所用原件引用/hash，未恢复旧树。

证明限制：当前正常Save只中心Node/trust持久变化；HTTP管理成功/challenge/Task只是组件fixture。历史revision/applied/Task为inert保全哨兵，不称Compile/application。原polling保持，encrypted invalid fixture private keys只隔离此fixture TCP，不推生产不会独立写。没有新Core/SSH网络/confirm/Bootstrap/Push/Compile、全仓Go/SQLfault/旧pool矩阵，无获准未完成产品/材料债。

catalog本人机械核仅C29-F02九fields+C02-F11 caller一field共10cells/两CSV原位行；534身份/owner/其它cells、532其它MD块/其余rawtext和948原edges保持，只新增准确C29-F02→C02-F11，完整MD同文含C02-F11原CSV Paths/task。STATUS协调/保全原字节保持。五公开Zcode标签为空，同UI方法/目标失效链无划算独立旁包，不为队列造任务/等292。

Worker最新turn `01a1290b-828f-73b2-b50c-7ea446970199`已本人核自然final/completed/error=null。唯一PR及精确合并、Issue2001关闭/#5同步、latest delivery1101 accepted/精确archive、remote head/Worker树/临时资源闭合的最后事实只取原 #2001/消息箱及稳定 `closure.json`，不预写未来终态。全部尾项完才PM delivered并立即自然final；PM clean assigned/已合branch/必要材料留Supervisor，旧accepted/STATUS/1498/十heads/指定资源保持。
