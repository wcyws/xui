# Wave 2 下一切片复核：N00-F01 合同补正（2026-08-09）

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## 结论

从不早于 `main` `46d348f064fc24ff32bd69ae97c874aa77e0a9bd` 的干净基线，唯一启动 PM01 既有 `N00-F01 InitNode(config)` 合同补正。该 Function 已随 PR #31 计入完成，本切片不新增 Function ID、不重复增加 1 个完成 Function，也不重复增加 3 points；只把原始合同仍缺失的权威 Node ID、`state.db` 和最小默认 meta 接入现有生产 CLI。

不得把已合入的 `N03-F05` 当作 production writer。它只是 generic `SetMeta` provider；只有 `N00-F01` 的真实 CLI 生命周期完成 `OpenStateDB -> MigrateStateDB -> NewMetaRepository -> SetMeta("node.id", nodeID)`，并通过重开 DB 与 `N08-F02` consumer 验证，`node.id` producer blocker 才解除。

## 现场基线

- 环境：Linux，`uid=0(root)`，完全文件系统访问；Go `1.25.0 linux/amd64`。
- `git fetch --all --prune` 后，Reviewer 起点 `HEAD == main == origin/main == 46d348f064fc24ff32bd69ae97c874aa77e0a9bd`；detached worktree 干净。
- GitHub：PR #67 已合入；无活动产品 PR，仅 PR #14/#15/#47 三个 Dependabot Web PR。Open 产品 issue 只有 PM tracking #5/#7/#17/#21/#22/#38/#41；远端产品分支只有 `main`。
- fresh `go vet ./...` 与 `go test -count=1 ./...` 全部通过；14 个有代码/测试的 Go package 通过，两个 migration package 无测试文件。
- 当前 `InitNodeConfig` 只有 `AgentBinary/ServiceUser/UDSSocket/DryRun`；当前生产顺序是 `detect -> dirs -> agent -> units`。`cmd/xnode` 只有 `bootstrap`，没有 `init --json`；生产代码没有打开、迁移或写入 Node DB。
- 当前已存在且可直接消费：`OpenStateDB`、`MigrateStateDB`、`NewMetaRepository`、`GetMeta`、`SetMeta`，以及 PM08 读取 exact `node.id` 的 `BundleTargetValidator`。

## 候选比较

| 候选 | 当前真实就绪度 | 主链价值 | 风险/缺口 | 裁决 |
|---|---|---|---|---|
| PM01 `N00-F01 InitNode` 合同补正 | 全部 DB/meta provider 已合入；现有 CLI/installer 可直接扩展 | 闭合 Controller Bootstrap 到本机身份、解除 N08-F02 生产 blocker | 需明确旧 CLI 兼容、身份重入与部分失败恢复 | **唯一选择** |
| PM03 `C05-F01 Dial` | `AuthMaterial` 已存在，但 transport 目录为空 | SSH trunk 扇出高 | endpoint/host-key/keepalive/connection ownership 尚未冻结；单做 Dial 仍不能触发远端 init | 暂缓 |
| PM06 `C14-F01 CreateTransport` | PM05 最小 IR 已存在，transport 目录为空 | compiler 前置 | 默认物化需 Xray Reference；当前无真实 compiler consumer，不能优先于已暴露身份 blocker | 暂缓 |
| PM08 Slot / N08 后续 | N08-F02 已合入 | 后续部署主链 | Slot schema、A/B 初态、active invariant、N07 provider 或 policy schema仍缺失 | 阻塞 |
| PM00 `C00-F03 RunControllerMigrations` | DB open/migration runner 已存在 | Controller composition root | 仍无真实领域 migration provider或 controller entrypoint；空列表会伪完成 | 阻塞 |

选择不是机械续做 PM01：`C05-F01` 与 `C14-F01` 都是合理 Wave 2 起点，但前者仍缺连接生命周期合同，后者仍需 Reference 冻结默认值；`N00-F01` 已具备全部 production provider，并且是当前唯一已被合入 consumer 明确暴露的 happy-path blocker。

## 既有接口与兼容性冻结

### Go interface

- 保持 public entry `install.NewBootstrapper().InitNode(cfg)` 和返回形态 `result.Result[InitResult]`；不新建替代 orchestrator。
- `InitNodeConfig` 保留现有 `AgentBinary`、`ServiceUser`、`UDSSocket`、`DryRun` 字段及语义，新增：
  - `NodeID string`：必填的权威 Node ID；
  - `StateDBPath string`：可选覆盖；空值默认 `filepath.Join(Layout.Path("var"), "state.db")`；
  - `Root string`：可选 layout root；空值保持 production `/`，非空值设置现有 `Layout.Root`，不得另建第二套 layout。
