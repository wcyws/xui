# N03-F12 — CounterRepo.AddDelta

任务：`N03-F12 CounterRepo.AddDelta(scope, delta)`

目标：在 Node-local SQLite `state.db` 中按精确 `(scope_type, scope_id)` 唯一保存 traffic counter，并以单条原子写入累加 uplink/downlink delta；成功返回与已提交状态一致的 `TrafficCounter`。

包含的 Function IDs：仅 `N03-F12`。

输入/输出与调用接口：

- `TrafficScope`：`Type` 取 current 产品词汇 `node|inbound|client|outbound`，`ID` 保存对应标识。
- directional delta：`Uplink`、`Downlink`，使用与现有 traffic provider 一致的 `int64` bytes。
- 返回 `TrafficCounter`：至少承载 `Scope`、`UplinkTotal`、`DownlinkTotal`、`CycleUsage`、`LastRawUplink`、`LastRawDownlink`、`XrayBootID`、`UpdatedAt`；本函数只累加 lifetime totals 与 `CycleUsage`，不修改 raw baseline 或 boot identity。
- 唯一直接 caller：`N05-F04 ApplyCounterDelta(scope, delta)`；本任务不实现 caller。无 catalog 上游 Function、无直接 callee。

主要代码路径：`internal/node/state/counters`、`migrations/node/traffic`。

允许修改的代码路径：仅 `internal/node/state/counters/**`、`migrations/node/traffic/**`。

允许修改的文档路径：仅本文件；PM 负责 `docs/pm/PM10/README.md` 与 tracking #715。

错误/日志行为：稳定 event/debug identity 为 `COUNTER_REPO_DELTA`；结构化失败 code 为 `node.counter_repo_delta_failed`；数据库不可用或写入/返回失败必须保留 cause。保持现有 Node state 风格，不新增配置、retry、fallback、多层异常捕获或理论性防御。

迁移责任：counter schema 由 `migrations/node/traffic` 显式定义；不得修改 PM01-owned `migrations/node/core` runner/registry。测试可直接应用本域 migration，当前 Agent startup 尚未组合 domain migration 不属于本 Function。

最小实现语义：

1. exact scope 由数据库唯一约束保证；首次 delta 原子创建 counter，后续 delta 原子累加同一行。
2. `UplinkTotal += delta.Uplink`、`DownlinkTotal += delta.Downlink`、`CycleUsage += delta.Uplink + delta.Downlink`。
3. 同一条 SQLite statement 完成 upsert/累加并返回最终行；不得 read-modify-write。
4. raw baseline 与 boot ID 在首次创建使用零值，后续 AddDelta 保持不变。

完成证明：SQLite 临时文件测试覆盖首次创建、重复累加、scope 唯一隔离、事务原子性/并发不丢增量、关闭并重开库后持久化、返回值与持久状态一致；运行 focused package tests、package vet、gofmt 和允许路径 diff check。只保留证明这些高价值状态转换的最小测试。

GitHub：PM tracking [#715](https://github.com/wcyws/xui/issues/715)；Function Issue [#742](https://github.com/wcyws/xui/issues/742)；唯一 branch `pm10/n03-f12-counter-add-delta-742`；唯一产品 PR [#743](https://github.com/wcyws/xui/pull/743) 已创建、OPEN（动态状态 fresh 查询）。

基线：`origin/main@3642e1396ded5ddc0f37744e8d3792f1725df189`。

不在本任务处理：N03-F10/F11/F13/F14、N05-F04/N05-F01、scheduler、quota、enforcement、Controller、Agent wiring、shared migration composition、Zcode。

文档整理：在本文件记录实现 head、验证和遗留项；无相关历史迁移。发现 current/catalog/source 冲突时列出精确路径、事实和影响，立即按 Worker → PM10 → Supervisor 上报，不自行改 shared contract 或猜测产品行为。

上下文规则：从分配 cwd 的 `docs/README.md` 严格走唯一启动链，读取 Worker task/current、目标 code/migration 与 catalog 中 N03-F12/N05-F04 精确行；archive/source 只按本任务已经点名的 contract 片段使用。只在 Codex 实际分配的 cwd/worktree 工作，不得切换或修改共享 `/work/xui`。

生命周期：正式 Worker Session `01a0324f-47b1-7691-8f5b-10441836fcbc`，`gpt-5.6-luna` / `max`，状态 active；root 用户自己的 `HOME=/root`、`CODEX_HOME=/root/.codex` 与 GitHub 认证，filesystem unrestricted、approval never，具备 root 级权限；allocated worktree `/root/.codex/worktrees/b194/xui`，保持 detached。PM 已验收 materialize/active/env/baseline/current，并授权实现。

实现 head：`2678909`（`feat(pm10): implement N03-F12 counter delta`）。实现路径为 `internal/node/state/counters/repository.go`、`internal/node/state/counters/repository_test.go`、`migrations/node/traffic/migrations.go`；使用显式 traffic migration 与单条 SQLite `INSERT ... ON CONFLICT ... DO UPDATE ... RETURNING`，保持 exact scope 唯一、total/cycle 原子累加、raw baseline/boot identity 不变，并返回同一 statement 的最终行。

验证：`go test -count=1 ./internal/node/state/core ./internal/node/state/counters ./internal/node/traffic ./migrations/node/core ./migrations/node/traffic` 通过；新增包 `go vet`、gofmt、diff/path check 通过。`go test -count=1 ./...` 仅在未修改的 `internal/node/ipc/common` 的 root 权限探测测试 `TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` 失败，已单独复现，不属于本任务路径。

遗留项：PM10 已裁决保持 current Node state error style：`COUNTER_REPO_DELTA` 为稳定 event/debug identity，`node.counter_repo_delta_failed` 为结构化 failure code；不要求以 uppercase identity 做 `errors.Is`/`CodeOf` 匹配。`docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md:10494-10502` 仍保留旧 PM00/WP-PM00-017 ownership 编排；current route 与 active catalog 已将本 Function 归 PM10，影响仅为 ownership text，不改变接口、行为或允许路径。Function Issue #742 已存在；唯一产品 PR #743 已创建、OPEN（动态状态 fresh 查询）；未新增第二 Issue/PR，未修改 core runner/registry、caller 或 shared contract。
