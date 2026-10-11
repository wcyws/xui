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

待唯一正式 Worker 实际启动并交固定成果后填本人实现/实读/测试/source/限制与版本；当前未交付。

## PM 独立验收与交付

待 PM 独立审查/本人新 literal/fresh DB-key 亲验完成后记录实际结果与材料映射；当前未验收、未合并、未 delivered。
