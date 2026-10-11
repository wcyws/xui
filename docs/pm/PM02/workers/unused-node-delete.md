# 正常 Nodes 删除未投入使用的空 Node #2009

## 当前任务与版本

唯一能力 [#2009](https://github.com/wcyws/xui/issues/2009)，integrating `PM02-2009` 直属稳定 `SUPERVISOR`，永久 [#38](https://github.com/wcyws/xui/issues/38)，相关 Web [#5](https://github.com/wcyws/xui/issues/5)。PM assigned `/work/xui/.worktrees/pm02-unused-node-delete`、唯一 branch `codex/pm02-unused-node-delete`，基线 `2628d9ff11a44e43aecfb8bb585cb9053283316d`。本合同由 PM 先冻结并提交推送，再创建唯一正式 detached `WORKER-PM02-2009`；冻结d6ca09be后已创建唯一Worker thread `01a12a22-ade1-7353-9628-ecba5b3c2fa4`、首turn `01a12a22-aec5-7412-9593-9b388f641893`，实际Sol/max never/full、detached冻结HEAD，产品尚未交付。原自动推进授权、paused0 保持，普通 checkpoint 不是审批。

原始指派 `/work/xui/.local/supervisor-unused-node-delete-20261011/assignment.md` SHA256 `4e17e61227d637f906dd20d0b9643178ea50143fda4a3a37acadbe8bd022b7b5`，同目录 `scope.json`、`intake.json`、`cycle-publication.md` 全文适用；[本任公开周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6107126163)。本页是本结果唯一行为/交付合同，精确路径与 catalog 权限以 scope 为准。

Worker 使用 `gpt-6.1-sol/max`、never/full。相对 Worker 默认 high，本题同原 tx 八表保护和同页七个 consumer 的真实 settle/迟到隔离需要同时判断，PM 选择允许的 max；普通 SQL、组件和证明实现仍由 Worker 自主。一个内聚结果，不按 Function 拆任务，不使用辅助 agent。

## 执行顺序与完成条件

1. 首 turn 核本人非空 thread/turn、native 与本人 rollout turn_context 的实际 model/effort/never/full、自有 capi HOME/CODEX_HOME/auth/config owner-mode、所属 socket 实际 target/daemon/sudo、detached assigned/冻结 HEAD，以及 global/cwd archived/unarchived sourceKinds appServer/cli/vscode/exec 全分页。读四指派原件→assigned `docs/README.md` 唯一链→USER_REQUIREMENTS/完整 DELIVERY→PM_INDEX→PM02 本页与 current、适用 PM16 PLAN/WEB/Reference、PRODUCT/ARCHITECTURE/API/纵向链。七 Function 完整 MD/CSV与本页指定实际 provider/consumer 全文实读；只补变化，不递归全历史，不查上级控制链。向自己的 PM 普通 status 报来源理解、实际版本、旧证据边界、剩余写者与下一原授权。
2. 本人读下方两 Reference，记录实际 clean head/文件 hash/采用拒绝边界。完成产品/最小必要验证，首个真实集成证据 checkpoint 给 PM；PM 继续原授权，不等待产品审批。运行材料属于本结果，按下方随交合同开发和亲跑。
3. 交回固定提交、全链自查、实际命令/原 raw/限制、最新可运行正常生产材料，更新本页“Worker 执行与交付”段。唯一产品 PR 由 PM 集成、独立亲验、写适用 current/catalog 后管理和合并。Worker 用 delivered、自然 final/completed/error=null 返回，不自行 accept/archive 或联系旧 PM。
4. PM 完整审 fixed/provider/source/input 断言，用派工前独立输入亲跑关键路径；缺材料先返原未 accepted Worker。产品、全部适用文档、merge/关闭2009/同步38与5、Worker 自然终态/accepted/精确archive/Git必要资源闭合后 PM 才 delivered 并立即自然 final。PM clean assigned/已合 branch/必要材料留 Supervisor 收口。

## 完整产品行为

正常 `/nodes` 从本 API source 成功读取的持久七字段摘要选一个已有 exact Node ID，最终确认显示 ID、alias、host、SSH port，说明仅删除未投入使用的中心记录。后端判断是否可删，页面不凭本地状态宣称可删。取消零 DELETE；一次最终确认只发一次。ID 不 trim、不重建、不用 alias/create 表单替代，不新增 preview/依赖扫描 API或 batch。

新增 bodyless/noquery `DELETE /api/v1/nodes/{id}`；Web `encodeURIComponent(exactID)`，Go 仅 native `PathValue`。新增 NodeDeleter 接 C03-F03，注入同 DB 的既有 NodeRepo/transactor，调用一次附属 C01-F09 的受限方法（例如 `DeleteUnused`）。一原 tx 内读目标是否存在、确认八表不存在该 `node_id` 任何行、执行唯一 Node DELETE并确定 commit，不能先独立 read 再调原自开 tx `Delete`。保持现 context/错误 cause，无新事务框架/DB/依赖注册机制。原通用 `NodeRepo.Delete`、原测试和 schema 保持。

八表精确为 `node_drafts`、`node_revisions`、`node_client_bindings`、`node_ssh_host_keys`、`node_snapshots`、`node_quota_policies`、`client_contribution_watermarks`、`tasks`。任一行都拒绝：空初始化 Draft、disabled/empty-inbound Binding、unconfirmed trust、offline snapshot、zero quota/watermark、历史终态 Task也占用。现 trust/snapshot 的 CASCADE 不能由本入口触发；Draft/Revision/A/watermark/Task 无 NodeFK、Binding RESTRICT 是现事实，不能漏查无FK表。模板/opaque JSON不展开成新 live 关系；全局Client/B/账本/凭据保持。

成功沿原 common Result HTTP200，`data` 恰 `{id: exactID}` 单字段，同 ID，确定 commit 后才返回。缺失404 NOT_FOUND，非幂等 success；占用以现 `CodeConflict`→409 CONFLICT和安全说明；非法 ID沿原 `validNodeText`，缺依赖503。真实 SQL/tx 故障保500 INTERNAL_ERROR/generic原 `internal error`、原 cause/request_id和 writer error，不修改 common映射或泄漏 SQL/凭据。C03-F03完整已使用 Node删除/明确 Draft-Revision级联需求仍属未来，本结果无cascade选项，所有附属行拒绝。

成功删除事实与真实 Node list刷新失败分列。当前源 list pending/failed不能拿旧候选发新 Node操作；成功发起真实list重读，已删 Node 的 management/edit/Clone source/A/traffic目标才失效。幸存目标输入、明确 Clone确认/receipt/error、独立 A-history和凭据状态保持；使用现局部组件/state/props/request-token，不整页remount，不建全局bus/mutex或第二truth cache。

失败保原确认和输入，明确修复后在原控件显式恢复；unknown可能已提交，不能自动重放或声称回滚，显式重读只读。相同 API source+exactNode 双向互斥到真实 settle，包括 NodeEdit Save、管理 SSHTest/HostKey confirm/Bootstrap、Clone源 quota读取/克隆保存、A读取/保存、traffic读取/reset 等会使用该目标或写附属状态的请求。关闭/取消/刷新/target切换/隐藏重开不能提前释放真实在途锁。API A→B→A、target、重读、unmount旧结果不能恢复已删或覆盖新源；同API幸存输入保持。accepted Task保原 ID/Node关联，独立历史仍可读；已缺失目标不能再新发 Node动作。

本入口只删一 Node 行。无自动解绑、Client/credential/附属行删除、远端卸载、新pool失效或自动SSH/Bootstrap/Compile/Push。原 shared manager/polling、Task/Dispatcher/lifecycle保持；原 PollNodeSnapshot先Run失败就返回、只有实际结果才Store。不能关闭 polling取证或声称生产polling不写。guard保证同原 tx内检查/删除，不承诺所有provider/Controller全局工作流串行。

## 实际合同、provider 与 Reference

完整七 Function：C29-F02、C01-F09、C03-F03、C02-F12、C00-F04、C02-F01、C02-F02。读取 `docs/catalog/FUNCTION_CONTRACTS.md` 完整七块及 `active_function_ownership.csv`七行；含现管理、凭据编辑/删除、NodeEdit、Clone和独立 A/traffic/reset，名称/摘要不能替代。原叶子 [C01-F09合同](c01-f09-node-repo-delete-407.md)和 `store/nodes/delete.go`全文维持通用单SQL语义；新方法是同Function受限附属入口。

实际后端：`store/core/transactor.go`、`store/nodes/repository.go`/`delete.go`、domain nodes/create/update、credentials/delete、http credentials/handler与common map/response/error、app/controller与production_polling、http router，以及八关联表当前 migration和真实 consumer。实际 Web：NodesPage/NodeOnboarding/NodeEdit/NodeClone/NodeQuotaEditor/NodeTrafficPanel/NodeResetPanel、CredentialDelete及API onboarding adapter和useAsync。新 service/handler尚缺，原planned调用边不代表生产注册；router真实52→53。既有七字段 list/大写持久Node DTO、原SSH typed trust/Task和safe credential边界保留。

两人各自本人实读 clean1Panel `/work/xui/reference_projects/1panel-20260912` HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923`：`frontend/src/views/terminal/host/index.vue`单目标onBatchDelete/search/button，`frontend/src/components/del-dialog/index.vue`全文，`frontend/src/api/modules/terminal.ts`全文。采用明确单目标、最终确认、pending、成功真刷新；拒绝batch IDs/POST hosts/del、默认root/secret回读或复制通用dialog。

各自本人读 cleanRemnawave `/work/xui/reference_projects/remnawave__backend` HEAD `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `src/modules/nodes/nodes.service.ts`完整deleteNode find→stop queue/event/cache链；其远端生命周期与本题纯中心未使用记录不适用，拒绝移植。只用 `git -c safe.directory=<该单root>`，Reference与global配置不改；PM个人receipt在 `.local/unused-node-delete/personal-reference-read.json`，Worker另写本人receipt，不能借PM hash冒读。

历史有效比较只取原指派所指原比较；fresh Git/GitHub/本地provider另核。#2007/PR2008已合到本题基线，#2001/#2003/#2005/#2007未改provider完整有效证明按版本复用；不重验矩阵、唤醒accepted或把历史哨兵/组件冒称新SSH/Core/cache证明。

## 写权限与单写者

Worker只修改下面最多31路径中的必要项，以及本页“Worker执行与交付”段。PM冻合同后共享任务交给Worker单写，Worker交回后PM写验收段；交替，不并发。必要本地source/input/key/DB/raw/normalbinary写 Worker 自己 `.local/unused-node-delete/`，不加入Git或更改旧证据。

```text
internal/controller/store/nodes/delete_unused.go
internal/controller/store/nodes/delete_unused_test.go
internal/controller/nodes/delete.go
internal/controller/nodes/delete_test.go
internal/controller/httpapi/nodes/delete.go
internal/controller/httpapi/nodes/delete_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
internal/controller/app/controller.go
internal/controller/app/controller_test.go
internal/controller/app/node_delete_integration_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/node-delete.test.ts
web/src/features/nodes/NodeDelete.tsx
web/src/features/nodes/NodeOnboarding.tsx
web/src/features/nodes/NodeEdit.tsx
web/src/features/nodes/NodeClone.tsx
web/src/pages/NodesPage.tsx
web/src/features/traffic/NodeQuotaEditor.tsx
web/src/features/traffic/NodeTrafficPanel.tsx
web/src/features/traffic/NodeResetPanel.tsx
web/tests/NodesPage.component.test.mjs
web/tests/NodeDelete.component.test.mjs
web/tests/NodeEdit.component.test.mjs
web/src/features/nodes/NodeClone.test.tsx
web/tests/NodeTrafficPanel.component.test.mjs
web/tests/NodeResetPanel.component.test.mjs
```

PM单写 scope 指定13文档，包含 PM02 README/旧叶子附属入口、PM16 README/PLAN/WEB/REFERENCE_NOTES、STATUS/ARCHITECTURE/DELIVERY_STAGES、API_COMMANDS与三catalog。PM16当前改为本题PM02 integration，旧2007有效证明保持且旧活动结束；不联系旧accepted PM。

catalog严格最多七行48cells及七完整MD镜像含Paths/Worker task，Implementation paths保持：C29-F02九格，C01-F09/C03-F03各八格，C02-F12十格，C00-F04/C02-F01各六格，C02-F02仅caller；逐字段原scope为准。仅加 C29-F02→C02-F12、去bodyless不消费的 C02-F12→C02-F02，两侧CSV/MD同步；其它951原rawedges、534身份/其它cells、527其它rawMD保持。STATUS“当前协调与工作方式”“协作与保全”逐byte/hash保持。

## Worker 必须随交的运行材料

随本结果交最新可运行的最小正常 production embedded SPA/HTTP/SQLite runner、seed、full snapshot、browser、输入/预先oracle及readme（按实际必要项组织，不为形式另建实验室）。入口接外部 `--repo --input --expected --oracle --key-file --run-root`，pre-execution先核独立oracle与expected，新absent run-root；读取的外部input/oracle/key保持原bytes。Worker自己另用不同literal/freshkey/input亲跑，保原失败raw与最终通过raw、实际normalbinary/key/DB、固定build commit/source hashes、命令/进程/exit/清理/限制。新raw/key/DB0600、binary0700；资源scope只有自己本题.local。

最少适配薄源只按 `/work/xui/.local/role-resources/01a129b5-b5b4-7712-9f96-2b19da0d7cf3/task-evidence/README.md` 与 `RELOCATION.md`→`source/` 入口，本人先完整读所用source，复制最少适用项并记录原/适配hash与作用。旧input/key/DB/normalbinary不改、不借、不重包。旧Worker source-v2仅经其独立stable入口，不按已删除cwd路径借源。Node空目标不能套旧credential seed为每Node初始化Draft/A/snapshot；必须按真实本题输入明确seed。

后端真实八表逐一 guard 集成，包含empty Draft、disabled/empty Binding、unconfirmed trust、offline snapshot、zero A/watermark、历史终态 Task。每例由真实该表行拒绝，不能只stub或只覆盖一个OR。正常网页用真实代表占用反例，不机械八次同UI。相关Go/store-domain-http-router-composition、REST/component/TS、normalbuild验证；覆盖失败cause/request_id、确认恢复、双向真实settle互斥、换源/重读/target/unmount迟到、saved与list失败分离和幸存输入/Task关联。

正常browser关键路径必须可用外部输入跑：原真实 createNode表单创建误建空Node→原exact成功POST NodeID绑定→Cancel零DELETE→最终确认单删/同ID单字段report/真实list；至少empty Draft/zero A真实占用409；原无附属abort目标安装真正 `AFTER DELETE ON nodes ... RAISE(ABORT,...)` 非FK trigger→原confirm DELETE SQL500/all表零partial→明确移除trigger后在原confirm显式恢复；同DB-key新Controller/新browser真实列表已删缺席、幸存管理/edit/Clone/A目标可选。不能通过删除占用行实现成功。

全15基线表须非空，完整schema项/all rows/all columns/BLOB逐项oracle：`schema_migrations`、`ssh_credentials`、`nodes`、`node_ssh_host_keys`、`node_drafts`、`node_revisions`、`clients`、`node_client_bindings`、`node_snapshots`、`tasks`、`templates`、`node_quota_policies`、`client_quota_policies`、`client_traffic_usage`、`client_contribution_watermarks`。只允许指定real Create/Delete的精确Node差量。seed→启动、每一步读/写、trigger完整schema安装/失败/移除、shutdown、同key重启/重读跨度分别核；schema不能exclude或只数table。原polling保持，实际diagnostic与独立写的snapshot结论分列。历史Revision/applied/Task/typedtrust为保全哨兵，不冒称本题SSH/Core/pool/Compile/Push。

## PM 派工前独立输入与亲验

PM已在创建Worker之前独立编写不同literal `pm02-2009-personal-4b92d713`、fresh secret.key、input.json、expected.json与oracle.py，原件位于 assigned `.local/unused-node-delete/pm-proof/`，`pre-dispatch-sha256.json`固化时间边界/hash。其预先期望规定realPOST的NodeID只绑定一次、单字段报告/409/404/原500、全15非空表完整保全、33→34唯一AFTER trigger→原33schema，以及只有realCreate/exact两个Delete差量。Worker材料必须支持这些输入字段；需要最小形状澄清先交PM，不将产品观察倒写expected。

PM亲自完整读最新fixed/provider/source/输入断言，再在自己新run-root、DB/key、normalbinary运行外部预先输入；允许复用Worker可运行入口，独立性来自预先输入/判断/亲跑。不使用Worker的旧key/DB/输入/已知输出，不以PASS文本或测试名代替。材料缺失返原未accepted Worker，必要修正在同一原合同与会话，不先accept再另开证明任务。

## 基线 schema 事实修订 v2

原冻结 `d6ca09be` 的十五表清单与PM预先expected/oracle误写了 `global_clients`、`client_traffic_policies`；派工前基线实际名称为 `clients`、`client_quota_policies`，直接依据 clients migration:31、traffic migration:44、app/migrations_test.go:138与获准stable snapshot.py:30。本修订只改该既有事实及直接派生oracle，不改migration、创建兼容表、忽略表或放宽完整schema比较，八guard/产品目标/scope不变。

保留原冻结commit及 `.local/unused-node-delete/pm-proof/original-d6ca09be/` 的错误expected/oracle/pre-dispatch哈希；当前corrected expected/oracle hash与依据写 `schema-fact-v2-sha256.json`，input/key原bytes相同。该修订依据先存基线schema，不来自运行产品输出；原pre-dispatch记录不冒称已正确。唯一Worker已创建，PM发布本修正版后沿原Worker定向取得/集成回执，产品尚未accept。最新验收读取current corrected expected/oracle并核v2 manifest。

## Worker 执行与交付

已创建上述唯一Worker，尚未交回产品。由该Worker填写本人identity/Reference、固定commit、真实验证和最新运行材料，PM交回后接手本页。

## PM 独立验收与收口

尚未进行产品验收或merge。最终逐项记录真实亲验、唯一PR、Issue/38/5与Worker自然终态/accepted/精确archive/Git资源闭合；全结果达成才完成本任。

Zcode本题危险删除/原子guard/局部state不合准入且无划算独立旁包，fresh五执行labels为空，不造活等292。1498/STATUS指定资源/c002/PM17refs/old-stack/十heads/两历史accepted未确认与旧accepted/paused保持。仅必要本题source/raw/key/DB/normalbinary稳定保一次；旧原件保全，工作树正常no-force回收，不恢复全树ignored/cache/Gitadmin。完整Node级联/远端卸载及其它CRUD是后继，完成本题不追加目标。
