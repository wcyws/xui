# PM08 — Node Xray, Slots & Deployment Apply

- 建议波次：Wave 2
- 范围规模：34 个 Function ID / 110 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现节点 Xray 进程、Slot A/B、Slot Repository、Bundle Apply 和 deployment IPC。

## 边界

**负责：**
- `internal/node/xray`
- `internal/node/slots`
- `internal/node/deploy`
- `internal/node/ipc/deployment`
- `internal/node/state/slots`
- `migrations/node/slots`

**不负责：**
- Controller 侧部署编排
- 业务 Draft 编辑
- 流量配额策略
- `internal/contracts/bundle` 的落盘或维护

## 输入与交付

**主要输入：**
- PM01 node platform/state core
- PM05 IR types
- PM06 compiler output contract
- PM07 落盘的最小 Bundle `manifest/apply-result` contract

**主要交付：**
- 实现节点 Xray 进程、Slot A/B、Slot Repository、Bundle Apply 和 deployment IPC。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Slot Repository** — N03-F06, N03-F07, N03-F08, N03-F09
2. **Xray 进程控制** — N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11
3. **A/B Slot 生命周期** — N07-F01, N07-F02, N07-F03, N07-F04, N07-F05, N07-F06, N07-F07, N07-F08
4. **Bundle Apply 与恢复** — N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08
5. **Deployment IPC handlers** — N02-F09, N02-F10, N02-F11

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| N02 | 3 | N02-F09, N02-F10, N02-F11 |
| N03 | 4 | N03-F06, N03-F07, N03-F08, N03-F09 |
| N04 | 11 | N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11 |
| N07 | 8 | N07-F01, N07-F02, N07-F03, N07-F04, N07-F05, N07-F06, N07-F07, N07-F08 |
| N08 | 8 | N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM01 node platform/state core
- PM05 IR types
- PM06 compiler output contract

**主要调用方：** PM10(5), PM01(3), PM09(2), PM12(1)

