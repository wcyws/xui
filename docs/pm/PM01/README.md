# PM01 — Node Platform Foundation

- 建议波次：Wave 1
- 范围规模：24 个 Function ID / 68 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

建立 xnode/xnode-agent、安装布局、Agent 生命周期、UDS common、Node SQLite 核心与 Meta Repository。

## 边界

**负责：**
- `cmd/xnode`
- `cmd/xnode-agent`
- `internal/contracts/command`
- `internal/node/install`
- `internal/node/agent`
- `internal/node/ipc/common`
- `internal/node/state/core`
- `migrations/node/core`

**不负责：**
- Controller 侧节点 CRUD
- 领域 IPC handler
- Xray Slot/流量/证书状态

## 输入与交付

**主要输入：**
- PM00 result/error contracts

**主要交付：**
- 建立 xnode/xnode-agent、安装布局、Agent 生命周期、UDS common、Node SQLite 核心与 Meta Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Node 环境与安装布局** — N00-F01, N00-F02, N00-F03, N00-F04, N00-F05, N00-F06
2. **Agent 生命周期** — N01-F01, N01-F02, N01-F03, N01-F04, N01-F05, N01-F06
3. **UDS/IPC common** — N02-F01, N02-F02, N02-F03, N02-F04, N02-F05, N02-F06, N02-F07
4. **Node DB 与 Meta State** — N03-F01, N03-F02, N03-F03, N03-F04, N03-F05

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| N00 | 6 | N00-F01, N00-F02, N00-F03, N00-F04, N00-F05, N00-F06 |
| N01 | 6 | N01-F01, N01-F02, N01-F03, N01-F04, N01-F05, N01-F06 |
| N02 | 7 | N02-F01, N02-F02, N02-F03, N02-F04, N02-F05, N02-F06, N02-F07 |
| N03 | 5 | N03-F01, N03-F02, N03-F03, N03-F04, N03-F05 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 result/error contracts

**主要调用方：** PM08(2), PM12(2)