- `InitResult` 可新增 `NodeID`、`StateDBPath` 与 `state` step 的可观察字段；现有 Environment/Layout/Agent/Steps 字段不删除、不改名。
- 不加入 `APIPort`。原始 v2.0 的 N00 logical input 提到 API port，但当前权威 PRODUCT/ARCHITECTURE 明确 Node 只监听 UDS、不提供 TCP 管理 API；现有 `UDSSocket` 是兼容后的有效配置。

### CLI

- 保留 `xnode bootstrap`，保留现有 flags 和 human-readable 输出；这是兼容入口，不改名删除。
- `bootstrap` 增加 `--node-id`（必填）、`--state-db`（可选）和 `--root`（可选）；缺少 Node ID 必须在任何主机写入前稳定失败，不能再返回“成功但无身份”。
- 同一 N00-F01 adapter 新增规范入口 `xnode init`；它与 `bootstrap` 使用同一个解析后 config 和同一个 `InitNode`，不得复制编排。
- `xnode init --json` 是 PM03 `C07-F06` 的后续稳定 provider seam：`--json` 表示 stdout 输出 `InitResult` JSON；Node ID、路径和既有 installer 参数仍通过 flags 传入，不在本切片发明第二套 stdin schema。错误写 stderr、进程非零退出，stdout 不混入 human 文本。
- `bootstrap --json` 与 `init --json` 都使用同一 JSON printer；不得让两个命令产生两套 schema 或行为。未来 C07-F06 应向 `init` 同时传入 Controller-owned Node ID 与已上传的 agent binary path；不得依赖隐式 hostname/ID 或第二套 state initializer。

## Node ID 与 default meta 冻结

- 权威 Node ID 只能来自 `InitNodeConfig.NodeID`，最终由未来 PM03 `C07-F06 InitializeNodeState(plan)` 从 Controller Bootstrap plan 传给远端 CLI。Node 端不得生成 UUID、读取 hostname 代替、trim 后静默改值或沿用 Bundle 中的 ID。
- 输入必须非空且无首尾空白；合法值逐字节保存。重入时 same exact ID 成功；若 DB 已有不同 `node.id`，必须在任何覆盖前以结构化 identity-conflict 失败。
- exact metadata vocabulary 是 `node.id`。PM01 state core 应声明 provider-owned常量供 installer 使用；PM08 现有 `deploy.NodeIDMetaKey` public 名称与值保持兼容，不要求本切片重写 PM08 行为。
- 本切片 default meta 的精确最小集合只有一行：`node.id = <exact NodeID>`。
- 不新增 `node.schema`、`schema`、`api.port`、`node.api_port`、hostname、版本、slot 或时间戳 meta。DB schema version 已由 `schema_migrations` 权威维护；API port 与 UDS-only 产品边界冲突；其余字段没有已冻结合同。

## State DB 编排、ownership 与恢复

生产顺序固定为：

```text
validate config (zero writes)
  -> DetectNodeEnvironment
  -> CreateNodeDirectories
  -> initialize state
       OpenStateDB(path)
       -> MigrateStateDB(db)
       -> NewMetaRepository(db)
       -> GetMeta("node.id") for re-entry/conflict decision
       -> SetMeta("node.id", exact NodeID)
       -> close db
  -> InstallAgent
  -> InstallSystemdUnits / daemon-reload
```

- `Bootstrapper` owns only the DB handle it receives from `OpenStateDB` and must close it on every later success/failure path。Repository 不 open/migrate/close。
- close failure is a state-step failure and preserves its cause；success不得返回仍由 installer 持有的 live DB。
- `MigrateStateDB` can commit v1 before meta write. If later meta write fails, do not delete DB/schema; retry reopens and idempotently migrates before retrying the write。
- `SetMeta` remains a generic UPSERT, but N00 orchestration must protect identity：missing key writes；same exact ID may replay `SetMeta`；different existing ID fails without overwrite。
- State initialization precedes agent and units so a fresh host never receives runnable service wiring before its identity DB is ready。Existing detect/dirs order remains；existing agent-before-units relation remains。
- This is fail-forward, not a host-wide transaction。Directory/schema/meta artifacts are not removed on downstream agent/unit failure；agent install already uses atomic rename and units keep their current per-file behavior。Retry with the same config resumes idempotently。No rollback may delete a pre-existing DB, overwrite a prior Node ID, remove a live binary or erase an existing unit。
- Unit install remains last。`daemon-reload` failure returns the units step error；committed identity remains for retry and must not be compensated away。