**主要被调用方：** PM01(2)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- Slot Repository、Xray process wrapper 和基础 Slot 状态可以在 PM01 的 Node core 完成后开始。
- PM08 是共享 Bundle contract 的评审方和消费者；在 N08 Bundle Apply 开始前评审 PM07 提供的最小 contract，但不在自己的路径复制或另建 Bundle 类型。
- Bundle Apply、manifest 校验和最终切换必须等待 PM07 最小 Bundle contract，并接 PM06 的 compiler output；不需要等待整个 PM06 或 PM07 Wave 3 编排完成。
## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Xray 进程/Stats/API | `XTLS/Xray-core` | 配置测试、运行和统计 |
| Node 安装布局 | `XTLS/Xray-install` | service 和目录；双 Slot 为 XUI 自有设计 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `N04-F01` — `TestConfig(binary, configPath)`
2. `N03-F06` — `SlotRepo.GetPair()`
3. `N03-F07` — `SlotRepo.Get(slot)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 当前任务：纠正 N04-F10 `GetXrayBootID()` production provider；Function Issue
  [#753](https://github.com/wcyws/xui/issues/753)，唯一产品分支
  `pm08/n04-f10-production-provider-753`，Worker current 为
  [`workers/n04-f10-production-provider.md`](workers/n04-f10-production-provider.md)。fresh
  `origin/main@9438bca4fe1a1e86beed57c65771662d9e302fce` 已确认 active catalog 的零输入 service 与现有
  `GetXrayBootID(pid, starttime)` formatter 不闭合；本次保留 formatter，仅新增由 PM08 自行读取固定
  `xray.service` MainPID 与 `/proc/<pid>/stat` starttime 的 context-aware production seam。
- Active Worker：正式 Worker Session/task `01a032ad-ba82-7340-b962-e0f4529b31e1` 已 materialize，Role 为
  Worker，模型/reasoning 为 `gpt-5.6-luna` / `max`。当前 Linux 用户为 `root`，使用自己的 `HOME=/root`、
  `CODEX_HOME=/root/.codex`；`/root/.codex/config.toml` 与 `/root/.codex/auth.json` 存在但未记录 secret/token；
  filesystem unrestricted、sandbox disabled、approval `never`，UID 0，具备完全访问与 root 级权限能力。assigned
  cwd/worktree 为 `/root/.codex/worktrees/c406/xui`，branch/upstream 为
  `pm08/n04-f10-production-provider-753` / `origin/pm08/n04-f10-production-provider-753`，startup head 为
  `86c2ef043bf7811c82050419c57259b91ec9e7e8`，baseline 为
  `origin/main@9438bca4fe1a1e86beed57c65771662d9e302fce`；startup fresh worktree clean，目标 branch 未被其他 worktree
  占用。只允许 `internal/node/xray/**`、本 README 与上述 Worker current；不得修改 PM10 code/current、global
  canonical、StartSlot/deployment/stats/traffic/Agent wiring，也不得读取或管理 Zcode。
- N04-F10 correction 下游交接目标：Provider PM08；consumer PM10/N05-F01；PM10 只传 context 并取得
  `(string, error)`，process discovery 保留在 PM08。本任务测试只证明 process identity 读取、boot ID 稳定性和
  error cause/context；不宣称 N05-F01 caller 或完整 traffic 主链已闭合。
- N04-F10 稳定实现证据：实现 commit `814370d11b12e3f4e95ae09740544ca3d14baa40`，MainPID 校正与新增
  parse-cause tests commit `79c5020fd12e4231e860ef5d41f3aa7da30affaa`。新增
  `(*RuntimeStatusProvider).GetXrayBootID(ctx)`，从固定 `xray.service` MainPID 读取 `/proc/<pid>/stat` field 22
  并复用既有 formatter；focused、identity stability/change、package race、package/global vet、gofmt、diff/path
  checks 通过。全仓仅失败于未改动的 N02-F01 root permission-probe；失败包相对 baseline 无 diff，未发现 N04-F10
  regression。唯一产品 PR [#754](https://github.com/wcyws/xui/pull/754) 为本修正的 sole candidate；PR head、状态和
  mergeability 均为动态事实，必须 fresh 查询，不在 current 固化 branch tip；Issue #753 与 tracking #41 未关闭。
  PM10/N05-F01 caller 仍不在本任务范围，待 PM08 review/merge/closeout。

- 最近完成任务：N04-F06 `QueryStats(pattern, reset) -> []RawStat`；Function Issue
  [#734](https://github.com/wcyws/xui/issues/734) 已关闭，唯一产品分支
  `pm08/n04-f06-query-stats-734` 已回收，baseline
  `origin/main@e669bb9b86590141dfee851af5af90658237579d`（含 PR #733）。Worker current 为
  [`workers/n04-f06-query-stats.md`](workers/n04-f06-query-stats.md)；正式 Worker Session/task
  `01a03210-1dc0-7171-aba2-f0db5953cc65` 已归档，模型/reasoning 为
  `gpt-5.6-luna` / `max`，当前用户为 `root`，`HOME=/root`、`CODEX_HOME=/root/.codex`，配置与认证文件
  存在但不记录 secret；filesystem unrestricted/full access、approval `never`，assigned
  cwd/worktree 为 `/root/.codex/worktrees/3208/xui`（现已回收），branch/upstream 为
  `pm08/n04-f06-query-stats-734` / `origin/pm08/n04-f06-query-stats-734`（现均已删除），startup head 为
  `3664b4420a6ca063c17ffea5c5d845f39a9a8e6e`；随后已将 fresh
  `origin/main@bcc149b359032511a5341935194a81d07ef3b1fa`（PR #738）以 merge 方式同步到本 branch，未 rebase。
- N04-F06 边界：向显式 loopback Xray gRPC Stats API 转发 `pattern/reset`，返回最小
  `RawStat{Name string, Value int64}` 列表；失败保留真实 cause 与 QueryStats context，不拥有、修改或清空
  XUI 本地计量。直接 consumer 为 PM10/N05-F01；N05-F01 仍另等 N05-F04→N03-F12，本 leaf 不代表完整
  traffic collector、Agent wiring、counter persistence、quota 或 scheduler 已完成。
- N04-F06 历史 closeout：当时 Active Worker 为无；tracking [#41](https://github.com/wcyws/xui/issues/41) 保持 OPEN，Function Issue #734
  已关闭；accepted product head 为 `6386ce2a7619efbff6fad37d87e583d50207a20c`，唯一产品 PR
  [#739](https://github.com/wcyws/xui/pull/739) 已以 merge commit
  `1083beb9786406b8e63a55d0717af282b7a62faf` 合入 `main`；fresh GitHub 未发现重复 N04-F06 Function Issue。
- N04-F06 startup gate：首次 fresh 检查发现 assigned worktree detached，PM08 在确认无其他 worktree
  占用后将同一 worktree attach 到既有唯一 branch；复验通过，未创建第二 Worker、branch、Issue 或 PR。
- N04-F06 dependency decision：Reference `XTLS/Xray-core` `v26.7.28` /
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 Stats API wire 已核验；详见 Worker current 的 exact
  files 与结论。Reviewer/Supervisor 已临时授权本 Function 使用 `internal/node/xray/**`、`go.mod`、
  `go.sum` 和两份 PM08 current，固定直 pin gRPC `v1.82.1`、protobuf `v1.36.11`，并原样同步官方
  `command.proto`、`command.pb.go`、`command_grpc.pb.go` 到 PM08 私有子包；不引入 Xray module、手写
  transport、retry 或 fake/no-op。accepted product head 为 `6386ce2a7619efbff6fad37d87e583d50207a20c`，Issue #734
  已关闭、tracking #41 保持 OPEN，产品 PR #739 已合并。
- N04-F06 implementation evidence：fixed point 为 `f90f5b88127b8e47d58ef0a4e55601f3f4fc779d`，accepted product
  head 为 `6386ce2a7619efbff6fad37d87e583d50207a20c`（实现 `00d4db1`、current evidence `8ad7019`、PR/current
  link `a5e1f20`、reset proof `8ea4f2d`、accepted current `6386ce2`）。
  `NewStatsProvider(endpoint)` 通过显式 endpoint 建立真实 blocking gRPC client，精确转发
  `pattern/reset`，把 Reference `Stat{Name,Value}` 映射为 `[]RawStat`；失败返回 nil stats，保留 cause
  及 `module=xray/function=QueryStats/endpoint/phase` context，不修改本地计量。改动仅为 `go.mod`、
  `go.sum`、`internal/node/xray/stats.go`、`stats_test.go` 和 `internal/node/xray/stats/command/` 三个
  Reference wire 文件；direct pins 为 grpc `v1.82.1`、protobuf `v1.36.11`，无 Xray module。focused test、
  `-count=100`、race、nested package test/vet、gofmt、diff-check 和三文件 byte comparison 均通过；PM10
  stat parsing/delta/counter/collector/caller wiring 仍为明确边界；success proof 已覆盖 reset true/false。
- N04-F06 fixed-head acceptance：独立 Standards review `0 hard / 0 smell`，独立 Spec review `PASS / 0 blockers`；
  PM validation 通过 `git diff --check`、exact allowlist、focused `-count=100`、race、command package tests、
  `go vet ./...`、`go mod verify`、gofmt 和 pinned generated-file byte comparison。`go test ./...` 仅有 clean
  `origin/main@bcc149b359032511a5341935194a81d07ef3b1fa` 可复现的既有 N02-F01 root permission-probe failure，
  未发现 N04-F06 regression。PR #739 已合并。
- N04-F06 生命周期：唯一正式 Worker Session/task `01a03210-1dc0-7171-aba2-f0db5953cc65` 已归档；clean
  Worker worktree `/root/.codex/worktrees/3208/xui` 已回收；远端与本地产品分支
  `pm08/n04-f06-query-stats-734` 已删除。下游 PM10/N05-F01 可消费 `NewStatsProvider(endpoint)` 与
  `QueryStats(ctx, pattern, reset)`；N05-F01 仍另等 N05-F04→N03-F12，未宣称完整 traffic collector。
- 最近完成任务：N04-F10 `GetXrayBootID(pid, starttime)` 已通过唯一产品 PR
  [#712](https://github.com/wcyws/xui/pull/712) 合入 `main`，merge commit
  `ba79692402de28ecf0452212ca772cb0193cf7ab`；Function Issue
  [#711](https://github.com/wcyws/xui/issues/711) 已关闭，tracking #41 保持 OPEN，未启动下一 Function。
- N04-F10 已完成能力：
  `GetXrayBootID(pid int, starttime uint64) string`：以 PID 与 Linux process starttime 形成稳定生命周期
  identity，供 N05-F01 判断 Xray 重启并避免跨生命周期 delta 错算；不在本任务实现 consumer、stats、traffic
  或 runtime orchestration。
- N04-F10 生命周期：唯一正式 Worker Session/task `01a03159-3a70-7831-8bb6-b3169779cc3f`
  （`gpt-5.6-luna` / reasoning `max`），`root` / `HOME=/root` / `CODEX_HOME=/root/.codex`，完全访问、
  approval `never`，现已归档；clean Worker worktree `/root/.codex/worktrees/b635/xui` 已回收；远端和本地
  产品分支 `pm08/n04-f10-get-xray-boot-id-711` 已删除。任务 current 为
  `workers/n04-f10-get-xray-boot-id.md`；branch fork-point/baseline 为
  `b8069d6026ac3dff0f95aedda7f31be01a47fd30`，最终产品 head 为
  `4dd8c60b573a687a02c8fe48bf4c98f8ddb13a7a`。
- N04-F10 下游交接：Provider PM08；consumer PM10/N05-F01；接口
  `GetXrayBootID(pid int, starttime uint64) string`，以十进制 `pid:starttime` 标识 Xray counter lifecycle。
  当前 leaf 只证明 exported consumer boundary；active catalog 要求的真实 caller integration 由 PM10 在
  N05-F01 接入时完成，不得据此声称 traffic delta 主链已完成。
- N04-F10 验收：accepted candidate head
  `56c8ef667183d4be7da894d3afea1d46fcbc1f71`；双轴 review 为 Standards 0 findings、Spec 0 findings。
  PM fresh `go test ./internal/node/xray -run '^TestGetXrayBootIDIsStableAndChangesWithProcessIdentity$' -count=100`、
  `go test -race -count=1 ./internal/node/xray`、`go vet ./internal/node/xray`、`go vet ./...`、gofmt、
  `git diff --check` 和四路径 allowlist 均通过。`go test -count=1 ./...` 仅失败于既有 N02-F01 root
  permission probe：`TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 的
  `ListenUnixSocket(permission probe) error = nil`；同一 focused/full 命令已在 clean baseline
  `b8069d6026ac3dff0f95aedda7f31be01a47fd30` 精确复现，未绕过。
- N04-F11 历史能力：`ReadRecentLogs(lines)` 已通过唯一产品 PR
  [#702](https://github.com/wcyws/xui/pull/702) 合入 `main`，merge commit
  `424ce04043a992ddfd89f4656e1ea1e5a0ff9a8a`；Function Issue
  [#701](https://github.com/wcyws/xui/issues/701) 已关闭，tracking
  [#41](https://github.com/wcyws/xui/issues/41) 保持开放，未启动下一 Function。
- N04-F11 已完成能力：`(*RuntimeStatusProvider).ReadRecentLogs(ctx, lines)` 对非正数在命令前返回带
  `module/function/unit/phase=validate` 的错误；正数通过既有 runner seam 精确执行
  `journalctl -u xray.service -n {lines} --no-pager`，原样返回最小 `LogChunk{Content string}`。命令失败保留
  真实 cause 与 `module=xray/function=ReadRecentLogs/unit=xray.service/phase=journalctl` context；实现只读，未接入
  consumer，未修改 shared contract/global schema，也未触碰真实 host service。
- N04-F11 验收：accepted head `ceccc6b326d6b4519c57ca93aeddf51dce888ca6`；PM fixed-head review 为
  Standards 0 hard findings、1 个低风险 duplicated-test-assertion judgement call（按最小原则不抽象），Spec 0 findings。
  PM fresh `go test -count=100 ./internal/node/xray`、`go test -race -count=1 ./internal/node/xray`、
  `go vet ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、gofmt、fixed-point diff-check 和严格四路径
  allowlist 全部通过。
- N04-F11 生命周期：唯一正式 Worker Session/task `01a02f29-16cb-7223-aab1-e5c6f5abc54b`
  （`gpt-5.6-luna` / reasoning `max`）已归档；clean Worker worktree
  `/home/capi/.codex/worktrees/ff1f/xui` 已回收；远端和本地产品分支
  `pm08/n04-f11-read-recent-logs-701` 已删除。Worker current 为
  `workers/n04-f11-read-recent-logs.md`；仅本 README 与 Worker current 通过 docs-only closeout 发布最终记录。
- N04-F11 启动 gate 与恢复：首次启动在读取 core/Git/code facts 前停止，因为 owned Worker current
  `docs/pm/PM08/workers/n04-f11-read-recent-logs.md` 缺失，PM README 仍写“当前任务无/Active Worker 无”；当时未修改产品代码。
  PM08 明确授权并提供 exact current/fresh facts，指示同一 Worker 创建 current、最小更新本 README 后继续。
  第二次 fresh Git gate 发现 `/home/capi/.codex/worktrees/ff1f/xui` detached 在
  `b17be6afb056efb116b687ba043aa8b1a2bfb334`，既有唯一分支 `pm08/n04-f11-read-recent-logs-701` 指向同一 baseline
  但未 checkout；两份授权文档修改被保留。PM08 核验无其他 worktree 占用该分支并 attach 同一 worktree 到既有分支，
  未创建第二 Issue/branch/PR/Worker。仅在第三次 fresh recheck 通过后才开始实现；首个 push 前 upstream 缺失正常，
  实现/push 后建立 `origin/pm08/n04-f11-read-recent-logs-701`。
- 状态：N04-F04 `RestartActive()` 已完成并通过产品 PR [#699](https://github.com/wcyws/xui/pull/699) 合入 `main`，merge commit `b7fcf94381192443ef37b6763ed099b76a3c4b16`；Function Issue [#698](https://github.com/wcyws/xui/issues/698) 已关闭。
- N04-F11 历史 Worker：唯一正式 Worker 已归档并完成 worktree/产品分支回收。
- N04-F04 启动 gate：首次 fresh 核验发现 Worker worktree detached、目标分支被 PM08 app-owned worktree `/home/capi/.codex/worktrees/a4ca/xui` 占用，Worker 已停止并报告；PM08 随后将该 app-owned worktree 切回 detached `b2807f4e25f307cd548087f9f8f24d389a9d5e1d`，未删除 worktree。修复后 Worker 在同一 Session/worktree checkout 既有唯一分支 `pm08/n04-f04-restart-active-698`，clean tracking `origin`，local/origin/HEAD 均为 `b2807f4e25f307cd548087f9f8f24d389a9d5e1d`。
- N04-F04 已完成能力：`(*RuntimeStatusProvider).RestartActive(ctx)` exact 执行 `systemctl restart xray.service`，成功后复用 N04-F05 `GetRuntimeStatus(ctx)` 返回可观察状态；restart 失败保留真实 cause 与 module/function/unit/phase，失败后不查询 status；status 失败保留既有 N04-F05 cause/context。未实现 N04-F09/N09-F06 caller 或相邻能力。
- N04-F04 验收：accepted head `7f8162da9a632150de108c06f527c5b06d397052`；Standards 0 hard findings，1 个低风险 duplicated-code judgement call（按最小修改原则不抽象），Spec 0 findings。PM fresh `go test -count=100 ./internal/node/xray`、`go test -race -count=1 ./internal/node/xray`、`go vet ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、gofmt、fixed-point diff-check 和严格四路径 allowlist 全部通过。
- N04-F04 生命周期：产品 PR #699 merge commit `b7fcf94381192443ef37b6763ed099b76a3c4b16`；#698 CLOSED；Worker Session 已归档；clean Worker worktree 已回收；远端和本地产品分支 `pm08/n04-f04-restart-active-698` 已删除。仅本 README 与 Worker current 通过 closeout PR 发布最终记录；未启动下一 Function。
- 状态：`N04-F01` 已通过 PR #43、`N08-F02` 已通过 PR #64、`N08-F01` 已通过 PR #73、N04-F05 已通过产品 PR [#693](https://github.com/wcyws/xui/pull/693)；N04-F03 已通过产品 PR [#696](https://github.com/wcyws/xui/pull/696) 以 merge commit `11d1797b4e23245f8ffa812936fd884e30471949` 合入 `main`。
- N04-F03 Function Issue [#695](https://github.com/wcyws/xui/issues/695) 已关闭，PM tracking [#41](https://github.com/wcyws/xui/issues/41) 保持开放。
- N04-F03 Worker 启动证据：Session/task `01a02eed-0dc4-7763-9a55-683f2b17465e`；模型 `gpt-5.6-luna` / reasoning `max`；Linux 用户/HOME `capi` / `/home/capi`；filesystem `unrestricted`、approval `disabled/never`；cwd/worktree `/home/capi/.codex/worktrees/b802/xui`；baseline `fb0c70c434483035e24522fccd6d8d5f8008e038`；startup head `e0a7683c0b017e8f5e57c77ee86ff286f5aba77a`。
- N04-F03 边界：对固定 P0 `xray.service` 执行真实 systemd stop，随后复用既有状态能力返回可观察 `RuntimeStatus`；不修改 Slot metadata，不实现 N07-F04 caller 或相邻 lifecycle 能力。
- N04-F03 已完成能力：API 为 `(*RuntimeStatusProvider).StopActive(ctx) (RuntimeStatus, error)`，先 exact 执行 `systemctl stop xray.service`，成功后调用既有 `GetRuntimeStatus(ctx)`。stop 失败保留真实 cause 并包含 module/function/unit/phase，status 失败保留既有 `GetRuntimeStatus` cause/context；inactive 服务按 systemd 成功语义处理，无 retry/fallback。唯一副作用为停止固定 service，不修改 Slot metadata/DB/symlink。
- N04-F03 验收：accepted head `0cdff0539d477966b5f8ebfd2bf3e76abd23469d`；Standards 0 hard findings，1 个低风险 duplicated-error-format judgement call（按最小修改原则不抽象），Spec 0 findings。PM fresh `go test -count=100 ./internal/node/xray`、`go test -race -count=1 ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、gofmt、`git diff --check` 和严格四路径 allowlist 全部通过。
- N04-F03 生命周期：产品 PR #696 合并后 #695 已关闭；Worker Session `01a02eed-0dc4-7763-9a55-683f2b17465e` 已归档，clean Worker worktree 已回收；远端和本地产品分支 `pm08/n04-f03-stop-active-695` 已删除。仅本 README 与 Worker current 通过 closeout PR 发布最终记录；未启动下一 Function。
- N04-F05 已完成能力：`RuntimeStatusProvider.GetRuntimeStatus(ctx)` 仅读取 P0 `xray.service`；以 `systemctl show` 的 `MainPID`、`ExecMainStartTimestamp`、`ExecMainStatus` 和 active PID 的 `/proc/<PID>/status` `VmRSS` 返回 PID、RSS bytes、started_at、exit status。PID 0 的 inactive/exited 状态正常返回且不读 `/proc/0`；命令、文件和解析失败返回带 module/function/unit/phase 且保留 cause 的错误。
- N04-F05 验收：reviewed code head `85845af63232905d9f1d54c38b89f383124e9e0b`，Standards 0（hard 0、judgement-call smells 0），Spec 0；PM fresh `go test -race -count=1 ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、gofmt、`git diff --check` 和严格四路径 allowlist 全部通过。
- N04-F05 生命周期：唯一 Worker Session `01a02ecc-f74e-7652-850a-b637d230b548` 已归档，clean Worker worktree 已回收；远端和本地产品分支 `pm08/n04-f05-runtime-status-692` 已删除。仅本 README 与 Worker current 通过 closeout PR [#694](https://github.com/wcyws/xui/pull/694) 发布最终记录；未启动下一 Function。
- 已完成能力：N08-F02 复用 `bundle.Manifest`，依次校验 v1 schema、非空 Node ID、Slot A/B，再恰好一次读取 deploy-owned `node.id` 并 exact match；N08-F01 读取并完整解码 public `bundle.Bundle` wire JSON，返回 `Manifest()`，保留 opaque descriptors；两者均不读取 payload、不拥有 DB 生命周期或任何写入副作用，且稳定保留各自错误的 `errors.Is`/`errors.As` 链
- 验收证据：N08-F01 先记录 RED（实现缺失导致 focused build failure），再由 `134622a` GREEN；覆盖真实 v1 wire、opaque descriptors、全部稳定 path/read/decode errors、trailing whitespace/second value、N08-F02 显式 deferral，以及 production `InitNode` temp Root + real executable + `DryRun=true`、state DB reopen、exact/different target validation 和 metadata/file 不变。初审 head `9b466f5` 为 Standards 0 hard findings、Spec 1 文档状态漂移；`70a5e48` 修正首个 Ready 状态后，`495c847` 提交 close-handoff 状态，PM 在该 head 才发现 chronology finding；`f6f482e` 修正 chronology 时又留下短 reviewed-head hash，最终由 `1bf321d7b63de07ced85f82632fcaeabfcea2b23` 修正 exact hash并达到 Standards/Spec 0/0，两个 inline threads 均已回复/resolved。fresh focused `-count=100`、race、gofmt/diff/path、source audit 22/22、23/23 hash、541/1598/645、`go vet ./...`、全量测试均锚定该最终 head通过，详见 `workers/n08-f01-inspect-bundle.md`
- 阻塞/待协作：无 blocker；PR #70 已由 production `xnode init --json` 生命周期写入 exact `node.id`，N08-F02 的 identity provider blocker 已解除；N02-F09、N08-F03..F08、Slot migration/state、完整 Apply stages 与 IPC caller 仍未完成
- 下一项：不自动启动 N08-F03；由新的 Stage Reviewer 基于真实 provider 图决定下一唯一切片