**主要被调用方：** PM09(6), PM13(5), PM10(4), PM12(3), PM08(3)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 安装目录与 systemd | `XTLS/Xray-install` | 观察 service user、FHS 和升级布局；Agent/UDS 为 XUI 自有设计 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `N00-F05` — `DetectNodeEnvironment()`
2. `N00-F04` — `CreateNodeDirectories()`
3. `N01-F02` — `LoadAgentConfig()`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 当前任务：既有 Function `N03-F02` 的 production traffic migration composition correction；不新增 Function ID
  或 points。唯一 Function Issue 为 [#817](https://github.com/wcyws/xui/issues/817)，tracking #21 保持 OPEN；
  唯一产品分支为 `pm01/n03-f02-traffic-composition`，产品 PR 在 Worker 推送实现后创建。
- Fresh blocker：`internal/node/state/core.MigrateStateDB(db)` 当前只显式组合 core v1 与 slot v4；PM10 已有
  `migrations/node/traffic.Definitions()` v2 `create_traffic_counters`、v3
  `create_current_traffic_policy`，但只有 PM10 tests 手工执行。真实 Agent DB 因此不会创建
  `traffic_counters`/`current_traffic_policy`，N03-F10/F12/F23/F24 不能视为 production-available provider。
- 冻结合同：`MigrateStateDB` 继续接收 caller-owned open SQLite DB，按现有 runner 组合已有
  `core.Definitions()`、`traffic.Definitions()`、`slots.Definitions()` 并应用 v1/v2/v3/v4；返回既有
  `MigrationReport` 且 `CurrentVersion=4`。不得复制 SQL、改变 migration version/name/排序语义，或新增
  fallback、repair、seed、registry、`init()`、配置与抽象层。
- 直接依赖边：active catalog 保持 `N00-F01 -> N03-F02`、`N01-F01 -> N03-F02`；本 correction 只修复既有
  runner 的 production composition，不实现 N01-F01 或修改 callers。PM10 migration/schema/repository/policy、
  PM08 slot provider 均只读。
- 验收：fresh real `MigrateStateDB` DB 必须创建 `node_meta`、`traffic_counters`、
  `current_traffic_policy`、`core_slots` 与精确 v1-v4 metadata；既有 v1+v4 DB 补 v2/v3并保留 node meta/slot
  state；reopen/replay 幂等。用同一真实 DB 证明 PM10 public counter read 返回正常/not-found 而不是
  `no such table`，policy replace/read 成功；只跑 focused core migration、必要 repository-shaped integration、
  affected race/vet、gofmt、diff/path checks。
- 允许路径：产品/测试仅 `internal/node/state/core/**`；PM 文档仅 `docs/pm/PM01/**`。禁止修改
  `migrations/node/{core,traffic,slots}/**`、`internal/node/state/{counters,trafficpolicy}/**`、catalog、其他 PM、
  N05-F01/full policy/PM04 identity/compiler/scheduler/telemetry/quota/Agent startup 或其他 Function。
- Worker 启动合同与可恢复交接见
  [`workers/n03-f02-traffic-migration-composition.md`](workers/n03-f02-traffic-migration-composition.md)。唯一正式
  Worker Session `01a047f1-fdfa-7040-a971-7eb35fa6b0dd`（`gpt-5.6-luna / max`，root 自有完全访问环境，
  worktree `/root/.codex/worktrees/b3e3/xui`）首次 materialize 为 clean detached `3cec6aa`，因为唯一分支仍被
  PM clean worktree 占用而按 DELIVERY 停止；PM 正在释放该占用并恢复同一 Session，不创建第二 Worker。
  baseline 为 `21ea2876378f9487a9d803eea0b43cdf18f5d282`，产品 PR 尚未创建。
- 上一轮 slot v4 composition 已收口，不得恢复旧 Role/branch：精确 current/历史线索见
  [`workers/n03-f02-slot-migration-composition.md`](workers/n03-f02-slot-migration-composition.md) 与
  [`archive/n03-f02-slot-migration-composition.md`](archive/n03-f02-slot-migration-composition.md)。

## 已收口历史与能力索引（按需读取）

- 当前任务：N02-F03 `HandleCommand(conn)` 已完成。唯一 Function Issue
  [#707](https://github.com/wcyws/xui/issues/707) 已 CLOSED；产品 PR
  [#708](https://github.com/wcyws/xui/pull/708) 的 accepted head
  `8d2c812e3d5725e74f4ecf35f98fdd334f964c1e` 经 Standards 0 hard/0 smells、Spec 0 findings 终验，并以
  merge commit `067bbf8dc79059a9870de8dbf2f314bde80ed6a8` 合入 `main`。tracking #21 保持 OPEN。
- N02-F03 accepted capability：PM01-owned command DTO 冻结 `schema_version/request_id/command/payload` 与
  `type=response` unary envelope；`(*CommandRegistry).HandleCommand(net.Conn)` 对单个 accepted connection 完成
  one-line NDJSON read、required-field/version/exact lookup、panic-safe handler dispatch、合法 JSON response、final
  write 和 close。完整 raw request 交给 handler，真实 `NewAgentHealthHandler` boundary 已通过；DomainError 只暴露
  code/message/context，普通错误稳定脱敏为 `internal`。不包含 accept/serve loop、持久连接、多路复用、N02-F05
  logs、CLI/startup composition、TCP/HTTP 或其他 PM payload contract。完整证据与 root-only N02-F01 既有测试限制见
  [`workers/n02-f03-handle-command.md`](workers/n02-f03-handle-command.md)。
- N02-F03 lifecycle：唯一正式 Worker Session `01a03124-3b17-7252-bc7c-096af850e38a`
  （`gpt-5.6-luna / max`，root-owned environment）已归档；Worker worktree
  `/root/.codex/worktrees/24de/xui`、local/remote 产品分支均已精确回收，Active Worker 为 none。PM fresh focused、
  race ×10、affected vet、gofmt/diff-check 全部 PASS；全仓仅有 baseline 同样复现的 N02-F01 root permission probe
  既有失败，不属于本交付。
- 当前任务：N01-F02 `LoadAgentConfig()` 已完成。唯一 Function Issue #684 已关闭；产品 PR #686 的 accepted
  head `819bd84d4e533d88962ea899038d3ab51a5042ea` 经 PM01 Standards/Spec 双轴终验为 0/0 findings，并以 merge
  commit `53370ec3c92ff9c7f2bf1349fa233c26cbf9697e` 合入 `main`。
- N01-F02 accepted capability：required `/etc/xui/agent/config.json` 严格 JSON；根字段仅
  `traffic_interval/state_db_path/ipc_socket_path/core`，`core` 仅 `type/api_address`。traffic 缺省 `5s`，
  state/IPC 缺省 `/var/lib/xui/state.db` 与 `/run/xui/agent.sock`；`core.type=xray` 和显式 loopback
  `host:port` 必填且端口无默认。失败稳定为 `node.agent_config_load_failed` / `NODE_AGENT_CONFIG_FAILED` /
  `agent.LoadAgentConfig`，成功事件 `NODE_AGENT_CONFIG_LOADED`；读取只读，不读取 env/CLI/其他文件且不
  fallback。provider 为 `internal/node/agent.LoadAgentConfig`，直接 consumer 仍为未来 N01-F01。
- 同一交付已最小纠正既有共享 health 合同：`AgentHealth` 的 `xray_healthy` 改为
  `core_type/core_healthy`，N01 使用窄 `CoreHealthProbe`，P0 concrete adapter 仍只检查 `xray.service`；该纠正
  不另计 Function，不实现 sing-box、Bundle/compiler/runtime 或统一大接口。
- N01-F02 lifecycle：唯一正式 Worker Session `01a02e88-6bc3-7172-abc9-d739b8490114`
  （`gpt-5.6-luna / max`）已归档；独立 worktree `/home/capi/.codex/worktrees/506e/xui`、local/remote 产品分支
  均已精确回收，Active Worker 为 none。PM fresh focused/race、affected vet、gofmt/diff-check、strict allowlist
  与全仓 `go test ./... -count=1` 全部 PASS；完整证据见
  [`workers/n01-f02-load-agent-config.md`](workers/n01-f02-load-agent-config.md)，领域 closeout PR #687。不启动
  下一 Function。
- 当前任务：N02-F07 `HandleAgentHealth(req)` 已完成。产品实现 commit `df93c5d0cbb7930c2258c82806fa34916e505280`、accepted head `c114b28ba163aead269c6da0c4f415cab7ce1bec` 经 PM01 Standards/Spec 双轴终验为 0/0 findings，并由 PR #678 以 merge commit `ead4967999aabede16ae13c9d16c056aa51f6f79` 合入 `main`；唯一 Function Issue #677 已关闭，tracking #21 保持 OPEN。
- N02-F07 accepted capability：`internal/node/ipc/common.NewAgentHealthHandler(AgentHealthProvider)` 把已完成的 N01-F04 `HealthService.AgentHealth(ctx)` 适配为现有 `command.Handler`。请求只解码 `command.CommandRequest` JSON、不重复 N02-F04 version validation；provider 恰调用一次；成功或 partial health 均按共享 `command.AgentHealth` DTO 确定性编码，provider error identity 原样透传；malformed JSON 返回 nil response 与 `node.ipc_agent_health_request_invalid` / `CMD_AGENT_HEALTH` / `ipc.HandleAgentHealth`，保留 JSON cause、不调用 provider、不回显 payload。生产 N02 不 import `internal/node/agent`，真实 provider 仅在 boundary test 组装。
- N02-F07 PM acceptance：fixed-head focused/affected tests、focused race、affected vet、gofmt、`git diff --check`、strict allowlist 与全仓 `go test ./... -count=1` 全部 PASS；修改链路、调用关系、数据流与只读性闭环，无新增 schema/API/DB owner、配置、retry、fallback 或无需求抽象。
- N02-F07 lifecycle：唯一正式 Worker Session `01a02e42-336a-77e3-96bb-2b10755b0346`（`gpt-5.6-luna / max`）已停止并归档；独立 worktree `/home/capi/.codex/worktrees/2880/xui`、local/remote 产品分支均已精确回收，Active Worker 为 none。未来 consumer 仍仅为尚未实现的 N02-F03 dispatch/registration；N02-F03、framing/envelope、connection serve loop、registry/startup composition、N01-F01 lifecycle、scheduler、CLI、用户可达 IPC 与 DB/Xray 改造仍未实现。
- 当前任务：N01-F04 `AgentHealth()` 已完成。产品 accepted head `287014114f45be052b20474dfc07a0e7e2ec7272` 经 Standards/Spec 双轴终验 0/0 findings，并由 PR #674 以 merge commit `3fd6f3dcf9e37ab7ffc59223032f9470bcb5e875` 合入 `main`；Function Issue #673 已按 completed 关闭。
- N01-F04 accepted capability：`internal/node/agent.HealthService.AgentHealth(ctx)` 从 caller-owned Node state `*sql.DB` 返回 uptime seconds、当前 goroutine count、DB health 与 Xray health；DB 仅执行 `PingContext`，不 open/migrate/write/swap/close。`SystemdXrayProbe` 真实执行 `systemctl is-active --quiet xray.service`，结果通过 `internal/contracts/command.AgentHealth` 稳定 DTO 暴露；DB/Xray 失败返回 partial result 与 `node.agent_health_unhealthy` / `agent.HealthService.AgentHealth` / component context，并保留 cause。未增加 retry、fallback、配置、schema 或 lifecycle。
- N01-F04 PM acceptance：首轮 fixed head 的两处无需求 nil dependency 防御已由同一 Worker 在 `948fa076b9abbd0be066d44fc2b9180e046e7045` 删除；最终 fixed head Standards 0 hard findings / 0 judgement-call smells，Spec 0 findings。PM fresh focused、race ×10、affected vet、gofmt/diff-check、strict allowlist、全仓 `go test ./... -count=1` 与 merged-main focused/race/full tests 全部 PASS。
- N01-F04 Worker lifecycle：唯一正式 Worker Session `01a02e20-b4aa-7ef2-afa1-027439255ceb`（`gpt-5.6-luna / max`）已归档；独立 worktree `/home/capi/.codex/worktrees/9e03/xui`、local/remote 产品分支均已精确回收，Active Worker 为 none。唯一未来 consumer 是尚未实现的 N02-F07；N02-F03、RunAgent/N01-F01、LoadAgentConfig、StartSchedulers、Reload、Shutdown、scheduler、command dispatch/framing/serve loop、CLI 与用户可达 IPC 仍未实现。
- 当前任务：N02-F06 `RecoverCommandPanic(handler)` 已完成。产品 commit `5b2a97b83345016e0f44044bb044d06978971dbd` 经固定 head `65d9ce4acc21a0d5ec88374b74917284801dceda` 验收，并由 PR #670 以 merge commit `5aed6467e047d83dbad4c808d7ab975049098f15` 合入 `main`；Function Issue #669 已按 completed 收口。实现只包装现有 `command.Handler`：正常 response/error 原样透传；panic 返回 nil response 与稳定 `node.ipc_command_panic` / `COMMAND_PANIC` / `ipc.RecoverCommandPanic` 结构化错误，并以 debug stack 供诊断；错误与日志均不携带 panic 值或 opaque payload。直接 consumer 仍是未来 N02-F03；不实现 framing、serve loop、N02-F05、领域 handler、N01 lifecycle、CLI 或用户可达 IPC。
- Worker lifecycle：N02-F06 唯一正式 Worker Session `01a02e08-d7d8-7c00-bf02-60f961422c35` 使用 `gpt-5.6-luna / max`、独立 worktree `/home/capi/.codex/worktrees/f592/xui` 和当前 capi 用户自己的完全访问环境；kickoff head `94ddac6ee71bdae773f2855ac7ebf9c9acf29bd5`。合并后 Session 已归档，Worker worktree、local product branch 与 remote product branch 均已精确回收；Active Worker 为 none，未启动下一 Function。
- N02-F06 PM acceptance：固定 head 双轴 review 为 Standards 0 个产品 finding（1 个 PM current 漂移已由本提交修正）/ Spec 0 findings；测试中的两处 response 透传断言重复按最小测试原则保留，不引入 helper 抽象。PM fresh focused、focused race ×10、affected vet、gofmt/diff-check、strict allowlist 与全仓 `go test ./... -count=1` 全部 PASS。
- 状态：N00 Node Install Foundation（N00-F01..F06）已通过 PR #31 合入 `main`；N03-F01/F02/F04/F05 已分别通过 PR #56/#58/#60/#67 合入；N03-F01 root-portable test 基线维护已通过 PR #62 合入且 Function 完成数不变；既有 N00-F01 correction 已通过 PR #70 合入 `main`，merge commit 为 `918106fe9e65fe53576392e7bb887e9984932343`
- 当前任务：N02-F04 `ValidateCommandVersion(req)` 已完成。PM01 在固定 head `43f824d9462e161ffc9ce7fd7f64af1632b0e544` 双轴验收为 Standards/Spec 0/0 findings，并由产品 PR #666 以 merge commit `75b7d739be7b258fd7f0d83f667666514cac0de6` 合入 `main`；Function Issue #665 已按 completed 收口。实现只提供 `command.CommandRequest{SchemaVersion}`、`command.SchemaVersionV1 = "command.xui/v1"` 与纯校验 seam；不实现 N02-F03、framing/serialization、连接循环、N02-F05/F06、领域 handlers、N01 lifecycle、CLI 或用户可达 IPC。
- Worker lifecycle：N02-F04 唯一正式 Worker Session `01a02df6-9b5b-70b3-bf66-94434421e1a8` 使用 `gpt-5.6-luna / max`、独立 worktree `/home/capi/.codex/worktrees/3eb4/xui` 和当前 capi 用户自己的完全访问环境；PM01 验收后已归档。唯一产品 branch 的远端已随 merge 删除，本地 branch 与 Worker worktree 已精确回收。上一 N02-F02 Worker Session `01a02de0-d8e2-72f1-94f1-b4a73052a019` 保持归档，不得恢复。
- N02-F04 accepted capability：`internal/contracts/command` 提供最小 `CommandRequest` 与唯一当前版本 `command.xui/v1`，`internal/node/ipc/common.ValidateCommandVersion` 对该版本返回 nil，对所有其他值（含零值）返回 `node.ipc_command_version_unsupported` / `COMMAND_VERSION_UNSUPPORTED` 并携带被拒绝版本。provider 仅为上述两个 package，consumer 留给未来 N02-F03。PM fresh affected tests、focused race ×10、affected vet、gofmt/diff-check、strict allowlist 与全仓 `go test ./... -count=1` 全部 PASS。
- N02-F02 accepted capability：provider 为 `internal/node/ipc/common`，shared `command.Handler` 为 `func(context.Context, []byte) ([]byte, error)`，消费者只留给未来 N02-F03 与领域 handler registration。`NewCommandRegistry` 是显式实例；首次注册成功，重复注册返回 `node.ipc_command_already_registered` / `NODE_IPC_COMMAND_REGISTER` 并保留首个 handler。PM fresh affected tests、focused race ×10、affected vet、gofmt/diff-check、strict allowlist 和全仓 `go test ./... -count=1` 全部 PASS；唯一产品 PR #663 关联 Issue #661 与 tracking #21。
- Worker startup/current evidence：`CODEX_THREAD_ID=01a009e2-8baa-7171-9451-8626c2cc4ab9`；startup kickoff `0c98d4ceb7487bb7d9b547b7fa1a3fc59280be5e`；restored product code head `5656f2fe73049ef862202591cc517ba71dd1fcab`，产品内容等价于 `ec288b2e6ef298ee582c865c0ab6fb974a91f0d2`；temp-bind 实验已通过普通 revert 保留历史但不进入产品。2026-08-18 PM fresh focused 与 focused race 均 PASS；PR #610 MERGED，Issue #609 CLOSED。
- Ownership 解释：活动 catalog 与阶段裁决将 Node Platform（含 N02 UDS common 与 Node state core）的实现/PM integration交给 PM01；历史 `WP-PM00-014`/`WP-PM00-015` 与旧 PM00 interface-owner字段只保留为 source provenance，不构成当前 PM00 ownership。Stage Reviewer 仅为 N00-F01 补入 N03-F01/F02/F04/F05 四条生产编排边，不改变 Function ownership/count/points。
- 已完成能力：
  - `internal/node/state/core`：`OpenStateDB(path)` 打开 Node 本地 SQLite，DSN 对每个物理连接设置精确 5 秒 busy timeout，返回前在真实连接上建立并验证 WAL/timeout；失败关闭新 DB并返回 `node.db_open_failed`（含 phase/path/cause），成功记录 `NODE_DB_OPEN`；不运行 migration、不创建 schema。
  - `internal/node/state/core` + `migrations/node/core`：`MigrateStateDB(db)` 作为唯一 Node migration runner，v1 `create_node_meta` 只创建 Node 自有 `schema_migrations` 与 `node_meta`；definitions 写前校验，单项 schema/version record 同事务，重跑幂等，version/name 冲突稳定失败，nil/closed DB 保留 cause；与 Controller metadata/runner 完全独立。
  - `internal/node/state/core`：`NewMetaRepository(db).GetMeta(key)` 对 exact 非空 key 严格只读查询 `node_meta` 并逐字节返回值；missing 通过共享 `ErrNotFound` 区分，invalid/nil/closed/SQL 失败均为带 `NODE_META_GET` 的结构化错误且保留底层 cause，不打开、迁移、关闭或修改 DB。
  - `internal/node/state/core`：N03-F05 `SetMeta(key, value)` 复用 caller-owned DB，以单条 SQLite UPSERT 精确写入 key/value 并刷新 `updated_at`；空 value 合法、同值重放幂等，invalid/unavailable/SQL write 失败保持 `node.meta_*` 诊断与 cause，错误和 debug event 不泄漏 value；rejected update 保留旧行，rejected insert 不留下新行。
  - `internal/node/state/core`：N03-F03 `WithStateTx(db, fn)` 在 caller-owned Node SQLite DB 上执行 begin → callback → commit 短事务；callback error/rollback failure 保留双重 cause，commit failure 保留真实 cause，callback panic best-effort rollback 后原值 re-panic；成功或失败后 DB 继续可用。不打开、迁移、关闭 DB，不新增 schema/policy。
  - `internal/node/install`：N00 六个 Function 全部实现 —
    - `N00-F05 DetectNodeEnvironment()` → `EnvironmentReport`（OS/kernel/arch/systemd/paths/isRoot，只读）。
    - `N00-F04 CreateNodeDirectories()` → `LayoutReport`（集中定义 FHS 布局，含 `/opt/xui`，生产 Root 报告为 `/`，幂等，失败带 `path` Context）。
    - `N00-F02 InstallAgent(binary)` → `InstallResult`（同目录 staging + chmod + 原子 rename；`src == dst` 与 staging 失败不损坏 live binary；返回版本/hash/target）。
    - `N00-F03 InstallSystemdUnits(templates)` → `error`（渲染最小 unit、写入、可注入 daemon-reload；支持 dry-run）。
    - `N00-F01 InitNode(config)` → `InitResult`（validate→detect→dirs→state→agent→units；exact `node.id`、state DB 重入/冲突保护、fail-forward，失败在正确步骤停止并保留底层 code）。
    - `N00-F06 UpgradeNodePackage(binary)` → `UpgradeResult`（同目录 staging 校验后单次原子 rename 覆盖；swap 失败保持旧 binary 与 live target，且不虚报 rollback；回显新旧版本）。
  - 副作用（FS / 进程 / 版本 / 时钟）全部通过 `Filesystem`/`CommandRunner`/`VersionReader`/`Clock` 小接口注入；默认实现真实可用，测试用 temp dir + fake runner。
  - 错误用 PM00 `DomainError`/`Result` + PM01 namespaced `node.*` code（`node.directory_create_failed` 等，见 `errors.go`）。
  - `cmd/xnode`：保留 `bootstrap`，新增共享 parser/config/printer 的 `init`；两者支持 `--json`，`detect` 仍为只读 smoke。
- N00-F01 correction 验收：真实构建的 `xnode` 以 temp Root、可执行 agent source、`--dry-run` 完成初次 init、state.db 重开、same-ID replay、different-ID 不变异，并由 PM08 `BundleTargetValidator` exact-match；第二轮 review code head `750cf4d` 后 focused ×100、focused race、真实 CLI、全仓 vet/test、gofmt/diff、source audit 22/22、source manifest hashes 与允许/禁止路径审计均通过。只有这条真实 production CLI evidence 解除 N08-F02 的 `node.id` producer blocker；N03-F05 仍只是 generic provider。
- Reviewer 收敛证据：N03-F01 portability 在首轮固定 head `e894f693` 发现 Standards judgement call 1（测试名漂移）与 Spec finding 1（context helper 未比较 phase/event value），同一 Worker/分支/PR 修正后在固定 code head `61297e1b` 重跑 Standards 与 Spec 均为 0 findings；PM fresh 的 root focused ×100、普通用户 focused、focused/package race、`gofmt -l`、`git diff --check`、`go vet ./...`、`go test -count=1 ./...`、允许/禁止路径与 Function declarations `54 -> 54` 全部通过。N03-F04 在固定 PM head `2a56862` 上双轴审查为 0 findings并通过同类 fresh gates；N03-F02 固定点 `70bbae2` 与原 N03-F01 固定点 `c3fac8f` 的双轴评审同为 0 findings；历史 N00 review #4887530833 findings 已修复，PR #31 已 MERGED。
- 阻塞/待协作：N03-F03 无剩余产品 blocker；未来 PM08 `N08-F04` 可消费该 transaction seam，但其 policy/schema 仍由 PM08 自行定义与实现。N00-F01 correction 已通过 PR #70 MERGED（merge commit `918106fe9e65fe53576392e7bb887e9984932343`），不再阻塞。C07-F06 仍受 PM03 SSH RunStream 依赖限制，未在本任务实现；N03-F04 只建立 DB-bound、严格只读的 Meta repository seam，领域 Repository 和其他 state schema 保持未实现。
  - N02-F01 implementation handoff：canonical 默认 path 为 `/run/xui/agent.sock`；`path` 是 caller 已解析的 exact non-empty pathname，`lockPath` 唯一派生为 `path + ".lock"`。在任何 socket inspect/probe/remove/bind前，以 `O_NOFOLLOW` 打开/验证 safe parent中的 owner-owned `0600` regular lock file并 non-blocking获取 exclusive flock；竞争立即以 `lock_acquire` + `EWOULDBLOCK/EAGAIN`失败，不等待。owned-listener持锁覆盖整个 lifetime及 Close listening-fd/owned-socket cleanup，随后无论前序错误都尝试unlock/close lock fd；lock file正常永不unlink，process death由kernel释放flock，后续Agent可清理stale socket。active listener、unsafe lock/parent、symlink、普通文件、目录或任何不确定错误均fail closed。稳定 error为 `node.ipc_listen_failed` / `NODE_IPC_LISTEN`，携带 `phase`、`path`、`lock_path`并保留close/cleanup/unlock/lock-close全部cause；setup 失败的 unlock/lock-close cause 也使用相同结构化 phase。直接 caller仍只有N01-F01；不得扩schema/policy/command protocol/call graph。完整合同见Reviewer文档与Issue #605。
- N02-F01 closeout Git facts：产品 branch `codex/pm01-n02-f01-listen-unix-socket` 从 `ad5839a1186c052b67786af7cfc79293455d7860` 创建，final head `5f5d53a708ab91e80c13a06ca50aaedaf952229c`；PR #610 已以 merge commit `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3` 合入，Issue #609 已关闭，唯一 Worker/branch/worktree 已收口。
- 下游交接（PM09/PM13/PM10/PM12/PM08 等 Node 调用方）：
  - 安装布局：`install.Layout{}` 提供 `Path(name)`/`Paths()`/`AgentBinaryPath()`；逻辑名 `bin`/`etc`/`etc/agent`/`var`/`opt`/`run`/`log`/`units`。
  - 编排入口：`install.NewBootstrapper().InitNode(cfg)`（幂等，可重复执行）；升级入口 `install.NewUpgrader().Upgrade(path)`。
  - systemd unit 由 `install.RenderAgentUnit(AgentUnitSpec{})` 渲染，默认 `User=xui`、`UDSSocket=/run/xui/agent.sock`；不 enable/start、不创建系统用户、不设 capability（留给后续 PM01 Agent 任务）。
- 限制/技术债：
  - 已实现 N00 六个 Function、N03-F01 OpenStateDB、N03-F02 MigrateStateDB、N03-F03 WithStateTx、N03-F04 GetMeta、N03-F05 SetMeta，以及 N02-F01 ListenUnixSocket、N02-F02 RegisterCommand、N02-F04 ValidateCommandVersion、N02-F06 RecoverCommandPanic；N00-F01 correction 只补合同与生产编排，不改变 Function/points。N02-F01 产品代码为 `5656f2fe73049ef862202591cc517ba71dd1fcab`，内容等价于 `ec288b2e6ef298ee582c865c0ab6fb974a91f0d2`；temp-bind + renameat2 实验被拒绝并普通 revert。按 2026-08-17 独立容器部署风险裁决，direct bind→首次 `Lstat` 理论竞争不属于当前产品 blocker；最小实现已随 PR #610 合入。N01 Agent 生命周期、N02-F03/F05/F07 与领域 migration/schema 仍未启动。
  - N02-F01 Worker handoff（2026-08-16）：同一 Worker task/session `01a009e2-8baa-7171-9451-8626c2cc4ab9` 在恢复后完成 fresh fixed-head self-review，并先后处理 PM 对 pushed heads `1e7feacf5f4237b30745a218b6adb274f206498f`、`51060a8d1b770a70f6a51c246bd2a69768c4e85a`、`d2ee77d6b66dbdcee2a55849777d131abf915f18`、`bec0743a3b2a9aab90ad0f1359031cfd71529bc5`、`860cfcd048c17e5973170374fcf4d8497815d7be`、`79ab0c4c69294d23ff41c72104eb91d9db4e2cc3`、`9efec1a0b5575f20ef6454d0e77112f059d35a47`、`ec288b2e6ef298ee582c865c0ab6fb974a91f0d2` 的 RED gate。临时方案已通过普通 revert commits 撤回，恢复产品代码 head 为 `5656f2fe73049ef862202591cc517ba71dd1fcab`；current exact branch head 以 PR #610 metadata 与 PM final report 为 authoritative record。
  - N02-F01 recovery/finding timeline：初始 RED→PM 同 worktree 修复→GREEN；随后 403 quota interruption→同一 session 恢复；PM first fixed-head RED→同一 branch 修复；PM second fixed-head RED→同一 branch 修复；latest PM fixed-head RED→同一 branch 修复；current PM P1 RED→同一 branch 修复；Supervisor PM P1 RED→同一 branch 修复；latest PM P2 RED→同一 branch 修复；latest PM P3 RED→同一 branch 修复。未创建替代 Worker、未切换/重置/清理 branch。
  - N02-F01 先前 code head `8811a5af4548acce7395794e1c7ce198f25b7b5b` 的 fresh verification 记录保留为历史证据；由于其后 temp-bind + renameat2 方案被拒绝，当前产品代码已恢复到 `5656f2fe73049ef862202591cc517ba71dd1fcab`，本次恢复后的最小验证与 blocker 见下方 `Rejected temp-bind experiment and reproducible blocker`。
  - N02-F01 changed paths：`internal/node/ipc/common/listen_unix_socket.go`、`internal/node/ipc/common/listen_unix_socket_test.go`、本 Worker note、`docs/pm/PM01/README.md`；未改 `go.mod`、core/catalog/source planning、其他 PM 或相邻产品路径。
  - N02-F01 recovery timeline：首次 startup acceptance 为 RED（同一 worktree detached HEAD）；PM01 修复同一正式 Worker worktree/branch 后复验 GREEN。随后上一 Worker turn 因用户额度不足触发 systemError 403 中断；额度恢复后在同一 task/session、同一 worktree/branch 上继续，未 reset、rebase、merge、清理或丢弃本地提交，重新完成 fresh review/验证。PM second gate 后曾按用户指令冻结；该冻结指令随后被用户明确纠正为错误，Codex 产品链恢复且 N02-F01 优先，冻结期间未丢弃既有 dirty。
  - N02-F01 resume boundary：外部任务若与本 Function 四路径或直接合同重叠必须让行；本链不读取、等待、评审或合并 PR #614，不触碰 Issue #613。
  - N02-F01 boundaries/未完成项：不实现 N01-F01、N02-F02..F07、accepted connections、command protocol/router/handler registry、process composition、schema/policy、用户可达 IPC；已加入仅用于本 package proof 的 deterministic bind-to-gate seam，不引入额外 dirfd/安全框架。实现依赖 compliant Agent 使用同一 lifecycle lock，并以 parent pathname identity 在关键阶段 fail closed。
  - PR #62 已合入 `main`；其改动仅将 N03-F01 失败清理测试改为 root/普通用户均真实失败的 SQLite `mode=ro` 输入并加强精确 context 断言，无 production 行为、schema、migration、repository 或 Function 计数变化。
  - unit 默认 service user 为 `xui` 但本任务不创建该系统用户；daemon-reload 注入但不在单元测试操作真实 systemd。
  - 无新增 Go 第三方依赖；新增 Go 1.25.0 工具链（官方 tarball）。
- N03-F03 closeout：PR #596 已于 2026-08-16T07:23:09Z MERGED，merge commit `84b9e6f013fbbca5b371f21272b3258927c725da`；accepted code head `4aab7a8a101d9146f5919f3ea7e5431bcd82ec81`，final head `b0c560cb722ed2cff922c140025fab077fc87e2b`。Supervisor terminal Standards/Spec 为 0/0；merged-main `go test ./internal/node/state/core -run '^TestWithStateTx_' -count=1 -v` PASS 6/6，且 merge 后 `main == origin/main`、工作树 clean；Function Issue #595 CLOSED completed，tracking #21 保持 OPEN。PM 不启动下一 Function。PM03 后续应消费 `xnode init --json` seam，不得把 Controller orchestration 或 N03-F05 generic provider 计作本任务。

## Historical PM adjudication: rejected temp-bind + renameat2 experiment

- PM01 对 pushed head `8ed70f85791d5105b8b06adbc88736b551a1ad7b` 于 2026-08-16 判定 RED/BLOCKED，并拒绝 temp-bind + `renameat2(RENAME_NOREPLACE)` 机制；不允许 patch around、弱化 exact-path/accepted-connection contract 或将该实验作为完成状态。
- 按普通 forward/revert commits 非破坏性恢复：`68d502126b2693a96348f681100a7c15d1261862` 撤回实验文档，`5656f2fe73049ef862202591cc517ba71dd1fcab` 撤回实验产品/测试；当前产品代码内容恢复为 Supervisor RED 基线 `ec288b2e6ef298ee582c865c0ab6fb974a91f0d2`，该已知 P1 保持未解决。
- 可复现 blocker：
  - direct exact bind 在 bind 返回到首次 pathname stat 之间，没有本允许范围内可捕获 bind-created filesystem identity 的 Linux 原子原语；普通 pathname `Lstat` 仍有 replacement window。
  - listener fd 的 `fstat` inode 与 filesystem socket pathname 的 `Lstat` inode 不匹配，不能作为独立 created-identity proof；本次 Linux AF_UNIX bind probe 直接比较两者返回 `same_inode=false`。
  - temp-bind 仍有同样的 temp pathname bind→first-Lstat race；wrapper `Addr` 掩盖 temp path 也不满足 accepted `net.UnixConn.LocalAddr` 的 exact observable identity，后者仍暴露 temp bind address；生成的 temp path 还可能使本已合法的 near-limit caller path 超过 Linux pathname limit；`net.ListenUnix` 在创建 temp entry 后失败时也没有已证明的 owned cleanup。
  - `/proc`、retained-dirfd/broad framework、accepted-connection verification machinery 均明确排除；不得通过弱化 exact pathname、observable identity 或 accepted-connection scope 绕过 blocker。
- 恢复后 fresh minimum verification at restored product code head `5656f2fe73049ef862202591cc517ba71dd1fcab`：focused/subprocess PASS；`go test ./internal/node/ipc/common -count=100` PASS；`go test -race ./internal/node/ipc/common -count=10` PASS；`GOFLAGS=-mod=readonly go test ./internal/node/ipc/common -count=1` PASS；`go vet ./internal/node/ipc/common` PASS；gofmt、`git diff --check`、strict four-path allowlist PASS。
- 历史状态：该实验在 2026-08-16 被判定 RED/BLOCKED 并完成普通 revert；历史评论与证据保留，不删除。其 blocker 结论已由下方 2026-08-17 产品风险裁决 supersede。

## Current product adjudication and PM acceptance

- Canonical source：`99da61aa5faca60186cf4d807fb35431ffec5e4f`（2026-08-18 同步用户 2026-08-17 裁决）。中心 UI 在独立容器部署，没有正常复杂进程争抢或替换 Agent UDS pathname；direct bind 成功到首次 `Lstat` 前被恶意/异常进程微秒级精准替换不属于当前产品风险模型，不再阻塞 N02-F01。
- 接受的最小实现：lifecycle flock 覆盖 listener lifetime；caller exact path 直接 bind；bind 后立即捕获 filesystem identity；后续 identity gates；Close 仅清理 identity 一致的 owned socket并保留正常 replacement。不得恢复 temp-bind + renameat2，也不得新增自连接/accepted-connection verification、`/proc`、retained-dirfd 或其他复杂框架。
- 2026-08-18 PM fresh minimum verification：`go test ./internal/node/ipc/common -run 'TestListenUnixSocket|TestUnixListener|TestFailAfterBind|TestDeriveLifecycleLockPath|TestLexicalParent|TestValidation' -count=1` PASS；对应 focused `-race -count=1` PASS；gofmt 无输出；`git diff --check` 与 strict four-path allowlist PASS。
- PM closeout：N02-F01 listener leaf GREEN/MERGED；PR #610 merge commit `9e68f0bf7e1722aacc036b15c8ad5925f02fe1b3`，Issue #609 CLOSED，唯一 Worker 已归档，branch/worktree 已精确回收。只完成 N02-F01；N01 Agent lifecycle、N02 command protocol/handler registry、process composition 与用户可达 IPC 仍未完成；不启动下一 Function。
