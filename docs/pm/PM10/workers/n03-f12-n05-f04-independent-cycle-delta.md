# N03-F12 / N05-F04 — Independent cycle delta correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：只修正 N03-F12/N05-F04 的同一 cohesive seam，使 directional lifetime delta 与独立 `cycle_delta`
在现有 raw/boot 原子写回中一起提交。

包含 Function IDs：`N03-F12`、`N05-F04`。PM tracking [#715](https://github.com/wcyws/xui/issues/715)；
Function Issue [#813](https://github.com/wcyws/xui/issues/813)；唯一实现分支
`pm10/n03-f12-n05-f04-independent-cycle-delta-813`；只允许一个产品 PR。

## 唯一产品合同

- N03-F12 原子接受 `scope + directional_delta + cycle_delta + current_raw + boot_id`。
- 同一条 SQLite statement：`uplink_total += directional_delta.uplink`、
  `downlink_total += directional_delta.downlink`、`cycle_usage += cycle_delta`，同时替换
  `last_raw_uplink`、`last_raw_downlink`、`xray_boot_id`，并返回该 statement 已提交行。
- N05-F04 是 thin service：全部参数原样、恰一次转发到 N03-F12，返回 committed row；provider 失败时保留
  原 error identity/cause。不重算 mode、不重试、不吞错、不增加 wrapper。
- future client/inbound/outbound caller 传 directional sum 作为 `cycle_delta`；future node caller 传 N05-F05
  计算结果。本任务不实现 caller，也不得启动 N05-F01。

直接调用边：未来 N05-F01 → N05-F04 → N03-F12；本任务只闭合后一个真实 edge。现有 SQLite schema 已有
`cycle_usage`、raw baseline 与 boot ID 列，原则上不需要 migration。

## 路径与边界

允许代码路径：仅 `internal/node/state/counters/**`、`internal/node/traffic/**`；只有现有 schema 被 fresh
代码证明无法支持时才可包含 `migrations/node/traffic/**`，并先向 PM10 报告精确原因。

允许文档路径：仅本文件。PM10 README、tracking、route/index/archive 和 GitHub lifecycle 由 PM10 维护。

不得处理：N05-F01、full collection policy、N03-F23/N03-F24、PM04 identity、scheduler、telemetry、quota、
enforcement、Controller/UI、Agent startup、其他 Function、Zcode；不得引入无需求抽象、配置、fallback、retry、
多层错误包装或防御矩阵。若必须越出允许路径或发现产品合同冲突，停止实现并向 PM10 报告精确路径、影响和
待裁决项。

## 最小完成证据

1. repository SQLite tests 证明 insert/update 使用独立 `cycle_delta`，directional totals 不受其形状影响；
2. 证明三种 node usage shaped values（MAX、SUM、outbound-only）及非 node directional sum shaped value；
3. 证明 raw uplink/downlink baseline 与 boot ID 和 totals/cycle 在同一 statement 原子替换/累计，返回值等于
   持久化 committed row；
4. 证明 statement 失败零修改且 repository error identity/cause 保真，关闭并重开数据库后结果持久；
5. service 使用可观察 fake/provider 证明全部参数恰一次原样转发、返回 committed row 或同一 provider error；
6. 运行 `gofmt`、focused `go test -count=1 ./internal/node/state/counters ./internal/node/traffic`、focused
   `go vet ./internal/node/state/counters ./internal/node/traffic`、`git diff --check` 与允许路径 diff check。

只保留上述直接证明，不扩大无关测试矩阵。完成后在本文件整理 implementation/final head、实际修改路径、
验证结果、错误/数据流证据、遗留项和 Ready handoff；不创建/关闭 Issue、不开 PR、不合并、不回收 branch/
worktree/Session，这些由 PM10 完成。

## 启动与事实规则

从 Codex 实际分配 cwd 的 `docs/README.md` 唯一启动链开始；按 Worker 入口读取 current 要求/索引、本文件、
PM10 README、DELIVERY/GITHUB、canonical
`docs/core/REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md` 中 independent-cycle-delta 精确段、live
#715/#813、active catalog 的 N03-F12/N05-F04/N05-F01 与精确 call edges，以及允许路径真实代码。archive/
source/旧 task/旧 PM 状态只作线索；不得读取、恢复或管理 Zcode。

只在系统分配给本 Session 的 cwd/worktree 工作；不得 `cd`、切分支、进入其他 Role worktree、修改共享
`/work/xui` 或跨 Linux 用户 fallback。必须使用 root saved project/host、当前 root 用户自己的 HOME、
Codex HOME、配置、认证和 token。启动后先向 PM10 返回：exact Session ID、模型/reasoning、用户/HOME、
cwd/worktree、filesystem/sandbox、approval、Git baseline/branch 状态、token/auth 可用性与 focused baseline；
未核验完全访问或任一硬条件不满足则停止。

## 当前 lifecycle

- PM baseline：`origin/main@4930c253a9bfb3862eb48438055270e1aabcb803`。
- PM10 Session：`01a045ee-a92a-7c11-a7a5-31406f58af3d`，`gpt-5.6-sol` / `medium`，root saved
  project/host，allocated worktree `/root/.codex/worktrees/0613/xui`。
- Worker：`01a045f3-94a7-7ff3-b30f-81ff97eaac5d`，`gpt-5.6-luna` / `max`，root 用户自己的
  HOME/CODEX_HOME/GitHub auth，filesystem unrestricted、approval never，分配 cwd/worktree
  `/root/.codex/worktrees/c0ac/xui`，detached clean startup HEAD
  `16d37883e9fbd870e79aa32d7aebbe3f37f65c7b`。
- Worker 已完成实现与 focused 验证；本地保持系统分配的 detached HEAD，不切换分支；唯一远端任务分支
  `origin/pm10/n03-f12-n05-f04-independent-cycle-delta-813` 已显式推送并与实现 head 相等。
- PR：唯一产品 PR [#814](https://github.com/wcyws/xui/pull/814) 已由 PM10 验收并合并。

## Implementation / Ready handoff

- Implementation/accepted product head：`870fdbc7fd4137d291ddb92b251fef5377afca6a`；父提交为 PM current
  `16d37883e9fbd870e79aa32d7aebbe3f37f65c7b`；branch 为
  `pm10/n03-f12-n05-f04-independent-cycle-delta-813`。
- 实际修改路径：
  - `internal/node/state/counters/repository.go`
  - `internal/node/state/counters/repository_test.go`
  - `internal/node/traffic/counter_service.go`
  - `internal/node/traffic/counter_service_test.go`
  - 本任务文档；未修改 `migrations/node/traffic/**`。
- 实现/数据流证据：N03-F12 的单条 `INSERT ... ON CONFLICT ... RETURNING` 现在以
  `directionalDelta.Uplink/Downlink` 累计 lifetime totals，以独立 `cycleDelta` 累计 `cycle_usage`，并在
  同一 statement 替换 raw uplink/downlink 与 Xray boot ID；返回值由该 statement 的 committed row 解析。
  N05-F04 仅按 `scope → directionalDelta → cycleDelta → rawUplink → rawDownlink → xrayBootID` 原样调用一次
  provider，直接返回 committed row 或原 provider error。
- 验证证据：
  - 启动 baseline `go test -count=1 ./internal/node/state/counters ./internal/node/traffic`：PASS。
  - 启动 baseline `go vet ./internal/node/state/counters ./internal/node/traffic`：PASS。
  - 实现后同一 focused test/vet：PASS。
  - repository tests 覆盖独立 cycle insert/update、MAX/SUM/outbound-only 与非 node directional sum shaped
    values、raw/boot 与累计值同次提交并返回持久化 committed row、失败 statement 零修改、error cause 保真、
    close/reopen 持久化；traffic tests 以可观察 fake 覆盖 exact-once 原样转发、committed row 与 provider
    error identity。
  - `gofmt`、`git diff --check` 与允许路径 diff check：PASS。
- 遗留项：无 migration 或临时 workaround；N05-F01、caller、policy/identity、scheduler、telemetry、quota/
  enforcement、Controller/UI、Agent startup 与其他 Function 均未实现，仍按合同交给后续 PM10 lifecycle。
- Ready handoff：PM10 可在本分支 fresh 复核上述四个实现/测试文件、运行 focused 命令并验收；PM10 负责
  原 PR 创建/Review/返修/合并、Issue #715/#813 lifecycle、远端 branch/worktree/Session 收口。Worker
  未创建/关闭 Issue、未创建 PR、未合并、未回收 branch/worktree/Session，也未读取或管理 Zcode。

## PM acceptance

- PM10 已在自己的系统分配 worktree fast-forward 到 accepted product head，逐项复核 SQL 参数/RETURNING、
  service exact-once 原样转发、provider error identity/cause、失败零修改、重开持久化与允许路径；无返修项。
- PM10 重跑 focused test/vet、gofmt diff、`git diff --check` 与从 fresh base 的 path check，全部 PASS。
- #814 是本任务唯一产品 PR；无第二 branch/Issue/Worker/PR，无 migration、workaround 或功能技术债。合并与
  Issue/branch/worktree/Session 回收已由 PM10 在同一 lifecycle 完成。
- Final reviewed head：`9e140c07c666288921a0856c99050678984b4734`；merge commit：
  `688aa00b5f89ec8fd580e754c15597e186676929`。#813 已 CLOSED，#814 已 MERGED；远端任务 branch 已删除，
  Worker Session 已归档，clean allocated worktree 已回收。merged-main focused test/vet、gofmt diff 与
  `git diff --check` 均 PASS。
