# 中央 B 入账范围总览 — #2073

## 唯一结果、授权和职责

合同 v1，2026-10-16。integrating `PM16-2073` 直属稳定 `SUPERVISOR`，任务 [#2073](https://github.com/wcyws/xui/issues/2073)，领域 [#5](https://github.com/wcyws/xui/issues/5)，能力周期 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6215295113)。唯一授权 `/work/xui/.local/supervisor-client-b-overview-20261016/assignment.md`；本文件是本题唯一执行合同。永久 PM16/PM09/PM10 ownership 保持。

正常 Statistics 现中央 B 独立历史面板，对**同一查询、同一份已加载原事件**显示全部双向合计、按原 `client_id` 的双向合计、按原 `node_id` 的双向来源贡献；保留原单 Client 跨 Node 逐事件明细。用户无需逐个 Client 或 Node 心算。按精确 ID 分组，采用原 ID 字符串升序，全部行显示，不设 topN。每事件在每种视图恰计一次，各 Client/Node 分组分别求和均等于全体。

本 Role 用户要求摘要：最短 Web 读侧接续，完整读适用 spec/当前源码/固定 Reference；不重做已 accepted 或旧 writer/Core 矩阵，不联系独立文档 Supervisor。Worker 交产品及可运行材料，PM 先审 spec/diff/provider/输入与断言，再以派工前不同输入、新 DB/key 本人正常生产亲验；完整 current/catalog 同唯一产品 PR，合并及 Worker/必要资源收口后 PM 才 delivered。checkpoint 是纠偏而非审批，有未被实际 gating 的原目标工作即继续。来源为原授权、[USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)、[DELIVERY](../../../core/DELIVERY.md)。

PM assigned `/work/xui/.worktrees/pm16-client-b-overview-2073`，唯一 branch `codex/pm16-client-b-overview-2073`，原基线 `7e8737473e00e7d0e731c9fa6460a4ed1abe6c14`。唯一正式 `WORKER-PM16-2073` 使用 PM 冻结提交分配的 detached `/work/xui/.worktrees/worker-pm16-client-b-overview-2073`，不建第二产品 Issue/branch/PR，不用辅助 agent。初始 `gpt-6.1-sol/high`：已核清 provider、分页及精度，属于有界组件/材料实现，默认足够；PM 为 sol/max，均 never/full、自有 root 环境。真实创建结果、非空 turn/config/持久列表及启动回执留本题 Issue/消息箱和共享 PM 材料，不把计划当 Active。

## 启动与完整适用来源

assigned `docs/README.md` 唯一链 → 完整 USER_REQUIREMENTS、DELIVERY 适用正文 → 本任务作为 Worker route。PM route 为 PM_INDEX/PM16 README。通信取 CODEX_ROLE_WORKFLOW 的连接、回执与报告；管理者另取管理操作，创建/收口各取对应动作；Git 动作前读 GITHUB。模型、生命周期、并发和权限只取 current。

完整读取 PRODUCT 的产品定义/Controller 交付/P0/两层流量/清零/非目标/不可违反边界；ARCHITECTURE 总体、中央 B 正入账历史与依赖方向；PM16 README/WEB/PLAN 当前 Statistics 完整语义，PM09/PM10 README 中央 B 章节。原 [#2071 合同](../../PM10/workers/client-b-history.md)只展开 F11 同 tx、provider/API、正常面板、Reference/证明边界，不重载旧验收流水。catalog README 后读 C29-F11/C28-F03 完整 CSV/MD 同文合同及直接 C23-F05、C02-F01 历史入口字段/调用边。

真实链：`traffic/client_contribution_history.go` → `store/traffic/client_contribution_history.go` → `dashboard/client_traffic_history.go` → `httpapi/dashboard/client_traffic_history.go`；`app/controller.go` 注入、`httpapi/router.go` route；Web 原 `getClientTrafficHistory`/DTO/精确 decoder → StatisticsPage → ClientTrafficHistory。每页本已含全部 Client/Node 事件，当前组件仅本地筛单 Client；本题不需新后端。原 source/parse/GET 错误行为保持，不改 wire。

## 完整行为合同

1. 独立 B 面板始终挂载，不依赖当前 Node 列表成功/非空/选择，不查 Client/Node/Binding 目录。原 UTC `[from,to)`、limit 默认 200/显式 1..500、固定 event 上界/opaque cursor、手动继续加载和重读保持，无自动无限拉尽。
2. 有非空事件就直接呈现全体、Client 分组、来源 Node 分组三种视图，无需先选 Client。每行保精确原 ID/上传/下载 B；原 Client 选择仅过滤原明细，续页保选择，后页新 Client/Node 自然纳入分组。选择不请求 HTTP/SSH/Task、不写入。
3. 两方向全程 decimal string/BigInt，求和、排序以外的字节展示均不经 Number。单事件单方向真实 0 保留。组顺序按精确 ID 字符串升序，不依赖当前名称/身份/Binding；历史身份缺失或解绑不裁数据，不猜已删除/用户名。
4. 有 cursor、正在续页或续页失败时，三种视图及原明细均明确是**已加载小计、未读完**。只在真实耗尽后称**本范围、本次记录上界内全部已记录中央 B 入账合计/分组**。显示原完整范围、事件数/首尾接收时间、页 read_at、history_migration_at 与页覆盖；不以 ID 行数称人数。成功空单独说明此范围无已记录正新增，不说真实零流量，也不造零组。
5. 来源 Node 分组仅表示这些中央 B 入账的来源贡献，不是 Node A、接口总流量、服务商账单或 Node 实际发生期。仅求真实已入账 delta，不从 raw/lifetime/cycle 推 delta，不复制当前 Binding 的 B。接收范围不等于当前 B cycle，不证明未上报已追平、在线/资格/执行/applied。迁移前不回填；migration 秒精度记录不是精确 writer 启用/首笔。
6. 查询/续页失败保持原既定行为：续页保原数据、cursor、选择和显式恢复，三视图继续小计；失败不冒空。重读清旧页和组，取得新上界，每事件仍只计一次。原范围/limit、API 来源含 ABA、重读/续页及卸载迟到隔离保持，旧组不得混入新查询。原 source_updated_at/received_at/read_at/history_migration_at 含义、单 Client 全列明细和 Node/resource/scope/current-mode 面板保持。
7. 无新 HTTP/SSH/Task/写入、timer/cache/采集/service。无 backend/schema/迁移/writer/F11/F12/NodeCore/Apply/reset/当前 getter/其它面板/依赖变更；不新增筛选平台、排行榜、通用聚合框架。无业务删除授权；普通必要实现替换按用户边界判断，原业务流程保留。

完整人数/专属连接及 F07 缺来源、calendar/reset 轨迹、当前全局同步/执行/applied 仍由原 PM09/PM10/PM16 后继，不宣称完整 C28-F03/C29-F11 或全部 Statistics。本题无获准未完成债。Zcode none：没有划算的独立机械包。

## 精确路径与单写者

Worker 单写产品及运行材料，只允许：

- `web/src/features/statistics/ClientTrafficHistory.tsx`
- `web/tests/ClientTrafficHistory.component.test.mjs`
- `web/tests/StatisticsPage.component.test.mjs`（仅必要保持集成）
- `web/src/api/client-traffic-history.test.ts`（仅必要 GET/精度证明，wire 不改）
- `tools/verification/client-b-overview.py`
- `tools/verification/client-b-overview.browser.mjs`
- `tools/verification/client-b-overview.example.json`

PM 单写本合同、PM16 README/WEB/PLAN 的本题 Statistics/路由；PM09/PM10 README 的 B consumer/总览与剩余；STATUS 对应能力/流量剩余、ARCHITECTURE 对应中央 B consumer、DELIVERY_STAGES 对应纵向链；catalog CSV/MD 逐字段同文：C29-F11 的 input/output/responsibility/state_contract/debug_event/test/paths/active_worker_task；C28-F03/C23-F05 仅 output/responsibility/state_contract/test/active_worker_task 的下游分组事实/剩余表述；module map 仅三 PM outcome 对应句。原 #2071 合同不改写。永久 owner/ID/points/owned_paths、signature/input/errors/calls（provider）、active_call_edges 不变；API_COMMANDS 无 wire 变化不改。

缺必要路径先带实际依赖/最小原因报 PM，经原授权链追加，不能自行扩范围。共享冲突键为该组件/测试、C29-F11/C28-F03/C23-F05 限定字段、三 PM 对应 outcome/README/core B 段，由本 PM 独占协调。

共享 `/work/xui/.local/client-b-overview/pm/` 归 PM，`worker/` 归 Worker；各自树 `.local` 可用，必要原件留共享。旧材料只读保原件，不复用旧 DB/key 冒独立亲验。VM `10.1.2.22` 本题由 PM 统一持有写权，Worker 仅在本次实现/首跑窗口使用隔离目录/准确 PID/端口；交清后 PM 独立跑，禁止同时写。root 受限 profile `/work/xui/.local/user-resources/node-test-vm-20261012.json` 只在进程内读取，不回显秘密。保护旧 service/binary/config/指定资源，共享根永不回收；Docker `10.1.2.3` 不需写。

## PM 派工前独立输入与 oracle

已保存共享 `pm/preselected-input.json`、`preselected-oracle.json`、`preselected-sha256.json`。input SHA256 `753f6b62971a945b408215ff0561f4dd952ae54d59827a8520aca46bd100e053`；oracle `35b4f9e0cd9766877a5994396c8218f5fb235a84ea54c3b1bd214470351e28ca`。Gannet/Harrier 两 Node key/alias 与两个 `bd16000…2073` Client ID、初始/advance/后页新 Client/reread 正新增已固定；正常创建 Node 的实际 ID 通过创建结果映射原 index，不按名称 join。

首上界五事件全体上传 `9007199254758746`、下载 `9007199254761035` B；新上界六事件为 `9007199254758949` / `9007199254761058` B。每 Client/Node、各事件 delta/source_updated_at 已逐项预存 oracle，包含 >JS 安全整数、单方向 0、后页新 Client/Node、旧来源时间。每个已加载 prefix 另按实际 HTTP 原事件独立算术核三视图。新库 `pm/independent-db/controller.db` 派工前不存在；新 `pm/independent-key/controller.key` 已生成 0600、不输出；HTTP19483、SSH20483/20484。Worker 使用不同字面输入/新 DB-key/端口，不消费 PM 私有运行库；参数化材料接受相同公开 layout，不按产品输出反填预期。

## 随交材料与最小完成证据

Worker 交参数化 Python/browser/example，明确 input/out/new DB/key/profile/binary/port/SSH ports/Chrome/playwright-module、命令、实际结果和限制。优先只读 import 原 client-traffic-history/node-history helpers，不能调用旧 full runner 重做 writer/reset/Core 矩阵。输入布局含两 Node 的 initial/advance、Node0 reread、后页 Client；无需旧 rollback/reset/zero_client 场景。Node CounterRepo fixture 可声明精确累计量，但不是实际用户网络测量；中央事件必须由正常 Controller/default30s poll/认证 SSH→CLI→Agent→原 F11 真实产生，不能 seed 中央 history 或拿数组/DOM 文本冒产品证明。无需删除任何业务身份，可令历史第二 ID 无当前目录记录证明不裁历史。

最小关键路径：

1. 两 Node/两 Client、若干真实正新增和大整数/单方向 0，保存 raw/DB/HTTP 来源对应；limit1 正常 embedded SPA 验部分页三种小计，真实 cursor 后页新组，耗尽后三组与 HTTP 原事件独立算术完全一致，原所选 Client 跨 Node 全列明细保持。本地选择不发新请求，Node 选择为空仍可 B 查询。
2. 一次真实读 SQL 失败/恢复：保原页/组/cursor/选择、明示未完，显式重试成功。不新增失败穷举。通过原生产 poll 新增 reread 事件，旧固定上界不混新事件，显式重读取新上界、清旧组、读完无双计。
3. 同 DB/key 新正常 Controller/browser 回读同一事件/时间/精确三组合计。读取窗口前后用已有完整 schema/所有表/列/行/BLOB 快照及远端命令日志核只读，原后台轮询/资格失败另列；不要将停后台零写冒正常生产无后台。
4. 组件最小行为证明新增三种分组、精度、后页发现/完整性、失败恢复、重读及原来源隔离；原 Statistics 必要回归、TypeScript、正常嵌入 build。wire 未改不重跑全 Go/provider/Core/Apply/reset 历史矩阵，不全仓 lint/test。

首次取得真实集成证据 Worker 报 checkpoint 后继续。每完成可验证阶段小步提交；失败原件/实际命令与退出码、输入/hash/源/binary、DB/browser/raw、VM准确资源与旧服务保全留共享 worker。交付时提交允许路径全部变更及可运行材料，并交回本题进程/目录/端口/VM写权。材料遗漏由原未 accepted Worker 返修，PM 不代开发随交证明。

PM 检查本合同/spec、全 diff、真实 provider/consumer 和脚本输入/断言后，亲自用预选新输入/DB-key 正常生产跑上述最短路径，完成相关 current/catalog 原位整理与全文核对。唯一产品 PR 合并/Issue 关闭、Worker accepted/原生归档与必要资源收口分别取证，然后 PM delivered。自然 final/归档 pending 准确分列，不把 Ready/准备当交付。

消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；Worker `WORKER-PM16-2073` → `PM16-2073` → `SUPERVISOR`。普通实现/环境自行解决，关键业务/路径冲突按原链 blocked/decision；普通 checkpoint 不挡工作。

## 实际实现材料与 PM 独立验收

Worker 固定 `8ffde9255cc8ec24315ed9ec409a84e3cae32578`，完整五路径 diff/manifest、真实命令/失败原件、Reference 与首跑证据在共享 `worker/delivery.md`。其产品 `f56ee97b`、材料 `2f45c8b6`、来源补块 `8ffde925` 分别集成为 PM `07661f34`、`9b21c5b8`、`58d26c34`；PM 自己维护授权 current/catalog。原 provider/API/DTO/StatisticsPage、writer/Core/Apply/reset 均未改，不新增调用边或身份删除。

PM 完整审 spec、固定 Reference/真实 provider-consumer、产品 diff 和 Python/browser/helper 的输入/断言后，亲跑共享 `pm/independent-command.txt`。派工前 input/oracle/hash 原 bytes 不变，新 DB/key 与 Worker 独立；测试产品 head `9b21c5b8` 的正常 `bash web/build-production.sh` 产物 SHA256 `905916bf2b80d5edc228d7eae7b7288ea2071f5ed4d489e3df701031c6e27a3c`。正常完整运行时 head `f8ecac8f` 只多 current 文档；最后 `58d26c34` 仅补来源材料块，PM 对保留的六事件 raw/DB/HTTP 原件实际执行该块通过，未冒最终 full runner 重跑或重建未变产品。

PM 正常原 default30s Controller→认证 SSH→CLI/隔离 Agent→F11 产生首上界五事件：全体上传 `9007199254758746`、下载 `9007199254761035` B。浏览器首 limit1 固定上界后，原 poll 新增第六事件；旧 cursor 仍恰五笔，显式重读清旧页/组/选择后恰六笔、无重复，上传 `9007199254758949`、下载 `9007199254761058` B。每 Client/每来源 Node 的精确值均与派工前 oracle、原 HTTP 和实际 SQLite 相符。PM 另独立复核 live/failure/reopen 的 11/7/6 个已加载 prefix、全部原明细列、12 份原 raw 的累计来源/旧行时间；大整数、单方向 0、后页新组/ID 升序及分组求和等于全体保持。第二历史 Client 无当前身份行、旧 getter404，历史仍显示，无删除或目录过滤。

正常 embedded SPA 在 Node 未选择时直接显示三视图；Client 本地选择零新请求。真实 SQLite 读失败返回一次安全500/INTERNAL_ERROR/request_id且无data，原页/组/cursor/选择与未读完小计保留，恢复后显式重试成功。新 Controller 和新 browser 用同 DB/key 回读同一六事件/来源与接收时间/migration记录及三组值。两个有界读取窗口的完整 schema、全部22表/列/行/BLOB 与远端命令记录分别相等；正常 polling 仍配置，窗口未跨 tick，其它真实后台接收/F12缺政策或缺当前身份失败在原日志/raw独立分类，不当成纯读、当前资格或执行证明。截图已由 PM 实际查看。

原件 `pm/independent-run-1/`、`independent-command.json`、`independent-verification.json`、`final-material-verification.json` 可独立回看。组件（含原精确 GET decoder/来源隔离）、Statistics 基本回归与正常 TypeScript/Vite/嵌入构建均 exit0，记录在 `local-verification.json`；wire未变不重跑旧Go/writer/Core/reset矩阵。PM 一次性来源块探针最初漏绑 `helpers.save`，在保存前 NameError 即停；补正确命名空间后同原件通过，失败与更正保存在 `final-material-probe-attempts.json`，无产品/VM改动。

本题 Worker、PM 各四个 Controller 全部 exit0，两次各两 Agent/SSHD 已停，HTTP19483/19485 与 SSH20483–20486 释放；两精确 tmpfs 已卸载并保留 archive，仅移除各自空 mountpoint。旧 VM service/binary/config/MainPID 前后完全相同，准确事实取 `pm/final-resource-return.json`。新 DB/key、全部必要 raw/browser/输入/命令/运行 binary 原件留共享；Worker accepted/自然final/原生归档与干净树回收、唯一 PR merge/任务关闭分别取原 Issue/消息箱，不在产品文档预写未来终态。

限制保持：声明的 Node CounterRepo fixture 不是实际用户网络字节；中央接收范围不冒 Node 发生期/Node A/接口或服务商账单、当前cycle、未上报追平或当前执行，ID组不冒人数。人数/专属连接、calendar/reset轨迹和当前全局执行仍后继，本题无获准未完成债。