## Function owner、路径与边界

- Active ownership is PM01。`N00-F01` catalog implementation owner remains **Worker** (`WP-PM01-004` historical source), so PM01 creates one Worker for this existing Function correction；PM handles integration/review, not a second Function implementation。
- Allowed product paths：
  - `internal/node/install/bootstrap.go`、`bootstrap_test.go`、`types.go`，以及同包为注入 state lifecycle / identity error 所必需的最小文件；
  - `cmd/xnode/bootstrap.go`、`version.go`、`cli_test.go`；
  - `internal/node/state/core/meta.go`、`meta_test.go` only for the stable `node.id` provider vocabulary constant, with no repository behavior change；
  - PM01 Worker note、PM01 README status。
- Allowed catalog sync：只更新 `N00-F01 -> N03-F01/F02/F04/F05` active calls；不改 Function ownership/count/points。
- Forbidden：PM03 SSH/bootstrap implementation、PM08 Bundle/Slot behavior、N03-F03、任何 N01/N02/N07/N08 Function、domain migrations/schema、Controller code、Xray code、`go.mod/go.sum`、system user creation、service enable/start、layout rename or `/var/lib/xui` to `/var/lib/xnode` migration。
- Do not fold N00-F02..F06 fixes into this slice。现有文件/agent/unit行为除为插入 state step 所需外保持不变。

## TDD、真实 CLI 集成与验收

1. RED first：blank/whitespace Node ID fails before detect/dirs/agent/unit；default DB path and explicit override are exact。
2. Verify order and stop points with injected fakes：`detect -> dirs -> open -> migrate -> repo -> get/set -> close -> agent -> units`；每个 state phase 失败后 agent/unit均未调用，DB close occurs exactly once when a handle exists。
3. Fresh DB：只创建 `schema_migrations`/`node_meta`，default meta只有 exact `node.id`；close/reopen 后值保持，PM08 validator exact-match succeeds。
4. Replay same config twice succeeds with one `node.id` row；different Node ID fails and old bytes remain unchanged。Migration/meta/close、agent、unit failure均可用同 ID 重试；不得靠测试 SQL seed证明 production writer。
5. Existing bootstrap CLI flags/output compatibility tests remain。Add `init --json` success/error tests and JSON-only stdout assertion。
6. Real CLI integration：build real `xnode`，以 temp root、real executable agent source and `--dry-run` run `xnode init --node-id <id> --root <tmp> --json`；inspect/reopen `<tmp>/var/lib/xui/state.db`，rerun same ID，then prove different ID is rejected without mutation。不得触碰 host production paths or real systemd。
7. Fresh `gofmt -l`、`git diff --check`、focused `-count=100`、focused race、`go vet ./...`、`go test -count=1 ./...`、allowed/forbidden path audit全部通过。
8. PR/PM handoff必须明确：这是 N00-F01 correction；Function declarations/completed count不变；N03-F05不是 writer；只有真实 CLI evidence解除 N08-F02 blocker。

## Reference 需求

本切片不改变 FHS layout、unit模板、systemd user、Xray安装语义或外部协议，因此不需要新增 Reference checkout，也不修改 `reference_manifest.yaml`。若实现试图改变目录、unit或安装恢复语义，必须停止扩张并由 PM 另行提出具体 Xray-install Reference 问题；不能借本修复顺手重做 installer。

## PM03 / PM08 后续交接

- Provider：PM01 N00-F01 exposes `xnode init --json` and persists exact `node.id`。
- PM03 consumer：`C07-F06 InitializeNodeState(plan)` later invokes that seam over `C05-F05 RunStream`, passes Controller-owned Node ID and receives structured `InitResult`；不得远端 SQL seed或自行创建 state DB。
- PM08 consumer：existing `N08-F02` continues reading exact `node.id` through `MetaReader`；after this correction its production happy path can be exercised without test-only seed。
- `C07-F06` remains unimplemented and blocked by PM03 SSH RunStream；本切片只交付远端 CLI provider，不把 Controller orchestration记为完成。

## 下一步

Supervisor creates one independent PM01 task from current `main`; PM01 creates one N00-F01 Worker and keeps the total formal-session limit at 2-3。PM/Worker complete TDD, real CLI integration, two-axis review and a Ready PR；Reviewer stops here and does not implement, start roles or merge。
