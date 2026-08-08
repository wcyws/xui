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

- 状态：`N04-F01` 已通过 PR #43 合入 `main`（merge commit `e25b107d415155d9fe8247f0ae610b992ca6669e`）
- 当前任务：无；Worker issue #42 已关闭，PM tracking #41 保持开放
- 已完成能力：`TestConfig(binary, configPath)` 通过参数数组执行 `xray run -test -c <configPath>`，保留 stdout、stderr、启动状态与退出码；exit 23、其他非零和 missing binary 可稳定分类并保留底层错误链
- 验收证据：PM fresh 通过 `gofmt`/diff check、`go vet ./internal/node/xray/...`、4 个 focused tests、`go test -count=1 ./...`；固定 Xray 26.7.28 / commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 合法配置 exit 0 + `Configuration OK.`、非法 JSON exit 23
- 阻塞/待协作：无；冻结两参数接口不接收 caller context，未来若需调用方 cancellation 由 PM 另行裁决契约
- 下一项：尚未启动；先基于当前 `main` 复核 Xray process wrapper 与缺失 Node state core 的依赖，再创建一个新的单 Function Worker
