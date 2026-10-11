# Clients 中心当前 B 与节点最近持久观察 #2016

## 任务与冻结版本

 integrating PM `PM10-2016` 的唯一任务是 [#2016](https://github.com/wcyws/xui/issues/2016)，永久领域 [#715](https://github.com/wcyws/xui/issues/715)，相关 #5/#805/#38/#17。唯一上级为 `SUPERVISOR`（thread `01a12b0d-36cb-7281-aa46-9951845a6d86`）；高层授权只取只读 `/work/xui/.local/supervisor-client-observation-20261011/assignment.md` 与[公开冻结](https://github.com/wcyws/xui/issues/1403#issuecomment-6109422721)。本文件是 PM 按实际 provider 冻结的一个完整 Worker 结果，版本 v1，2026-10-11。普通技术与产品合并已授权，checkpoint 用于边界/证据传递。

PM assigned `/work/xui/.worktrees/pm10-client-observation`，唯一产品 branch `codex/pm10-client-observation`，基线 `11b33d6e8d8ee424272569c2125bcff9df32d54f`。一个正式 Worker `WORKER-PM10-2016` 使用 `/work/xui/.worktrees/worker-pm10-client-observation-2016` 的 detached HEAD 交 commit；不建另一产品 branch/PR，不使用辅助 agent。PM 独立验收、同一 PR 集成产品与授权 current/catalog，永久 ownership 保持。

## 一个可验收结果

正常 `/clients` 已读的实际 Client 下增加独立的 `Client B observation` 区域。初次及用户 `Refresh B observation` 读取中心本次全局 B，以及每个当前 Binding（包括 disabled）节点最近持久完整观察中的该 Client B。分别显示中心判定/读取时刻、原 Node `observed_at`、原 Controller `received_at`、本次 Node 持久读时间和已知相同/不同/未知。空 Binding 是真实空列表，缺策略/观察/可用确认/精确 Client 是未知。

同一 DB/key 新 Controller 进程与新浏览器仍读原事实。值相同或不同只比较此次中心与那次历史观察；页面明确历史观察不能确认现在在线或当前同步/执行。Client 身份、Binding、B 编辑、reset、静态导出和原 `/traffic` 账本及输入保持。账本仍含全部历史解绑贡献及 null/零原义。

交付包含产品实现、相关必要测试、可重跑正常生产材料、完整来源/hash/命令/实际结果与限制。仅 UI、局部 fixture、测试 PASS 文本或 commit 不满足结果。

## 已核来源与真实调用链

Worker 按 `docs/README.md` → `USER_REQUIREMENTS` → 完整 `DELIVERY` → Worker route 读取职责、通信、生命周期与适用 GITHUB；本任务替代旧未完包。相关业务直读 PRODUCT 的 A/B 与保存/执行边界、ARCHITECTURE 的同库组合、PM10/PM09/PM16 的本能力正文及完整 C23-F05/C02-F40/C29-F08/C09-F07/C23-F12/C03-F04/C00-F04/C02-F01。CSV/MD同文只读一次，路径名不代替合同。旧 #2011/#2009 已 accepted，保留资源，只从已交源码/文档取得有效依赖。

实际依赖：

| 来源 | 本题消费及边界 |
| --- | --- |
| `traffic/client_nodes.go` / C09-F07 | `ListClientNodes` 先真实身份/完整 Binding，再原 ledger；返回 provider NodeID 顺序及 disabled。历史无 Binding 水位不进入本题节点集合。 |
| `traffic/client_eligibility.go` / C23-F12 | 原纯 `GetClientEligibility(ctx,id,now)`，政策与周期账本；disabled 优先、到期 `now >= expiry` 拒绝、额度 0 耗尽、缺 usage 取原 0。缺策略 NotFound，仅消费者映射未知，不改 getter/sync。 |
| `nodes/get.go` / C03-F04 | 原 `GetNodeDetail`：真实 Node、同 DB 最近完整观察安全投影及真实 `ReadAt`，不 SSH/写入。 |
| `telemetry/observation_view.go` / `saved_observation.go` | 原持久 reader→原 parser→原目标校验→安全投影；缺观察 nil，真实 DB/五段解析/目标错配返回原错误，畸形可缺确认由原 parser 独立变为不可用。 |
| `internal/node/agent/runtime_confirmation.go` | 可用确认的 `limits.client_eligibilities` 是 Node 当时最近收到的全局 B 字段。`decisions` 属 Node A/入站/本地到期执行，不能替代全局 B。 |
| `app/controller.go` / `httpapi/router.go` | 同 caller DB/原 repos/原纯 getter/原安全 Node reader 注入附属 service，新增一个真实 GET；constructor 不产生业务调用。 |
| `ClientsPage` / `ClientTrafficPanel` / REST provider | 新区独立挂在已读 Client，复用正常 Result/error/token 风格；原 `/traffic` 的 lossless 整数 wire 不改。 |

Reference 只取 `reference_projects/xboard-20260912-4f48e61` clean head `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Models/User.php:145–174`、`app/Services/ServerService.php:85–112`。中心可用条件与节点关联集合分开；其商业 plan/group、通信拓扑及到期边界不替换 XUI 原合同。

PM 派前独立原件为 assigned `.local/client-observation-pm/oracle-v1.json`（SHA256 `2df431a68539a16a5cc3d704ed17d402baf5cf04c89ec6445d99f870db30d2cc`）。`provider-probe/main.go` 与 `provider-probe-p3.json` 实测原 repos/getters/BuildController Services/Node HTTP GET：精确双 Binding、disabled、历史 unbound 7/11、allow/disabled/缺策略、原畸形确认不可用、错目标错误及全部 16 表/schema/列值/BLOB 纯读一致，exit 0。该探针的确认是明确标记的存储关联 fixture，不能作为真实 positive runtime；前两次一次性探针命令/依赖失败原件保留，修复后才依赖 p3。旧静态导出证明 DB 早于 #2011，没有 node_observations，不可拼造正向原始观察。

## 冻结 service 与 wire

附属 C23-F05：`NewClientObservationReader(EligibilityNodeReader, ClientEligibilityReader, NodeObservationReader)` → `GetClientObservation(context.Context, string) (ClientObservation, error)`。前两个复用现有窄接口；第三个只包含原 `GetNodeDetail(context.Context,string) (nodes.SavedNodeDetail,error)`，traffic 不导入 telemetry，不复制 parser/provider。普通代码结构、私有 helper 由 Worker 选择最短实现。

顺序为当前 Binding/身份→一次中心纯资格判定→每个当前 Node 一次原安全持久 detail。中心显式 `now := time.Now().UTC()` 是原 getter 的判定时间和 `center_b.read_at`；Node `read_at` 原样取实际 detail。独立读取不声称全局原子 snapshot。任何真实依赖错误返回零结果和原 cause，无 partial success。仅身份已核之后，中心 getter 的缺政策 NotFound 映射为中心未知并继续节点读。

附属 C02-F40：`HandleGetClientObservation`，bodyless `GET /api/v1/clients/{id}/observation`，唯一目标是原 native PathValue，GET 不调用同步或 Node 命令。common envelope 和 request_id；成功 200，缺 Client 404，空目标 400，缺依赖 503，真实读取/解析/错目标等原 common 500，failure 无 data/cause 保留。响应与 REST fetch 均 `no-store`。稳定安全事件 `API_TRAFFIC_CLIENT_OBSERVATION_GET` 只记原风格 client_id/操作。

完整 JSON data：

```json
{
  "client_id": "exact-client-id",
  "center_b": {
    "value": {"eligible": true, "reason": "", "expires_at": null},
    "unknown_reason": null,
    "read_at": "2026-10-11T13:00:00.123456789Z"
  },
  "nodes": [{
    "node_id": "exact-node-id",
    "node_alias": "Saved alias",
    "binding_enabled": false,
    "value": {"eligible": false, "reason": "disabled", "expires_at": null},
    "unknown_reason": null,
    "observed_at": "2026-10-10T12:00:00.000000004Z",
    "received_at": "2026-10-10T12:00:02.000000006Z",
    "read_at": "2026-10-11T13:00:00.123456999Z",
    "comparison": "different"
  }]
}
```

字段必含，不以省略/0/false 代替未知。`value` 类型为 `{eligible:boolean, reason:""|"disabled"|"expired"|"quota_exhausted", expires_at:UTC RFC3339Nano|null}|null`；非空 value 的 true 对应空 reason，false 对应原拒绝原因。已知 null expiry 是无到期；null value 才是未知。

`center_b.unknown_reason` 仅 `null|"client_policy_missing"`。每个 Node 的 `unknown_reason` 为 `null|"observation_missing"|"confirmation_missing"|"confirmation_unavailable"|"no_live_window"|"window_invalid"|"limits_unconfirmed"|"client_missing"`：缺完整观察用第一个；缺扩展用第二个；段失败/畸形或无可用 value/limits 用第三个；有效 confirmed=false 保原安全 reason；可用 confirmed=true 的 limits 中无精确 Client 用最后一个。只有 unknown 时非 null。

`received_at` 在完整观察存在时取原接收时间，否则 null。`observed_at` 只有安全确认提供原非零观察时间时保留，即使 confirmed=false；缺/畸形确认是 null。Node `read_at` 始终为本次原 detail 的真实读时间。全部时间 UTC RFC3339Nano 字符串，保纳秒，不由浏览器 Date 重造。

已知 Node B 只消费 section 无错误、confirmed=true、明确 limits 中精确 Client 的三字段；实际链确保 Node/观察/确认精确关联当前 Binding.NodeID，错配不借其它节点/Client 值。Node Binding.Enabled 仅独立展示，不更改历史 B。可用确认不是现在执行保证。`comparison` 为 `same|different|unknown`：两 value 都已知时比较 eligible、reason、nullable expiry 的精确 instant（三项全同才 same）；任一未知为 unknown。不能从账本/旧回执/running_config 或中心 true 补出值。

data 只公开目标 Client ID、当前 Node ID/alias/Binding.enabled、以上 B/时间/比较及固定未知原因；不输出其他 Client、raw、boot ID、凭据、stderr、配置/证书/二进制路径或 Node A/入站执行解释。

## Clients 消费

`ApiClient.getClientObservation(clientId)` 使用上述 DTO/正常 Result；production REST 校验目标关联、必含字段/空值/枚举与原时间格式，保 backend code/request_id 与 network/invalid_response。新 mock/unavailable 方法明确 unavailable，保旧 fallback。

新 `ClientObservationPanel` 首次/显式 Refresh 一次 GET；加载、真实空、成功未知和真实错误分开，错误不保旧成功值冒充本次。刷新/Client/API 变更/卸载使旧请求失效；延迟响应不得发布旧目标，包括 A→B→A。新区域不更改父级身份/Binding/B/reset/导出输入，不新增自动刷新、poll、重试、同步按钮或新缓存。展示字段含原字符串时间、known allow/deny 与 reason/expiry、disabled Binding 独立标识和 comparison；简短提示清楚说明历史观察不能确认当前同步/执行。

## 单写范围与交付材料

Worker 仅写以下产品路径，任务文件仅下面 `Worker 实现与运行证据` 节；PM 保持其它合同/验收正文单写：

```text
internal/controller/traffic/client_observation.go
internal/controller/traffic/client_observation_test.go
internal/controller/httpapi/traffic/client_observation.go
internal/controller/httpapi/traffic/client_observation_test.go
internal/controller/app/controller.go
internal/controller/app/client_observation_integration_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/clientObservation.test.ts
web/src/pages/ClientsPage.tsx
web/src/features/traffic/ClientObservationPanel.tsx
web/src/features/traffic/ClientObservationPanel.test.tsx
tools/client-observation-proof/
docs/pm/PM10/workers/client-observation.md
```

不改 catalog/current、dependency/package、schema/migration、原 parser/poller/F11/F12/Node/Core、setter、readiness、静态导出或 DeleteUnused。必要额外精确文件报 PM，PM 沿原链取得 scope decision。业务/fallback 删除须 PM→Supervisor→用户授权；新增路径内的正常修正不构造新业务流程。

Worker 原始输入/日志/DB/key/正常二进制/浏览器材料写自己 assigned `.local/client-observation-worker/`，private key/DB/log 保正确 capi owner 与 0600；不要输出秘密。保持 old accepted 材料、supervisor intake、上级 native queue 和 old accepted outbox 原状。build ignored 产物限自己 assigned；可读复用共享原材料但不覆盖。

`tools/client-observation-proof/` 必交可运行入口（例如 `run.mjs`/原 repo Go driver），接受外部明确 JSON input、独立 run-root/key 路径和必要原 Core 路径，PM 可换一份 literal 在 fresh DB/key 亲跑。必须先持久化完整 input/oracle，再驱动/读取结果；断言从输入和原合同独立推导，不能读取产品输出来生成 expected。使用 repo 已有 Go/node/esbuild/react-test-renderer，不加测试依赖；给 `.test.ts/.tsx` 可重跑实际命令。

生产证明使用正常 `cmd/xpanel-controller`/BuildController/StartController/HTTP/嵌入 SPA，保默认 scheduler/共享 SSH。若原真实 positive 观察按版本复用，给精确源、raw hash、原 producer/版本与证明限制；无真实源则由原 Node/SSH/CLI/UDS/Agent/Push 最小链生成 positive raw 并经原完整持久入口。存储 fixture 只测未知/关联/映射，不能标 real runtime。允许自有 `.local` 只观察的 private Go build overlay 记录 SQL/GET/SSH 栈与时间，必须交 overlay/hash/命令/原入口未变证据，不更换业务 provider、关闭 scheduler 或冒造确认。

## 验收 oracle 与必要检查

PM 已独立冻结 oracle，Worker 须覆盖这些真实分支，无需凑测试数或重跑旧 accepted 矩阵：

| 输入/动作 | 独立预期 |
| --- | --- |
| 原 policy enabled、未到期、cycle < quota | 中心 known true/空 reason；disabled、到期或额度耗尽按原 getter 拒绝。缺政策 center value=null，不创建 policy。 |
| 两当前 Bindings（一个 disabled）及历史解绑贡献 | 两 Node 仍各读最近观察；disabled 不扭曲 B；历史 Node 不进新列表，原 `/traffic` 完整 watermarks/usage 字节语义保持；真实空 Bindings 为 []。 |
| 可用确认含不同 Client、含精确 Client | 仅精确 B 行；三字段分别差异、null/精确纳秒 expiry、known same/different；不输出另一 Client 或 A/decision。 |
| 无观察/无确认/畸形或失败确认/false确认/缺 Client | 各自 value=null/安全原因，保可知原时间；不能从已有流量/持久 running 标识推 B。 |
| 实际 DB 读失败/损坏完整观察/错目标 | common failure、无 data、原 cause；用户明确恢复后重读，未将失败变未知成功。 |
| 新 DB/key 正常 Controller/嵌入 SPA，真实 producer 原始观察 | 初读/显式 refresh/未知与 known、全部四类时间/当前 Binding；同 DB/key 新 Controller 进程/新 browser 回读相同历史事实，read_at 是新读。 |
| 读前后与实际故障前后 | 保存全部 schema/sql定义、16 表 columns/rows/精确值及 BLOB；GET 零写、零 SSH。原默认 polling 的独立行为单独分类，不能删表或排除快照表凑一致。 |
| 页面 Refresh、Client/API 切换/卸载、迟到请求 | loading/error/empty 分开；旧响应不覆盖，父级原编辑输入保持；mock/unavailable 无假成功。 |

PM 亲跑必要 fresh-literal 正常生产 GET/嵌入 SPA/新进程新浏览器/真实失败恢复/完整 DB 与 GET-SSH 证明，独立审固定 diff、真实调用链、输入及断言，跑相关 Go/REST/component/TypeScript/正常 production build。旧未变 producer/恢复/同步矩阵按原有效版本复用。缺项退原未 accepted Worker 补齐；失败原件保留。足够关键证据即验收，不扩大业务。

Worker 首 turn 核自己的非空 thread/turn、模型 effort/never/full（native实际与自己 rollout turn_context）、assigned detached HEAD、capi HOME/CODEX_HOME/auth/config/gh owner/mode（不输出秘密）、socket target/daemon/sudo与持久 thread/list 真实分页；按本人 Role report status，保显式 paused。RPC 使用 `/work/xui/.local/role-mailbox/venv/bin/python`，入口 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，仅向直属 PM 发送必要 checkpoint/decision/blocked/delivered。提交 fixed commit 和完整材料后自然结束；PM 验收后正常 close/archive，PM 保全原材料再回收本任务 Worker Git 树。

## Worker 实现与运行证据

待正式 Worker 填写：固定 commit、实际调用链/修改路径、input/oracle/原 producer 源与 hash、可运行材料命令和实际 exit、DB/HTTP/浏览器证据及精确限制。其它合同和 PM 验收正文由 PM 单写。

## PM 独立验收与产品收口

尚未验收。产品实现/材料、PM 独立关键链与 fixed diff review、同 PR current/catalog/调用双方、exact PR/head/merge、Worker 自然终态/accept/archive/原材料与 Git 回收依次据真实结果登记；不先写未来完成。
