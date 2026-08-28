# N03-F12 / N05-F04 — Independent cycle delta correction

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
- Worker：尚未创建；由 PM10 在本 current 提交到唯一 branch 后创建并完成启动验收。
- PR：尚未创建。

