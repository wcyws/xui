# C23-F09 — 同次编译映射到四字段 collection policy 投影

完整匹配策略、真实资格、Bundle/Node 单例消费已由后继 [#1494 已验收 task](c23-f09-matched-policy.md) 承接；本文件保存已交 #1464 的四字段 `BuildCollectionPolicy` 合同、固定验收和兼容用途。四字段 wire 仍供采集，但不代表完整限制；旧 Worker 不恢复。

[Function #1464](https://github.com/wcyws/xui/issues/1464) · [PM10 tracking #715](https://github.com/wcyws/xui/issues/715) · [当前 Reviewer 修正](https://github.com/wcyws/xui/issues/1403#issuecomment-5815132957)。PM10 是唯一产品 PR 的集成、验收、合并 owner；本片不计完整 C23-F09 的 2 points。

## Worker route 与冻结合同

从 `docs/README.md` 唯一入口完整读 `USER_REQUIREMENTS`、`DELIVERY`，再以本 task 为 Worker route。按实现读取 PRODUCT 的产品定义、中心保存与节点应用、两层流量与限制/清零、Node usage、Core 扩展及不可违反边界，ARCHITECTURE 的总体与依赖方向，catalog README 后的 C23-F09、C19-F01、C17-F01/F09、C10-F06/F08、C23-F01 和直接 CSV/edge/API 合同。按动作读 GITHUB 和 CODEX_ROLE_WORKFLOW；Worker 不读、管理或等待 Zcode。只需追溯上述 Reviewer 修正；旧 F06 立即任务推荐已撤回，不展开 USER_DIALOGUE、archive、全部 PM/STATUS 或旧 F07 Role。

在 `internal/controller/traffic` 交付一个可直接调用的纯转换：

```go
func BuildCollectionPolicy(quota NodeQuotaPolicy, compiled compiler.CompiledNode) (trafficpolicy.TrafficPolicyDocument, error)
```

调用方从 `storetraffic.Repository.GetNodeQuota(ctx, nodeID)` 取得显式 A policy，并把同次 `drafts.FrozenCompilation.Compiled`（以后也可取已创建 revision 的 `Frozen.Compiled`）原值传入；两者 NodeID 必须非空且相同。输出只用既有四字段：`NodeUsageMode=quota.Mode`；按原序将 `compiled.ClientIdentities` 的 ClientID/CoreEmail、`InboundBindings` 的 InboundID/Tag、`OutboundIdentities` 的 OutboundID/Tag 投影到 `TrafficPolicyDocument` 的三组映射。新建输出切片，不改输入。复用既有 `TrafficPolicyDocument.Validate` 和 `MarshalJSON` 的严格合同；缺/非法 mode、错 Node、非法或冲突映射都返回零文档与保留具体原因的 error。缺 A policy 由现有 `GetNodeQuota` 返回 NotFound/`sql.ErrNoRows`，不调用投影、不创建默认。

不裁决 `QuotaBytes`、Client B 额度、启用/到期/资格及 0 额度语义；不读 DB/Draft/最新 C09-F08 补 maps，不重编译或从 JSON 反推，不写 Bundle、节点或 usage，不新增协议、持久真相、缓存或配置。PM07 C19-F01 是后继 caller，未来从同一 revision 取 compiled 与策略后再交 C17-F09；本片不实现该调用方，不声称实际 Core、应用、周期采集或完整 F09 已完成。

直接 provider：PM10 `NodeQuotaPolicy`/`GetNodeQuota`（migration 2010）；PM17 `CompileFrozen`/typed revision；PM06 `CompiledNode` 的 final JSON 与 maps；PM10 现有四字段 `trafficpolicy.TrafficPolicyDocument`。`internal/node/traffic/collect_once_integration_test.go` 的同次 maps 手工转换仅是现有测试证据，本片将转换提供为正式 Controller 入口，不搬动该文件。

## 路径、最小证据与通信

唯一产品分支 `codex/pm10-c23-f09-collection-policy`；PM 从已发布本 task 提交分配 `/work/xui/.worktrees/pm10-c23-f09-worker-1464` 的 detached 树。Worker 只改 `internal/controller/traffic/collection_policy.go`、`collection_policy_test.go`、真实 provider 集成例确需时的 `collection_policy_integration_test.go` 和本 task；不改 PM10 README/catalog、其他 owner 产品、共享类型、repository/migration、Agent/Apply/Bundle/UI。无业务删除、获准未完成债或第二产品 PR。PM 独占 README 和 C23-F09 精确 catalog 字段；Worker 将跨路径问题报 PM。

最小证明：同一真实已迁移 Controller SQLite 中持久写入 NodeQuotaPolicy、Draft、GlobalClient、Binding；对双入站同一 Client、一个 outbound、CoreEmail 不同于展示身份的输入只调用一次真实 `CompileFrozen`。三种 mode 各经 `GetNodeQuota` → 本投影 → 严格四字段 JSON 往返，逐项比对同次 final maps 的 ID、identity/tag 与顺序。错 Node、缺/非法 mode、非法 maps 返回零文档/cause；缺 A 仍由 repository 报 NotFound；检查输入及持久业务状态在投影前后不变。PM 在精确 PR head 独立复跑定向测试、核 diff/gofmt；无需重跑 Core/Controller 轮询或后继 C19-F01/N08-F06/N02-F09/PM01。

Reference 实际源码起点：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/dispatcher/default.go`、`app/proxyman/{inbound/always.go,outbound/handler.go}`、`app/stats/command/command.go`；`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/xray/{api.go,inbound.go,client_traffic.go}`。按 REFERENCES/manifest 核实际 checkout 并读适用源码；采用 Xray 原 `user>>>email`、inbound/outbound tag 名与 `reset=false` 的只读统计事实，拒绝以 stat name、3x-ui email/额度字段推定 XUI canonical ID、revision、资格或已应用状态。不复制 Reference 代码。

Worker 消息箱 `WORKER-PM10-1464`，直接上级 `PM10-1464` / thread `01a0d3a0-f210-72f0-90a4-6b8b386b7ad9`，再上级 `SUPERVISOR` / thread `01a0d38f-5594-75e3-91dd-e234992a3fd5`。统一入口 `/work/xui/tools/role-mailbox/role-mailbox` 与共享 `/work/xui/.local/role-mailbox/state.sqlite3`；首次核验后 `report status`，临时指令 `ack`，阻塞/待裁决/交付用对应 report。普通技术自主处理，真实产品或授权冲突沿 Worker→PM→Supervisor。相关文档新版本发布后按 GITHUB fetch/read/实际集成并给 PM 精确回执。Worker 提交 detached commit、列精确路径、Reference、命令/PASS/SKIP、数据流与剩余边界；PM 独立验收并登记 accept。

Worker 实际 App Server thread `01a0d3a5-6a82-7b20-aaf1-daf3f4302a72` 从 detached `4523c7251fbb63200e3b4980b43a3331cb1e4759` 启动；首个非空 turn `01a0d3a5-caf7-7ed3-93a3-846f229fd06d`、`gpt-6-sol/high`、`danger-full-access/never` 与独立 cwd 已核。最新 turn `01a0d3ab-656c-77a0-bf1e-059a73c770ae` 自然 completed/error=null 并有 final answer，最终干净 detached HEAD `0f004d51210291e458e0fd252281c6344507cb4e`。PM 已通过消息箱接受交付 85，原生归档并从 archived list 读回，再精确回收干净 Worker 树；资源终态记于 [#715](https://github.com/wcyws/xui/issues/715)。

## Worker 实施与 PM 固定验收

- `BuildCollectionPolicy` 只读取显式 quota Mode/NodeID 与 caller 同次 `CompiledNode` 的 NodeID/三组 final maps，新建四字段切片并调用既有 `TrafficPolicyDocument.Validate`；缺 A 仍由 `GetNodeQuota` 报 NotFound。未解释 QuotaBytes 或 B 资格，未读写持久状态。
- 定向命令：`/home/capi/.local/go1.27.1/bin/go test ./internal/controller/traffic -run 'TestBuildCollectionPolicy' -count=1`，PASS、0 SKIP。真实迁移至 2012 的同一 Controller SQLite 中持久写入 Node/Quota/Draft/Client/Binding，只调用一次 `CompileFrozen`，双入站同 Client、一出站、CoreEmail 区别展示值；三 mode 经 `GetNodeQuota` 投影、逐项比对原序 final maps 和严格四字段 JSON 往返。错 Node/冲突映射零结果保因，输入及数据库 `total_changes()` 不动；缺 A 保留 `ErrNotFound` 与 `sql.ErrNoRows`。
- Reference 实读：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/dispatcher/default.go`、`app/proxyman/inbound/always.go`、`app/proxyman/outbound/handler.go`、`app/stats/command/command.go`；`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/xray/api.go`、`inbound.go`、`client_traffic.go`。采用 Xray 原 user email 与 inbound/outbound tag 统计身份、`reset=false` 只读事实；不把 3x-ui 的 email/额度字段当作 XUI 稳定 ID、资格或已应用状态，未复制源码。
- PM 未合并纯文档版本已按通知读并集入 detached 树：README `d7b9eb7b`→`880f27bb`（blob `f8815ea6`）；catalog `ce660baf`→`8432e77f`（blobs `fdec9c65`、`4ba908f1`），已由消息箱精确回执。产品 task 合同仍冻结于 `4523c725`。
- PM 验收返修：`b0c4a81a1230f3ca3d4968c4bd0f35c604886c59` 仅在真实同库集成测试打开 DB 后加 `db.SetMaxOpenConns(1)`，使连接级 SQLite `total_changes()` 前后读数固定在同一连接；产品函数未改。复跑上述原定向命令 PASS、0 SKIP，gofmt 与 `git diff --check` PASS。
- PM 在唯一产品 [PR #1467](https://github.com/wcyws/xui/pull/1467) 精确 head `306d586017278bdc3c42a213340a002e68cc7764` 独立验收，三产品文件与 task 的 blob 均与 Worker 相同；`/home/capi/.local/go1.27.1/bin/go test -mod=readonly -count=1 -timeout=2m -v ./internal/controller/traffic -run '^TestBuildCollectionPolicy'` 两主例、14 子例 PASS，0 SKIP，gofmt 与 diff 检查通过。同一真实 ControllerDB 迁移 2012、显式 Quota/Get、持久 Draft/Client/Binding → 一次 CompileFrozen → 三 mode/三组原序 final maps → 严格四字段 JSON 往返；失败零文档保因、缺 A NotFound，输入和持久业务状态不变。[PM 固定验收评论](https://github.com/wcyws/xui/pull/1467#issuecomment-5815407085)已读回。
- 产品 PR #1467 已以 merge `38e8ee0f3d18b836e71eb5f91b8b14bc5f107f4c` 入 main，#1464 CLOSED。仅本四字段纯投影子片完成；完整 F09 两点、资格/额度、Bundle/Apply、实际 Core/maps 配对和 Agent 周期调用仍由后继承担。PM07、PM01、PM08 的公开 consumer 交接与产品分支回收见 [#715](https://github.com/wcyws/xui/issues/715)；本 task 的最终状态文字由纯文档 [#1468](https://github.com/wcyws/xui/issues/1468) 收口。
