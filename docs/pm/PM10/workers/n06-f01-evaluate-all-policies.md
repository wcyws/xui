# N06-F01 — 完整本地策略评估组合

[Function #1520](https://github.com/wcyws/xui/issues/1520) / [PM10 tracking #715](https://github.com/wcyws/xui/issues/715) / [主线 #1403](https://github.com/wcyws/xui/issues/1403)。唯一 integrating PM `PM10-1520`（thread `01a0e2bc-acad-7c71-9157-d6118e8e022d`），直接上级 `SUPERVISOR`。唯一产品分支 `codex/pm10-n06-f01-evaluate-all-1520`，原基线 `c655badbf9dabc959a734384ad181d2c02a1ef62`；已实读并快进集成全局 STATUS #1522 文档 `087c8d1c1bab03402fa1ddea5d25319d9386eb6f` / main `9ad3a7c8ec990a37a4877540e786d4ec465d2b69`，STATUS blob `b5d240238c60a353204c1b845d248959508c4ae8`。本 task 与 README 为派 Worker 前冻结合同；唯一 [PR #1523](https://github.com/wcyws/xui/pull/1523)、正式 Worker thread `01a0e2c0-e016-7f33-b4c8-360efa45ee4a` / turn `01a0e2c1-1e33-79d1-beb8-5b045e56abaa`、产品与实施证据提交 `fd2229ce6af4031ceb1cf1c7a5de846113892770` 已补记。PM 在该固定产品 head [独立验收](https://github.com/wcyws/xui/pull/1523#issuecomment-5855695514)并接受正式 Worker 交付。

## 来源、消费者与最短生产 API

- 上游同次已持久 `revision.Frozen.Compiled`、显式 Node A 与真实中心 B 资格由 `traffic.BuildTrafficPolicy` 生成七字段 `TrafficPolicyDocument`；PM07 `BuildMatchedPolicyBundle` 经既有 Bundle，PM08 `deploy.ApplyPolicyDocument` 仅严格解码并替换 Node 同一 singleton。`Applied=true` 只说明策略已保存。Node `state/trafficpolicy.Repository.CurrentTrafficPolicy(ctx)` 从该 singleton 一次读取并 `ValidateFull()`；旧四字段 collection 行在此失败，不补默认。
- caller 从同一 Node DB 的 `core.MetaRepository.GetMeta(core.NodeIDMetaKey)` 取得原样 nodeID，注入真实 `state/trafficpolicy.Repository` 和 `counters.CounterRepo`；F01 精确调用 `Get(counters.TrafficScope{Type:"node", ID:nodeID})`，只取 `CycleUsage`，不拿 lifetime/raw、client/inbound scope 或 mode 重算。两个独立读取不虚构事务/原子快照；caller 拥有 DB 生命周期。正式 Agent、Apply 与配置检查上层调用仍属各 owner 后继。
- 后继 PM10 N06-F05 消费计划决定与真实目标；PM08 N08-F06/N07-F04 将在候选检查和单配置 Apply 中消费这一可调用结果。本片只给纯评估入口，无生产上层 caller、Core/maps 实际配对、执行或已应用回报。

Worker 在 `internal/node/quota/evaluate_all_policies.go` 冻结下列 API；两个窄读侧接口仅描述既有真实 provider，不创建第二来源：

```go
type FullTrafficPolicyReader interface {
    CurrentTrafficPolicy(context.Context) (trafficpolicy.TrafficPolicyDocument, error)
}
type NodeCounterReader interface {
    Get(counters.TrafficScope) (counters.TrafficCounter, error)
}
func EvaluateAllPolicies(ctx context.Context, nodeID string, policyReader FullTrafficPolicyReader, counterReader NodeCounterReader, now time.Time) (EnforcementPlan, error)

type EnforcementPlan struct {
    NodeID   string
    Node     Decision
    Inbounds []InboundPlan
}
type InboundPlan struct {
    InboundID string
    XrayTag   string
    Protocol  string
    Decision  Decision
    Members   []MemberPlan
}
type MemberPlan struct {
    ClientID             string
    XrayUserStatIdentity string
    Decision             Decision
}
```

`NodeID`、`InboundID`、`ClientID`、`XrayTag` 和 `XrayUserStatIdentity` 均保原样，不 trim/case-fold，不发明 policyID。`XrayUserStatIdentity` 来自同次 final compiler 的 CoreEmail 投影，`XrayTag` 来自同次 final 入站映射；计划只保留限制目标相关的 final 映射，不把标签推测为当前运行 Core 已匹配。入站 `Protocol` 保留原值以供后继按协议执行。Outbound map 仍在原七字段策略内验证，F01 不据它构造限制动作。

## 评估顺序与错误

1. 一次 `CurrentTrafficPolicy(ctx)` 成功取得完整七字段，再一次准确 node `Get(...)` 成功取持久 `CycleUsage`；随后调用已交 `EvaluateNodePolicy(policy, cycleUsage)`。任一步失败立即返回 `EnforcementPlan{}` 与带 `%w` 的原 cause，绝不把零 `Decision` 传给 F03/F04 或当作拒绝。
2. 对同次策略每个 `InboundMembership` 按原序调用 `EvaluateInboundPolicy(binding, nodeDecision)`，以已校验的 `InboundID` 对应原序 `InboundIdentities.XrayTag`。每个入站都保留一个 `InboundPlan`；`no_members` 仅说明无业务成员，`Members` 为空，不产生停用/删除入站动作。
3. 按原样稳定 `ClientID` 建立同次 `ClientEligibilities` 与 `ClientIdentities` 查找，不以 CoreEmail 或两个数组的下标配对成员。对每个入站的每个 `ClientID`，以同一最近资格和该入站父决定调用 `EvaluateClientPolicy(binding, received, parent, now)`，按成员原序输出 `MemberPlan`。同一 Client 跨入站复用同一收到的 B 资格，但各入站保留自己的成员决定；B 拒绝者仍在成员计划中。F04 若报错同样返回零计划并保 cause，不返回部分结果。
4. F02/F03/F04 保持已交优先级：节点 A 父拒绝先于 B、到期；最近 `!Eligible` 的原拒绝原因随离线/时间推进保持；已下发 `ExpiresAt` 在 `now >=` 时本地过期。F01 不重算中心 B 或自动解禁。成功计划只表达判定，F05 才能尝试执行；旧四字段 `BuildCollectionBundle→显式Apply/store→collection` 业务保留。

## 精确 allowlist 与最小证明

唯一正式 Worker 从含本 task/README 的冻结提交，在 `/work/xui/.worktrees/pm10-n06-f01-worker-1520` 干净 detached 工作树启动；只可**新增** `internal/node/quota/evaluate_all_policies.go`、`internal/node/quota/evaluate_all_policies_test.go`、`internal/node/quota/evaluate_all_policies_integration_test.go`，并更新本 task 的实际实施/验证证据。PM 独占 README、两 catalog、Issue/tracking、PR、固定 head 独立验收与产品合并。不得改现有 F02/F03/F04、shared policy、reader/counter、schema/migration、Controller、PM07/PM08/Agent、旧四字段流程或删业务代码。越界先报 PM；真产品/ownership/未授权删除冲突由 PM→Supervisor。无获准未完成债。

- 一条真实最短链：production Controller SQLite 的 Client/Binding/Draft→`CompileFrozen` 最终双入站/跨入站 Client 身份与 tags→显式 A、真实中心 B policy/ledger→`GetClientEligibility`→`BuildTrafficPolicy` 七字段→production Node SQLite 同一 singleton 写入、关闭重开；同库 node scope counter 使 cycle 与 lifetime/raw 不同；Meta 原样 nodeID→真实 policy/counter reader→生产 F01→已交 F02/F03/F04。证明允许、A 恰达限额父拒绝、最近 B 拒绝仍在成员且时间推进不解禁、到期等号、空成员入站保留、稳定 ID 跨入站资格复用/映射、原顺序及原样 final 身份/tag。评估前后 policy/counter 与 DB `total_changes` 不变。
- 真实缺完整策略、旧四字段、缺 node counter、关闭 DB 读错，以及 F02 负 cycle 等至少各自定向证明错误零计划、`errors.Is`/cause 保留；F04 配对错误可用定向函数输入证明。测试不以 fake/no-op 执行器、零父决定或测试 caller 冒充生产 F01。只跑本包 `^TestEvaluateAllPolicies` 定向测试、`gofmt -l` 与 `git diff --check`；不做全量测试/覆盖率。
- Worker 提交产品与本 task 证据，用统一消息箱 `delivered` 返回 commit、实际路径、验证、Reference 复核和剩余边界；PM 在固定 PR head 独立读 diff/调用与数据流并重跑最小证明后验收。不得宣称实际 enforced、完整 Apply/Agent、Core/maps 配对或 F05 完成。

## Reference：本轮实际源码与取舍

PM 已核下列本地 checkout HEAD 并实读源码；Worker 实施前定向复核同 commit/文件，记录采用与拒绝，不复制外部代码。

| Repository / commit | 已读源码 | 本片采用 / 不采用 |
|---|---|---|
| `XTLS/Xray-core` `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `app/proxyman/command/command.go:38-102`、`app/stats/command/command.go:30-48,164-185`、`app/stats/command/command.proto:9-31` | 确认用户操作以入站 tag + email 定位且与入站对象操作分开，Stats 非 reset 读和 reset 会改变 Core counter。本片只保 final 目标，不触 Core/Stats/reset；Node A 用 XUI 持久 cycle。 |
| `MHSanaei/3x-ui` `2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/web/service/inbound_disable.go:13-130`、`inbound_traffic.go:28-105`、`inbound_node.go:232-260` | 观察用户与入站可分别判定，跨面板用量会影响用户拒绝，主节点限制与节点旧拒绝须区分。不采用独立入站额度/停用、重启/DB写入并入评估、24小时 freshness 自动排除中心拒绝或其商业续期。 |
| `cedar2025/Xboard` `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` | `app/Models/User.php:159-171`、`app/Services/ServerService.php:90-109`、`app/Http/Controllers/V1/Server/UniProxyController.php:23-40` | 观察中心按用户资格向节点提供候选；XUI 保同次稳定 ClientID/最近下发资格并在本地到期判定。不采用直接过滤掉 B 拒绝成员、group/plan/HTTP拓扑或以中心在线作为节点评估前提；Xboard 两处到期等号不同，XUI 沿已交 F04 的严格 `now>=ExpiresAt`。 |

## 正式 Worker 通信与回执

Worker 标识 `WORKER-PM10-1520`、直接上级 `PM10-1520`，唯一入口 `/work/xui/tools/role-mailbox/role-mailbox`、唯一消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`。从 assigned cwd 按 `docs/README.md` 唯一链→本 task 作为 Worker route；Role 规则只认 `docs/core/DELIVERY.md`，通信、文档新版本回执、最终交付和归档按 `docs/core/CODEX_ROLE_WORKFLOW.md` 对应章节及 `docs/core/GITHUB.md`。首次核原生 thread/非空 turn、[DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never、capi 自有 HOME/CODEX_HOME/auth、detached cwd/冻结 HEAD、独立列表可见并 `report --kind status`。不读/管理/等待 Zcode，不展开历史对象。PM 仅从 Worker 摘要、回执、最终包管理；必要异常才原线程定向读最新项。

## Worker 启动与实施证据

2026-09-27，正式 `WORKER-PM10-1520` 原生 thread `01a0e2c0-e016-7f33-b4c8-360efa45ee4a`、非空 turn `01a0e2c1-1e33-79d1-beb8-5b045e56abaa` 已核 `gpt-6-sol/high`、danger-full-access/never、capi 自有 HOME/CODEX_HOME/auth、独立列表可见；assigned cwd 是干净 detached `8b7c34e2`。`087c8d1c` 是该 HEAD 祖先，STATUS blob 为 `b5d240238c60a353204c1b845d248959508c4ae8`。PM 通知后 fetch、实读唯一 PR #1523 的 README-only `b745e3cd08c13cfb82894a6c62e0729e60a36fb7` 并干净 fast-forward 至该 detached HEAD；README blob `9c6d1fdd6ad4e67f1464b2b5405d408959231fd4`，STATUS blob 未变，消息箱指令 `pm10-1520-readme-b745e3cd` 已 handled 回执。冻结 task/API/allowlist 未变。

实施只新增上述三个 `evaluate_all_policies*.go` 文件。`EvaluateAllPolicies` 由现有完整策略与准确 node scope counter 顺序读取，失败零计划并 `%w` 保因；F02 成功后才按同次成员顺序调用 F03/F04。按原样稳定 ClientID 查最近 B 资格和 final CoreEmail，按 InboundID 查 final tag；Node/入站/成员决定及 protocol 一并输出。空成员仍有入站计划，B 拒绝成员仍有成员计划；没有 Core/DB 写入或执行动作。

最短证明：production Controller `OpenControllerDB`/migrations 中保存 Client、Binding、Draft、Node A 和全局 B policy，经真实 ledger `IngestClientContributions`、`GetClientEligibility`、`CompileFrozen`、`BuildTrafficPolicy` 产生双入站/跨入站同 Client 的完整七字段；production Node `OpenStateDB`/migrations 同单例写入策略与准确 node counter，关闭重开后由 Meta 原样 nodeID 和真实 policy/counter reader 调用 F01。测试覆盖允许、A 恰达阈值父拒绝、最近 B 额度拒绝随时间推进不解禁、到期等号、空成员保入站、跨入站稳定 ID 与 final 身份/tag、原序及 protocol；每次成功评估前后 policy/counter 与同连接 `total_changes()` 不变。缺策略、旧四字段、缺 node counter、关闭 DB 与负 cycle 均零计划且保读错/F02 cause；另定向证明 F04 配对错误。未用执行器。

定向命令 `/usr/local/go/bin/go test ./internal/node/quota -run '^TestEvaluateAllPolicies' -count=1 -v`：3 顶层 PASS、0 FAIL/SKIP；`/usr/local/go/bin/gofmt -l` 三个新 Go 文件无输出，提交前 `git diff --check`。未跑全仓测试或宣称 F05、Core/maps 实际配对、上层 Apply/Agent 或已执行。

Worker 定向复核 Reference 固定 checkout 与源码：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go`、`app/stats/command/command.go` 与 `command.proto` 显示用户操作按入站 tag + email，非 reset 读与 reset 含义不同；本片仅保 final 目标，拒绝触 Core/reset。`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `inbound_disable.go`、`inbound_traffic.go`、`inbound_node.go` 分开用户/入站限制并使用跨面板用量；本片采用分层决定，拒绝独立入站额度、DB 写入/重启和 24 小时 freshness 解禁。`cedar2025/Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `User.php`、`ServerService.php`、`UniProxyController.php` 由中心筛选候选，且到期等号口径不一致；本片保完整本地成员和最近资格，拒绝直接过滤 B 拒绝、中心在线前提与其商业/HTTP 模型，按已交 F04 的 `now >= ExpiresAt`。未复制外部代码。
