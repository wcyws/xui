# XUI 当前状态

最近核对：2026-10-02。本页保存当前能力、主链缺口与保全入口；Git/GitHub/Role 和资源状态使用前 fresh 查询。角色职责、任务粒度、模型及通信规则只取 [DELIVERY](DELIVERY.md) 和其链接的操作文档。

## 当前协调与工作方式

[中心生产 Push #1789](https://github.com/wcyws/xui/issues/1789) 已由 integrating PM07 通过 [#1790](https://github.com/wcyws/xui/pull/1790) 交付：HTTP Push → 本次同库冻结/编译/revision/匹配策略 → Task → 真实 SSH/SFTP → Node CLI/UDS/Agent/官方 Core → 本次整体结果 → 中心 applied及读取。成功、真实 partial/恢复、丢回执后一次 snapshot观察且保持unknown、不重放，以及 shutdown收尾均经PM独立关键验收。精确合同和证据见 [PM07 current](../pm/PM07/README.md)与[本轮任务](../pm/PM07/workers/center-push-1789.md#pm独立验收与终包)，不重做已交 Node入口或内部Apply分支。

用户[2026-10-03 要求](../archive/2026-10-03_USER_AUTOMATIC_RESUME.md)是最大程度自动推进；此前手动交接停令已结束。本轮PM最终包已被Supervisor接受；PM原turn曾在合并后收口停滞，精确中止后同会话/同配置恢复，最终turn自然完成再归档读回，干净PM树已回收。全局收口与自动接续见 [#1791](https://github.com/wcyws/xui/issues/1791)，精确Role和资源终态以该Issue及[PM07终包](https://github.com/wcyws/xui/pull/1790#issuecomment-5959043386)为准。上下文已较长，本任停止新增产品派遣，完成原目标后按route自动交接，继任fresh接管同一SUPERVISOR，不重启accepted角色。框架实际自评在 `.local/supervisor-20261003/role-framework-review.md`，不是新规范或常驻审批层。

本轮明确保留的缺口是**丢回执后的现场运行/限制确认**：现有snapshot只读持久行，真实读到相同标识也持续unknown、不推进applied。后继由PM09负责实际读取、必要时PM08提供运行依据，再由PM07消费；先fresh调查最小可证依据，不能以缓存成功收据或旧confirmed行替代。普通技术和交付范围自主决定，关键业务/架构取舍或未授权删除才请用户。

验证中systemctl/busctl受控以隔离宿主daemon，SSH/SFTP、CLI/UDS/生产Agent/同库、官方Core/process/proc/API实际执行。canonical Agent config、Node identity、binary/API/service预备，不代表Bootstrap writer、完整compiler/Profile或UI已闭合。SHA和Role数量只在终包记录当时事实，接续始终先取fresh canonical/Git/Role。

## 已有能力与证明边界

| 能力 | 已交付结果与当前边界 | 合同与证据入口 |
|---|---|---|
| Controller 与基础 API | 启动、SQLite、密钥/HTTPS、嵌入 SPA、Task 读写/列表/重试及 Dashboard 持久快照装配已有实现；不据此宣称所有 UI 流程可用 | [PM00](../pm/PM00/README.md) |
| 保存、读取、校验与编译 | 真实持久 Draft、绑定读取、typed 聚合、CompileNode、raw patch 保护与 Trace 已被 GET/PATCH/validate/compile 生产入口消费；保存不推进节点已应用状态，编译不保存 Draft | [PM17](../pm/PM17/README.md)、[PM04](../pm/PM04/README.md)、[PM05](../pm/PM05/README.md)、[PM06](../pm/PM06/README.md)、[校验装配 #1324](https://github.com/wcyws/xui/pull/1324) |
| 冻结版本与 Bundle | 同次 Frozen、不可变 NodeRevision 持久化/创建、纯 Bundle 组装、四字段 collection 及七字段匹配策略 Bundle/Node 持久接收已交付；版本创建、上传或策略落库不表示节点已应用 | [PM17](../pm/PM17/README.md)、[PM06](../pm/PM06/README.md)、[PM07](../pm/PM07/README.md)、[匹配策略 #1497](https://github.com/wcyws/xui/pull/1497) |
| Node Apply 生产入口与内部链 | `xnode deploy apply --json --bundle <absolute path>` 经真实 Agent/同库/实际 Core 运行既有检查、单配置应用、限制执行、策略/来源/记录及必要恢复；共享串行窗口，每请求 Previous=nil，失败保持真实阶段及部分报告并非零退出。中心 Push/确认仍缺 | [PM08 当前合同](../pm/PM08/README.md#生产入口与-pm07-消费)、[PM10](../pm/PM10/README.md)、[生产入口 #1782](https://github.com/wcyws/xui/pull/1782) |
| 策略与贡献账本 | Node A 与全局用户 B 策略存储、全局 B 资格只读判定、匹配策略生成、Node A/入站/成员评估、可调用限制执行已有实现；真实 Core 单次采集、SQLite 累计出口、中心 lifetime 水位事务入账和账本/绑定读取已交付，完整 setter/reset/资格同步仍缺 | [PM10](../pm/PM10/README.md)、[事务入账 #1396](https://github.com/wcyws/xui/pull/1396)、[账本读取 #1400](https://github.com/wcyws/xui/pull/1400) |
| Snapshot 与贡献传输 | 五来源 collector、本机组合、结构化服务、版本化 command/CLI/parser、生产 Agent snapshot 注册、单节点 SSH 拉取与成功 traffic 入账已交付；Controller 默认 30 秒同库/共享 SSH 调度已装配。不能扩大为完整 latest/history/applied、完整 poll 或 Agent 其他命令/周期 | [PM01](../pm/PM01/README.md)、[PM09](../pm/PM09/README.md)、[Agent #1435](https://github.com/wcyws/xui/pull/1435)、[Controller 调度 #1459](https://github.com/wcyws/xui/pull/1459) |
| 证书与本机观察 | 真实候选证书文件安装/同库记录、内容读取/collector，以及 Linux/Core 本机指标已有实现；不等于完整签发、续签、重载或生产部署 | [PM12](../pm/PM12/README.md)、[PM09](../pm/PM09/README.md)、[证书安装证明边界](https://github.com/wcyws/xui/issues/1030#issuecomment-5750140819)、[Core 指标证明边界](https://github.com/wcyws/xui/issues/805#issuecomment-5749990541) |

#1779 的 PM 独立核心场景实际运行官方 Xray checker/process/proc/API、生产 RunAgent/CLI/Apply 和同库仓库；busctl/systemctl 受控以隔离宿主 daemon，Bundle/七字段策略是 fixture。因此证明 Node 入口及核心状态转换，不冒报完整 compiler、实际宿主 systemd 或中心编排。已有内部 Previous 仍要求原成功收据、连续独占且无 Core/config mutation、同库/同 boot 门槛；生产独立请求不缓存收据，前置拒绝可保旧配置却返回 unknown/空运行 ID。

以下含义在后续组合中保持，精确接口仍取上述 owner 合同：

- Draft GET 缺行可初始化，后续读取失败仍可能保留初始化；validate 只读、不初始化，缺 Draft 为 404。已有保存/校验/编译入口不重复派遣，校验成功不替代 Core/API/raw patch 检查或 Push。
- TrafficContributionSnapshot 由 PM10 唯一拥有，PM09 消费并拥有外层。node 两 total、client lifetime、Node cycle 与中心 B cycle 分开；逐行 UpdatedAt 是持久写入时间，不证明在线/新鲜/完整。正常空、缺 node 及已解绑累计不伪装 ready 或确认零用量。
- 中心按同 nodeID+ClientID 的 lifetime 高水位计新增；旧/重复累计不倒退或重加，不按 boot/revision/新绑定另开账。B reset 保留 lifetime/raw/水位，迟报新增按中心收到时间计入当前周期；90 秒 readiness 不能丢弃未入账累计。Relay managed service identity 不进入普通 client maps，完整 Relay 计量仍未证明。
- 四字段显式 collection 业务保留，完整限制读侧拒绝缺字段；限制 Plan/动作完成、正 PID、阶段成功均不等于整体 ready、当前候选仍在运行或中心已应用确认。证书文件对与 SQLite 不是跨介质原子提交，安装记录也不证明签发/重载成功。

## 尚未闭合的主链

这些是当前产品缺口，不是自动派遣队列。恢复项目后按 [PRODUCT](PRODUCT.md)、[纵向交付阶段](DELIVERY_STAGES.md)、真实代码与 owner 合同判断可验收结果。

1. **回执未知后的现场确认**：正常中心保存→生产Push→真实回包→applied已由#1789/#1790闭合。丢回执时真实snapshot/parser只保存观察并持续unknown，不重放。现有running_config行缺当前Core/限制证据；provider owner PM09（必要PM08），consumer PM07，需实际可证读取接入后才解除此债。精确范围见[PM07任务](../pm/PM07/workers/center-push-1789.md#首轮-provider-反证与-unknown-边界)。
2. **Agent 配置与其他命令**：PM03→PM01 同源 Agent API 配置传写仍缺。公共 unary 已支持安全 error 与有效 partial data 同时返回，部署失败报告已到 CLI；组件 unhealthy 的成功-envelope目标仍需对应领域适配，不能据公共运输修复推定健康语义已闭合。精确目标见 [API 合同](../catalog/API_COMMANDS.md)、[PM01](../pm/PM01/README.md)。
3. **持续限制与资格同步**：实际 Core/maps 配对、Agent 日常周期、跨节点 F11→F12 资格同步、完整策略 setter/reset 和账本业务调用链仍待闭合。已有纯判定、可调用 F05、内部安装/恢复重施加及 Controller 贡献轮询不替代这些边界，见 [PM10](../pm/PM10/README.md)。
4. **其余编辑与展示**：其余 Draft 编辑/差异、UI 与真实 Profile 来源仍缺；缺 Profile 保留真实解析错误。完整 snapshot latest/history/applied 与相应展示仍有缺口，见 [PM17](../pm/PM17/README.md)、[PM09](../pm/PM09/README.md)及各 UI owner。

旧 Function/points 覆盖数是固定基线的实现估算，不是用户流程完成率；按需查 [进度基线](PROGRESS_2026-09-13.md)与[历史索引](../archive/README.md)，本页不沿用旧百分比描述当前交付。

## 协作与保全

Zcode 协作取 [唯一协议](ZCODE_COLLABORATION.md)。本轮中心Push/composition/migration/运行确认由Codex完成，没有制造外部任务。后续恢复在规划/收口时按实际范围 fresh 核公开状态和独立结果的价值，不把本轮 `none` 或旧 Reserve 观察当未来结论；不填队列或等待异步结果。

资源保全与任务是否结束分开处理；恢复角色不授权回收或改变这些资源：

- [#1498](https://github.com/wcyws/xui/issues/1498)资源待项仍 OPEN。既有证据记录：旧 PM managed artifact 已归档，但 clean detached `bbb43709` 目录/Git 登记仍在；hysteria-consumer 的 attachment `01a0e685-60d9-7681-a30c-a5a8baf8b206` 已由 native 工具归档，`8b90087e` 目录/Git 登记及 local 分支当时仍在、远端已删。后续 chat 未取得旧 artifact identity，未完成物理回收；不能把归档等同目录消失，也不 shell 强删或复用归档树。实际残留使用前核验，不阻塞产品。
- c002 曾缺失，已从完整校验归档恢复；保留其锁、原 HEAD/ref、完整归档及旧 bundle 校验材料，不改写为目录始终存在。PM17 六个 preservation refs、旧 stack/#222/#223、role-probe、共享 `.local/`、历史 native 树、指定保留 PM 树与明确 heads 继续保全。精确资源见[既有保全证据](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)和[最近终包](https://github.com/wcyws/xui/issues/1769#issuecomment-5950342086)。
- 该终包记录的四个无 PR head 为指定保留的 Zcode docs-mirror 与 PM17 F21/F22/F23；历史远端 head/PR 数量不作 live 常量。共享根 `/work/xui` 不回收；本地 main 名曾被旧归档 managed 树占用，不覆盖/删除旧树取名，任何更新前先核实际归属和未提交成果。

逐轮提交/tree/blob、取版回执、模型/session、验收日志与已完成 Role 生命周期按[现有历史索引](../archive/README.md)定位，不进入通用启动链。9月文档专项的范围与验证分别见 [#1303/#1304](https://github.com/wcyws/xui/issues/1303)、[#1297 最终回执](https://github.com/wcyws/xui/issues/1297)及[审查索引](REVIEW_PROGRESS.md)；旧待办不作为新派遣授权。
