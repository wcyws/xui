# PM 路由索引

PM 与 Worker 只按 [`docs/README.md` 的“唯一启动链”](../README.md#唯一启动链) 启动。PM 必须先读完
本 route 的“PM 通用约定”，再从列表选择自己的 README；默认不读取其他 PM 工作包。PM 给 Worker 的
任务文件必须包含完成当前任务所需的业务目标、接口、路径、边界和证据。

PM 开始或恢复任务前，必须把 `docs/core/STATUS.md` 的高层阶段/阻塞/最近观察、自己 README、fresh Git
和 live GitHub Issue/PR metadata 交叉核对。Active/Ready 生命周期尚未合并时，PR 分支可能已经包含最新
PM README，而 `main` 上的副本仍短暂停留在启动前状态；此时以 fresh PR metadata、exact PR head、PR 分支
README 和实际代码为当前任务事实，不得据 `main` 的旧副本或 STATUS 的历史观察重复启动同一 Function。integrating PM
合并后，Supervisor 同轮核对 PM README 已随 PR 回到 `main` 且生命周期已收口。

Role/Session、责任、并发和 Worker 生命周期统一见 [`docs/core/DELIVERY.md`](../core/DELIVERY.md)，GitHub
规则见 [`docs/core/GITHUB.md`](../core/GITHUB.md)。

## PM 列表

| PM | 领域范围 | 函数 | 点数 | 建议波次 | Reference |
|---|---|---:|---:|---|---|
| [PM00](../pm/PM00/README.md) | Controller Platform, Store Core & Task Runtime | 41 | 114 | Wave 1 | remnawave/panel |
| [PM01](../pm/PM01/README.md) | Node Platform Foundation | 24 | 68 | Wave 1 | XTLS/Xray-install |
| [PM02](../pm/PM02/README.md) | Node Inventory, Credentials & Repositories | 41 | 113 | Wave 2 | remnawave/panel |
| [PM03](../pm/PM03/README.md) | SSH Transport & Node Bootstrap | 20 | 65 | Wave 2 | XTLS/Xray-install |
| [PM04](../pm/PM04/README.md) | Clients, Node Bindings & Repositories | 29 | 77 | Wave 2 | remnawave/panel / MHSanaei/3x-ui |
| [PM05](../pm/PM05/README.md) | Xray Domain & Protocol Model | 29 | 74 | Wave 1 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM06](../pm/PM06/README.md) | Xray Stream, Security & Compiler | 37 | 108 | Wave 2 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM07](../pm/PM07/README.md) | Controller Deployment & Slot Planning | 22 | 83 | Wave 3 | XTLS/Xray-install / XTLS/Xray-core |
| [PM08](../pm/PM08/README.md) | Node Xray, Slots & Deployment Apply | 34 | 110 | Wave 2 | XTLS/Xray-core / XTLS/Xray-install |
| [PM09](../pm/PM09/README.md) | Telemetry, Events & Dashboard Read Models | 42 | 113 | Wave 3 | remnawave/panel / MHSanaei/3x-ui |
| [PM10](../pm/PM10/README.md) | Traffic, Quota & Node Autonomy | 45 | 131 | Wave 3 | XTLS/Xray-core / MHSanaei/3x-ui / remnawave/panel |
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
   交接至少在 owning current、task 或 PR 中记录 `Provider`、`Consumer`、`Type/interface/DTO/command`、
   最小示例和兼容性说明；不另建重复文档。
5. Reference 只围绕具体功能问题使用，结论记录实际 commit、查看文件、采用和拒绝内容。
6. GitHub PM tracking issue 保存领域进度；Worker issue 默认对应一个 Function ID 或不可拆最小组，PR 必须关联两者并写明完成证据和明确获准的未完成债。
7. 系统或权限操作需要特权时直接使用 root/`sudo -n`；不要把权限问题扩张成设计任务。
8. PM 默认隔离 owned paths 和状态生命周期。共享 contract 由一个 PM 唯一落盘，其他 PM 作为 reviewer/consumer；当前 Bundle contract 由 PM07 落盘、PM08 评审和消费，`TrafficPolicyDocument`/`NodeUsageMode` contract 由 PM10 落盘、PM07 透传、PM08 解码应用。
9. PM 每接收或完成一个 Worker，都更新自己的 README、tracking issue、Active Worker/branch/PR、
   已完成能力、阻塞、交接和明确获准的未完成债；Worker 只更新自己的任务文件、实现和证据。
10. PM 接受 Worker 时现场核对 diff、允许路径、调用链、数据流和最小验证；没有可复查证据的口头完成
    不计入进度。
11. PM 是 Worker 的唯一直接管理者。发现 Worker 扩张范围、增加无需求防御或偏离用户目标时，由 PM
    纠正、返修、停止或替换，并向 Supervisor 只返回短证据和真实 blocker。
12. PM 创建 Worker 时，必须显式提醒其文档责任，并完整采用
    [`docs/core/DELIVERY.md`](../core/DELIVERY.md#模型session-与工作区) 的启动提示清单；不得只给实现目标。
13. PM 按 [`docs/core/DELIVERY.md`](../core/DELIVERY.md#文档责任) 的共同流程，在 Worker 启动/验收和
    Function 收口时实际核对 README、tracking、task 证据与链接；本路由不重复通用整理步骤。
14. current 要求启用 Zcode 时，PM 必须完整读取并执行
    [`docs/core/ZCODE_COLLABORATION.md`](../core/ZCODE_COLLABORATION.md)：在正常领域工作中自然发现并直接
    发布合格任务，返回最短标记后继续主线；被派回收时在自然边界做最小验收，不向运行中的 PM/Worker
    插单。准入、成本、冻结包、队列、返修和容量只认该 canonical，本路由不复制。
    PM README/Worker 文件中属于旧、bounded 或已收口 lifecycle 的 Zcode 边界只作历史事实，不能覆盖
    current `USER_REQUIREMENTS.md`、唯一启动链和本路由。
15. PM 或 Worker 发现 current 文档缺失、互相冲突、语义不明或与 fresh 代码/GitHub 不一致时，不得自行
    猜测产品合同或关键业务行为。Worker 立即报 PM，PM 写明路径、影响和待裁决项并报 Supervisor，最终
    由 Supervisor 反馈用户；受影响实现保持 blocked。
16. PM 目录下所有已关闭 task/Worker 文档仅作实现证据，其中旧启动链、Role、Session、Zcode 和 lifecycle 指令全部失效；
    只有 PM current 明确指定的 Active task 文件可作为 Worker current。

## Worker 任务说明模板

PM 在 `docs/pm/<PM>/workers/` 下写一个简短任务文件即可：

```text
任务：<Function ID 或最小任务名>
目标：
包含的 Function IDs：
输入/输出与调用接口：
主要代码路径：
允许修改的代码路径：
允许修改的文档路径：
需要保持的错误/日志行为：
Reference 文件（没有则写无）：
完成后如何证明行为：
修改链路、调用关系与数据流闭环：
GitHub PM issue / Worker issue：
明确允许但尚未完成的技术债及退出条件（没有则写无；不得据此发明 fallback）：
不在本任务处理：
文档整理：本任务 current/证据位置；完全作废内容删除；确需保留的已落实历史及索引：
上下文规则：遵守 docs/README.md“唯一启动链”；需要历史时才填写一份精确对象，否则写无：
文档冲突：无；如有，写明路径、冲突事实、影响和已上报对象，不自行猜测：
Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记：
```

模板是上下文传递工具，不是审批表。实际代码清楚时可以保持很短。
