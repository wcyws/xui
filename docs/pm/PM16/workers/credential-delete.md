# 正常 Nodes 明确删除无引用凭据（#2007）

## 执行关系与版本

冻结 v1，2026-10-11。唯一任务 [#2007](https://github.com/wcyws/xui/issues/2007)，永久 [PM16 tracking #5](https://github.com/wcyws/xui/issues/5)，唯一产品分支 `codex/pm16-credential-delete`、一个产品 PR；产品基线 `ae38685f90eff017be648f77ef678199a00f918f`。Integrating `PM16-2007` 直属稳定 `SUPERVISOR`；PM assigned `/work/xui/.worktrees/pm16-credential-delete`，正式 thread `01a129b5-b5b4-7712-9f96-2b19da0d7cf3`，本人实际 `gpt-6.1-sol/max`、never/full、自有 capi。本人首 turn/配置、自有 HOME/CODEX_HOME/auth/config owner-mode、daemon/socket 实际 target/sudo 和 global/cwd archived/unarchived 完整持久分页在 `.local/credential-delete/pm-start.json`。

唯一正式 `WORKER-PM16-2007` 直属 PM16-2007。PM 提交推送本合同后分配 `/work/xui/.worktrees/worker-pm16-credential-delete-2007`，detached 于合同提交，不另建分支/PR。初始 `gpt-6.1-sol/high`、never/full、自有 capi：原删除 provider/HTTP/RESTRICT 已清楚，难点是单目标确认与三个安全选择消费者的局部状态；默认档适用。唯一创建请求/结果在 PM `.local/credential-delete/worker-request.json`、`worker-result.json`；实际 thread/非空 turn/config/落盘与本人理解回执随原 Issue/消息箱记载。必要升档按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)沿原 thread 的自然新 turn，不中断重建或用辅助 agent。

上位原指派 `/work/xui/.local/supervisor-credential-delete-20261011/assignment.md` SHA256 `9fc5f753d03ef7c795e960b1f30912c9c1c495d15e333b1d93fa6f7bf98c512a`，同目录完整 `intake.json/path-audit.json/cycle-publication.md`；[本任公开周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6106360839)。原持续推进授权有效，paused0；checkpoint 只纠偏。自然边界是本完整网页删除结果、PM 独立亲验、全部适用同 PR 文档、唯一 Issue/PR、Worker/Git/必要资源闭合后 delivered/立即自然 final；无本题未完成债，不新增其它目标。Supervisor 不代产品终验或管理 Worker。

## 启动、完整合同与真实依赖

