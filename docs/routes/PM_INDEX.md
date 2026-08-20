# PM 路由索引

所有 PM 和由 PM 创建的 Worker 启动时先执行
[`docs/README.md` 的“所有 Role 首读硬规则”](../README.md#所有-role-首读硬规则)。PM 必须把这些上下文
与文档边界写入每个 Worker 任务说明，不能假设 Worker 会从历史自行恢复。

PM 从 `docs/README.md` 到本文件，再到自己的 README；默认不读取其他 PM 工作包。

PM 默认必须读取 `docs/user/USER_REQUIREMENTS.md`、`docs/user/USER_DIALOGUE.md` 索引和
`docs/archive/README.md` 索引，再读自己的 README。索引指向的原始内容不在默认阅读链；只有恢复本领域
具体残留、追溯明确旧 Function/commit/Issue/PR或解决 current 事实冲突时才精确读取，禁止通读历史。

PM 开始或恢复任务前，必须把 `docs/core/STATUS.md` 顶部当前状态、自己 README 和 live GitHub Issue/PR metadata 交叉核对。Ready handoff 尚未合并时，PR 分支可能已经包含最新 PM README，而 `main` 上的副本仍短暂停留在启动前状态；此时以 `core/STATUS.md` 记录的 exact head、目标 PR metadata 和 PR 分支 README 为当前任务事实，不得据 `main` 的旧副本重复启动同一 Function。integrating PM 合并后，Supervisor 同轮核对 PM README 已随 PR 回到 `main` 且生命周期已收口。

每个 PM 新任务由 Supervisor 创建独立 Session，固定使用 `gpt-5.6-sol`、reasoning `medium`。PM 为每个 Worker 新任务创建独立 Session，固定使用 `gpt-5.6-luna`、reasoning `max`。

这里的独立 Session 必须通过 Codex 新建任务/Session 流程创建，并在任务列表中独立可见、可恢复；Subagent 或同一会话内辅助 agent 不算正式 PM/Worker。创建者必须选择“完全访问”，并在启动后核验模型、reasoning、真实用户/HOME、cwd/worktree、filesystem/sandbox 与 approval 状态。

## PM 列表

| PM | 领域范围 | 函数 | 点数 | 建议波次 | Reference |
|---|---|---:|---:|---|---|
| [PM00](../pm/PM00/README.md) | Controller Platform, Store Core & Task Runtime | 40 | 111 | Wave 1 | remnawave/panel |
| [PM01](../pm/PM01/README.md) | Node Platform Foundation | 24 | 68 | Wave 1 | XTLS/Xray-install |
| [PM02](../pm/PM02/README.md) | Node Inventory, Credentials & Repositories | 41 | 113 | Wave 2 | remnawave/panel |
| [PM03](../pm/PM03/README.md) | SSH Transport & Node Bootstrap | 20 | 65 | Wave 2 | XTLS/Xray-install |
| [PM04](../pm/PM04/README.md) | Clients, Node Bindings & Repositories | 29 | 77 | Wave 2 | remnawave/panel / MHSanaei/3x-ui |
| [PM05](../pm/PM05/README.md) | Xray Domain & Protocol Model | 29 | 74 | Wave 1 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM06](../pm/PM06/README.md) | Xray Stream, Security & Compiler | 37 | 108 | Wave 2 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM07](../pm/PM07/README.md) | Controller Deployment & Slot Planning | 22 | 83 | Wave 3 | XTLS/Xray-install / XTLS/Xray-core |
| [PM08](../pm/PM08/README.md) | Node Xray, Slots & Deployment Apply | 34 | 110 | Wave 2 | XTLS/Xray-core / XTLS/Xray-install |
| [PM09](../pm/PM09/README.md) | Telemetry, Events & Dashboard Read Models | 42 | 113 | Wave 3 | remnawave/panel / MHSanaei/3x-ui |
| [PM10](../pm/PM10/README.md) | Traffic, Quota & Node Autonomy | 43 | 127 | Wave 3 | XTLS/Xray-core / MHSanaei/3x-ui / remnawave/panel |
| [PM11](../pm/PM11/README.md) | Encrypted Relay & Repository | 23 | 63 | Wave 4 | xeefei/X-Panel / XTLS/Xray-core |
| [PM12](../pm/PM12/README.md) | Domain, Cloudflare & Certificate Autonomy | 39 | 109 | Wave 4 | go-acme/lego / xeefei/X-Panel |
| [PM13](../pm/PM13/README.md) | System Operations | 30 | 90 | Wave 4 | 无默认外部项目 |
| [PM14](../pm/PM14/README.md) | DD/Reinstall & Backup/Restore | 16 | 93 | Wave 5 | bin456789/reinstall / XTLS/Xray-install |
| [PM15](../pm/PM15/README.md) | Reuse, Static Export & Template Repository | 33 | 91 | Wave 4 | MHSanaei/3x-ui / remnawave/panel |
| [PM16](../pm/PM16/README.md) | Web Application & Operations UI | 16 | 38 | Wave 1 foundation; Wave 3–5 features | remnawave/panel / MHSanaei/3x-ui / XTLS/Xray-core / xeefei/X-Panel |
| [PM17](../pm/PM17/README.md) | Drafts, Revisions & Configuration Workspace | 23 | 65 | Wave 2 | remnawave/panel / MHSanaei/3x-ui |

## 选择原则

- PM 按产品领域和状态生命周期划分，不按参考仓库数量划分。
- Repository/State 随业务领域垂直归属，避免横跨全项目的持久化 PM。
- Client/Binding 与 Draft/Revision 分开；Telemetry 与 Traffic/Quota 分开。
- Web UI 为一个 PM、三个里程碑，避免为少量页面创建多个微型 PM。
- PM 工作区持久，Agent 会话可重建；PM 数量不等于同时运行的 Agent 数量。

