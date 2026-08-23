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

- 状态：`N04-F01` 已通过 PR #43、`N08-F02` 已通过 PR #64、`N08-F01` 已通过 PR #73 以 merge commit `b10cf67` 合入 `main`；N04-F05 已完成 PM08 fixed-head 双轴验收，当前为 product-merge-pending。
- Active Worker：N04-F05 `GetRuntimeStatus()`，唯一 Session/task `01a02ecc-f74e-7652-850a-b637d230b548`，模型 `gpt-5.6-luna` / reasoning `max`，Linux 用户/HOME `capi` / `/home/capi`，cwd/worktree `/home/capi/.codex/worktrees/e41f/xui`。
- 启动事实：filesystem `unrestricted`、approval `disabled/never`；产品 baseline `8b245f25e285f819ab8720701f57498eeac56aa5`；setup head `b016093809b00a1bda185f76725511e6271dcd0b`；唯一分支 `pm08/n04-f05-runtime-status-692`，已挂接且当前 clean。
- fresh GitHub：Issue [#692](https://github.com/wcyws/xui/issues/692) OPEN、无 assignee；当前唯一 PR [#693](https://github.com/wcyws/xui/pull/693) OPEN、非 Draft、目标分支 `main`；`N04-F05` 查询未发现其他同 Function Issue/PR/Worker；未发现其他同名 branch。PM tracking [#41](https://github.com/wcyws/xui/issues/41) 保持开放。
- N04-F05 Ready handoff：实现 head `b03935b7b5c83a700b1f63bc8114a1af5db2131f`，PR #693，exact changed paths 为 `internal/node/xray/runtime_status.go`、`internal/node/xray/runtime_status_test.go`、本 README 与 `workers/n04-f05-get-runtime-status.md`；生产事实源是 `systemctl show xray.service` + `/proc/<PID>/status`，只读；active/inactive-exited/error 语义与 contextual cause 保留已记录在 Worker current。
- N04-F05 验证：`go test -race ./internal/node/xray`、`go vet ./...`、`go test ./...`、gofmt、`git diff --check` 和严格 allowlist 均通过；focused tests 覆盖 active、inactive/exited、systemd failure、systemd parse failure、`/proc` read failure；未实现 production caller 或相邻 Function，返修继续原分支/PR #693。
- N04-F05 PM08 fixed-head acceptance：审查代码 head 固定为 `85845af63232905d9f1d54c38b89f383124e9e0b`；Standards 0（hard 0、judgement-call smells 0），Spec 0。PM fresh checks：`go test -race -count=1 ./internal/node/xray`、`go vet ./...`、`go test -count=1 ./...`、gofmt、`git diff --check`、严格四路径 allowlist，全部通过。
- N04-F05 product-merge-pending：PR #693 保持 OPEN、非 Draft；当前不合并、不关闭 Issue、不删除 branch/worktree。以下验收记录提交仅更新本 README 与 Worker current，是 docs-only head，不替代上述 reviewed code head。
- 已完成能力：N08-F02 复用 `bundle.Manifest`，依次校验 v1 schema、非空 Node ID、Slot A/B，再恰好一次读取 deploy-owned `node.id` 并 exact match；N08-F01 读取并完整解码 public `bundle.Bundle` wire JSON，返回 `Manifest()`，保留 opaque descriptors；两者均不读取 payload、不拥有 DB 生命周期或任何写入副作用，且稳定保留各自错误的 `errors.Is`/`errors.As` 链
- 验收证据：N08-F01 先记录 RED（实现缺失导致 focused build failure），再由 `134622a` GREEN；覆盖真实 v1 wire、opaque descriptors、全部稳定 path/read/decode errors、trailing whitespace/second value、N08-F02 显式 deferral，以及 production `InitNode` temp Root + real executable + `DryRun=true`、state DB reopen、exact/different target validation 和 metadata/file 不变。初审 head `9b466f5` 为 Standards 0 hard findings、Spec 1 文档状态漂移；`70a5e48` 修正首个 Ready 状态后，`495c847` 提交 close-handoff 状态，PM 在该 head 才发现 chronology finding；`f6f482e` 修正 chronology 时又留下短 reviewed-head hash，最终由 `1bf321d7b63de07ced85f82632fcaeabfcea2b23` 修正 exact hash并达到 Standards/Spec 0/0，两个 inline threads 均已回复/resolved。fresh focused `-count=100`、race、gofmt/diff/path、source audit 22/22、23/23 hash、541/1598/645、`go vet ./...`、全量测试均锚定该最终 head通过，详见 `workers/n08-f01-inspect-bundle.md`
- 阻塞/待协作：无 blocker；PR #70 已由 production `xnode init --json` 生命周期写入 exact `node.id`，N08-F02 的 identity provider blocker 已解除；N02-F09、N08-F03..F08、Slot migration/state、完整 Apply stages 与 IPC caller 仍未完成
- 下一项：不自动启动 N08-F03；由新的 Stage Reviewer 基于真实 provider 图决定下一唯一切片
