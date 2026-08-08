# PM02 — Node Inventory, Credentials & Repositories

- 建议波次：Wave 2
- 范围规模：41 个 Function ID / 113 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

管理 Node、SSH 凭据、连接测试、节点探针入口及对应 Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/nodes`
- `internal/controller/credentials`
- `internal/controller/httpapi/nodes`
- `internal/controller/httpapi/credentials`
- `internal/controller/store/nodes`
- `internal/controller/store/credentials`
- `migrations/controller/nodes`
- `migrations/controller/credentials`

**不负责：**
- SSH transport 细节
- Bootstrap 阶段实现
- Node 主动回连

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM03 SSH transport interface for connection-test functions

**主要交付：**
- 管理 Node、SSH 凭据、连接测试、节点探针入口及对应 Repository/REST adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Node Repository** — C01-F06, C01-F07, C01-F08, C01-F09, C01-F10
2. **Credential Repository 与加密材料** — C01-F57, C01-F58, C01-F59, C01-F60, C01-F61
3. **Node/Credential 领域服务** — C03-F01, C03-F02, C03-F03, C03-F04, C03-F05, C03-F06, C03-F07, C03-F08, C03-F09, C03-F10, C04-F01, C04-F02, C04-F03, C04-F04, C04-F05, C04-F06, C04-F07, C04-F08, C04-F09
4. **REST adapters** — C02-F08, C02-F09, C02-F10, C02-F11, C02-F12, C02-F13, C02-F14, C02-F71, C02-F72, C02-F73, C02-F74, C02-F75

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 10 | C01-F06, C01-F07, C01-F08, C01-F09, C01-F10, C01-F57, C01-F58, C01-F59, C01-F60, C01-F61 |
| C02 | 12 | C02-F08, C02-F09, C02-F10, C02-F11, C02-F12, C02-F13, C02-F14, C02-F71, C02-F72, C02-F73, C02-F74, C02-F75 |
| C03 | 10 | C03-F01, C03-F02, C03-F03, C03-F04, C03-F05, C03-F06, C03-F07, C03-F08, C03-F09, C03-F10 |
| C04 | 9 | C04-F01, C04-F02, C04-F03, C04-F04, C04-F05, C04-F06, C04-F07, C04-F08, C04-F09 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM03 SSH transport interface for connection-test functions

**主要调用方：** PM09(2), PM15(1), PM03(1)

**主要被调用方：** PM00(25), PM03(4), PM09(3), PM17(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## PM02/PM03 起步配合

- PM02 先给出不暴露明文的 `CredentialRef` / `AuthMaterial` 结构。
- PM03 给出 `Dial/Run/Ping` 的小型 transport interface。
- PM02 的连接测试调用该 interface；Node/Credential CRUD 不等待完整 Bootstrap。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node/Host 对象关系 | `remnawave/panel` | 观察中心节点清单和状态字段；拒绝 Node 主动回连 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C04-F06` + `C04-F07` — `SecretCodec.Encode/Decode`；这是可作为一个最小内聚任务的成对函数。
2. `C04-F05` — `MaskCredential(entity)`
3. `C01-F57` — `CredentialRepo.Create(ctx, credential)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C04-F06/C04-F07 已通过 PR #40 以 merge commit `7219e64c67e9e46cb5e14117d850eee84104076d` 合入 `main`；C01-F57 PR [#76](https://github.com/wcyws/xui/pull/76) 已由 PM review 为 Ready，保持 OPEN、未合并；修复验收 head `97f0f1b609f51f36affd6fc5404388821afc7ea6`，Standards/Spec remediation 通过
- PM tracking：GitHub #38；当前 Worker issue：GitHub #75
- 当前任务：C01-F57 `CredentialRepo.Create(ctx, credential)`（既有 2 points），只包含不可分离的 `SSHCredential` entity 与 credentials migration provider；不新增 Function、points 或 active edge
- Active Worker：无；C01-F57 已 PM-reviewed Ready；RED `8e58354`，GREEN `4b8d302`，review remediation `97f0f1b`；交接说明见 [`workers/c01-f57-credential-repo-create-75.md`](workers/c01-f57-credential-repo-create-75.md)
- 已完成能力：`CredentialKind`/`SSHCredential` persistence entity；version `2001` / `create_ssh_credentials` migration；caller-owned DB + injected `TxRunner` repository；opaque ciphertext 单条参数化 `INSERT ... ON CONFLICT(id) DO NOTHING`、duplicate conflict、输入/返回隔离、UTC RFC3339Nano 同时戳与结构化 error diagnostics。
- 已冻结下游边界：`CredentialRef{ID string}` 与
  `AuthMaterial{Username string, Password []byte, PrivateKey []byte}`。后续 C04-F04
  负责读取 Credential Repository 并解密；PM03 C05-F02/C05-F01 只消费内存
  `AuthMaterial`，不得直接读取 Repository、持久化或记录明文材料。
- 完成证据：C01-F57 focused `go test -count=100`、focused race、`gofmt -l`、`git diff --check`、source audit 22/22、source manifest 23/23、active catalog 541/1598/645/endpoints、`go vet ./...` 与 `go test -count=1 ./...` 均通过；真实链路覆盖 `OpenControllerDB -> Definitions -> core.Migrator -> same-DB core.Transactor -> SecretCodec.Encode -> Create -> close/reopen -> read-only SQL observe`。
- TDD 证据：RED 先以 `8e58354` 提交，基线因缺少 entity/store/migration 实现而 focused build failure；GREEN `4b8d302` 补齐实现；review remediation `97f0f1b` 修复 cancellation-before-WithTx、真实 INSERT/commit failure、provider schema-drift、精确 diagnostics 与 injected TxRunner count evidence，并通过 focused ×100/race。未修改 `go.mod/go.sum`、PM00 core、app、HTTP、Node、SSH、Client、Draft、Xray 或 Bundle。
- Review/Reference：未使用 Reference；实现只复用 PM00 errors、OpenControllerDB、Migrator、Transactor 与 PM02 SecretCodec public seam，Repository 不调用 codec。
- 阻塞/待协作：Worker issue #75 由 PR #76 `Closes`；C00-F03 composition、C01-F58..F61、C04-F01/C04-F04、Node endpoint、SSH 与用户可见 REST create 仍未完成。
- 后续候选：PR #76 合入后由 Supervisor/Reviewer 重新裁决 C00-F03、C01-F58/C04-F04 或 Node repository；PM02 不自行启动第二个 Worker。
