# PM 路由索引

按 [唯一启动链](../README.md#唯一启动链)读取通用规则，然后只取自己的README当前任务/能力/合同与live tracking Issue/PR。
从[STATUS当前协调](../core/STATUS.md#当前协调与工作方式)取得本轮限制；仅在本领域依赖需要时读对应交付证据。
PR分支可能比main上的PM README更新，必须结合exact head、实际代码和最新turn排重，不从旧副本恢复已结束任务。

## PM 列表

| PM | 领域范围 | 函数 | 点数 | 建议波次 | Reference |
|---|---|---:|---:|---|---|
| [PM00](../pm/PM00/README.md) | Controller Platform, Store Core & Task Runtime | 41 | 114 | Wave 1 | remnawave/panel |
| [PM01](../pm/PM01/README.md) | Node Platform Foundation | 24 | 68 | Wave 1 | XTLS/Xray-install |
| [PM02](../pm/PM02/README.md) | Node Inventory, Credentials & Repositories | 41 | 113 | Wave 2 | remnawave/panel |
| [PM03](../pm/PM03/README.md) | SSH Transport & Node Bootstrap | 20 | 65 | Wave 2 | XTLS/Xray-install |
| [PM04](../pm/PM04/README.md) | Clients, Node Bindings & Repositories | 28 | 74 | Wave 2 | remnawave/panel / MHSanaei/3x-ui |
| [PM05](../pm/PM05/README.md) | Xray Domain & Protocol Model | 28 | 71 | Wave 1 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM06](../pm/PM06/README.md) | Xray Stream, Security & Compiler | 37 | 108 | Wave 2 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM07](../pm/PM07/README.md) | Controller Deployment & Push Planning | 18 | 66 | Wave 3 | XTLS/Xray-install / XTLS/Xray-core |
| [PM08](../pm/PM08/README.md) | Node Core Runtime & Deployment Apply | 29 | 97 | Wave 2 | XTLS/Xray-core / XTLS/Xray-install |
| [PM09](../pm/PM09/README.md) | Telemetry, Events & Dashboard Read Models | 42 | 113 | Wave 3 | remnawave/panel / MHSanaei/3x-ui |
| [PM10](../pm/PM10/README.md) | Traffic, Quota & Node Autonomy | 45 | 131 | Wave 3 | XTLS/Xray-core / MHSanaei/3x-ui / remnawave/panel |
| [PM11](../pm/PM11/README.md) | Encrypted Relay & Repository | 23 | 63 | Wave 4 | xeefei/X-Panel / XTLS/Xray-core |
| [PM12](../pm/PM12/README.md) | Domain, Cloudflare & Certificate Autonomy | 39 | 109 | Wave 4 | go-acme/lego / xeefei/X-Panel |
| [PM13](../pm/PM13/README.md) | System Operations | 30 | 90 | Wave 4 | 无默认外部项目 |
| [PM14](../pm/PM14/README.md) | DD/Reinstall & Backup/Restore | 16 | 93 | Wave 5 | bin456789/reinstall / XTLS/Xray-install |
| [PM15](../pm/PM15/README.md) | Reuse, Static Export & Template Repository | 33 | 91 | Wave 4 | MHSanaei/3x-ui / remnawave/panel |
| [PM16](../pm/PM16/README.md) | Web Application & Operations UI | 17 | 40 | Wave 1 foundation; Wave 3–5 features | remnawave/panel / MHSanaei/3x-ui / XTLS/Xray-core / xeefei/X-Panel |
| [PM17](../pm/PM17/README.md) | Drafts, Revisions & Configuration Workspace | 23 | 65 | Wave 2 | remnawave/panel / MHSanaei/3x-ui |

## PM 执行责任

