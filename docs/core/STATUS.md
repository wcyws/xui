# XUI 当前状态

最近核对：2026-10-02。本页保存当前能力、主链缺口与保全入口；Git/GitHub/Role 和资源状态使用前 fresh 查询。角色职责、任务粒度、模型及通信规则只取 [DELIVERY](DELIVERY.md) 和其链接的操作文档。

## 当前协调与工作方式

本轮协作框架见 [DELIVERY](DELIVERY.md)，交付版本与最终核验见[Role框架证据](../archive/2026-10-02_ROLE_FRAMEWORK.md)。四Role隔离行为实测与工具终态修复见[#1777](https://github.com/wcyws/xui/issues/1777)，不能代替后续产品任务的效果验证。产品保持暂停；没有接管原项目 SUPERVISOR、启动产品 PM/Worker 或创建继任，隔离TEST会话已归档。由用户另开项目对话；新对话先取得框架最终提交及最新 canonical，再判断产品安排，不沿旧提示词中的模型矩阵或“下一最薄 Function”继续派遣。

上一产品与全局任务已收口：[#1770](https://github.com/wcyws/xui/issues/1770)、[#1769](https://github.com/wcyws/xui/issues/1769) CLOSED，[产品 #1772](https://github.com/wcyws/xui/pull/1772)、[全局 #1771](https://github.com/wcyws/xui/pull/1771) MERGED。该轮产品最终 main 为 `fdceeccdbb4990a90f8e3e4f9c2d00a163cdec6e`；这是产品停点，不是框架更新后的最新版本常量。

- [最终产品、文档、Role 与资源终包](https://github.com/wcyws/xui/issues/1769#issuecomment-5950342086)、[主线 #1403 停点](https://github.com/wcyws/xui/issues/1403#issuecomment-5950356123)。原项目 Supervisor 保持可见；终包记录当时下级已全部 accepted、无在途工作，产品/docs 分支与 Worker 树已回收。后续操作须重新取得实际状态，不把历史数量当 live 结果。
- [PM 完整交付](https://github.com/wcyws/xui/issues/41#issuecomment-5950207030)、[PM 独立固定验收](https://github.com/wcyws/xui/pull/1772#issuecomment-5949528660)、[高层接受](https://github.com/wcyws/xui/issues/1770#issuecomment-5950270287)：官方 Xray/真实 Node DB 定向证明 1 PASS、0 FAIL、0 SKIP；固定到最终仅文档，final 与 merge 同 tree。Supervisor 核已提交成果与证据，没有代 PM 重跑终验。
- [本轮用户原文](../archive/2026-10-02_USER_AUTOMATIC_ITERATION.md)及[项目停点执行记录](../archive/2026-10-02_AUTOMATIC_ITERATION.md)保留暂停与框架讨论的来由。历史中的“当前/后继/停派”只属于其记录时点。

## 已有能力与证明边界

| 能力 | 已交付结果与当前边界 | 合同与证据入口 |
|---|---|---|
| Controller 与基础 API | 启动、SQLite、密钥/HTTPS、嵌入 SPA、Task 读写/列表/重试及 Dashboard 持久快照装配已有实现；不据此宣称所有 UI 流程可用 | [PM00](../pm/PM00/README.md) |
| 保存、读取、校验与编译 | 真实持久 Draft、绑定读取、typed 聚合、CompileNode、raw patch 保护与 Trace 已被 GET/PATCH/validate/compile 生产入口消费；保存不推进节点已应用状态，编译不保存 Draft | [PM17](../pm/PM17/README.md)、[PM04](../pm/PM04/README.md)、[PM05](../pm/PM05/README.md)、[PM06](../pm/PM06/README.md)、[校验装配 #1324](https://github.com/wcyws/xui/pull/1324) |
| 冻结版本与 Bundle | 同次 Frozen、不可变 NodeRevision 持久化/创建、纯 Bundle 组装、四字段 collection 及七字段匹配策略 Bundle/Node 持久接收已交付；版本创建、上传或策略落库不表示节点已应用 | [PM17](../pm/PM17/README.md)、[PM06](../pm/PM06/README.md)、[PM07](../pm/PM07/README.md)、[匹配策略 #1497](https://github.com/wcyws/xui/pull/1497) |
| Node 安装、限制执行及恢复内部链 | 原始配置来源、有效候选准备、真实用户读取、检查/安装、F05 限制执行、匹配策略提交、来源保留、成功运行记录、失败恢复/观察/记录及 ApplyMatchedBundle 公共阶段汇总已组合；实际 Apply 生产入口仍缺 | [PM08 当前领域合同](../pm/PM08/README.md#当前领域合同)、[PM10](../pm/PM10/README.md)、[#1770 生产接入边界](https://github.com/wcyws/xui/issues/1770#issuecomment-5949708469) |
| 策略与贡献账本 | Node A 与全局用户 B 策略存储、全局 B 资格只读判定、匹配策略生成、Node A/入站/成员评估、可调用限制执行已有实现；真实 Core 单次采集、SQLite 累计出口、中心 lifetime 水位事务入账和账本/绑定读取已交付，完整 setter/reset/资格同步仍缺 | [PM10](../pm/PM10/README.md)、[事务入账 #1396](https://github.com/wcyws/xui/pull/1396)、[账本读取 #1400](https://github.com/wcyws/xui/pull/1400) |
| Snapshot 与贡献传输 | 五来源 collector、本机组合、结构化服务、版本化 command/CLI/parser、生产 Agent snapshot 注册、单节点 SSH 拉取与成功 traffic 入账已交付；Controller 默认 30 秒同库/共享 SSH 调度已装配。不能扩大为完整 latest/history/applied、完整 poll 或 Agent 其他命令/周期 | [PM01](../pm/PM01/README.md)、[PM09](../pm/PM09/README.md)、[Agent #1435](https://github.com/wcyws/xui/pull/1435)、[Controller 调度 #1459](https://github.com/wcyws/xui/pull/1459) |
| 证书与本机观察 | 真实候选证书文件安装/同库记录、内容读取/collector，以及 Linux/Core 本机指标已有实现；不等于完整签发、续签、重载或生产部署 | [PM12](../pm/PM12/README.md)、[PM09](../pm/PM09/README.md)、[证书安装证明边界](https://github.com/wcyws/xui/issues/1030#issuecomment-5750140819)、[Core 指标证明边界](https://github.com/wcyws/xui/issues/805#issuecomment-5749990541) |

最近 #1770 只扩展实际 checker 已调用但未启动时的 unchanged 准入条件：原成功 Previous、连续独占且无 Core/config mutation、同库 confirmed、Node/Core/API 与同 boot 门槛保持；缺证为 unknown、空运行 ID、零失败写入，成立才一次原失败记录。已有内部阶段汇总不是 Agent/IPC 的生产执行证明。官方 Core 验证中的受控 Start harness 也不等于生产 systemd/Agent 部署。

以下含义在后续组合中保持，精确接口仍取上述 owner 合同：

- Draft GET 缺行可初始化，后续读取失败仍可能保留初始化；validate 只读、不初始化，缺 Draft 为 404。已有保存/校验/编译入口不重复派遣，校验成功不替代 Core/API/raw patch 检查或 Push。
- TrafficContributionSnapshot 由 PM10 唯一拥有，PM09 消费并拥有外层。node 两 total、client lifetime、Node cycle 与中心 B cycle 分开；逐行 UpdatedAt 是持久写入时间，不证明在线/新鲜/完整。正常空、缺 node 及已解绑累计不伪装 ready 或确认零用量。
- 中心按同 nodeID+ClientID 的 lifetime 高水位计新增；旧/重复累计不倒退或重加，不按 boot/revision/新绑定另开账。B reset 保留 lifetime/raw/水位，迟报新增按中心收到时间计入当前周期；90 秒 readiness 不能丢弃未入账累计。Relay managed service identity 不进入普通 client maps，完整 Relay 计量仍未证明。
- 四字段显式 collection 业务保留，完整限制读侧拒绝缺字段；限制 Plan/动作完成、正 PID、阶段成功均不等于整体 ready、当前候选仍在运行或中心已应用确认。证书文件对与 SQLite 不是跨介质原子提交，安装记录也不证明签发/重载成功。

## 尚未闭合的主链

这些是当前产品缺口，不是自动派遣队列。恢复项目后按 [PRODUCT](PRODUCT.md)、[纵向交付阶段](DELIVERY_STAGES.md)、真实代码与 owner 合同判断可验收结果。

1. **保存到实际节点应用**：完整 Prepare/Push/Apply 编排、真实 `deploy.apply` consumer、依赖装配和独占应用窗口、真实运行回报及中心已应用确认尚未闭合。ApplyMatchedBundle 的实际 caller 仍仅测试，RunAgent 只注册 snapshot；不能因为内部失败分支不断补齐就声称主链可用。其他必要失败身份/记录与阶段按生产 consumer 的完整需求判断，不能预设继续逐条件拆分。边界见 [#1770 有限清单](https://github.com/wcyws/xui/issues/1770#issuecomment-5949708469)与[最终终包纠正](https://github.com/wcyws/xui/issues/1769#issuecomment-5950342086)；清单中的实际目录为 `internal/node/state/trafficpolicy`。
2. **Agent 配置与错误结果传输**：PM03→PM01 同源 Agent API 配置传写仍缺。公共 `common.HandleCommand` 的 handlerErr 分支丢弃 response Data，组件 unhealthy 的 partial 与部署失败报告都不能据 provider 结果宣称已到达 caller；UDS 每连接并行不自然满足 Apply 独占窗口。目标取 [API 合同](../catalog/API_COMMANDS.md)、[PM01](../pm/PM01/README.md)及 PM08 合同，由相关 owner 判断接法。
3. **持续限制与资格同步**：实际 Core/maps 配对、Agent 日常周期、跨节点 F11→F12 资格同步、完整策略 setter/reset 和账本业务调用链仍待闭合。已有纯判定、可调用 F05、内部安装/恢复重施加及 Controller 贡献轮询不替代这些边界，见 [PM10](../pm/PM10/README.md)。
4. **其余编辑与展示**：其余 Draft 编辑/差异、UI 与真实 Profile 来源仍缺；缺 Profile 保留真实解析错误。完整 snapshot latest/history/applied 与相应展示仍有缺口，见 [PM17](../pm/PM17/README.md)、[PM09](../pm/PM09/README.md)及各 UI owner。

旧 Function/points 覆盖数是固定基线的实现估算，不是用户流程完成率；按需查 [进度基线](PROGRESS_2026-09-13.md)与[历史索引](../archive/README.md)，本页不沿用旧百分比描述当前交付。

## 协作与保全

Zcode 协作取 [唯一协议](ZCODE_COLLABORATION.md)。上一产品停点的队列/Reserve 观察见最终终包；本轮不恢复产品派遣，不把旧 `none`、队列数量或 Reserve 状态当成未来选择结论。新项目对话按实际范围判断适用工作，不制造任务填队列或等待异步结果阻塞主线。

资源保全与任务是否结束分开处理；本轮未接管、回收或改变这些资源：

- [#1498](https://github.com/wcyws/xui/issues/1498)资源待项仍 OPEN。既有证据记录：旧 PM managed artifact 已归档，但 clean detached `bbb43709` 目录/Git 登记仍在；hysteria-consumer 的 attachment `01a0e685-60d9-7681-a30c-a5a8baf8b206` 已由 native 工具归档，`8b90087e` 目录/Git 登记及 local 分支当时仍在、远端已删。后续 chat 未取得旧 artifact identity，未完成物理回收；不能把归档等同目录消失，也不 shell 强删或复用归档树。实际残留使用前核验，不阻塞产品。
- c002 曾缺失，已从完整校验归档恢复；保留其锁、原 HEAD/ref、完整归档及旧 bundle 校验材料，不改写为目录始终存在。PM17 六个 preservation refs、旧 stack/#222/#223、role-probe、共享 `.local/`、历史 native 树、指定保留 PM 树与明确 heads 继续保全。精确资源见[既有保全证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)和[最近终包](https://github.com/wcyws/xui/issues/1769#issuecomment-5950342086)。
- 该终包记录的四个无 PR head 为指定保留的 Zcode docs-mirror 与 PM17 F21/F22/F23；历史远端 head/PR 数量不作 live 常量。共享根 `/work/xui` 不回收；本地 main 名曾被旧归档 managed 树占用，不覆盖/删除旧树取名，任何更新前先核实际归属和未提交成果。

逐轮提交/tree/blob、取版回执、模型/session、验收日志与已完成 Role 生命周期按[现有历史索引](../archive/README.md)定位，不进入通用启动链。9月文档专项的范围与验证分别见 [#1303/#1304](https://github.com/wcyws/xui/issues/1303)、[#1297 最终回执](https://github.com/wcyws/xui/issues/1297)及[审查索引](REVIEW_PROGRESS.md)；旧待办不作为新派遣授权。
