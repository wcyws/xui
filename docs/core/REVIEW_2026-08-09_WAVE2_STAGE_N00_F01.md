# 技术合同：N00-F01 合同补正（2026-08-09）

`N03-F05` 是 generic `SetMeta` provider；`N00-F01` 的真实 CLI 生命周期负责 `OpenStateDB -> MigrateStateDB -> NewMetaRepository -> SetMeta("node.id", nodeID)`，并通过重开 DB 与 `N08-F02` consumer 验证。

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
- public `xnode init --json` 的本地安装合同：`--json` 表示 stdout 输出 `InitResult` JSON；Node ID、路径和既有 installer 参数仍通过 flags 传入，不使用第二套 stdin schema。错误写 stderr、进程非零退出，stdout 不混入 human 文本。
- `bootstrap --json` 与 `init --json` 都使用同一 JSON printer；不得让两个命令产生两套 schema 或行为。本地入口显式接收 Node ID 与已有 agent binary path。当前 Controller 下载校验后调用 `bootstrap-managed --json`，完整链见 [PM03 合同](../pm/PM03/workers/bootstrap-managed-node.md)；不能沿用旧上传/init 调用说明。

## Node ID 与 default meta 冻结

- 权威 Node ID 只能来自 `InitNodeConfig.NodeID`，Controller 管理安装的身份来自冻结 Bootstrap plan，经其独立 CLI adapter 传入同一初始化器。Node 端不得生成 UUID、读取 hostname 代替、trim 后静默改值或沿用 Bundle 中的 ID。
- 输入必须非空且无首尾空白；合法值逐字节保存。重入时 same exact ID 成功；若 DB 已有不同 `node.id`，必须在任何覆盖前以结构化 identity-conflict 失败。
- exact metadata vocabulary 是 `node.id`。PM01 state core 提供常量供 installer 使用；PM08 的 `deploy.NodeIDMetaKey` 保持相同值。
- default meta 的精确最小集合只有一行：`node.id = <exact NodeID>`。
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

## 真实 CLI 集成与验收

1. blank/whitespace Node ID fails before detect/dirs/agent/unit；default DB path and explicit override are exact。
2. Verify order and stop points with injected fakes：`detect -> dirs -> open -> migrate -> repo -> get/set -> close -> agent -> units`；每个 state phase 失败后 agent/unit均未调用，DB close occurs exactly once when a handle exists。
3. Fresh DB：只创建 `schema_migrations`/`node_meta`，default meta只有 exact `node.id`；close/reopen 后值保持，PM08 validator exact-match succeeds。
4. Replay same config twice succeeds with one `node.id` row；different Node ID fails and old bytes remain unchanged。Migration/meta/close、agent、unit failure均可用同 ID 重试；不得靠测试 SQL seed证明 production writer。
5. CLI 验证覆盖既有 bootstrap flags/output 兼容性、`init --json` 成功/错误及 JSON-only stdout。
6. Real CLI integration：build real `xnode`，以 temp root、real executable agent source and `--dry-run` run `xnode init --node-id <id> --root <tmp> --json`；inspect/reopen `<tmp>/var/lib/xui/state.db`，rerun same ID，then prove different ID is rejected without mutation。不得触碰 host production paths or real systemd。