Worker 从本人 assigned [docs/README](../../../README.md)唯一链完整读 USER_REQUIREMENTS/DELIVERY，以本文件为 route；启动本人核真实非空 thread/turn/model/effort/never/full、uid/HOME/CODEX_HOME/auth/config owner-mode、socket 实际 target/现有 daemon/sudo、assigned/detached/HEAD 和完整持久 global/cwd archived/unarchived 分页。材料写本人 `.local/credential-delete/identity/`，普通 status 给 PM 完整来源理解、实际版本、已交证明边界、剩余项/当前写者/下一原授权，不能只说 ready。通信统一 `/work/xui/tools/role-mailbox/role-mailbox`、共享 venv/唯一箱 `/work/xui/.local/role-mailbox/{venv,state.sqlite3}`；完整读 [通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，Git 动作取 [GITHUB](../../../core/GITHUB.md)。Worker 首次真实集成给 PM checkpoint，PM 沿原链向 Supervisor 给能力证据；没有明确阻塞继续授权工作。

本人实现前完整读 PM16 README 当前任务/领域合同、PLAN、WEB API/已有 Node 编辑/凭据编辑/onboarding/debt/production build 与 REFERENCE_NOTES 本题；PM02 README 当前合同/状态、三个完整原删除技术合同 [C04-F03](../../PM02/workers/c04-f03-delete-credential-155.md)、[C02-F75](../../PM02/workers/c02-f75-delete-credential-161.md)、[C01-F61](../../PM02/workers/c01-f61-fk-conflict-145.md)及其精确 SQLite RESTRICT 引用。旧 [#2005](credential-edit.md#完整行为合同)只理解安全 editor/provider/局部状态与原证明限制；[原 Node 管理](../../PM02/workers/node-onboarding.md#4-同源信任旧数据并发与旧连接)、[#2001](node-edit.md#pm-独立验收与交付)、[#2003](../../PM02/workers/credential-invalidation.md#pm-独立验收与交付)按未改版本复用，不递归历史、唤醒 accepted 或重跑其缓存/SSH/Core/安装矩阵。

PRODUCT 完整取产品定义/Controller运行/P0/中心保存与节点应用/Node修改/非目标/不可违反边界；ARCHITECTURE 总体/Controller process/共享内核/垂直包/依赖方向。由 [catalog导航](../../../catalog/README.md)完整读 C29-F02/C02-F75/C04-F03/C01-F61 与 C02-F71→C04-F09→C01-F60/C04-F05；CSV/MD同文后读一次，不能用名称或摘要替代适用语义。API 取 Credential 与 Nodes 原 wire/管理与公共 envelope。

源码核 `NodesPage/NodeOnboarding/NodeEdit/NodeClone/CredentialEdit`、ApiClient/types/rest/mock/unavailable/index，真实 credential delete service/repository/handler、common map/error/writer、nodes FK migration、root/router，以及安全 list/view。完整生产链：正常 embedded SPA `/nodes` → `ApiClient.deleteCredential(exactID)` → 原 C02-F75 → C04-F03 → C01-F61 一次事务/DELETE → 同 ID DeleteReport → 真实安全 list/三个相关 selector → 同 DB/key 新 Controller/browser 原控件回读。Go/common/codec/pool/schema 不修改。

## 完整行为合同

1. **明确单对象与最终确认。** 只能从本源成功读取的 `CredentialView{id,name,type,updated_at}` 明确选择 exact ID/name/type，单独打开本次删除最终确认。说明仅无 Node 引用才可删、旧秘密无法由安全 view 恢复。取消未提交确认零 DELETE/零写，不批量、自动选择、秘密回读、默认 root、自动解绑/删 Node/级联或撤销。已有凭据创建/编辑与 Node 管理入口保留。
2. **原 bodyless DELETE。** 每次最终确认只调用一次 `DELETE /api/v1/credentials/{encodeURIComponent(exactID)}`，无 body/query/Trim/ID 改写。成功 HTTP200 原 common envelope data 恰 `DeleteReport{id}` 且 ID 等于明确目标；不是空响应或任意 ID 成功。缺失404 `NOT_FOUND` 保原失败，不包装成功。失败保明确目标/原确认，安全 code/request_id 分列。network/非法 JSON/envelope/report 等 unknown 可能已提交，保目标并提示结果未核，不自动重试或声称未删除。
3. **真实引用保护与 wire。** 原 nodes.credential_id immediate `ON DELETE RESTRICT` 是保护来源，不用页面快照/新 COUNT 替代。C01-F61 valid input 一次 TxRunner/一次参数化 DELETE，真实 pinned SQLite *Error code1811 + exact FOREIGN KEY message 才 CodeConflict，原 driver cause 保留；C04-F03仅该 conflict 转 `CREDENTIAL_IN_USE`，其它 cause 原 identity。此私有码经现 common 实际是 HTTP500 `INTERNAL_ERROR`、generic `internal error`，UI显示实际 wire/static引用规则，不伪写409/CREDENTIAL_IN_USE或猜message，不扩 Go/common 映射。引用拒绝与真正 AFTER DELETE SQL abort 都保所有原行，用户保原确认，故障清理后显式原确认恢复。
4. **成功与真实安全刷新。** 成功清掉该 exact ID 的选择/已保存回执/旧确认，删除成功事实与 list 重读失败分别显示。真实重读安全 list；本页 Node 创建、已有 NodeEdit 与 NodeClone 各自持有的列表都须取得这次更新，不继续消费已删或尚未核清旧目标。pending/failed读取不能恢复旧候选或提交旧 ID；成功后幸存值保持，用户另行明确选择，不替用户改引用。可沿现局部 props/request token/source generation 传刷新与必要状态，不建通用 bus/cache/dialog 抽象或全页 remount。
5. **互斥、未知与迟到。** 删除最终确认/在途 DELETE 与同凭据编辑、相关 Node 创建/保存/Clone 保存局部互斥，避免已确认对象同时被本页 consumer 新引用；在途相关保存反向禁止本题删除。真实 DELETE settle 前 Cancel/重读/隐藏重开不得释放同 exactID/source pending 或自动重放。Cancel 在途只结束本地展示，不称撤销服务端操作。目标/API（包括 A→B→A）/重读/Cancel/unmount 隔离迟到结果；旧成功不删新源同 ID、不恢复旧确认。unknown 后相关旧候选须重读核清，不能自动重试。#2005 原认证编辑管理互斥/迟到失效保持，删除不等于认证替换、不新增 pool 失效来源。
6. **局部输入与独立业务保持。** 相关 selector 更新仅使本题无效选择/确认/结果失效，保其它创建/NodeEdit/Clone 输入、管理 test/challenge/安装输入、原接受 Task 的 exact ID/原 Node 关联、独立 A/traffic/reset/history。允许普通局部刷新时已清候选后用户明确重选幸存对象；不用清整表单/关整页换取刷新。失败/取消均保全部独立状态；成功只删所选 credential 行，其它 credential 原字段/字节、所有 Node metadata/host trust、Draft/version/revision/applied、Client/Binding、独立非零 A-B/账本/水位、Task/snapshot/template/schema 保留。无自动 SSH/confirm/Bootstrap/Compile/Push/远端操作，原 polling 保持、实际独立采样写单列。

## Reference：本人实读与取舍

只读 `/work/xui/reference_projects/1panel-20260912`，本人核 clean HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923`；只该单路径 `git -c safe.directory=...`，不改 Reference 或 global 配置。PM 已本人实读 `frontend/src/views/terminal/host/index.vue` 的明确 single row `onBatchDelete(row)`/完整 search 调用，`frontend/src/components/del-dialog/index.vue` 全文，`frontend/src/api/modules/terminal.ts` 全文；本人证据 `.local/credential-delete/pm-reference.json`。三 SHA256 分别 `cead870f8c55b978912361e68524e2f2bc31de7000d7d2ad4453dc63c5141b32`、`9de3e04bfeefc8adf9eebddb9b384ef9c9a412947a6415017721a6d8c27a13ea`、`7bc50a290a40b68ca62abfe8ffb58cd45ecc4b995e6292d027699c78f297db02`。

采用明确持久目标/最终确认/loading阻止重复/成功真实 search 刷新；拒绝 batch IDs、host与credential混合、POST删除拓扑、默认root、Base64秘密/秘密回读、通用callback dialog新抽象。Worker必须各自本人实读并给自己hash与理由，不借PM/Supervisor回执，不复制外部实现。

## 允许路径与文档单写者

Worker最多17条tracked路径；未用不造修改。NodeEdit/Clone及其测试只本题安全选择刷新/不可消费与保输入必要接线。PM先冻结本文件，Worker只写下方交付记录，普通实现方法自主。

- `web/src/pages/NodesPage.tsx`
- `web/src/features/nodes/NodeOnboarding.tsx`
- `web/src/features/nodes/CredentialDelete.tsx`（新）
- `web/src/features/nodes/NodeEdit.tsx`
- `web/src/features/nodes/NodeClone.tsx`
- `web/src/features/nodes/NodeClone.test.tsx`
- `web/src/api/types.ts`
- `web/src/api/ApiClient.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/index.ts`
- `web/src/api/credential-delete.test.ts`（新）
- `web/tests/CredentialDelete.component.test.mjs`（新）
- `web/tests/NodesPage.component.test.mjs`
- `web/tests/NodeEdit.component.test.mjs`
- 本文件 `docs/pm/PM16/workers/credential-delete.md`

PM单写13条current/catalog，同唯一产品PR：

- `docs/pm/PM16/README.md`
- `docs/pm/PM16/PLAN.md`
- `docs/pm/PM16/WEB.md`
- `docs/pm/PM16/REFERENCE_NOTES.md`
- `docs/pm/PM02/README.md`
- `docs/pm/PM02/workers/node-onboarding.md`
- `docs/core/STATUS.md`
- `docs/core/ARCHITECTURE.md`
- `docs/core/DELIVERY_STAGES.md`
- `docs/catalog/API_COMMANDS.md`
- `docs/catalog/active_function_ownership.csv`
- `docs/catalog/FUNCTION_CONTRACTS.md`
- `docs/catalog/active_call_edges.csv`

本文件是唯一冻结落点。README/PLAN原位转新周期，#2005改已交入口保原有效证明；WEB/API/PM02/onboarding/STATUS原位修正凭据删除缺口，旧1817/2001/2003/2005证明前提保持。STATUS当前协调/协作保全原字节保持，只改本能力/主链缺口。完成前本人完整读修改后正文与相关引用，不以计数/链接检查代实际阅读；普通文档问题本题收完，不另开PR。

catalog只C29-F02 responsibility/input/output/state_contract/debug_event/test/paths/active_worker_task/calls九格及C02-F75 called_by_or_actor一格，最多10cells；唯一新增C29-F02→C02-F75，F71已存在不重复。对应两完整MD同CSV并含Paths/task；534身份/owner/name/points/其它cells、532其它MD块、951原edges/raw保持，C02-F75原后端合同/错误保持。无ownership变更。

各自assigned `.local/credential-delete/` 可写本题最小source/input/预先oracle/fresh DB-key/正常build/browser/raw/结果/cache，raw/keys/DB0600，必要binary0700。无Go业务/common/schema/migration/package/依赖变更，无业务代码删除授权。额外必要tracked路径/关键业务/未授权删除沿 Worker→PM→Supervisor 给具体作用/原因/影响；不能为框架或验证形式扩范围。

## 随交材料与 PM 独立亲验

旧薄源只从 `/work/xui/.local/role-resources/01a1296c-d7bc-7873-9860-1d0e88c8cd85/task-evidence/README.md` 和 `source/README.md` 入链，按stable README映射旧absolute prefix。PM仅复制需适配的`run.py/seed.go/snapshot.py`原bytes到本人`.local/credential-delete/parent-source/`，hash在`parent-source-sha256.json`。Worker可同样取必要薄源适配，不复制旧input/oracle/keys/DB/normalbinary/整树，不改/重包旧原件。

Worker随产品交本人`.local/credential-delete/source/README.md/run.py/seed.go/snapshot.py/browser.mjs/oracle.py`或等价最小分工，准确命令/前提/全部input/预先expected/实际结果/失败尝试/限制/source hash/cleanup。`run.py`支持`--repo --input --expected --oracle --key-file --run-root`；run-root为本人repo.local下新不存在目录，原32-byte Base64 key-file只读使用。oracle模块提供`expected(input)`，执行前核输入与expected一致，不读实际结果构expected。允许作者用原repo/codec seed现有对象与全15非空表哨兵；不能SQL预置删除后结果。运行正常`web/build-production.sh`嵌入SPA/唯一Controller/原HTTP/SQLite，不关polling。无本题SSH/Core矩阵需要，不另建实验框架。

PM在派工前独立固定新literal `pm16-2007-亲验-7d605982`、5个exact编码credential ID（两个直接删、一个写后abort恢复、一个真引用拒绝、一个幸存private_key）、3 Nodes/两个独立Document/Client/Binding/非零A-B账本水位/历史Task-revision-applied-template及表单保全输入。本人 `.local/credential-delete/pm-proof/input.json` SHA256 `074bcfe943c695eecc820a6eb5eede2bb2d58a6b92ee6bbf928c3c55cee2087f`、`expected.json` `8c0cdaf9df644d05a34c8ac2c421af6cb672dc83d39f6cf958fbd0dc4486051c`、`oracle.py` `7b1a4eacfca513e14d4dd0ad3ccd414fc20d543484b5b799274f90634a215054`、新32-byte DB key hash `a1b4bab3e23a37e6f41b0e206fd76507c92927bd9990f54ba042d4e39b4b8b8b`。预先oracle只按明确actions算删除集合/safe字段和5次nonGET（3成功DELETE、2失败DELETE），reopen0mutation，前后schema/15表/输入保全；完整私有原bytes0600。

Worker用自己的不同literal/新DB-key运行自己的input/oracle，不能运行PM seed/亲验或改变PM input/expected/key/oracle。随交入口须直接支持PM不同输入；PM本人完整审fixed diff/provider/每个实际source与预先input/断言后在assigned亲跑，不能借PASS代判断。必须材料缺失/大改交原未accepted Worker补齐；PM不先accept后长期自建证明。

必要正常关键链及最小证明：

1. 正常 `/nodes` 本源safe列表明确目标/最终确认；Cancel零DELETE/全行schema保持。未引用password和private_key分别沿原bodyless exact-ID DELETE成功，同ID DeleteReport/真实safe列表/删除目标缺席；所有相关selector实际更新且幸存控件可明确选择，其余本页输入保持。
2. 至少一条实际nodes FK引用造成原HTTP500 INTERNAL_ERROR/generic message/request_id/无data失败，原credential/Node及全部独立表保持，原目标确认保留；不模拟引用保护、不伪写409。
3. 新DB真正`AFTER DELETE ON ssh_credentials ... RAISE(ABORT,...)`（非FOREIGN KEY message）验证执行写入之后零partial；失败保原确认/安全code-request_id，DROP本题trigger后用户原确认显式恢复。安装trigger期间以完整当时schema比较，清理后完整schema直接比seeded，不能排除schema条目冒保持。
4. 停初次Controller/关browser，以同DB-key起新Controller/新browser，通过正常safe selector确认3已删ID缺席/2幸存ID-name-type及安全四字段，NodeEdit/Clone幸存选择可用、替换秘密仍不回读；本次重开零mutation。每阶段及两启动/关闭跨度按预先删除允许集比较全部15非空基线表/全部行列/完整sqlite_master，成功只目标行消失、失败/取消全保持，Node/trust/Draft/applied/Client/Binding/非零A-B/账本水位/Task/snapshot/template保持。
5. 原polling不关；观测实际采样尝试/原诊断/独立写入分列。可用作者本地未监听端口使本隔离采样失败，或已有最小响应源，但不称真实远程OS/安装/Core。历史Task/applied只保全哨兵，组件REST/管理fixture只证交互。
6. focused REST/component证原入口/编码/无body/no-query/成功report exactID、原失败code/request_id、unknown不重放；最终confirm/pending、目标/API A→B→A/重读/Cancel/unmount迟到隔离、三个selector刷新/pending-failed不消费、相关保存反向互斥/真实settle前锁、原Task-node关联/管理输入/独立A-history保持。运行受影响Nodes/凭据编辑删除/NodeEdit-Clone/A-traffic-reset、REST、TS及正常Web+Controller build；未改后端/旧accepted不追加重验。

PM准确亲验入口（Worker交材料后本人执行，新不存在run-root）：

```sh
cd /work/xui/.worktrees/pm16-credential-delete
python3 .local/credential-delete/source/run.py \
  --repo "$PWD" \
  --input "$PWD/.local/credential-delete/pm-proof/input.json" \
  --expected "$PWD/.local/credential-delete/pm-proof/expected.json" \
  --oracle "$PWD/.local/credential-delete/pm-proof/oracle.py" \
  --key-file "$PWD/.local/credential-delete/pm-proof/secret.key" \
  --run-root "$PWD/.local/credential-delete/pm-run-final"
```

## Worker 交付记录

### PM未accepted返修后的最终版本 v2

2026-10-11，原指令 `pm16-2007-proof-complete-v1` 和 `pm16-2007-clone-refresh-preservation` 已handled（1135/1136）。最新固定产品 `f971a1fa3f5fca9a0c8a991f58cfabd359547ad5` 在原 `f0efa1f6` 上补4条已有授权路径：同API Clone凭据refresh只先禁消费/失效迟到quota-save，fresh list仍含explicit credential则保确认、既有saved receipt/error和其它输入；已删ID才清无效选择/确认/result。原API换源/手改invalidate保持。新增NodeClone及NodesPage删除refresh fixture核幸存确认/回执、pending/failed禁Save、late quota/save不写新状态、错误保留与已删目标不可Save。累计16/17 tracked路径，仍无Go/common/schema/依赖或其它Worker，冻结非Worker正文未改。

NodesPage新增真实typed `SSHTrustRequired`（经现 `sshTrustChallenge`校验）交互：旧endpoint `old-trust.example:2227`、version `9007199254741099`、新candidate `new-trust.example:2228`/`SHA256:delete-candidate` 在取消删除、原500失败、显式safe-list重读、无关成功删除及再重读后，原信任确认组件/candidate/管理安装输入/原Task-node与独立A值保持，confirm仍可用且零隐式confirm；最后用户明确确认调用恰原nodeID/expected_version/observed三字段。管理fixture仅交互，不宣称真实SSH/Core。

保留原 `source/`、两次fixed proof及全部失败raw原bytes，最新可运行源为 [source-v2/README.md](../../../../.local/credential-delete/source-v2/README.md)，同样支持原六必需参数，PM复制/阅读本版源后使用自己的预先4文件亲验。新browser精确构造预定trigger sqlite_master四字段entry，断言installed完整schema恰等于原每条entry/SQL字符串加唯一 `credential_delete_abort AFTER DELETE ... RAISE(ABORT,'credential proof delete abort')`；不以length代证明。后续failure与完整installed比较、remove与完整seeded比较仍执行。README修正为重开列出两幸存ID、只显式选择private_key幸存项于三selector，空替换秘密核回读，不再过称逐项选择两幸存。预先input/expected/oracle/key hash与首次相同；本人未运行/改PM预固定bytes。

准确命令（本人assigned cwd；本次新run-root，复跑需新目录）：

```sh
python3 .local/credential-delete/source-v2/run.py \
  --repo "$PWD" \
  --input "$PWD/.local/credential-delete/source-v2/worker-input.json" \
  --expected "$PWD/.local/credential-delete/source-v2/worker-expected.json" \
  --oracle "$PWD/.local/credential-delete/source-v2/oracle.py" \
  --key-file "$PWD/.local/credential-delete/worker.key" \
  --run-root "$PWD/.local/credential-delete/worker-revision-v2"
```

最新 `worker-revision-v2/summary.json` 25结果/16完整snapshot/15非空表、Cancel/两无引用删除/真FK500/真AFTER DELETE abort与原确认恢复/同DB-key新Controller-browser/三个safe选择及预先输入保全均通过；initial5nonGET=3成功+2失败DELETE，reopen0mutation。所有seed/normalbuild/browser/比较进程exit0。原schema33条，只trigger安装到34，failure完全保34、移除后与seeded33逐条相同；全部50→47行只三个exact credential行消失。原polling保持，六条实际connection-refused诊断与独立写0分列；仍只normalSPA/HTTP/SQLite、安全控件与保全，历史Task/revision/applied哨兵/管理fixture和旧SSH/Core/cache证明边界不变。

受影响 `node tests/NodesPage.component.test.mjs`、`node tests/NodeEdit.component.test.mjs`（含新增Clone/原REST）、`node tests/CredentialDelete.component.test.mjs` 与 `npm run typecheck` 本版均exit0，八组全量准确command/log/hash在 `focused-results-v2.json`（其余未变4组复用）。最终normalbuild通过，原Vite chunk提示。`revision-v2-attempts.md`/`nodeedit-clone-v2-attempt1.log` 保留一次fixture未resolve Promise而挂起、主动中断exit130的实际尝试，后修fixtureblock回调并成功，不改旧失败为PASS。

最新source逐文件hash在 `worker-revision-v2/source-sha256.json`，该manifest SHA256 `a4fe15b4646538e16a7cecc375590c7cae9ba153c89447c4b82c7e89c655f6c6`；summary `541eca477132c79b11a583ffe3a8c5fb86937ccad7c99b8db5440b35d9980476`；normalbinary `3268c467eca0bbd967f204c66cd3d6db00d2dd969ba0cc87268a7620d41bf500`；完整v2源/input/newDB-key/binary/raw/focusedmanifest `delivery-sha256-v2.json` SHA256 `f8b78487448b3afded4b15310cbc645607c60d4ea73d3ba3066e9c681ced2574`。原 `delivery-sha256.json` 每项本人重新核相同；原四预先input/expected/oracle/key hash保持如下首次记录。最终source逐项与run记录匹配，fixed产品bytes未变。

最终Controller PID2621745/2621964均正常exit0、两个browser/context均关闭，cleanup及实际/proc不存在再核；raw/key/DB0600/binary0700。本人完整必要产品/source/结果与限制已补齐，原未accepted链再次delivered/立即自然final；PM独立审最新source和fixed并亲验/唯一PR/merge/accept/archive/Git收口。

### 首次随交记录（原版本与原材料保留）

2026-10-11，唯一 `WORKER-PM16-2007` 已完成本人产品和必要随交材料，交直属 PM 独立验收；不预写 PM accepted/merge/archive。固定产品提交 `f0efa1f6dffed6ffb389182c35ccd6ac345cbea1`，本人 detached 自冻结 `953f2fc6013844e0788d85df8c1eb0e339c24640`，产品14条加本节共15条授权tracked路径，无其它 Worker/辅助agent。PM通知 `b04e353a9cb2fed6614755dc7382136843e732f7` 已实际fetch/read本题current/catalog变更、核冻结本文件原版本完全相同并handled（消息1133）；本人未合入/改PM13current/catalog。首次真实集成checkpoint已交（消息1131），没有阻塞或新增审批。

本人完整来源理解复用本文件启动链，实际首thread `01a129cb-f860-7f02-8b68-4b7042d01184`、非空turn `01a129cb-f951-78a3-a51e-ba934990b11e`、`gpt-6.1-sol/high`、never/danger-full-access。自有capi uid1002、HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`，auth/config及socket本人owner/0600，sudo实际root；现有capi daemon/socket未重启或改global。持久global unarchived1页4条/archived8页756条、cwd unarchived1页1条/archived1页0条，全部末页nextCursor=null。身份、分页、原Issue/provider/catalog合同与通知取版回执在本人 `.local/credential-delete/identity/`；通知理解在 `identity/pm-current-b04e353a.json`。

本人完整实读clean1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 三原文件；hash和取舍在 `identity/reference.json`，host全文 `cead870f8c55b978912361e68524e2f2bc31de7000d7d2ad4453dc63c5141b32`、dialog全文 `9de3e04bfeefc8adf9eebddb9b384ef9c9a412947a6415017721a6d8c27a13ea`、terminal全文 `7bc50a290a40b68ca62abfe8ffb58cd45ecc4b995e6292d027699c78f297db02`。仅该单路径safe.directory，采用明确单对象/最终确认/在途阻重复/真实search，拒绝batch、POST删除、defaultroot、Base64/秘密回读及通用dialog框架。

产品接原bodyless exact-ID DELETE与严格同ID单字段报告。正常NodeOnboarding最终确认、明确失败保原确认/code-request_id、unknown核清不重放；页面仅用局部props/真实request-settlement锁和刷新序号接Node创建/NodeEdit/Clone。三个安全list pending/failed不可Save，刷新保其他表单输入。相关保存反向禁止删除，Cancel/重读/隐藏重开仍保真实DELETE/Save锁；target/API A→B→A/重读/卸载迟到隔离，旧同源settle只发新真实list读取，不直接改新来源值或恢复确认。原凭据编辑、Node管理test/challenge/安装输入、接受Task原Node关联及独立A/history保持。Go/common/codec/pool/schema/依赖未改，没有业务代码删除、自动解绑/删Node/级联/远端动作。

全部本人材料在 assigned `.local/credential-delete/`。可运行入口 [source/README.md](../../../../.local/credential-delete/source/README.md)，实际六source `README.md/run.py/seed.go/snapshot.py/browser.mjs/oracle.py`；`run.py`支持合同六个必需参数及可选Chrome路径。旧源仅从指定stable两README取run/seed/snapshot原bytes保在 `parent-source/`，hash见 `parent-source-sha256.json`，seed原bytes `253fa04c1193e53d55798a2ed2961c2af7e3cdbee0feaded83b9e5cb0851ab6d`；旧DB/key/binary/input/原材料未复制、改写或重包。

本人不同新literal `worker2007-新-11ee8242`、5凭据/3Node/完整15非空表/非零A-B账本水位/history哨兵与管理-NodeEdit-Clone-A输入在 `source/worker-input.json`；新32-byte Base64持久 `worker.key`，无他人auth/key使用。预先 `source/worker-expected.json` 由本人 `oracle.py.expected(input)` 生成，仅按输入算删除集合、安全字段、请求数及输入值；执行前核一致。PM自己4个固定文件bytes保持，Worker没有执行其seed/亲验。

最终准确命令（cwd本人assigned；run-root本次执行前不存在，复跑须换新目录）：

```sh
python3 .local/credential-delete/source/run.py \
  --repo "$PWD" \
  --input "$PWD/.local/credential-delete/source/worker-input.json" \
  --expected "$PWD/.local/credential-delete/source/worker-expected.json" \
  --oracle "$PWD/.local/credential-delete/source/oracle.py" \
  --key-file "$PWD/.local/credential-delete/worker.key" \
  --run-root "$PWD/.local/credential-delete/worker-final-02"
```

真实结果 `worker-final-02/summary.json`：25条结果、16份完整SQLite快照，正常 `web/build-production.sh`/seed/browser及所有比较命令exit0。Cancel零DELETE且全行schema保持；password/private_key各原exact-ID/bodyless/no-query删除成功，同ID报告和三个实际safe控件更新；真实Node引用HTTP500 INTERNAL_ERROR/generic/request_id/无data保原确认；真正AFTER DELETE trigger非FK abort保全部行，安装期间完整schema33→34条、失败schema34完全保持，DROP后schema33直接比seeded，原可见确认显式恢复。合计仅5次nonGET（3成功/2失败DELETE），其余行列/BLOB bytes完全保持，50→49→48→47行只消失三个目标credential行；15表全部持续非空。两启动/关闭跨度及同DB-key新Controller/browser实际幸存三个selector/空替换秘密已核，重开0mutation。浏览器初值逐个等于预先input，所有实际表单管理/创建/NodeEdit/Clone/A值在Cancel、成功及两种失败后保持。原HTTP、安全四字段list、控件回读、两截图、完整sqlite_master/全部行列、accurate cmd/pid/exit/build/hash均在同run-root，不以summary代原材料。

准确hash：input `c51040256f923c0bf223f2d74c994e975ad1279cd6143a39cc3c8b9acdfc5947`；预先expected `8f01bee66555340ea2356080c4451e36c9441d0076f40376247c99618a728ebc`；oracle `97abb7fddb5dadbaec11115223057130c430a1496fb54d6261c0b734020396b8`；新key `de6e84d41def5b59d75d7976bad30298e160db98c4acd0a4a761e3479456b6da`；normalController `78bc04aa066a309839377177cdd1607d36b56761858b6b1ed08ec8708f06fa8e`。所有source逐文件hash在 `worker-final-02/source-sha256.json`（该manifest SHA256 `7e1cd4645c2456e786f0d481886ee21607fe39395196d3daee55d46ad38a14b9`）；summary SHA256 `eb986cefa64635ae2a8d8a417585c105fa026a08334a9b24f2cf24546602ece9`。完整身份/Reference/source/input-key/DB/binary/raw材料manifest `delivery-sha256.json` SHA256 `3ac853ddf08c8898d96586016cad5fe739a5e0dd6e4e065b7a7a09f55746bda4`；final source bytes与run内逐文件hash再核一致，产品HEAD未变。

八组focused与TS结果/准确cwd-command/原log/hash在 `focused-results.json`，均exit0：本人web cwd执行 `node tests/CredentialDelete.component.test.mjs`、`node tests/NodesPage.component.test.mjs`、`node tests/NodeEdit.component.test.mjs`（含原Clone）、`node tests/CredentialEdit.component.test.mjs`、`node tests/NodeTrafficPanel.component.test.mjs`、`node tests/NodeResetPanel.component.test.mjs`、`node tests/PolicyEntryPage.component.test.mjs`、`npm run typecheck`。前三REST合同随组件入口；删除unknown/404/exactwire/目标/API ABA/Cancel重读卸载/在途settle锁/NodeEdit-Clone-create-credential-save反向锁/三个selector不可消费均实际断言。NodesPage新删除交互断言保原Task exactID/Node、SSH测试与管理安装输入及A子树/值；traffic/reset/A未变验证按既得结果复用。`git diff --check`及allowlist核通过。正常构建只原Vite chunk-size提示；不为此扩范围。

限制和失败完整入口 `failure-attempts.md`、早期 `worker-live/worker-live-02/worker-live-03/worker-final/` 原日志/退出/raw。原polling一直开启；最终六条实际NODE_POLL_SCHEDULE connection-refused诊断在 `sampling.json` 单列，完整前后快照独立证明本次独立写0，不推生产polling不写。loopback隔离端口/作者认证只供本题保全，不证真实SSH/remote OS/xnode/Bootstrap/Core/Compile/Push或#2003缓存失效；历史Task/revision/applied只保全哨兵，管理Task/迟到fixture只证交互。未重跑2003或旧SSH/Core/缓存矩阵。

临时进程已全部停止：最终Controller PID2619921、2620105均正常exit0，两个新browser/context均关闭；cleanup原记录与/proc实际不存在已核。raw/key/DB0600、normalbinary0700；材料留本人local由PM验收/保全，产品+本节fixed提交供PM独立检查、亲验、唯一PR/merge/accepted/archive和Git收口。本人没有剩余实现/必要材料项；Worker delivered后立即自然final，不管理或等待上级控制链。

## PM 独立验收与交付

2026-10-11，PM本人完整产品与必要证明独立验收通过。唯一原assignment及附属3文件/公开周期、assigned启动链、完整适用Function合同/PM02 provider与clean1Panel三源码均本人实读；原13provider文件逐bytes与基线相同。唯一Worker最新固定产品 `f971a1fa3f5fca9a0c8a991f58cfabd359547ad5`、最新完整交付节 `f808222a92125ebbb0fb5a41240a904ef9aa2e1a`，delivery1137；原链返修在未accepted状态补齐幸存Clone确认/receipt/error、typed信任candidate/旧endpoint-version与精确trigger schema证明后再作验收。本人集成亲跑头 `88c31e8e6e02708ad0fecd27bc138bbb07290756` 与Worker产品bytes相同，无其它Worker/辅助agent。

本人完整实读最新 `source-v2` 六份 `README.md/run.py/seed.go/snapshot.py/browser.mjs/oracle.py`、实际inputs/预先oracle及断言，只按原bytes最少复制六源到本人 `.local/credential-delete/source`，hash/原副本路径在 `source-copy-sha256.json`。指定两stable README的原薄run/seed/snapshot复制hash保持，旧原件/key/DB/normalbinary不改不重包；Worker新input/key/DB/binary未复制到本人证明。Worker两manifest126/106文件本人逐项核hash真实一致。PM派工前固定不同literal `pm16-2007-亲验-7d605982`、新DB-key与input/oracle/expected bytes在执行前后均逐hash保持，未从实际响应构造expected。

本人准确命令即上方预先冻结的六参数入口，run-root为执行前不存在的 `.local/credential-delete/pm-run-final`，exit0；正常 `web/build-production.sh` 构建原embedded SPA/Controller，真实Chrome与SQLite运行。25结果/16完整snapshot覆盖Cancel零DELETE/零写、password/private_key无引用单删/原exact-ID bodyless无query DELETE/same-ID单字段report/三个真实safe selector；两个真实Node共同引用目标的原FK拒绝HTTP500 INTERNAL_ERROR/internal error/request_id/无data；真正AFTER DELETE非FK RAISE(ABORT)后完整行/schema零partial，原可见最终确认在移除故障后用户显式retry成功。安装schema逐项恰为原33条每条SQL加唯一预定trigger34，failure完整34保持，remove后原33直接相等。全部15表持续非空，50→49→48→47行只少三个exact credential行；其它每列/BLOB/Node-trust/全部Draft-version-applied/revision/Client-Binding/独立A-B账本水位/Task-snapshot-template/migrations及两启动关闭跨度保持，无排除表。

原始initial恰5次DELETE（200,200,500,500,200），reopen0mutation。相同DB/key的新Controller与新browser实际列出两个幸存ID、三个safe selector显式选private_key幸存项，原安全editor替换username/secret为空；15个预写实际创建/NodeEdit/Clone/管理安装/A控件在Cancel/成功/两失败后等于预先oracle。Task与typed trust及迟到/unknown互斥由本人独立组件核交互，不称新SSH/Core。原polling开启，两次启动共6条真实NODE_POLL_SCHEDULE connection-refused诊断单列，独立0写另由全部完整前后snapshot证明，不推生产polling不能写。

本人web cwd八组准确command/log/hash在 `.local/credential-delete/pm-focused/results.json`，均exit0：`node tests/CredentialDelete.component.test.mjs`、`node tests/NodesPage.component.test.mjs`、`node tests/NodeEdit.component.test.mjs`（含Clone/原REST）、`node tests/CredentialEdit.component.test.mjs`、`node tests/NodeTrafficPanel.component.test.mjs`、`node tests/NodeResetPanel.component.test.mjs`、`node tests/PolicyEntryPage.component.test.mjs`、`npm run typecheck`。已核实际DELETE/Save settle前exactID/source双向锁、API A→B→A/目标/显式重读/Cancel/unmount迟到隔离、pending/failed旧safe选择不可Save、失败明确恢复/unknown不重放、saved与list失败分列、同API重读保幸存Clone确认/receipt/error但已删选择才失效。原typed信任candidate/旧endpoint-version/管理安装输入/接受Task原ID-Node/独立A保持。原#2005/#2001/#2003按未改provider复用，不重跑旧SSH/Core/缓存矩阵；normalbuild仅原Vite chunk-size提示，无本题未完成产品债。

PM原始材料 `.local/credential-delete/pm-run-final/` 全部HTTP/真实safe reads/controls/screenshot/fullsqlite_master与每行列/accurate cmds-pids-exits/build/cleanup保留，完整独立复核 `review/pm-evidence-audit.json`；结论与生命周期收口依据 `review/acceptance.md`。summary SHA256 `8937803d05e8615167cd2af85e44bf9a3f237799bd186bcb9b49fccfc609cfd9`、normalbinary `90a869b7393297adbc5ea1adeee643522991e349b11e4d33838ee4f4613ffbf5`，126份必要PM证明manifest `pm-proof-material-sha256.json` SHA256 `04e44bd9f38afbab7e481551fb0fd77c61054227b9d9aef051be669afa892c72`。两个Controller PID2627094/2627285正常exit0/browser-context全关，cleanup与本人实际/proc不存在相符；raw/key/DB0600、binary0700。

产品实际16/17 Worker最大路径、PM全部13适用current/catalog同 [唯一 PR #2008](https://github.com/wcyws/xui/pull/2008)。catalog本人独立审计534身份、C29-F02九格+C02-F75 caller一格、两完整MD含Paths/task镜像/其它532rawMD和CSVrows；951原rawedges保持，唯一新C29-F02→C02-F75、原F71不重复；STATUS当前协调/协作保全两节原bytes保持。所有current原位替换本题删除缺口/旧活动安排，#2005/2001/2003/1817原证明入口与边界保持。无Go/common/schema/deps/业务代码删除、新pool失效、自动解绑/删Node/级联/远端动作或通用dialog框架。

PM按原授权独立merge、关闭2007/同步永久5、验收Worker最新自然final/completed/error=null并accepted/精确archive，必要材料一次stable保全与clean detached树Git正常回收；精确最终事实只在 #2007/原消息箱及 `review/acceptance.md` 记实际发生，不预写未来终态或另开文档PR。全部收口后PM delivered/立即自然final，clean assigned/已合branch/必要材料留Supervisor最终收口，不向Supervisor请求产品终验。Zcode删除/凭据/相关consumer状态内聚不合准入、无划算独立旁包，五labels此前本人fresh空，不造活/等292；结束再核变化，paused0及旧accepted/1498/全部指定保全保持，本任不新增其它目标。
