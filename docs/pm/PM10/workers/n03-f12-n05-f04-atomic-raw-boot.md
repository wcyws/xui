# N03-F12 / N05-F04 — Atomic raw and boot baseline correction

任务：修正 `N03-F12 CounterRepo.AddDelta` 与 `N05-F04 ApplyCounterDelta` 的同一 cohesive seam，使一次成功 collection 的 directional delta、新 raw uplink/downlink baseline 与 Xray boot identity 原子提交。

包含 Function IDs：N03-F12、N05-F04。Function Issue #759；PM tracking #715；唯一 branch `pm10/n03-f12-n05-f04-raw-boot-759`；只允许一个产品 PR。

当前缺口：现有 `AddDelta` 的单条 SQLite upsert 只累加 totals/cycle，明确保持 `last_raw_uplink`、`last_raw_downlink`、`xray_boot_id` 不变；现有 `ApplyCounterDelta` 只传 scope/delta。因此 N05-F01 无法原子闭合 baseline read → delta compute → new baseline write。

要求的数据流：exact `TrafficScope` + directional `TrafficDelta` + current raw uplink/downlink + current Xray boot ID → `CounterService.ApplyCounterDelta` → `CounterRepo.AddDelta` → 单条 SQLite insert/upsert 同时累加 totals/cycle、替换 raw/boot baseline → 返回同一 statement committed `TrafficCounter`。

最小行为：首次 insert 与 conflict update 都写入所给 raw/boot；既有 repository error code/event/cause 保持，service 直接透传，不增加 wrapper、日志、retry、fallback、理论校验、schema/migration 或无需求抽象。若改变 public signature/type，先向 PM 报告 exact compatibility impact；仓内 call sites fresh 核验后走最小 seam，不扩张产品含义。

允许代码：`internal/node/state/counters/**`、`internal/node/traffic/counter_service.go`、`internal/node/traffic/counter_service_test.go`。允许文档：本文件与 PM10 README 的本任务 current；按相关性整理/归档并同步索引，只有真实相关历史才迁移。不得修改其他 PM owned code/current、active catalog、source、core migration composition 或 Zcode。

最小证明：SQLite/repository/service tests 证明 exact scope、insert/update 的 delta totals/cycle 与 raw/boot 同一 committed row、returned equals persisted，以及 repository failure identity/cause 经过 N05-F04 不丢失。运行 focused test/vet、gofmt、fixed-head diff/path check；完成 fixed-head Standards + Spec review。

不在本任务：N03-F10、N05-F01、policy reader、user→client/report contract、PM08 provider、scheduler/Agent runtime、quota/enforcement、Controller/UI、shared migration wiring。

启动链：从系统实际分配 cwd 的 `docs/README.md` 唯一链开始，读取 USER_REQUIREMENTS、USER_DIALOGUE index、archive index、Worker route，再读本文件、PM10 README、live #715/#759、DELIVERY/GITHUB、active N03-F12/N05-F04/N05-F01 catalog/call edges 与真实代码。archive/source 只作线索，不恢复动态结论；Worker 不读取、管理或等待 Zcode，候选只报 PM。只使用系统实际分配 cwd/worktree，不得切换或修改共享 `/work/xui`。

## Worker handoff

- 状态：Ready handoff；本任务无实现 blocker。正式 Worker Session `01a032ee-5c17-7943-93f6-24a6f78b703d`，`gpt-5.6-luna / max`；当前用户自己的 `HOME=/root`、`CODEX_HOME=/root/.codex`、filesystem unrestricted、approval never；allocated cwd/worktree 为 `/root/.codex/worktrees/dd55/xui`，未触碰共享 `/work/xui`、PM worktree 或 Zcode。
- Git heads：startup/allocated detached head `e4fe74df49afe96fc91a7b37210810d3777b4d62`；fresh product base `origin/main@e1b9588de93ce26d446d5388b2edc7b2056e164c`；implementation/fixed-review head `7b471acec525f868b16f74d6509ee2f0761f2636`；Ready handoff 的首个 docs-only push head `14f521d025d12e37a16fcf6a94aee4cc43d59afe` 已由 target remote non-force fast-forward 接收并完成 equality 核验；后续仅为本 current 证据的 docs-only 收口。
- 远端/生命周期：startup 时唯一远端 `pm10/n03-f12-n05-f04-raw-boot-759` 与 allocated detached head 均为 `e4fe74df...`；#715/#759 fresh 均 OPEN，未创建产品 PR、第二 branch、第二正式 Worker 或 Issue。本 Worker 不创建 PR、不关闭 Issue、不合并、不回收 branch/worktree。
- 修改路径：`internal/node/state/counters/repository.go`、`internal/node/state/counters/repository_test.go`、`internal/node/traffic/counter_service.go`、`internal/node/traffic/counter_service_test.go`；本文件为唯一文档修改。未修改 active catalog、source、archive index、PM01 core migration composition、shared wiring 或其他 PM current。
- 兼容影响：`TrafficScope{Type, ID string}`、`TrafficDelta{Uplink, Downlink int64}`、`TrafficCounter` 表示与返回值不变；仅追加 `rawUplink int64, rawDownlink int64, xrayBootID string` 到 `CounterRepo.AddDelta` 与 `CounterService.ApplyCounterDelta` 的现有 `scope, delta` 之后。fresh 仓内唯一 production caller 是 service→repo 直调；其余 callers 仅两组允许测试文件；未发现 HTTP/RPC/外部接口风险。service 继续直接透传 repository error identity/cause。
- Provider → consumer 数据流：exact `TrafficScope` + `TrafficDelta` + current raw uplink/downlink + Xray boot ID → `CounterService.ApplyCounterDelta` → `CounterRepo.AddDelta` → 一条 SQLite `INSERT ... ON CONFLICT ... DO UPDATE ... RETURNING`；insert/update 都累加 lifetime/cycle、替换 raw/boot，并返回同一 committed `TrafficCounter`。
- 验证：`gofmt`、`git diff --check`、focused `go test -count=1 ./internal/node/state/counters ./internal/node/traffic`、focused `go vet ./internal/node/state/counters ./internal/node/traffic` 均 PASS；`go test -count=1 ./...` 中所有受影响包及其余包通过，唯一失败为本任务无关且已知的 `internal/node/ipc/common/TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe` root permission-probe。
- Fixed-head review：`e4fe74df49afe96fc91a7b37210810d3777b4d62...7b471acec525f868b16f74d6509ee2f0761f2636`；等价独立双轴审查已完成，Standards `0 hard / 0 judgement-call smell`，Spec `0 findings`；首轮辅助 reviewer bounded wait 超时后已中断，未产生代码或 GitHub 写入。
- 遗留/边界：N05-F01 orchestration、policy reader、稳定 user→client/report contract、scheduler/Agent runtime、quota/enforcement、Controller/UI 和 shared migration wiring 仍是后续 PM10 工作，不在本任务宣称完成；本任务无需 schema/migration、fallback、retry、validation 或其他技术债。
- 文档状态：本任务 current 已按相关性去重并记录 startup/base/implementation/review/验证/交接证据；无真实相关历史需要迁移，因此未改 archive index。PM10 README/tracking 的 Active Worker/Ready acceptance/最终 branch lifecycle 字段由 PM10 验收时更新。

## PM acceptance

- PM 已在 final Worker handoff head 独立复核允许路径、SQL 参数/返回映射、service 透传、focused test/vet、gofmt、diff-check 与 provider→consumer 数据流并接受；唯一产品 PR #760 已创建，等待 merge eligibility 核验与合并后生命周期回收。
