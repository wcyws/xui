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

尚未创建；Worker只在本节记录自己的实际版本/来源/实现、随交材料、准确命令与结果/限制/临时进程终态。产品和全部13current/catalog同唯一PR由PM独立验收合并。Worker完成本人全部工作后delivered并立即自然final；PM核最新自然final/completed/error=null再accepted/精确archive，正常回收clean detached树与Git登记，将本题必要source/input/新DB-key/DB/normalbinary/raw/hash保留。旧accepted/paused/1498/STATUS指定资源/十heads/两历史accepted未确认不reconcile或重发，不查上级控制链。

## PM 独立验收与交付

尚未实现/亲验。PM负责fixed/provider/source-input断言与正常生产亲验、13current/catalog同唯一PR、merge/关闭2007/同步永久5、Worker自然终态与accepted/精确archive及本题Git/必要材料闭合；全部完成才delivered/立即自然final。PMclean assigned/已合branch/必要材料留直属Supervisor收口，产品终验不向Supervisor请求。Zcode删除/凭据/相关consumer状态内聚不合准入，无划算独立旁包，五执行labels本人fresh空（`.local/credential-delete/zcode-intake.json`），不造活/等292。独立新目标留后继。
