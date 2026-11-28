# PM08 — Node Core Runtime & Deployment Apply

当前 #1823 为 PM09 只读确认补充真实 Core 的 tag-only handler 列表；A 拒绝须证明业务 handler 已移除且管理 handler 保留，RPC 错误不能当空集。no_members 仍保业务 handler。持久状态、旧 Complete、PID/文件/用户集合均不能单独证明完整 revision；独立 Apply 的 Previous=nil 与真实失败/partial 保持。合同及验收进度见 [本次运行确认合同](../PM09/workers/runtime-confirmation.md)。

- 建议波次：Wave 2
- 范围规模：29 个 Function ID / 97 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- 任务与会话粒度、模型和临时跨域集成授权只按 [DELIVERY](../../core/DELIVERY.md)；Function 是合同索引，不是派工单位。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、任务 Issue/PR 和最小验证证据；必要文档随同一结果交付；跨路径按本任务明确授权，不擅改其他 owner 的合同。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 按 DELIVERY 核对成果价值、实际能力边界与高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 显式策略入口 #1811

独立A与既有B均先同库保存，再由真实Agent同owner用当前source/effective执行F01/F05，Node保存不表示执行完成。`ResolveEligibility`先校验完整raw，再覆盖最近成功收到的A/mode及B；安装前即投影，原Bundle字节保留。独立key缺失才用合法种子，损坏/读取错误不回退；内容ID只关联不排序。mode改变只影响后续增量，历史cycle/lifetime/raw不清。[#2048](../PM10/workers/node-a-auto-cycle.md)显式fixed计划只从独立A进入同库，旧严格4/7字段Bundle不携带或改动计划，Apply/重建保最近关联进度；到期提交后仍由原owner按当前A/最近B/expiry执行，不解除blocked或重建未知可信窗口。永久owner仍PM08，合同与证明见[唯一任务](../PM10/workers/explicit-policy-entry.md)。

已管 sing-box 的管理 .21 接通独立 A，管理 .22 同时接通独立 Client B 资格。两种接收与部署候选共用 ApplyService 的独占锁和既有同库存储。持久后返回 `accounting/unavailable`，节点实际运行修订、业务成员和施限各按本次证据核验。[节点 A 实机](../PM07/workers/sing-box-2271.md#已管-1146-节点的线上额度接收) · [客户端 B 实机](../PM07/workers/sing-box-2271.md#已绑定客户端的全局额度-b)

## 任务目标

实现节点Core进程、单运行配置状态、Bundle检查/应用与deployment IPC。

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
- 实现节点Core进程、单运行配置状态、Bundle检查/应用与deployment IPC。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **运行配置状态** — N03-F07, N03-F08
2. **Xray 进程控制** — N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11
3. **单配置应用生命周期** — N07-F01, N07-F02, N07-F03, N07-F04, N07-F07, N07-F08
4. **Bundle Apply 与恢复** — N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08
5. **Deployment IPC handlers** — N02-F09, N02-F10

这些分段用于定位依赖，不规定一个分段、Function 或提交必须单独创建 Role、Issue 或 PR。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| N02 | 2 | N02-F09, N02-F10 |
| N03 | 2 | N03-F07, N03-F08 |
| N04 | 11 | N04-F01, N04-F02, N04-F03, N04-F04, N04-F05, N04-F06, N04-F07, N04-F08, N04-F09, N04-F10, N04-F11 |
| N07 | 6 | N07-F01, N07-F02, N07-F03, N07-F04, N07-F07, N07-F08 |
| N08 | 8 | N08-F01, N08-F02, N08-F03, N08-F04, N08-F05, N08-F06, N08-F07, N08-F08 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM01 node platform/state core
- PM05 IR types
- PM06 compiler output contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 当前状态

[#1779](https://github.com/wcyws/xui/issues/1779) / [产品 PR #1782](https://github.com/wcyws/xui/pull/1782) 提供真实 Node Apply 入口。正式 integrating PM08-1779 从 `be460b29fd674cc11579e7cfa96a046079a2cf27` 集成一个内聚结果；本次冻结及实际链路见 [生产入口任务](workers/node-deploy-entry-1779.md)，能力计划见 [PLAN](PLAN.md)。PM 实际 `gpt-6.1-sol/max`，唯一 Worker 实际 `gpt-6.1-sol/xhigh`；独立验收、合并、会话与资源终态统一由 [tracking #41](https://github.com/wcyws/xui/issues/41) 和目标 Issue 保存。

`RunAgent`已注册真实CLI→UDS→同库/实际Core Apply，原snapshot保留；中心同次编译/Prepare/Push/Finalize已由#1790接入。现[#1805](../PM10/workers/node-traffic-autonomy.md)由PM10整合唯一连续运行owner，串行原Apply与traffic周期。新请求先结束旧日常窗口，每请求Previous=nil；前置拒绝仍可unknown/空ID，失败阶段、候选/恢复partial报告保持。完整source/Core/API/maps配对与当前限制真实重建才建立日常窗口，不新增持久或跨独立调用成功cache。Bootstrap/health基础由#1813、A reset由#1831、fixed由#2048、证书候选同owner提交及作业排空由#2127接通；cleanup等其余Agent入口仍按原领域后继。#1809独立资格同步已接现owner，原#1779手动交接不约束新目标。正常Node整包恢复由[PM14 #2139](../PM14/workers/node-recovery.md)统一集成，复用本页原来源/当前限制重建，尚不能以局部Restore leaf称完整恢复已交付。

[#1770](https://github.com/wcyws/xui/issues/1770)/[PR #1772](https://github.com/wcyws/xui/pull/1772) 已完成，不重启原 accepted PM/Worker；其证据见 [原终包](https://github.com/wcyws/xui/issues/41#issuecomment-5950207030)。指定资源按 [STATUS 保全边界](../../core/STATUS.md#协作与保全)。本次 Apply/composition/shared contract/concurrency 禁投 Zcode；规划 fresh 四公开 label 的 Issue/PR 均空，无独立低风险真实交付包，不为填队列拆分。

## 当前领域合同

- [#2165 正常版本更新](../PM07/workers/normal-core-update.md#同次-apply旧-pair限制与确认)在原Apply service/唯一连续owner中选择两固定trusted installed binary，使用实际loaded唯一cfg；跨binary前核旧pair/完整confirmed source/Running，不下载或改变其它owner。check/apply detail以实际version/path/hash配本次Enforcement/boot/revision；原check成功后失败仅一次旧pair/current A/最近B/expiry/恢复时now Restore，unknown不覆盖原source。InstallCore仍先SHA/实际version、同值复用/异值拒绝，安装不Apply。正常生产和PM不同冻结输入亲验通过：完整source/当前限制/record/strict receipt、check失败零Stop及一次旧pair恢复已核；原件与限制取同一合同。

本节按行为保存当前合同；完整类型字段、接口细节由对应链接的技术章节定位，调用时只读适用部分及实际代码。旧任务中的模型、Session、路径授权、最薄粒度、必读历史与停派指令不再作为当前执行规则；原始证据从文末按需取得，不默认逐轮重读。

### 产品边界与状态来源

- 按 [PRODUCT 中心保存与节点应用](../../core/PRODUCT.md#中心保存与节点应用)消费 PM07 唯一 `bundle.xui/v2`：目标 Node、本次 revision、Core 元数据/完整配置和独立策略。检查通过前不提交有效配置或策略，允许应用时短暂断流；文件写入、命令接受、正 PID 和单个阶段成功均不代表整次应用成功。
- PM08维护唯一运行配置、实际应用/必要恢复与运行结果；PM07拥有共享 Bundle 类型，PM10拥有策略/账本，PM09读取运行结果。`slots` 目录保留既有 ownership、承载单运行状态，不恢复 A/B 产品流程。N08-F02只接受当前 schema/目标 Node，见[目标校验](workers/n08-f02-validate-bundle-target.md)和[PM07 Bundle 迁移](../PM07/workers/bundle-single-config-1171.md)。
- 配置应用、Core重建与恢复后必须重新施加当前限制，确认后才成功；不能因Push恢复被额度停用的用户。PM08不重置或回退 traffic策略、累计用量、周期计数或raw baseline。`Plan` 是决定与真实 tag/统计身份，不是认证来源或执行回报；[Relay typed service](../PM11/workers/normal-reality-relay.md)由同源完整配置/maps确定，原 effective 候选按普通或服务 IdentityID 过滤，仍先当前限制再 Install/F05，不新建 owner。
- [单运行状态](workers/running-state-1182.md)的 N03-F07/F08、N07-F01、N02-F10及PM09读取只返回持久事实，不重新证明当前Core或revision。旧行、原始文件、有效配置或PID均不独立证明当前运行身份。
- 策略由 PM10 持有：普通完整七字段为原 mode/三映射加 `node_quota_bytes/client_eligibilities/inbound_memberships`；可信 Relay 扩展的严格九字段再成对带 `service_identities/relay_outbounds` 和合法 service_ids。`ApplyPolicyDocument` strict decode/`Validate()`分别接受合法四/七/九字段，旧四字段显式写入与采集读取保持；`CurrentTrafficPolicy`用`ValidateFull()`拒绝缺Node A/Client B/成员的旧行，不补默认资格或A=0。`Applied=true`仅证保存。见[匹配策略合同](../PM10/workers/c23-f09-matched-policy.md)与[验收](https://github.com/wcyws/xui/pull/1497#issuecomment-5854995440)。

### Core 与候选配置 provider

受管 sing-box 管理观察从原 systemd active/MainPID 及同一 `/proc` 进程代际，核 canonical installed 路径、完整唯一配置 argv、同 inode 已加载程序、本机架构官件摘要和回环 API 版本。版本清单提供 1.14.4、1.14.5 和 1.14.6 的管理观察资格，1.14.3 仍用于安装。部署候选资格为 1.14.4 和 1.14.5。原健康 probe 复用一致性核验，独立观察取原配置 SHA。#2306 用既有 binder 和真 systemd 运行、切换和复原同一无业务管理配置。固定 .31 用正常冷初始化 Task 启动官方 1.14.6 并读回同代。正式应用及失败恢复仍按下方旧可信 binary/config/source、当前 A/最近 B/到期和真实施限合同。 [#2306 独立现场](../PM07/workers/sing-box-managed-runtime-2306.md#独立现场与接续) · [固定 .31 同代观察](../PM07/workers/sing-box-2271.md#固定-31-的-sing-box-1146-冷初始化)

| 能力 | 当前输入、结果与限制 | 技术合同/证据 |
|---|---|---|
| 启动/停止/重启/状态 | `StartConfiguredCore(ctx, ConfiguredCore{Binary, ConfigPath})`消费PM01 N00-F03 binding，确认停止或首次未安装后启动固定`xray.service`；[#2184](../PM14/workers/dd-reinstall.md)在原启动后直接复用固定Xray-install一次1s/is-active确认，随后保原身份检查；复用N04-F05核实际executable、唯一配置argv/confdir。inactive/不匹配保真实快照和cause，不自动恢复。Stop/Restart/状态各保其真实结果 | [Start](workers/n04-f02-start-configured-core-1185.md)、[Stop](workers/n04-f03-stop-active.md)、[Restart](workers/n04-f04-restart-active.md)、[Status](workers/n04-f05-get-runtime-status.md) |
| 配置检查 | N04-F01 TestConfig；N07-F03 CheckCandidateConfig已被N08-F05 CheckBundleConfig直接消费。显式 binary/config 的 checker 仅排除 `xray.location.confdir` 和 `XRAY_LOCATION_CONFDIR`，与固定单配置 service 同输入，其余环境/args/结果/stdout/stderr/cause保持。候选检查不提交有效配置、策略或运行状态 | [TestConfig](workers/N04-F01-test-config.md)、[候选检查](workers/n07-f03-check-candidate-config-1173.md)、[Bundle检查](workers/n08-f05-check-bundle-config-1175.md)、[#1779 环境反证](workers/node-deploy-entry-1779.md#v2-单配置-checker-环境纠正545) |
| VLESS添加/移除 | 显式API endpoint/context与实际tag；添加的UUID、统计email、Flow来自真实配置，不从Plan/maps推断。移除通过真实HandlerService，不承诺存量连接全部断开；dial/encode/RPC错误保cause。PM10 N06-F07/F06已消费 | [Add](workers/n04-f07-add-vless-user.md)、[Remove](workers/n04-f08-remove-vless-user-1199.md) |
| Hysteria用户替换 | `ReplaceHysteriaUsers(ctx, ConfiguredCore, filteredConfig)`接caller按同次真实配置过滤的完整JSON；同目录候选TestConfig通过后替换唯一有效文件，至多一次RestartActive，成功需正PID。只返回ConfigReplaced/RuntimeStatus；检查拒绝保旧/零重启，错误保阶段/cause。provider不评估策略或过滤认证，caller保未请求配置；PM10 N06-F08/F05已消费，重建后全部当前限制完成才ready | [替换合同](workers/n04-f09-replace-hysteria-users.md) |
| 删除入站/读取用户 | `RemoveInbound(ctx, actualTag)`单次真实RPC，只移除当前handler，不写文件/策略/账本或重启；PM10 N06-F09已消费。`GetInboundUserEmails(ctx, actualTag)`只读VLESS/Hysteria全体原样统计email，合法空集与错误区分、不返回认证；F05已消费 | [RemoveInbound](workers/n06-f09-remove-inbound-provider.md)、[用户读取](workers/n07-f04-runtime-users-1612.md) |
| boot/流量/日志 | production GetXrayBootID从systemctl MainPID与/proc starttime读取，调用纯formatter；QueryStats用显式endpoint/context，原pattern/reset与计量签名保持。附属只读GetAllOnlineUsers返回固定官方Core的完整统计keys，供[最近在线身份 #2075](../PM09/workers/node-online-observation.md)同owner当前代/能力/身份映射；成功空与RPC/unsupported失败分开，不读取Agent配置、不重置counter或公开IP。PM10 N05-F01单次采集与N05-F04→N03-F12的cycle delta/raw/boot原子写回已交，生产Agent周期及实际Core/maps配对由[#1805连续owner](../PM10/workers/node-traffic-autonomy.md)消费 | [boot provider](workers/n04-f10-production-provider.md)、[formatter](workers/n04-f10-get-xray-boot-id.md)、[Stats](workers/n04-f06-query-stats.md)、[Logs](workers/n04-f11-read-recent-logs.md)、[单次采集](../PM10/workers/n05-f01-collect-traffic-once.md) |

### 生产入口与 PM07 消费

`xnode deploy apply --json --bundle /absolute/path/bundle.json` 从唯一 canonical Agent config 读取 socket，发送 `command.xui/v1` 的 `deploy.apply` 和 `payload:{"bundle_path":"/absolute/path/bundle.json"}`。`RunAgent` 在原已迁移 DB 上共用 Meta target、Running/PolicyStore/CurrentPolicy/Reports/Counter、cfg.Core.APIAddress 和 production runtime；唯一连续owner串行接受Apply和traffic周期，原ApplyService保留单请求锁及私有0400 received复制，全部读取/应用/保留来源使用同次字节，结束只清自己的临时文件。原上传与confirmed来源保留。Agent退出先取消/排空owner及在途handlers，之后才关DB。

上述完整运行及连续 owner 对应已交 Xray。sing-box 固定1.14.4 独立管理入口复用同一 CLI/UDS、ApplyService receive/target 与独占窗口，不冒称连续计量/限制。[Node v0.1.7-pm07.8](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.8) [#2299](../PM07/workers/sing-box-2271.md#普通-hysteria2-资格匹配与-node-正常候选官校-2299) 在明确 sing-box manifest 限定严格 matched decoder 语境保普通 HY2/TLS native hysteria2；[Node v0.1.7-pm07.9](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.9) [#2300](https://github.com/wcyws/xui/issues/2300) 又按原 N07-F04/N08-F06 有效配置准备接普通 VLESS RAW、literal WS path、gRPC string service_name（含空）各 None/TLS，严格原普通两字段 transport/三字段 TLS pair、不放宽旧高级或改变已有 HY2。原 F01、原 stable name/UUID 或 HY2 password 一一对应，仅保允许原对象、A 父拒绝移除业务入站；保原 TLS 引用、客户端信任边界。[Node v0.1.7-pm07.10](https://github.com/wcyws/xui-releases/releases/tag/v0.1.7-pm07.10) [#2301](https://github.com/wcyws/xui/issues/2301) 增同次普通 direct 的既有解析族/可选单族源 IP：只在显式 dns 时接受 .14 原唯一 local DNS server 与同一个 direct.domain_resolver 的 server=local / 四个精确策略，及 .15 原可选一个正确族具体无 zone、非 mapped/unspecified bind；保该原生值、原仅 route.final 与管理地址，片外 DNS/额外字段仍拒绝；原无 DNS /单独绑定 raw outbounds 不被收紧。 目标固定官校 check0 后 accounting、apply skipped、失败 unknown/空运行修订、无 Complete/持久策略/账本/实际施限修改；官校拒绝在 check，原正式 Push503。

[证书 #2127](../PM12/workers/node-certificate-autonomy.md)的已生成候选提交也进入同一 owner。未被运行 Core 消费的首次文件安装保持 unloaded；活跃文件先 Stop/零 PID，再 F05 安装与当前 source/限制下的 RestoreConfirmedConfig 重建。本次安装失败先按 F05 的本次材料恢复文件/原 mode，再走原有界当前限制恢复；恢复成功仍保原失败，恢复失败保持 blocked。原 Restore/Apply、F05/F07 和旧证书 restart leaf 产品合同不变，没有新 Core 锁、策略回退或计数清零；完整外部证明取该任务。

[Node完整恢复 #2139](../PM14/workers/node-recovery.md)由进程外CLI在旧holder真实退出后换入完整状态。当前A/周期与中央资格先写候选并经F01预过滤，才允许新RunAgent沿本页原Restore/Install/F05真实重建；新PID/boot/当次施限与安装事实分列。旧Previous/confirmable/online窗口不恢复，不把Node恢复补认为旧Push成功，原有界恢复/blocked语义保持。

binary/唯一 config 来自 `busctl --system --json=short` 读取已加载 `xray.service` 的 typed ExecStart；不拆显示文本或猜默认路径。只接受固定 env-clearing binding 或经过真实 executable/argv/confdir `/proc` 核验的运行中直接绑定；停止的直接 binding 缺 confdir 证据、多个 ExecStart、多配置或未知来源拒绝。canonical 配置、Node identity/state、binary/config/service、systemctl/busctl 与显式 API 由外部预备，绑定按每次请求读取。checker 同样排除两种 confdir 环境；时间使用本次 time.Now。

公共 `data` 为 `apply`（原 bundle.ApplyResult）、`enforcement`（完整候选 quota.ApplyReport）、可省略 `recovery`（RevisionID/CoreType/CoreVersion/Core/Enforcement/FailurePhase/Restored 安全投影）和 `failure_phase`。保留原字段大小写、真实阶段、Actions/Recorded/Complete；不编码 Plan、原 Bundle、完整配置、认证或策略。有效 data 与安全 error 可并存，失败固定 `node.deploy_apply_failed` / `Bundle apply failed` / `CMD_DEPLOY_APPLY`，CLI 输出原始单帧 NDJSON 后非零退出。仅全部应用/限制/策略/来源/运行记录成功才 ok=true。

每请求Previous=nil；新独立Apply先终止旧日常窗口，其前置拒绝不能消费此前日常或独立Apply收据。连续owner只在本人亲历完整成功结果后用原样F05 Complete接续日常窗口。read/binding 或 checker 前置拒绝保旧配置/策略/计数，缺连续收据时返回 unknown/空运行 ID，不借持久旧行补身份。真实恢复可返回 restored/旧 ID 及完整恢复报告，整次仍 failed。PM07 必须按公共整体结果消费，断连、运输/协议失败或 unknown 不能据此推进中心 applied 或自动重放；正常 Prepare/Push/Finalize 已由 PM07 #1789/#1790 闭合；丢回执后的有限现场确认按本页 #1823 合同由 PM09 提供、PM07 消费；原五段或旧行仍不足。精确 wire 见 [API_COMMANDS](../../catalog/API_COMMANDS.md#deployapply-生产入口1779)。

### 同次 Bundle 成功链

caller从**同一已迁移Node DB**构造Running、PolicyStore、CurrentPolicy、Reports、Counter，StateDBPath指向同库；显式提供真实Node target、同次不可变ReceivedPath、实际Core binary/唯一config path/API、Now及运行provider。内部函数的这些前提由上述生产 caller 提供，内部函数本身不持应用锁或跨调用身份缓存。

1. `InstallMatchedBundleConfig(ctx, MatchedBundleInstallInput{ReceivedPath,Target,Counter,Runtime,Core,Now,Eligibility})`一次读PM07同版manifest、完整原始 Core JSON 与普通七字段/Relay 九字段策略；经真实Meta target和`ValidateFull()`，先经非nil独立策略resolver以同库已收A/mode与F12覆盖本Bundle对应种子，再用**本次effective策略**、准确node `CycleUsage`和显式Now调用F01，运行替换前生成过滤候选。读取失败在替换前终止；未收到独立A key或对应F12成员key才使用各自合法匹配种子。返回`ReceivedPath/Manifest/CompleteConfig/TrafficPolicyJSON/TrafficPolicy/EffectivePolicyJSON/EffectivePolicy/Plan/Install/FailurePhase`；不以旧singleton评估候选、不提前存新策略。安装错保同次来源/Plan和已发生的动作、cause。见[Bundle安装](workers/n08-f06-matched-bundle-install-1637.md)。
2. `xrayconfig.PrepareEffectiveConfig(original []byte, plan quota.EnforcementPlan) ([]byte,error)`将同次完整未过滤JSON与F01 Plan匹配，按Node A/入站/成员过滤双协议；认证取原配置，允许用户原对象及其他配置保持，空clients明确为`[]`，可观察错配零产物。`InstallEffectiveConfig(ctx,runtime,input)`真实检查通过后Stop并核零PID、原子置入唯一文件、Start；成功返回可交F05的实际RebuiltStatus，失败保检查/停止/置入/启动部分事实。见[准备](workers/n07-f04-effective-core-config.md)、[安装](workers/n07-f04-effective-install-1628.md)。
3. `InstallMatchedBundleWithEnforcement(ctx, MatchedBundleEnforcementInput)`仅安装成功后，将同次Plan、原始CompleteConfig、有效Install.EffectiveConfig、manifest revision/Core type、实际Core/RebuiltStatus及显式API/caller-owned EnforcementRepo交F05一次。返回安装和ApplyReport，错误保原cause/部分事实；不重复评估、不提前提交策略。F05 Complete仅确认本次限制。见[限制消费](workers/n08-f06-bundle-enforcement-1644.md)。
4. `InstallMatchedBundleWithPolicyCommit(ctx, MatchedBundlePolicyCommitInput{Enforcement,PolicyStore})`先核同库store，原Install→F05均无错后，以同次实际执行的完整EffectivePolicyJSON调用ApplyPolicyDocument一次；返回`Matched/Enforcement/Policy/FailurePhase`。input/install/enforcement/policy错误保前段事实、旧策略/计数和cause，策略写错不伪造恢复。见[策略提交](workers/n08-f06-policy-commit-1651.md)。
5. `InstallMatchedBundleWithSourceRetention(ctx, MatchedBundleSourceRetentionInput{PolicyCommit,StateDBPath}) (MatchedBundleSourceRetentionResult,error)`在前段全成功后，用同次ReceivedPath/manifest/实际Core调用RetainAppliedBundle一次，原字节保存收到wire；返回完整PolicyCommit、SourceRetained、FailurePhase。source错误保前段事实/cause，不提前写running。见[来源保留](workers/n08-f06-source-retention-1658.md)。
6. `InstallMatchedBundleWithRunningRecord(ctx, MatchedBundleRunningRecordInput) (MatchedBundleRunningRecordResult,error)`先拒nil Running；前段来源链无错后，以manifest和实际Install.Core一次Upsert：requested=running=该revision，SourceRevisionID空，CoreType/Version来自manifest，BinaryPath/ConfigPath来自实际Core，applied/succeeded。成功才`Recorded!=nil`；写错为record、保cause/前段事实，原持久行保持但实际Core可能已改变。完整类型与逐字段语义见[运行记录技术章节](workers/n08-f07-running-record-1665.md#具体生产接口与数据流)。

`RetainAppliedBundle(receivedPath,stateDBPath,observed,actualCore)`保留已确认观察对应的Bundle v2原始wire；`ReadCurrentBundle(stateDBPath,running,actualCore)`按生产RunningRevisionID选不可变源、核manifest和实际Core绑定，返回原manifest NodeID、TrafficPolicyJSON及完整未过滤JSON/Core/revision。连续owner核Meta身份、当前三maps/成员与原来源相同，并核显式canonical API与受保护xui-api片段；当前额度/资格始终取当前policy，旧Bundle策略只参与结构配对。持久状态仅选择版本，源读取不探测Core、不推进applied/ready；后继清理不能删当前源。见[原始来源](workers/n08-f06-current-bundle-source.md)。Extract物化`core/config.json`及`policy/traffic-policy.json`；旧N02-F09-shaped harness仅测试helper，catalog registry边也不证明生产接线。

独立资格保存leaf由同owner调用，保存成功不等于执行；执行失败不回滚资格。当前完整 reader 在普通七字段或 Relay 九字段结构/maps上投影同库已收 A/mode及F12，服务仅继承 Node/入站 A，不混入普通B，恢复沿同一reader，raw Bundle/source字节保留；不是资格或成功收据cache。严格旧四/七字段 primitive 保持，Relay 九字段不得丢来源降级。完整来源顺序与安全结果见[#1809唯一合同](../PM10/workers/client-eligibility-sync.md)。

### 失败、恢复与 Previous 门槛

`InstallMatchedBundleWithFailureOutcome`一次消费成功链，保留完整结果与原应用error。候选检查成功、后续可能改变Core时才调用`RestoreConfirmedConfig`至多一次；未实际检查或检查拒绝不恢复。各阶段cause和部分事实保留，不能把失败结果记录或恢复成功改写成整次应用成功。

`RestoreConfirmedConfig(ctx, ConfirmedConfigRecoveryInput) (ConfirmedConfigRecoveryResult,error)`在caller独占窗口内，通过ReadCurrentBundle取旧已确认revision的完整原始配置，读取**当前同库完整七字段或 Relay 九字段策略和准确周期计数**评估F01，再Install、F05重新施加限制；只在F05无错后`Restored=true`。input/source/evaluate/install/enforcement错误保阶段、原cause和实际动作/已提交报告；不使用旧Bundle策略授权、不从有效过滤文件反造认证、不写策略/counter/raw或running。前段已经提交的新策略继续有效，恢复不回退。完整输入输出与绑定见[恢复API与数据流](workers/n07-f04-recovery-1672.md#冻结-api-与数据流)。Agent连续owner在新进程/窗口失效时也复用该入口，但必须先核严格原来源/当前策略/API/maps；只有本人亲历真实重建与F05完成才有新窗口。F05 partial撤销收据，有有效输入时最多恢复一次，恢复失败停止该未知窗口自动mutation；缺输入仍提供snapshot/独立Apply，不强行收敛unknown。

- **restored**：真实恢复无错后返回旧running ID，以本次requested/旧running/旧Core元数据一次原Upsert保存restored/failed，成功才FailureRecorded非nil；写错保恢复事实、原应用cause及restored-record cause。恢复选源前不覆盖旧行。见[失败记录](workers/n08-f06-restored-failure-record-1686.md)。
- **unavailable/unknown**：仅一次恢复返回错误后读固定xray.service状态，零MainPID才即时unavailable/空running；正PID或读取错仍unknown，读取错加入observe cause及原应用/恢复cause。unknown/unavailable不拿旧行补ID，也不写会清空confirmed恢复选源的失败单例。见[不可用观察](workers/n08-f06-unavailable-observation-1693.md)。
- **unchanged**：仅下表实际前置拒绝可进入原Previous门槛；缺收据/配对不足/boot变更仍unknown、空running、零失败写入，不用旧行或单PID猜身份。

`Previous *MatchedBundleRunningRecordResult`只接受此前`err==nil`成功RunningRecord链的原样结果，或成功FailureOutcome的原样RunningRecord；从成功到本次失败必须一直由caller持同一独占应用窗口，期间没有Core运行进程或配置mutation。不是手造成功值、持久收据、跨调用cache或新的状态来源。

配对须同时满足：Previous.Recorded非nil、Previous.FailurePhase空、SourceRetained及Policy.Applied为真；Recorded的SourceRevisionID空、状态applied/succeeded、requested=非空running revision。manifest、Install和F05收据的revision相同，manifest CoreType/Version、Install的binary/config与Recorded相同；Install.ConfigReplaced为真、RebuiltStatus正PID；F05 Complete、CoreBootID非空、NodeID等于原manifest NodeID、Core等于实际Install.Core。实际Core与本次输入Core相同、原API与本次API相同；除下表五类零manifest例外，旧manifest NodeID/CoreType还须与本次retained manifest相同。随后同库Running.Get非空、SourceRevisionID空、running revision/Core元数据及路径仍与原记录相同（当前requested可变），再由production GetXrayBootID核同一PID:starttime boot。缺Previous不进入本unchanged分支的额外观察/写入。完整配对细节见[#1701 API与可信来源](workers/n08-f06-confirmed-unchanged-1701.md#api-与可信来源)，其中“只允许非零checker退出”已由下表所列当前分支扩展，旧任务不得覆盖本表。

| 当前可进入unchanged的拒绝 | manifest/请求语义 | 对应证据 |
|---|---|---|
| checker已启动且非零退出 | 本次已保留manifest参与Node/Core比较，requested取本次revision | [原检查拒绝](workers/n08-f06-confirmed-unchanged-1701.md) |
| 实际checker已调用但未启动：Check.RevisionID非空、Started=false | 同样保retained manifest比较；ExitCode零不表示成功 | [#1770](workers/n08-f06-checker-start-failure-1770.md#选择与冻结合同) |
| Matched.FailurePhase为read、target、收到策略的policy、evaluate或内层input | 五类零manifest例外；请求NodeID/RevisionID/CoreType及requested保持空，不从旧行补请求。policy仅strict decode/ValidateFull拒绝，evaluate为收到策略的F01/真实Counter读取失败，input仅检查前内层拒绝；不扩外层依赖错误 | [read](workers/n08-f06-read-failure-1746.md)、[target](workers/n08-f06-target-failure-1751.md)、[policy](workers/n08-f06-policy-failure-1756.md)、[evaluate](workers/n08-f06-evaluate-failure-1761.md)、[input](workers/n08-f06-input-failure-1765.md) |

全部门槛成立才unchanged/旧running ID，并用此前Core元数据一次原Upsert保存unchanged/failed；成功才FailureRecorded非nil。Running.Get/boot读取错以unchanged-observe与应用拒绝Join，仍unknown/空ID/nil；写错以unchanged-record与应用拒绝Join，保已观察unchanged/旧ID、指针nil。错误cause可达，原RunningRecord/检查结果保持；不因FailureRecorded为空否定已观察身份。有效文件、当前策略、准确周期/累计/raw、F05报告和confirmed原始源按未mutation事实保持。

### 公共 Apply 汇总与阶段

签名保持`ApplyMatchedBundle(ctx, MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult,error)`；一次调用FailureOutcome，同时返回`Apply bundle.ApplyResult`、原`Outcome`及原`error`。仅err=nil为整体succeeded；unchanged/restored及其FailureRecorded非nil仍为整体failed。请求元数据取同次manifest，早期未保manifest时为空；运行ID沿真实Outcome，unknown/unavailable为空。Stage只投影实际调用，没发生就不造，完全没有实际阶段时Stages=nil；不新增执行、写入、观察或恢复。

| 顺序/阶段 | 触发与状态 | Detail与Error |
|---|---|---|
| validate | Matched.target失败为failed；input/policy/evaluate/install或retained manifest证明校验通过时succeeded；read/外层未调用不造 | Detail仅retained revision_id（早期可空）；target失败取原application完整cause |
| check-config | Check.RevisionID非空才有；Started且exit0才succeeded；未启动或非零退出failed | revision_id/started；仅Started时有exit_code。Error为原typed TestConfigError.Error，完整stdout/stderr/cause在Outcome/error |
| apply-config | 本次候选真实检查通过后才有；安装失败为failed | revision_id/config_replaced，实际正PID才有rebuilt_pid；Error为原application分支（顶层Join第一项），不递归剥包装 |
| reconcile-limits | 原候选F05 Report.RevisionID非空；Complete才succeeded | revision_id/complete/action_count/recorded_count，非空才有core_boot_id；Error取原application完整分支 |
| apply-policy | 同次Policy.Applied或PolicyCommit.FailurePhase=policy才有；Applied才succeeded | 原manifest revision_id/applied；失败Error取原application完整分支 |
| 候选record | RunningRecord.Recorded非nil或FailurePhase=record才有，位于候选阶段之后、restore之前；指针非nil才succeeded | 恰revision_id、running_revision_id、runtime_state、recorded四字段；前两者为本次manifest revision，runtime_state=applied，recorded为bool字符串。拒写Error为application/顶层Join第一项，Detail是尝试值、不证明最终运行身份 |
| restore | Recovery非nil才有；Restored才succeeded | recovery revision_id/restored及非空failure_phase；失败Error取顶层Join第二项恢复cause |
| 失败结果record | Outcome为unchanged/restored才有，位于restore后（若存在）；FailureRecorded非nil才succeeded | 同样恰四字段：本次manifest revision_id、Outcome running_revision_id/runtime_state、FailureRecorded非nil的bool字符串；拒写Error取顶层Join第二项完整unchanged-record/restored-record cause |

候选和恢复事实不混合；后续失败不反写此前成功阶段。一次结果可以有两个record，分别表示两次真实Upsert尝试，不能合并或吞掉拒写。record成功仅证持久事实，restore成功仅证真实恢复，apply-policy成功仅证策略保存；任何阶段都不证明候选最终仍运行。类型及精确投影见[公共入口](workers/n08-f06-apply-result-1706.md)、[记录投影技术章节](workers/n08-f06-record-stage-1736.md#实际调用与冻结输入输出)，各阶段证据由文末定位。

## 验证与完成边界

现有`TestApplyMatchedBundleProductionSummary`证明持久Controller revision/Bundle→迁移NodeDB/完整策略与准确计数/F01→官方Xray process/proc/API→Install/F05→来源/记录/失败结果→公共汇总；最新[PM独立验收](https://github.com/wcyws/xui/pull/1772#issuecomment-5949528660)在fixed `ec1f00e26bf18f1c3bb96073185bdbed2f9ddf4d`一次1PASS/0FAIL/0SKIP。CompiledNode是seeded，Start受控，不证明完整compiler、生产systemd或Agent/IPC。

#1779 的 `TestDeployApplyProductionCLI` 由 PM 在自己的集成树独立复跑：真实 CLI/canonical config/UDS/RunAgent registry→同库 Apply/F01/F05→官方 Core checker/process/proc/API→策略/来源/record 成功；前置拒绝保旧配置/策略/计数；候选 Actions=1、Recorded=3、Complete=false 与真实恢复报告到 CLI，整体 ok=false；两个已建立连接的请求窗口串行、snapshot 仍可服务、接收后上传源变更不改变 retained 原字节。原 confdir 额外无效文件会使官方直接 checker 失败，production checker 与 service 的单配置对齐已实证。一个核心场景 1 PASS/0 FAIL/0 SKIP，5.473s；聚焦既有 snapshot/unary/Agent/Xray 行为通过。仅 busctl/systemctl 受控以隔离宿主 daemon，实际配置和七字段策略为 fixture；此证据不证明实际宿主 systemd、完整 compiler 或中心 Push。命令与边界见 [任务交付证据](workers/node-deploy-entry-1779.md#交付证据)，exact head/日志/生命周期见 [PR #1782](https://github.com/wcyws/xui/pull/1782)。

后续按实际修改和目标选择最小真实行为证明，不继承历史全部测试矩阵；模型/验收/会话规则只见DELIVERY。领域交付必须能说明真实caller、provider和数据流、用户可用边界及剩余依赖；跨域结果由获授权integrating PM收口，永久领域owner不因临时路径授权改变。

## Reference 提示

既有[Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md)和[1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md)保留固定commit、文件与采用/拒绝原因；Xray配置/进程/Stats/API参考`XTLS/Xray-core`，Node安装/service布局参考`XTLS/Xray-install`。按[参考顺序](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)只针对未决技术问题读取；已稳定采用的结论按链接复用，不每次完整重读相同源码。Reference不覆盖XUI产品合同，不照搬商业模型或旧双Slot流程。

## 接口与任务证据

下列是按接口/问题定位的技术说明与永久证据，不是恢复旧Role的任务清单。只读取当前问题所需的合同/验证章节；本页已归并的当前行为不要求再逐轮读同文。任务中的旧停点、模型、权限及历史测试数量只说明当时事实。
历史逐轮SHA/blob、取版、验收和生命周期的原始记录仍可从[框架整理前固定README](https://github.com/wcyws/xui/blob/fdceeccdbb4990a90f8e3e4f9c2d00a163cdec6e/docs/pm/PM08/README.md)、[tracking #41](https://github.com/wcyws/xui/issues/41)、各任务和PR取得；[文档修复#1303](DOCUMENT_REPAIR_1303.md)保留更早逐文件证据。旧Slot命名任务只用于追溯，当前单运行状态按本页合同及running-state-1182。

其他按需接口/阶段证据：

- [n02-f10-handle-slot-list](workers/n02-f10-handle-slot-list.md)
- [n03-f06-slot-repo-get-pair](workers/n03-f06-slot-repo-get-pair.md)
- [n07-f01-get-slots](workers/n07-f01-get-slots.md)
- [n08-f01-inspect-bundle](workers/n08-f01-inspect-bundle.md)
- [n08-f03-extract-bundle](workers/n08-f03-extract-bundle.md)
- [n08-f04-apply-policy-document](workers/n08-f04-apply-policy-document.md)
- [n08-f06-apply-config-stage-1716](workers/n08-f06-apply-config-stage-1716.md)
- [n08-f06-apply-policy-stage-1726](workers/n08-f06-apply-policy-stage-1726.md)
- [n08-f06-check-stage-1711](workers/n08-f06-check-stage-1711.md)
- [n08-f06-failure-outcome-1679](workers/n08-f06-failure-outcome-1679.md)
- [n08-f06-reconcile-limits-stage-1721](workers/n08-f06-reconcile-limits-stage-1721.md)
- [n08-f06-restore-stage-1731](workers/n08-f06-restore-stage-1731.md)
- [n08-f06-validate-stage-1741](workers/n08-f06-validate-stage-1741.md)

#1813 的管理初始安装由 [Bootstrap唯一任务](../PM03/workers/bootstrap-managed-node.md) 接入：`slots.InstallCore` 先核官方 archive digest、仅提取 xray、版本匹配后独占发布版本目录；`InstallInitialCore` 用原 TestConfig 检查同次 Compiler JSON，再不覆盖发布唯一配置并调用原 StartConfiguredCore。归属/停止态与执行窗口由 Bootstrap caller持有，首次管理不写 RunningConfig、TrafficPolicy 或 confirmed Bundle，不调用业务Apply/F05；后续业务仍沿原显式Push。真实 systemd/发行整体验收按该任务证据，不由构建或provider单测推定。
