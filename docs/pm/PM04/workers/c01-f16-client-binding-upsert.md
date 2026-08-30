# C01-F16 — ClientRepo.UpsertBinding

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务

实现唯一 Function C01-F16 `ClientRepo.UpsertBinding(ctx, binding)`。内部能力是把 caller-owned
`NodeClientBinding` 原子写入 Controller SQLite 并返回已提交对象；不宣称 service/API 或用户可达。

## 冻结合同

- 输入/输出：`clients.NodeClientBinding` → `clients.NodeClientBinding`。
- 最小字段：`NodeID string`、`ClientID string`、`InboundIDs []string`、`Enabled bool`、
  `CreatedAt time.Time`、`UpdatedAt time.Time`。`ClientID` 即 stable ClientRef；不得加入 GlobalClient
  credentials、`xray_user_stat_identity`、Traffic Policy、quota、expiry、reset 或 compiler/map 字段。
- 直接 callers：C09-F04、C09-F05；直接 callee：无；debug event：`BINDING_REPO_UPSERT`。
- 表唯一键：`(node_id, client_id)`；两个字段分别外键引用 `nodes(id)` / `clients(id)`，保持 RESTRICT/no-cascade
  语义；`inbound_ids` 必须无损保存/恢复 slice，`enabled` 必须保存/恢复布尔值。
- 合法调用只进入一次现有 caller-owned `TxRunner`。同一事务内确认 node/client 引用存在并执行 upsert；
  insert 生成同一 UTC created/updated time，update 只替换 `inbound_ids/enabled`、保留 created time、刷新
  updated time。返回值必须反映实际提交时间；任何失败不产生部分状态。
- 最小错误语义：nil/非法 context 或空白 node/client/inbound ID 为 invalid；repository/DB/TxRunner 不可用为
  unavailable；缺 node 或 client 为 not_found；事务/编码/SQL/commit failure 使用 domain-specific persistence
  failure 并保留 cause。日志/错误上下文只允许 opaque node/client ID，不得输出 credential/stat identity。

## 路径与 GitHub

- 允许产品路径：`internal/controller/clients/**`、`internal/controller/store/clients/**`、
  `migrations/controller/clients/**`。
- 仅 production migration composition 的现有直接断言确实需要随 migration version/table 更新时，允许最小修改
  `internal/controller/app/migrations_test.go`；不得修改 composition 架构或其他 app 路径。
- 允许文档路径：本文件。PM README/tracking 由 PM 修改。
- Function Issue：#836；PM tracking：#830；唯一 branch：`codex/pm04-c01-f16-upsert-binding-836`；
  一个产品 PR，关联 #836 与 #830。

## 最小完成证据

- focused migration/repository tests：真实 SQLite insert、same-key update 不新增行且保留 created time、引用缺失
  返回 not_found 且无行、事务/persistence failure 无部分状态、close/reopen 后字段与时间可恢复。
- 证明 migration 唯一键/外键进入现有 production composition；只更新直接受影响的 migration assertions。
- 运行 focused tests、受影响 package tests、`git diff --check`；只有改动确实影响全仓编译时才补最小 build。
- Ready handoff 提供 exact commit/PR、实际路径、验证命令结果、调用链和数据闭环；不得把 catalog 大型候选机械
  扩成无关测试矩阵。

## 明确不做

C01-F18、C09-F08、C23-F09、N05-F01、C09 service/HTTP、compiler maps、Traffic Policy/quota/expiry/reset、
新抽象/配置/registry、fallback、retry、多层异常捕获、理论性防御或其他 CRUD。

不预计删除任何业务代码、fallback、兼容或降级逻辑。若实现必须删除，立即停止并向 PM 写明当前作用、删除原因
与影响，由 PM 上报 Supervisor 等待用户确认。

## 启动与文档责任

严格从本 Session 创建流程实际分配的 cwd/worktree 开始，按 `docs/README.md` 唯一启动链读取 Worker route、本文件、
DELIVERY/GITHUB；不得 cd 到共享 `/work/xui` 或其他 Role worktree。使用当前 root 用户自己的 HOME/Codex HOME/
GitHub token，完全访问；Worker 不读取、恢复、管理或等待 Zcode，候选只报 PM。

启动第一步只 fresh 核验并向 PM 返回 Session ID、模型/reasoning、user/HOME/cwd/worktree、权限、baseline、GitHub
token 可用性；PM 把验收结果写入 README/tracking 后再下发实现继续指令。阶段性整理本任务 current 与证据；只在
相关内容需要归档时标注位置并交给 PM 同步索引。发现 current/代码/GitHub 冲突时停止猜测，按 Worker → PM →
Supervisor 上报精确路径、影响和待裁决项。

## Ready handoff — implementation complete

- Implementation commit: `298cb2964eb123421568915ce4c8c2e57e34cac0` (`[PM04][C01-F16] upsert node client bindings`); product PR [#837](https://github.com/wcyws/xui/pull/837) is the only PR for this task and its description contains `Closes #836` and tracking `#830`.
- Actual paths: `internal/controller/clients/types.go`; `internal/controller/store/clients/binding.go`; `internal/controller/store/clients/binding_test.go`; `migrations/controller/clients/migrations.go`; `migrations/controller/clients/migrations_test.go`; and the directly affected production-composition assertions in `internal/controller/app/migrations_test.go`. PM README/tracking were not modified by this Worker.
- Migration/data evidence: `2004/create_node_client_bindings` is consumed by the existing `migrations/controller/clients.Definitions()` composition. The table stores only `node_id`, `client_id`, JSON `inbound_ids`, integer boolean `enabled`, and UTC `created_at`/`updated_at`; `(node_id, client_id)` is the composite primary key, and both references use `ON UPDATE RESTRICT`/`ON DELETE RESTRICT`.
- Repository flow: the frozen direct consumers are C09-F04/C09-F05; `Repository.UpsertBinding` validates opaque IDs, enters the caller-owned `TxRunner` once, checks node/client references in that transaction, performs insert-or-update, reads back the committed logical row, and emits `BINDING_REPO_UPSERT` with only node/client IDs. Insert uses one UTC timestamp for created/updated; update changes only inbound IDs/enabled and refreshes updated time. No credential/stat identity, Traffic Policy, quota, expiry, reset, compiler/map, service, or HTTP data is introduced.
- Verification passed: `go test ./internal/controller/store/clients ./migrations/controller/clients ./internal/controller/app`; `go test -race ./internal/controller/store/clients ./migrations/controller/clients ./internal/controller/app`; `git diff --check`.
- No business, fallback, compatibility, or degradation code was deleted. C01-F18, C09-F08, C23-F09, N05-F01 and all other out-of-scope work remain untouched. PM owns PR review/merge and README/tracking closeout.
