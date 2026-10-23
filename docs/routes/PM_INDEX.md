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
| [PM05](../pm/PM05/README.md) | Xray Domain & Protocol Model | 29 | 74 | Wave 1 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM06](../pm/PM06/README.md) | Xray Stream, Security & Compiler | 37 | 108 | Wave 2 | XTLS/Xray-core / MHSanaei/3x-ui |
| [PM07](../pm/PM07/README.md) | Controller Deployment & Push Planning | 18 | 66 | Wave 3 | XTLS/Xray-install / XTLS/Xray-core |
| [PM08](../pm/PM08/README.md) | Node Core Runtime & Deployment Apply | 29 | 97 | Wave 2 | XTLS/Xray-core / XTLS/Xray-install |
| [PM09](../pm/PM09/README.md) | Telemetry, Events & Dashboard Read Models | 42 | 113 | Wave 3 | remnawave/panel / MHSanaei/3x-ui |
| [PM10](../pm/PM10/README.md) | Traffic, Quota & Node Autonomy | 45 | 131 | Wave 3 | XTLS/Xray-core / MHSanaei/3x-ui / remnawave/panel |
| [PM11](../pm/PM11/README.md) | Encrypted Relay & Repository | 23 | 63 | Wave 4 | xeefei/X-Panel / XTLS/Xray-core |
| [PM12](../pm/PM12/README.md) | Domain, Cloudflare & Certificate Autonomy | 39 | 109 | Wave 4 | acmesh-official/acme.sh（主实现）/ go-acme/lego（对照）/ xeefei/X-Panel |
| [PM13](../pm/PM13/README.md) | System Operations | 30 | 90 | Wave 4 | 无默认外部项目 |
| [PM14](../pm/PM14/README.md) | DD/Reinstall & Backup/Restore | 16 | 93 | Wave 5 | bin456789/reinstall / XTLS/Xray-install |
| [PM15](../pm/PM15/README.md) | Reuse, Static Export & Template Repository | 33 | 91 | Wave 4 | MHSanaei/3x-ui / remnawave/panel |
| [PM16](../pm/PM16/README.md) | Web Application & Operations UI | 17 | 40 | Wave 1 foundation; Wave 3–5 features | remnawave/panel / MHSanaei/3x-ui / XTLS/Xray-core / xeefei/X-Panel |
| [PM17](../pm/PM17/README.md) | Drafts, Revisions & Configuration Workspace | 23 | 65 | Wave 2 | remnawave/panel / MHSanaei/3x-ui |

## PM 执行责任

1. 从自己的README、active catalog和live tracking取得领域范围与路径，按[任务决策边界](../core/DELIVERY.md#任务决策与完成边界)核能力授权、依赖和冲突，冻结可验收结果；返修或环境工作明显增长时重核必要性和粒度，并按[上下文自查](../core/DELIVERY.md#上下文恢复自查)核本人及Worker的本任区间、续任理由与接续点。普通技术按[参考顺序](../user/USER_REQUIREMENTS.md#参考项目与提问顺序)解决；真实范围/ownership或关键业务冲突给出反证，沿PM→Supervisor上报，仅停冲突部分。
2. 按 [PM 与 Worker 的工作方式](../core/DELIVERY.md#pm-与-worker-的实际工作方式)管理唯一未收口 Worker；创建/恢复取 [WORKFLOW 对应动作](../core/CODEX_ROLE_WORKFLOW.md)，能力冻结和集成证据按[检查点](../core/DELIVERY.md#能力检查点)报告。重要提醒先读 attention，依[消息分类](../core/DELIVERY.md#空闲等待与唤醒)处理和等待。
3. 亲自完成约定关键路径的独立验收、产品合并、领域文档及Worker生命周期/资源收口，具体责任取上述工作方式和[GITHUB](../core/GITHUB.md)。整个能力目标完成才delivered；本人及Worker按[本任区间](../core/DELIVERY.md#本任工作区间)执行，到界/承压而无充分续任理由或已发现偏移时先用[request-handoff](../core/CODEX_ROLE_WORKFLOW.md#交接共用操作)登记，再按[安全交回](../core/DELIVERY.md#安全交回与换任)接续，由同任务继任继续，责任不转给Supervisor代做。
4. 文档修改与验收按[文档责任](../core/DELIVERY.md#文档与完成责任)整体整理 README/PLAN、任务及下游交接。普通接口直接与对应 PM 对齐；本人或 Worker 换任、换账号时读 [DELIVERY 读取范围](../core/DELIVERY.md#读取范围)及[继任操作](../core/CODEX_ROLE_WORKFLOW.md#同任务继任与账号切换)。

## Worker 任务说明模板

在 `docs/pm/<PM>/workers/` 保存可独立执行的行为合同，实现方法交Worker；收到反证按DELIVERY明确决定并原位修订，不另开任务逃避纠偏。不粘贴通用规则或全部历史。模板按任务删去不适用项：

```text
本Role用户要求/提醒摘要及来源 / 可验收结果 / Function IDs / 对能力目标的作用 / 后继owner与未完成边界：
直接上级 / Issue与tracking / 唯一branch或PR / 已分配cwd、branch或detached、冻结基线：
运行证据入口（配置/理由、启动、暂停/恢复、取版回执） / 本人、上级消息箱标识：
输入输出 / 真实provider-consumer / 完整适用合同 / PRODUCT与ARCHITECTURE章节：
允许代码及文档路径 / 明确不做 / 必要错误与日志 / 最小行为证明及调用与数据流闭环：
本任覆盖范围 / 可观察的结束条件 / 提前反思交接信号：
首次真实集成检查点 / WORKFLOW适用通信小节：
Reference实际commit、文件与取舍 / 文档及跨域授权、owner交接：
确需历史对象及读取原因 / 未决冲突及上报对象 / 获准债与退出条件（无则无）：
启动：docs/README唯一链；Role规则只取DELIVERY。
```

创建提示还必须满足[DELIVERY的上下文清单](../core/DELIVERY.md#role-模型与-session-生命周期)；
动态运行记录只存原任务/消息箱，合同引用证据入口。任务文件已有完整内容时只传路径、版本和本次差异，不再全文复制一遍。
