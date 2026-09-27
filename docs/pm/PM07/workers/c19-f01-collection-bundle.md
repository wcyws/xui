# C19-F01 — 同次 revision 与四字段采集策略 Bundle 组装子片

完整匹配策略直接消费已由 PM10 唯一 integrating 的 [#1494 已验收 task](../../PM10/workers/c23-f09-matched-policy.md) 承接：在本文件已交 `BuildCollectionBundle` 四字段兼容入口旁新增 `BuildMatchedPolicyBundle(ctx,revision,quota,reader,now)`，依同一已持久 revision、显式 A 和真实 B 资格组七字段策略，再走既有 PM06 builder。旧四字段 Bundle 的显式 Apply/store 与采集读取保持可用，但不能当完整限制；新完整读侧拒绝旧字段。#1474 的固定验收、原接口和本文件下述交付证据继续有效；#1494 在唯一 [PR #1497](https://github.com/wcyws/xui/pull/1497) 固定 head `ff8354cc` 已由 PM10 独立验收；不代表完整 Prepare/Push/Apply。

PM07；[Function #1474](https://github.com/wcyws/xui/issues/1474)；[tracking #7](https://github.com/wcyws/xui/issues/7)；主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm07-c19-f01-collection-bundle`，原始产品基线 `f17bc3ac1893bfceba22434cec34edb0291135d6`；Supervisor 纯文档 `50d4395ca139224d8794cb8dbf2eb448d36cd85f` 已在本分支集成为 `6a09d6627e82a4534a17cbae3f4b99456246a267`。PM07 从本 task 的已发布提交分配项目 `.worktrees/` 中的 detached Worker 树，启动提示给出其精确 HEAD、cwd、thread 与配置。

## Worker route、责任与路径

Worker 从实际 assigned cwd 完整读 [docs/README 唯一启动链](../../../README.md)，以本文件为 Worker route；按动作读 [GITHUB](../../../core/GITHUB.md) 和 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。必须读 PRODUCT 的产品定义/P0/高级配置与身份/中心保存与节点应用/两层流量/Node usage mode/不可违反边界，ARCHITECTURE 的总体框架、单一配置生成与依赖方向，catalog 的 C19-F01、C10-F06/F08、C17-F09、C23-F09 与直接调用边。直接 provider task 为 [PM17 F06](../../PM17/workers/c10-f06-frozen-compilation.md)、[F08](../../PM17/workers/c10-f08-create-revision.md)、[PM06 F09](../../PM06/workers/c17-f09-deployment-bundle.md)、[PM10 F09](../../PM10/workers/c23-f09-collection-policy-projection.md)；当前代码和共享 Bundle v2 为准。不展开旧 PM07 文档专项或旧 Worker，不重复下游终验。Worker 不读、管理或等待 Zcode。

Worker 只可新增/修改 `internal/controller/deployment/collection_bundle.go`、同目录 `collection_bundle_test.go` 与必要的 `collection_bundle_integration_test.go`，以及本 task 的实现/验证证据；冻结合同变更先报 PM07。不得修改 README、tracking、catalog、其他 owner 产品、共享 contract、schema、go.mod、migration 或协议；不删除现有业务代码、fallback、备用/降级流程。跨路径缺口给 PM07 精确文件/影响，由 PM07 交 owner。无获准 workaround 债。

直接上级消息箱 `PM07-1474` / thread `01a0d3bf-2b25-77e1-9cee-4be2603b24a0`；Worker 消息箱 `WORKER-PM07-1474`，再上级 `SUPERVISOR`。唯一工具 `/work/xui/tools/role-mailbox/role-mailbox`，共享 `/work/xui/.local/role-mailbox/state.sqlite3`。首次核验后 report status，临时指令明确 ack，阻塞/待裁决/交付以对应 report 上报 PM07；普通实现细节自主解决，真正产品/ownership冲突沿 Worker→PM07→Supervisor。新相关文档先 fetch/read/实际集入，再向 PM 回执所读版本和集成 HEAD。

## 冻结函数合同

```go
func BuildCollectionBundle(revision drafts.NodeRevision, quota traffic.NodeQuotaPolicy) (*bundle.Bundle, error)
```

输入 `revision` 必须是 caller 经真实 `CompileFrozen` → `CreateRevision` 得到的**已持久返回值**；本函数消费同一对象的 `RevisionID` 和 `Frozen.Compiled`。`quota` 是 caller 从 `GetNodeQuota(ctx, compiled.NodeID)` 显式取得的 Node A policy；缺行的原 `NotFound`/`sql.ErrNoRows` 停在 caller，不生成默认 policy，也不调用本函数。纯函数不接收 context、repository、Draft/Client reader 或另一个编译产物。

依次调用 `traffic.BuildCollectionPolicy(quota, revision.Frozen.Compiled)` → 返回文档的既有 `MarshalJSON()` → `compiler.BuildDeploymentBundle(revision.RevisionID, revision.Frozen.Compiled, json.RawMessage(policyJSON))`。成功返回现有 `bundle.xui/v2`，Manifest 的 revision/node/Core/version 取同一 revision/compiled，Core component 直接用 compiled final JSON，traffic-policy component 携带原 mode 与三组 final ClientID/CoreEmail、InboundID/Tag、OutboundID/Tag 映射及原序。所有调用均一次，不重编译、不从 JSON 反推、不从最新 Draft/身份补 maps、不生成 ID、不读写 DB/SSH/Node、无缓存或第二 truth。

上述三个 provider 任一失败都返回 `nil` Bundle；仅以 `%w` 加最短阶段上下文，保留 provider 的 `errors.Is/As` cause，不回显配置/凭据。错 Node、缺/非法 mode、非法或冲突 maps 由 `BuildCollectionPolicy` 报具体原因；策略编码由现有 `MarshalJSON` 报错；非法 Core JSON 由既有 builder/AddComponent 报错。本片不重复 quota/domain/schema 校验，不解释 `QuotaBytes` 或 0 额度；caller 所给 revision 的持久来源是前置条件，本函数不虚构 DB 校验。不得在错误时返回半成品 Bundle。

这是不可再拆的薄组合：必须从同一 revision 的 compiled 先投影并严格编码策略，再交既有 builder，才能保证本次输出配对。它只交 C19-F01 的 Bundle 组装子片，不计完整 `PrepareDeployment`/F01，也不计完整 PM10 F09。资格/B额度/启用与到期、Push/SSH、Node Apply/实际运行 Core 与 maps 配对、applied、Agent 周期与失败恢复均不在本片；不以 collection policy 冒充完整可部署限制。

## Reference 与最小证明

PM07 已实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go`：`startXray` 载入确定的 Core 配置，`-test` 在载入/构造后止步于启动前。采用“同次已生成最终 JSON 作为配置组件，检查与运行仍为后继”的边界；不采用该 CLI 的默认文件、环境或 stdin 查找作为 XUI 配置 fallback，也不把 `-test` 当作已应用。Worker 自己再实读适用源码并在本 task 记 commit/文件/采用与拒绝；本仓 `internal/contracts/bundle/bundle.go` 及 Node `inspect_bundle.go`/`extract_bundle.go` 是 wire 直接权威，不加外部容器。无需普通库研究专项。

定向真实链：同一生产迁移 Controller SQLite 持久 Node/Quota/Draft/GlobalClient/Binding，**一次** `CompileFrozen` 后 `CreateRevision`，用其已持久返回值和显式 `GetNodeQuota` 调本函数；JSON wire 往返，再调用既有 `InspectBundle`/`ExtractBundle`。逐项核 revision ID、node/Core/version、final Core JSON、严格四字段策略的 mode 与三组 final maps 原值和顺序。冻结后修改原 Draft/Client/Binding 再组装，证明不补最新值；输入 compiled/策略和持久业务状态不变。错 Node、非法 mode/maps/Core JSON 各返回 nil 产物和具体 cause，失败前后输入与持久状态不变。缺 A 只验证原 GetNodeQuota NotFound，不给组装函数造空 provider。可定向复用既有 PM06/PM10 集成测试的真实 fixture 形状，不复制其全套终验。

只跑本片 `go test ./internal/controller/deployment -run '^TestBuildCollectionBundle' -count=1 -v`、gofmt 和 `git diff --check`；PM07 对固定产品 head 独立执行。Worker 提交 detached commit，回报精确 commit/路径、PASS/SKIP、Reference、调用与数据流、限制，并在本 task 写实现证据；PM07 独占验收/返修、集成、唯一 PR 合并、README/catalog/tracking 与 Worker 生命周期。不得把测试数量或 Bundle 组装当作实际 Apply。

保全共享 `/work/xui` 与 `.local`、c002 目录/锁、六个 PM17 preservation refs、旧 stack、role-probe、旧 #222/#223；不广泛 prune、移动或回收他人资源。

## Worker 实施与验证证据

- 文档取得：从 detached `52b3577b51f49416ca8c1b58240c47942eceb93c` 启动并 fetch；本 task 与 PM07 README 取该提交（blobs `9a984ea0`、`2f49f3b9`），STATUS 取已合并 #1476 的 `6a09d6627e82a4534a17cbae3f4b99456246a267`（blob `dcf9bf57`）。三者均已在本树，`origin/main` 的 `a3db9ae21f65b513a3861d03fcb02e522fe45e3f` 为祖先；已通过 Worker 消息箱给 PM07 精确版本回执。
- 新增 `internal/controller/deployment/collection_bundle.go`：`BuildCollectionBundle` 从已持久返回的同一 `NodeRevision` 取得 `RevisionID` 与 `Frozen.Compiled`，依次一次 `BuildCollectionPolicy`、文档原 `MarshalJSON`、一次 `BuildDeploymentBundle`；每段失败 nil Bundle，`%w` 保留 provider cause。函数不读库、不重编译、不补最新身份或默认 quota，不写状态。当前 `BuildCollectionPolicy` 成功后已 Validate，`MarshalJSON` 的错误出口按合同保留，但现有真实 provider 无可构造的正常输入失败例。
- 真实链：生产 Controller SQLite 迁移至 2012，同库持久 Node/Quota/Draft/GlobalClient/Binding；一次 `CompileFrozen` → `CreateRevision` 的已持久返回值 → 显式 `GetNodeQuota` → 本函数 → Bundle v2 JSON wire 往返 → Node `InspectBundle`/`ExtractBundle`。双入站同一 Client、一出站、CoreEmail 异于展示身份；检查 revision/node/Core/version、final Core JSON、严格四字段 policy 的三组 ID/identity/tag 原值与顺序及三种 mode。冻结后实际修改 Draft/Client/Binding，输出仍只取旧 revision；输入 revision 不变，组装期同一连接 `total_changes()` 不变。
- 反例：缺 A policy 停在原 `GetNodeQuota` NotFound/`sql.ErrNoRows`，未调用组装；错 Node、缺/非法 mode、非法/冲突 maps 与非法 Core JSON 均 nil Bundle、阶段和具体 cause 可追溯。单测检查输入不变，真实同库反例检查持久状态不变。不解释 QuotaBytes/0 或资格，未做 Push/Apply、实际 Core/maps 配对、运行确认或 Agent 周期。
- Reference 实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go`：`startXray` 加载配置并构造 server，`-test` 在 `server.Start` 前返回。采用已生成 final Core JSON 供既有 Bundle/Node 后继检查的边界；拒绝 CLI 默认文件、环境、stdin 查找作为 XUI fallback，拒绝将 `-test` 视作已应用。Bundle wire 仍以本仓 `internal/contracts/bundle/bundle.go` 和 Node Inspect/Extract 为准。
- 定向命令 `/home/capi/.local/go1.27.1/bin/go test ./internal/controller/deployment -run '^TestBuildCollectionBundle' -count=1 -v`：2 顶层、12 子例 PASS，0 SKIP；仅本片测试。格式与 diff 检查随 detached 提交前完成；PM07 固定产品 head 验收见下节。本片没有新增 workaround 债，不计完整 C19-F01/F09。

## PM 独立验收与 Worker 生命周期

- 唯一产品 [PR #1477](https://github.com/wcyws/xui/pull/1477) 的固定产品 head 为 `a9f1ef098eb6e56484eba7fa5ef1b5f1c3f88e96`，与 Worker 干净 detached final 相同；`internal/controller/deployment` tree 为 `16df169ec01670e919ad61476d45ae73d382d166`。[PM 独立验收](https://github.com/wcyws/xui/pull/1477#issuecomment-5816007836)已读回：29 行生产函数依次真实调用三 provider，失败 nil Bundle/%w；仅本 task 和三本片产品/测试文件由 Worker 修改。PM 在自身 assigned cwd 对固定 head 执行 `/home/capi/.local/go1.27.1/bin/go test -mod=readonly -count=1 -timeout=2m -v ./internal/controller/deployment -run '^TestBuildCollectionBundle'`，2 顶层、12 子例 PASS，0 SKIP；三 Go 文件 `gofmt -l` 为空，`git diff --check origin/main...HEAD` 通过。真实同库链与范围限制见上节及验收评论，不重复运行下游终验。
- Worker `WORKER-PM07-1474` / thread `01a0d3c6-b623-7a82-9a22-c19d66dfd2a2`，assigned `/work/xui/.worktrees/pm07-c19-f01-worker-1474`，从冻结 task `52b3577b51f49416ca8c1b58240c47942eceb93c` 启动。原生创建响应、live/list 核 `gpt-6-sol/high`、`danger-full-access/never`、独立 cwd 和非空 turn `01a0d3c7-5ee5-74e0-a3b9-b2c1fd363987`；该 turn 自然 completed/error=null，最后 item 为 `agentMessage final_answer`。delivered 消息 92 已由 PM07 依据上述验收评论登记 accepted；原生 archived 列表读回同一 thread，干净 detached 工作树已精确回收。无 Active Worker，旧 Role/保全资源未动。
- PM07 在同一 PR 仅补本 README、task 最终证据及 catalog 两文件 C19-F01 的 input/output/responsibility/state_contract/test/debug_event 六字段；534 IDs 与 name/owner/points/calls/callers/edges/API 保持。PR 的最终 exact head/合并结果及下游消费由 [tracking #7](https://github.com/wcyws/xui/issues/7) 和 PR 实际状态给出；本 task 无待 PM 验收占位或未获准债。

Zcode: none（本片是 Codex 主线直接依赖，不可投；公开 Reserve #287 未有新 Reference ID，#288/#289/#292 的相关 DTO/UI/formatter 触发未因本片出现；公开 ready/claimed/review 队列为空）。