## PM 通用约定

1. 只维护自己 README 列出的领域和路径；读取其他领域接口不等于拥有其实现。
2. 同时聚焦一个 Active Worker；Worker 默认一个函数，也可处理不可再拆的最小内聚任务。
3. PM 自己 review Worker，并维护本领域集成和下游交接。
4. 一般跨 PM 接口由相关 PM 直接对齐；只有 ownership 或全局架构冲突才调用 Reviewer。
5. Reference 只围绕具体功能问题使用，结论记录实际 commit、查看文件、采用和拒绝内容。
6. GitHub PM tracking issue 保存领域进度；Worker issue 默认对应一个 Function ID 或不可拆最小组，PR 必须关联两者并写明完成证据与技术债。
7. 系统或权限操作需要特权时直接使用 root/`sudo -n`；不要把权限问题扩张成设计任务。
8. Subagent 不是正式 Role，不受 Role 模型和新 Session 限制；PM 和 Worker 均可在自身任务范围内使用 Subagent，但不能借此冒充 Worker/PM、绕过新 Session 或并发限制、改变 ownership，或替代正式交接。
9. PM 默认隔离 owned paths 和状态生命周期。共享 contract 由一个 PM 唯一落盘，其他 PM 作为 reviewer/consumer；当前 Bundle contract 由 PM07 落盘、PM08 评审和消费。
10. PM 每接收或完成一个 Worker，都必须同步自己的 README/PLAN、tracking issue、Active Worker/branch/PR、已完成能力、阻塞、交接和技术债；Worker 只更新自己的任务文件、实现和交接证据，不改写 PM ownership 或其他 PM 状态。
11. PM 接受 Worker 完成时必须现场核对 diff、允许路径和验证输出，再更新 README/Issue；没有可复查证据的口头完成不计入进度。
12. PM 是 Worker 防漂移的直接监督者。下发前确保 Worker 只看到当前 Function/最小任务所需的业务目标、代码路径、调用关系、边界和证据；发现 Worker 从局部信息推断整体、扩张范围、增加无需求防御或偏离用户目标时立即纠正或停止。
13. PM 审查代码时必须确认主流程与支线分离、修改最小并保持现有架构/风格；禁止无需求抽象、配置、扩展机制、无限重试、多层异常捕获、理论性输入校验和低概率复杂兜底。
14. PM 接受 Worker 前必须从入口到输出/副作用复查修改链路、调用关系和数据流，确认逻辑自洽、链路闭环、无无意义代码且未破坏主业务流程；测试只保留证明当前明确功能的最小集合，安全只保留项目定义的最低功能边界。
15. PM 创建 Worker 后必须完成启动验收，并在 README/tracking 持久记录 exact task/session ID、模型/reasoning、权限、cwd/worktree 与 baseline。只有正式 Session 独立可见、可恢复且状态为 `active` 才可写 Active；未 materialize、prompt conflict、`stopped` 或 `systemError` 都是启动失败。
16. 等待 Worker 必须 bounded wait；timeout/错误后重查正式 Session 终态。发现 conflict/stopped/systemError 时保全 worktree/branch、停止创建新 Worker、更新 README/tracking 并向 Supervisor 返回 blocker。PM 是唯一 Worker 控制者；Supervisor 不直接管理 Worker。
17. PM 按当前工作相关性整理自己的 README/PLAN/workers：active 或近期仍消费的 Function、合同、依赖
    证据、阻塞和下一步留 current；关联弱/无关联、被替代或短期不再消费的快照无损迁入领域历史或
    `docs/archive/` 并登记对象/关键词/读取条件。不是每次状态变化都机械归档，但禁止只追加不优化。
18. Supervisor 指派 Zcode branch/package 时，owning/integrating PM 把 Zcode 当特殊的大 Worker管理：
    PM 负责领域 harvest、frozen contract、branch/PR、公开返回验收、预算内返修/终止接管和文档整理，
    向 Supervisor 只返回 Function/路径/冲突、exact head/PR、验证、阻塞和生命周期短证据。PM 不把 Zcode
    大段实现/Checker 对话转贴给 Supervisor，Zcode 也不获得 PM/正式 Worker 权力。
19. PM 或 Worker 发现 current 文档缺失、互相冲突、语义不明或与 fresh 代码/GitHub 不一致时，不得自行
    猜测产品合同或关键业务行为。Worker 立即报 PM，PM 写明路径、影响和待裁决项并报 Supervisor，最终
    由 Supervisor 反馈用户；受影响实现保持 blocked。

## Worker 任务说明模板

PM 在 `docs/pm/<PM>/workers/` 下写一个简短任务文件即可：

```text
任务：<Function ID 或最小任务名>
目标：
包含的 Function IDs：
输入/输出与调用接口：
主要代码路径：
需要保持的错误/日志行为：
Reference 文件（没有则写无）：
完成后如何证明行为：
修改链路、调用关系与数据流闭环：
GitHub PM issue / Worker issue：
允许的临时变通和后续技术债：
不在本任务处理：
文档整理：当前结论保留位置、完成/失效内容的历史位置与索引：
上下文规则：遵守 docs/README.md“所有 Role 首读硬规则”；已读用户要求摘要和两份索引；本任务需要展开的历史对象：
文档冲突：无；如有，写明路径、冲突事实、影响和已上报对象，不自行猜测：
```

模板是上下文传递工具，不是审批表。实际代码清楚时可以保持很短。
