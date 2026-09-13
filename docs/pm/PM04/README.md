# PM04 — Clients, Node Bindings & Repositories

- 建议波次：Wave 2
- 范围规模：29 个 Function ID / 77 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现全局 Client、节点绑定及 Client Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/clients`
- `internal/controller/httpapi/clients`
- `internal/controller/store/clients`
- `migrations/controller/clients`

**不负责：**
- Draft/Revision 生命周期
- Xray JSON 编译
- Traffic Policy/Quota 的保存、额度/到期/reset 生命周期
- Node 本地配额执行

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM05 client identity field contract

**主要交付：**
- 实现全局 Client、节点绑定及 Client Repository/REST adapters。
- Client Binding 只维护 ClientRef、Inbound 关联和 enabled 等非 Traffic 字段；quota/expiry/reset 的执行请求必须交给 PM10，PM04 不把这些字段写入 Draft。`C09-F09` 只构造 reset request DTO，不执行 reset。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Client/Binding Repository** — C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20
2. **Client 与节点绑定服务** — C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F07, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12
3. **Client REST adapters** — C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 10 | C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20 |
| C02 | 7 | C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31 |
| C09 | 12 | C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F07, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM05 client identity field contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

本轮已实际阅读的 [Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md) 与 [1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md) 提供固定commit、文件与采用/拒绝理由；按具体接口问题精读，不照搬商业模型或通信拓扑。

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Client/Node/Binding | `remnawave/panel` | 观察多节点 Client 关系 |
| Client 字段与交互 | `MHSanaei/3x-ui` | 观察常用字段和管理交互 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C01-F11` — `ClientRepo.Create(ctx, client)`
2. `C01-F12` — `ClientRepo.Get(ctx, clientID)`
3. `C09-F01` — `CreateClient(input)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 一个全局 Client身份可绑定多个节点；Binding只负责 Client/Inbound关联与启用状态，用户 B总额度按全局 Client跨节点累计，不能复制为每节点独立额度。
- PM10唯一拥有额度、到期、reset及账本副作用；PM04向 PM10提供稳定全局身份与节点关联只读视图。`C09-F09`只构造请求，不执行 reset。
- 保存 Client/Binding不隐式改写节点运行配置；配置相关变更经中心持久化与明确 Push生效，运行限制同步由 PM10合同定义。

## 当前状态

[Tracking #830](https://github.com/wcyws/xui/issues/830) / [事务读取补强 #1262](https://github.com/wcyws/xui/issues/1262) / [唯一 PR #1266](https://github.com/wcyws/xui/pull/1266) / [任务与验收](workers/c01-f12-f18-tx-read.md)。C01-F12/F18 的 GetTx/ListBindingsByNodeTx 已通过 PM 独立验收；原 Get/List/C09-F08 语义保持。本片没有新 Function。合并、Worker 归档与分支/干净临时树回收的动态终态见 tracking，不恢复旧 Worker。

PM `01a09b44-778a-7503-bf51-40389e879b34` 在 assigned `/home/capi/.codex/worktrees/ad75/xui`，Astra/medium/full-access/never、自有 capi 环境及 sudo 已核验。唯一 Worker `01a09b4a-903e-7341-b668-d524b32800bb`，assigned8f8a/xui，actual Luna/max/full-access/never。PM fixed-head `86e397c51ccfcac1b9488d463a6109f395efc83a` 独立运行两个受影响包通过；产品树 `d686215dd216f01086087edd3000c5d536dbb9da`。本片合入后的 PM17 生产消费仍待 #1263/#1264，不把 provider 交付记成 C10-F06 完成。

[Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646) 在 `b1d25251` 核对：`clients.GlobalClient` 与 repository Create/Get 已持久保存并读取 VLESSUUID、HY2Auth、独立 XrayUserStatIdentity；ListBindingsByNode 与 C09-F08 ListNodeClients 已提供真实节点绑定/统计身份视图。不能再把身份 provider 写成不存在。

C09-F08 返回 ClientID、Binding、XrayUserStatIdentity，不含 display/协议凭据，不读取最新节点状态，也不是跨 Draft/Client 的原子冻结快照。PM17 负责同次编译冻结与按实际 inbound/protocol 投影；需要补充 PM04 读接口时由 PM04 在自有路径提供，不能由 compiler 再读最新 Client 拼接。[Review #1249](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308) 明确现有 Get/List 直接使用 DB，外包 WithTx 不会加入同一事务。PM04 本片已提供 GetTx/ListBindingsByNodeTx 显式事务读取，签名见任务；PM17 拥有自身 Draft 纯读、一次短事务冻结及结束后的投影/编译，生产 consumer 尚未实现。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM04/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

本次输入来源的源码及接口证据见 [Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646)；原 repository/view 到 compiler 的最小验证见 [PM06 C17-F02](../PM06/workers/c17-f02-stable-identities.md)。该验证中的投影 helper 是测试示例，不是已交付生产 adapter。新任务使用PM路由模板冻结输入输出、允许路径与证据。

## PM17 同事务消费示例

本片 `GetTx(ctx, tx, clientID) (clients.GlobalClient,error)` 与
`ListBindingsByNodeTx(ctx, tx, nodeID) ([]clients.NodeClientBinding,error)` 只读传入事务。
PM17 自己提供 Draft 纯读函数；不能在该 callback 内调用会另开事务的 GetOrCreate。
下面的 `readDraft` 是 PM17 待实现的纯读函数参数，示例不代表 C10-F06 已交付：

```go
func freeze(ctx context.Context, db *sql.DB, repo *storeclients.Repository,
    readDraft func(context.Context, *sql.Tx, string) (drafts.Draft, error), nodeID string,
) (drafts.Draft, []clients.NodeClientBinding, []clients.GlobalClient, error) {
    var d drafts.Draft
    var bindings []clients.NodeClientBinding
    var globals []clients.GlobalClient
    err := core.NewTransactor(db).WithTx(ctx, func(tx *sql.Tx) error {
        var err error
        d, err = readDraft(ctx, tx, nodeID)
        if err != nil { return err }
        bindings, err = repo.ListBindingsByNodeTx(ctx, tx, nodeID)
        if err != nil { return err }
        globals = make([]clients.GlobalClient, 0, len(bindings))
        for _, b := range bindings {
            g, err := repo.GetTx(ctx, tx, b.ClientID)
            if err != nil { return err }
            globals = append(globals, g)
        }
        return nil
    })
    if err != nil { return drafts.Draft{}, nil, nil, err }
    return d, bindings, globals, nil
}
```

成功返回后事务已结束；bindings 与 globals 同序，完整凭据/stat 保持原值，实际
binding/inbound/protocol 的投影由 PM17 决定并传给既有 BuildNodeIR→CompileNode。
任一读取或提交失败，示例丢弃全部输入。接口不生成身份、不做资格过滤、不复制 Draft SQL，
C09-F08 view 继续只含 ClientID/Binding/stat。PM17 consumer 已在 [#1263 / PR #1264](https://github.com/wcyws/xui/pull/1264) 冻结，尚待实现；
其 `docs/pm/PM17/workers/c10-f06-compile-preview.md` 与 README 由 PM17 自行更新。