- 领域范围及路径取自己的README和active catalog；[DELIVERY](../core/DELIVERY.md)已定义模型/并发/Role，不在此重复矩阵。
- 同时一个未收口Worker。先按[任务决策边界](../core/DELIVERY.md#任务决策与完成边界)冻结可验收结果/允许路径/输入输出/直接依赖/必要证明，创建前按难度选择允许model/effort，再按[操作方式](../core/CODEX_ROLE_WORKFLOW.md)分配工作树、登记消息箱关系、创建或续跑独立Session并核实际配置；日常从摘要/消息箱管理，最终成果仍由PM实际验收。
- 冻结能力范围时按[能力检查点](../core/DELIVERY.md#能力检查点)向Supervisor报告`checkpoint`，处理Worker首次真实集成的检查点与反证；没有明确阻塞就继续授权工作。只等Worker且无独立可执行工作时自然结束turn，收到重要提醒先读[attention](../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，不长期挂wait。
- 接受新增能力时核父级指派引用的[有效范围/续任依据](../core/DELIVERY.md#role-的防漂移与交接)；发现本任务越界或前置事实冲突，以decision给出反证，仅停冲突部分。PM自身与Worker的范围核验沿现有冻结/能力检查点，不另加常驻审核层。
- PM独占Worker联系、指导、返修、恢复/替换与验收；保持原Issue/branch/PR唯一性。独立检查真实diff、生产调用链和数据流，亲验约定关键路径；形成能力级集成证据时按[能力检查点](../core/DELIVERY.md#能力检查点)先向Supervisor报告`checkpoint`，没有明确阻塞就不等审批，继续产品PR合并、领域状态、Worker归档及资源收口；整个获派能力目标完成后再以`delivered`给Supervisor最终短包。
- 用户授权账号切换时按[账号情形](../core/DELIVERY.md#账号切换与原链恢复)及[对应继任操作](../core/CODEX_ROLE_WORKFLOW.md#同任务继任与账号切换)接手原PM并管理所属Worker迁移；原任务模板继续承载成果与剩余项。
- 每次接收/完成任务维护README/PLAN、tracking与下游交接；Worker只维护允许的任务材料。共享contract指定唯一写入者；按任务获准的跨域路径整合代码与必要文档，永久owner不变。普通接口直接对齐，跨目标/ownership上报Supervisor。
- 按[GITHUB](../core/GITHUB.md#相关文档的及时同步)对影响依赖的变更及时发布并核实际取版；普通证据随交付发布。current替换失效事实，不追加会话流水。
- 普通实现细节按[参考顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)处理，缺合同细节不是直接提问理由；范围外/关键业务选择沿PM→Supervisor上报。
- 在正常领域规划中按[Zcode职责](../core/ZCODE_COLLABORATION.md#按职责读取)判断有真实价值的独立结果，合格即发布；不局限单Function或旧Reserve，不设找活配额，不等待外部结果。

## Worker 任务说明模板

在 `docs/pm/<PM>/workers/` 保存可独立执行的行为合同，实现方法交Worker；收到反证按DELIVERY明确决定并原位修订，不另开任务逃避纠偏。不粘贴通用规则或全部历史。模板按任务删去不适用项：

```text
可验收结果 / 涉及Function IDs / 对PM能力目标的作用 / 后继owner与未完成边界：
直接上级 / Issue / tracking / 唯一branch或PR：
已分配cwd / branch或detached / 冻结基线 / 初始及最近生效model-effort、升档理由 / threadId与配置证据入口：
本人/直接上级消息箱标识 / 共享消息箱路径 / CODEX_ROLE_WORKFLOW通信章节：
首次真实集成证据的能力检查点 / 暂停与恢复状态证据入口（规则只引DELIVERY、操作只引CODEX_ROLE_WORKFLOW）：
输入输出 / 真实provider-consumer / 完整适用合同 / PRODUCT行为与ARCHITECTURE依赖章节：
允许代码路径 / 允许文档路径 / 明确不做：
必要错误与日志 / 足以完成的最小行为证明 / 修改链与数据流闭环：
Reference起点及实际commit/文件/采用或拒绝原因：
文档责任与必要跨域授权 / 影响依赖的新版本取得回执 / owner交接：
必要历史对象及读取原因（没有则不展开）：
未决冲突与上报对象 / 明确获准的债及退出条件（无则无）：
启动：docs/README唯一链；Role规则只引DELIVERY。Worker不读/管理/等待Zcode。
```

创建提示还必须满足[DELIVERY的上下文清单](../core/DELIVERY.md#role-模型与-session-生命周期)；
任务文件已有完整内容时只传路径、版本和本次差异，不再全文复制一遍。
