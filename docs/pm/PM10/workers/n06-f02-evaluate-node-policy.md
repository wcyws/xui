# N06-F02 — 节点 A 纯判定子片

Function [#1502](https://github.com/wcyws/xui/issues/1502)；PM tracking [#715](https://github.com/wcyws/xui/issues/715)；主线 [#1403](https://github.com/wcyws/xui/issues/1403)；[正式 Reviewer 判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5855141392)。唯一 integrating PM `PM10-1502`，唯一产品分支 `codex/pm10-n06-f02-node-policy-1502`；原指派基线 `731f0abb05b4e39f7d5d26bbe90b25255da637e1`，已先取得仅改 STATUS 的 main `5c18003b7573176a9000571545f3369fee832bb6`。本文件所在提交是 Worker 冻结起点，实际 Worker detached HEAD/thread/turn 由启动回执补入。

## 冻结接口与行为

在 `internal/node/quota/evaluate_node_policy.go` 实现：

```go
type Decision struct {
    Allowed bool
    Reason  string
}

func EvaluateNodePolicy(policy trafficpolicy.TrafficPolicyDocument, nodeCycleUsage int64) (Decision, error)
```

- `policy` 必须是完整七字段 `TrafficPolicyDocument`。函数用既有 `ValidateFull()` 校验；显式 `NodeQuotaBytes` 是唯一 A 阈值，nil/旧四字段或不完整/非法策略返回零 `Decision` 与保留原校验 cause 的 error，绝不把缺失 A 当 0。`nodeCycleUsage` 是非负的持久节点周期值；负值报错且返回零结果。
- 后继 N06-F01 的 caller 在同一 Node 上先用既有 `trafficpolicy.Repository.CurrentTrafficPolicy(ctx)` 读完整单例，再用既有 `counters.CounterRepo.Get(counters.TrafficScope{Type: "node", ID: nodeID})` 读准确 node scope，`nodeID` 取本 Node 稳定身份；两个 reader 成功后只传 `counter.CycleUsage`。reader 错误由 caller 原样保 cause 返回；缺 policy/counter 不造默认值。函数不持有 reader、context、DB，不自行读写存储或推导 nodeID。
- `nodeCycleUsage >= *policy.NodeQuotaBytes` 返回 `Decision{Allowed:false, Reason:"node_quota"}`，包含显式 A=0/usage=0；未达额返回 `Decision{Allowed:true, Reason:""}`。不重算 `NodeUsageMode`，不使用 `UplinkTotal`、`DownlinkTotal` 或 raw baseline 替代 `CycleUsage`；不更改输入。
- 当前无 manual 输入，函数不创造 manual 状态、默认 policy/counter、enforcement 状态、日志或执行动作。仅给 N06-F01 可调用的节点父决定；本片不计完整 N06-F02 的 3 points，不声称 N06-F01/F03/F04/F05、Core、Apply、Agent 或用户 B 已闭环。

## 允许路径与最小证明

Worker 仅可改 `internal/node/quota/evaluate_node_policy.go`、`internal/node/quota/evaluate_node_policy_test.go`、确需真实 SQLite 证明的 `internal/node/quota/evaluate_node_policy_integration_test.go`，以及本任务文件。PM 独占 README、catalog 与获授权的 PM07/PM08 两处旧事实修正。不得改 shared policy、store、counters、PM08 Apply/Agent、迁移、其他产品路径或删除旧四字段 `BuildCollectionBundle→Apply/store→collection` 业务。跨路径需求报 PM10-1502，PM 仅在真正关键产品/授权冲突时沿 PM→Supervisor 上报；无获准未完成债。

最小定向证明：纯函数覆盖低于/恰达/A0 等阈值、完整输入与旧四字段直传的区别、负周期输入；使用 production `statecore.MigrateStateDB` 建真实 Node SQLite，写完整七字段单例与准确 node scope 的周期计数，关闭重开后经 `CurrentTrafficPolicy` 和 `CounterRepo.Get` 进入本函数。让 node `CycleUsage` 与 lifetime/raw 不同，并用同 ID 的非 node scope 对照，证明判定只看准确 node 周期值；旧四字段完整 reader 拒绝，实际数据库读错保原 cause，评估前后 policy/counter 持久值不变。只运行本包相关 Go 定向测试及 gofmt/diff 检查；不重跑 #1497 全链、全仓测试或 lint。

## Reference 与 current 依据

PM 已按 `docs/core/REFERENCES.md` 与 `docs/catalog/reference_manifest.yaml` 核实际 checkout 并读源码；Worker 实施前也定向核这些固定文件：

| Repository / 实际 commit | 已读文件 | 采用 / 不采用 |
|---|---|---|
| XTLS/Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `app/dispatcher/default.go:155-183`、`app/stats/command/command.go:163-180` | 采用真实 user Stats 与 `QueryStats(reset=false)` 为既有采集来源；Core 不给 XUI A 阈值或周期决定，判定只消费 XUI 持久 `CycleUsage`。 |
| cedar2025/Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` | `app/Models/Server.php:42-56`、`app/Services/ServerService.php:55-65,124-141` | 观察节点额度与用户资格分离、恰达阈值不可用；拒绝其 `transfer_enable=0/null` 无限、group/商业逻辑与中心推送拓扑。#1340 task 的 0 仅存储且拒绝照搬无限只是边界证据。 |
| MHSanaei/3x-ui 实际 checkout `2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/database/model/model.go:47-61,892-912`、`internal/web/service/xray.go:195-225` | 仅观察其流量字段/禁用呈现；不引入按 inbound/client 的本地额度、续期或隐藏用户流程。 |

`PRODUCT` 的高级身份、中心保存/节点应用、两层流量/限制、清零与 Node usage mode，以及 `ARCHITECTURE` 总体框架/依赖方向是产品边界；current N06-F02 行与 N06-F01→F02 直接边不增删。实现后 Worker 在本文件写实际提交、验证、输入→输出数据流及剩余边界，不复制 Role 规则。

## Worker 实施与最小证据（2026-09-27）

- 产品提交 `d311f0650f95910be4f66eb15353c977672991e1`，只增加本包三个获准产品文件。`EvaluateNodePolicy` 先以 `ValidateFull()` 拒绝旧四字段/不完整或非法策略，随后拒绝负的 `nodeCycleUsage`；仅比较传入周期值与显式 `NodeQuotaBytes`，返回零结果加错误、`node_quota` 拒绝或空原因允许。不读写 DB、不重算 mode、不执行限制。
- 数据流：后继 N06-F01 在同一 Node 读 `CurrentTrafficPolicy(ctx)` 完整单例 → 用稳定 `nodeID` 读 `CounterRepo.Get({Type:"node",ID:nodeID})` → 成功时仅传 `counter.CycleUsage` 给本函数；两个读错均由 caller 保 cause 返回。集成测试以同样读序构造 test-only caller，未把它接入生产 N06-F01。
- `/usr/local/go/bin/go test ./internal/node/quota -run '^TestEvaluateNodePolicy' -count=1 -v`：两个顶层测试、八个纯判定子例全部 PASS。production `MigrateStateDB` 的真实 Node SQLite 写完整七字段与 `node-a` 周期 4、lifetime 100/80、raw 120/90，以及同 ID 非 node 周期 99；关闭重开后经现有两个 reader 验证 4<5 允许、4=4 拒绝、0=0 拒绝。四字段 collection reader 仍可读、完整 reader 拒绝并保校验 cause；缺 node counter 保 `sql.ErrNoRows`/NotFound，关闭 DB 后完整 reader 保原数据库错误；评估前后持久策略与计数相等。
- `/usr/local/go/bin/gofmt -l` 对三个文件无输出；`git diff --cached --check` 通过。Reference 三个实际 checkout 已核为表中固定 commit；采用既有真实 Stats/持久周期来源与分层额度、恰达拒绝，拒绝 Xboard 的 0/null 无限及 3x-ui 的本地用户/入站额度和其他商业/中心拓扑。
- 本片只交 N06-F01 可调用的节点 A 父决定，不计完整 N06-F02 三点。N06-F03/F04/F01/F05、Core 限制、Apply、Agent 与用户 B 执行仍由后继负责；旧四字段 Bundle→Apply/store→collection 业务保持。无获准未完成债。
- 唯一正式 Worker `WORKER-PM10-1502` 在 assigned clean detached `cca250d6` 的 App Server thread `01a0e27d-a599-7fa3-9f99-f7ebc50086d9` / turn `01a0e27d-fc73-7580-80ea-29006c423741`，实核 Sol/high、danger-full-access/never、capi 自有环境；原 turn 自然 completed/error=null/final。delivery 126 已由 PM 在 [PR #1505 固定 head 验收](https://github.com/wcyws/xui/pull/1505#issuecomment-5855214819)后 accepted；归档/工作树终态由 PM tracking 收口记录。

## 正式 Worker 通信

Worker Role 标识 `WORKER-PM10-1502`，直接上级 `PM10-1502`，上级的上级 `SUPERVISOR`。唯一消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`；启动与状态/回执/交付使用 `docs/core/CODEX_ROLE_WORKFLOW.md` 的“连接现有 App Server”“通信等待与续跑”“收口与自动交接”。启动入口是 `docs/README.md` 唯一链及 Worker 的本任务文件；实际模型/权限只认 `docs/core/DELIVERY.md`，Worker 不读/管理/等待 Zcode。Worker 首次实核 cwd、detached HEAD、model/effort、权限及当前用户环境后报 status；交付以原会话 delivered、自然 final 和真实提交为准。
