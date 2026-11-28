# PM01 — Node Platform Foundation

## Node A 显式固定周期 #2048

RunAgent 将本人同 DB 绑定到原连续 traffic owner；首个及正常 tick 在 blocked/source/采集前调用 fixed 到期短事务，然后沿原采集/F01/F05执行。准确 A cycle 与最近计划 last/commit/next 同事务，重启不重清同边界、auto 不写 manual epoch；Apply/A/B/manual 与 tick 仍串行。新 `node_a_cycle` collector 经同 owner 只读队列，读取不安排到期或执行。实现、独立 VM/Core/事务及正常页面亲验见 [PM10 #2048](../PM10/workers/node-a-auto-cycle.md#pm-独立验收与产品收口)，永久owner及原退出顺序保持。


## 独立管理健康 snapshot 接缝 #2056

RunAgent把同库原HealthService绑定为可缺 `management_health` collector，返回实际NodeID、UTC源时间及AgentHealth；Controller原30秒poller独立写readiness，管理健康不保证代理可用，完整合同见[管理健康](../PM09/workers/node-health-probe.md)。[最近在线身份 #2075](../PM09/workers/node-online-observation.md)另绑定独立 `xray_online` collector，经原唯一owner只读队列核实际loaded Core、同代有效配置/能力和身份来源，再读canonical API的GetAllOnlineUsers；不依赖RuntimeConfirmation/配额Complete、不触发采集/恢复或改window/blocked。IPC保独立安全错误，缺/坏/未启用段unavailable；原owner写流程、旧流量gate、退出顺序和其它观察保持。

## Node A 显式周期重置 #1831

`xnode traffic reset --json`以精确node_id stdin进入原RunAgent registry及同一连续owner，与Apply/A/B/tick/确认串行。准确Node counter cycle和单项manual epoch在原SQLite事务提交；随后按当前A/最近B/本地到期调用原reconcile(false)。八字段safe data在失败时仍输出，CLI非零退出保留提交与执行的分别事实。readonly Snapshot/确认保持；永久ownership不变，见[PM10合同与独立验收](../PM10/workers/node-a-traffic.md#pm独立验收与交付)。

当前 #1823 运行确认沿 RunAgent 装配的原连续 owner 串行只读入口进入 snapshot；与 Apply、周期及独立 A/B 请求共享串行顺序。资格只来自本人整体成功 Apply 的有效连续窗口；重启或失效后的恢复窗口不能补原 Push。读取不调用 reconcile/F05/Apply/Restore/CollectTrafficOnce，不改 window/blocked。完整门槛、扩展 wire 与验收进度见 [本次运行确认合同](../PM09/workers/runtime-confirmation.md)。

- 建议波次：Wave 1
- 范围规模：24 个 Function ID / 68 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 显式策略入口 #1811

Xray 的生产 `traffic.policy.apply` 与 deploy、eligibility、ticker 进入同一连续 owner，接受后排空再关同库 DB。没有完整业务来源也可保存独立 A，执行为 unavailable，后续原 Push 可建立运行窗口。已管 sing-box 的管理 .21 注册 `traffic.policy.apply`，管理 .22 注册 `traffic.eligibility.apply`。两者与 deploy.apply 共用现有独占锁、同库目标校验和持久存储，CLI 分别回传已收 A 或 B 资格和计量不可用。公共 InitNode 只在可证明新建的私有状态完成迁移、Meta 及准确 Node 零计数，关闭 WAL 后无覆盖发布。已有库沿原成功语义，保留历史计数及缺行，空 boot 表示未采样。[独立策略合同](../PM10/workers/explicit-policy-entry.md) · [已绑定 B 实机](../PM07/workers/sing-box-2271.md#已绑定客户端的全局额度-b)

## 任务目标

建立 xnode/xnode-agent、安装布局、Agent 生命周期、UDS common、Node SQLite 核心与 Meta Repository。

## 边界

**负责：**
- `cmd/xnode`
- `cmd/xnode-agent`
- `internal/contracts/command`
- `internal/node/install`
- `internal/node/agent`
- `internal/node/ipc/common`
- `internal/node/state/core`
- `migrations/node/core`

**不负责：**
- Controller 侧节点 CRUD
- 领域 IPC handler
- Core运行配置/流量/证书领域状态

## 输入与交付

**主要输入：**
- PM00 result/error contracts

**主要交付：**
- 建立 xnode/xnode-agent、安装布局、Agent 生命周期、UDS common、Node SQLite 核心与 Meta Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Node 环境与安装布局** — N00-F01, N00-F02, N00-F03, N00-F04, N00-F05, N00-F06
2. **Agent 生命周期** — N01-F01, N01-F02, N01-F03, N01-F04, N01-F05, N01-F06
3. **UDS/IPC common** — N02-F01, N02-F02, N02-F03, N02-F04, N02-F05, N02-F06, N02-F07
4. **Node DB 与 Meta State** — N03-F01, N03-F02, N03-F03, N03-F04, N03-F05

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| N00 | 6 | N00-F01, N00-F02, N00-F03, N00-F04, N00-F05, N00-F06 |
| N01 | 6 | N01-F01, N01-F02, N01-F03, N01-F04, N01-F05, N01-F06 |
| N02 | 7 | N02-F01, N02-F02, N02-F03, N02-F04, N02-F05, N02-F06, N02-F07 |
| N03 | 5 | N03-F01, N03-F02, N03-F03, N03-F04, N03-F05 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 result/error contracts

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 安装目录与 systemd | `XTLS/Xray-install` | 观察 service user、FHS 和升级布局；Agent/UDS 为 XUI 自有设计 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- [#2165](../PM07/workers/normal-core-update.md)只为本题CLI `core install --json`与原UDS `core.install`接薄installer注册，RunAgent原DB/registry/退出和连续traffic owner保持；下载/InstallCore不占Apply窗口、不改canonical配置或runtime来源。本题CLI/Agent由原release脚本构建，旧端unsupported真实可见；新Agent沿原完整source/当前限制重建、旧Push确认不继承的正常独立现场已核；原root/chroot环境失败保留，amd64实际运行与arm64构建边界取合同。

- Bootstrap二进制由节点自行下载并校验，按已决 `amd64`/`arm64` 产物选择；PM01提供构建产物，PM03通过远程命令执行节点侧下载/校验，不将SFTP上传改为Bootstrap主流程。

- Agent 生命周期承载当前节点运行配置、本地持久状态及领域调度；中心离线仍继续本地服务、额度执行和证书续签，连接恢复后由 PM09/PM10完成用量补齐与限制同步。
- Node state core 只拥有 DB/事务/Meta 基础；PM10拥有流量策略与账本语义，PM08拥有运行配置应用状态，不能由基础层另造业务 schema。
- 新启动/重启不得绕过 PM10 已知的节点和用户限制。command DTO/framing 由 PM01统一，领域 payload与handler留给对应 PM。
- [Node完整恢复 #2139](../PM14/workers/node-recovery.md)复用同RunAgent/registry与DB core：state.import的活动handler仅准备交回，进程外CLI取得回执后实际停止旧Agent/handler/owner/DB，再安装并用新RunAgent重建全部holder。首次业务启动前已有当前限制与显式恢复依据，原Agent配置来源/未知Task不重放保持；本域基础路径授权不改变永久owner。

## 当前状态

[#1809 / PR #1810](https://github.com/wcyws/xui/pull/1810)把固定CLI `xnode traffic eligibility apply --json` 的JSON stdin经原UDS注册到现连续owner；保存、当前source/有效窗口配对及F01/F05与原Apply/周期串行。独立资格持久保留，duplicate不能解除blocked或无限恢复；取消后排空接受的请求再关DB。CLI保有效失败data并非零退出，公共安全字段与真实证明见[唯一任务](../PM10/workers/client-eligibility-sync.md)。不改canonical config或增加runtime配置来源。

本轮 [#1433](https://github.com/wcyws/xui/issues/1433) / [PR #1435](https://github.com/wcyws/xui/pull/1435) 已交付 N01-F01 的生产 `snapshot` Agent入口最小子片，冻结合同和实证见 [任务](workers/n01-f01-production-snapshot-agent.md)。唯一产品分支 `codex/pm01-n01-f01-production-snapshot-agent` 从 `ad2b0ddf` 起，在 Worker 启动前集成全局文档 #1434 merge `d1a5fbf8`；Worker 最终 detached head `b45c5982` 已集成为 PM 代码 head `940dc332`。`main` 只从 canonical 配置路径严格加载一次，`RunAgent` 以同一已迁移 Node DB/Meta `node.id` 绑定真实五源→N10-F07→N02-F08→registry/UDS，并由进程信号取消、释放 listener/DB。PM 固定 head 的聚焦 Go 测试 3 PASS、0 SKIP，隔离真实 `xnode-agent`→`xnode snapshot --json` 进程链及失败/停止实证通过。该历史snapshot子片不计完整N01-F01五点；配置、DB、PEM与socket权限须外部预备。当前Apply/traffic周期及Controller polling已分别接通，该历史片未交Bootstrap自动部署；#1813当前入口见下文。

#1813 的 InitNode 支持显式 Core/API 成对输入，在首次 Agent 启动前写既有 canonical schema；不导入 Agent runtime、不增加运行配置回退。旧 init 缺两字段时保原 state/install 语义并明确未写配置。新增 InitNodeDetailed 保留实际完成步骤及失败阶段，旧 Result 入口与 counter/version fallback保持。RunAgent 注册同库 health，具体 Core probe 配对固定 service 与显式 API 非reset Stats RPC；已观察 inactive 为成功查询的 unhealthy，取消/执行/协议错误仍失败。新增 `xnode agent health --json` 和无需配置立即退出的 Agent `--version`；真实 systemd/完整可信发行 Bootstrap 仍按[唯一任务](../PM03/workers/bootstrap-managed-node.md)验收。

已交付安装基础、state core/Meta、UDS listener/registry/version/panic、单连接 dispatch、持续 accept 的 ServeCommands、Agent 配置 reader/health 基础、config-only Agent unit；#1813扩展同head双架构 versioned xnode+xnode-agent 四资产、source_commit manifest/SHA256SUMS构建。v2私有clean H构建，仅向PUBLIC wcyws/xui-releases发布manifest元数据commit R和六资产，tag绑定R、不公开私有源码/历史；发布执行由PM持有。`xnode snapshot --json` 保留原生产 caller；PM08 [#1779 / PR #1782](https://github.com/wcyws/xui/pull/1782) 已将 `xnode deploy apply --json --bundle /absolute/path/bundle.json` 接入同一 `RunAgent` registry/已迁移 DB，通过真实 Xray service/runtime/API 执行单配置 Apply。一个共享 service 持接收/绑定/应用/恢复/结果窗口，Previous=nil；Agent 退出等待在途 handlers 后才关 DB。CLI 复用唯一 config reader，只取 socket，不增加 binary/config/API 参数。[连续自治 #1805](../PM10/workers/node-traffic-autonomy.md)已由同一RunAgent owner接通traffic周期：原Apply与采集/当前限制串行，当前完整source/Core/API/maps严格配对，重启只经当前限制受控重建建立新窗口，退出排空owner及handlers后关DB。原 #1805 只交 N01-F03 的 traffic 子链；[证书 #2127](../PM12/workers/node-certificate-autonomy.md)现已在同 RunAgent 注册 cert.policy.apply/issue/renew，并持有立即及24小时检查、作业取消/排空和同 owner 候选提交。策略/ACME state 留 Node，canonical AgentConfig 不改；该任务已由 PM 独立正常 Issue/DNS-01、TLS 消费、中心离线共享 renew、Agent state 重启和中心纯读真实回读证明；staging 与未观察生产自然 due 的边界留原任务。cleanup、其余配置重载/CLI及长任务日志不由本题补交；health基础沿#1813，独立snapshot health与Controller writer见上方#2056接缝。入口、DTO与独立核心证据见 [PM08 当前合同](../PM08/README.md#生产入口与-pm07-消费)。旧binary leaf仍只处理xnode-agent；#1813内部管理组合已增加核digest后的xnode自身安装。N00-F06升级与Agent重启目标仍保留，未借首次安装交付。

N00-F03 指定 Xray binary/config 服务绑定见 [PR #1194](https://github.com/wcyws/xui/pull/1194)、[#1188](https://github.com/wcyws/xui/issues/1188)。`install.NewUnitInstaller().BindXrayService(binary, configPath)` 默认写 `/etc/systemd/system/xray.service`，reload 后核对加载来源；仅绑定不启停。PM08 [PR #1190](https://github.com/wcyws/xui/pull/1190) 已合并为 `399c001d1cacc83930c39baa39ba37945d7bad5f`：生产 `NewRuntimeStatusProvider` 注入 installer，`StartConfiguredCore` 实际消费绑定，再 start 并核对进程。该接通不表示完整 Apply、业务 ready、PM10 限制或运行 revision 写入已完成。

[#2184 DD私有包plan](../PM14/workers/dd-reinstall.md)直接消费薄export `install.RenderXrayUnit(binary, configPath)`，纯生成沿原模板、转义及绝对路径校验，无写盘/systemd副作用；原Bind行为保持。本次已取得所有权的 `bootstrap-managed` 组合仅对实际生成的Agent/Xray两unit显式0644，官方archive/chroot已核两unit与归属摘要；不扩共享UnitInstaller、全局umask、旧init/已有安装或启停语义。发行仍由PM执行；当前DD同v0.1.6六资产的真实最终系统、匹配管理/Restore首次B0及原B新增已有独立PM证明，取唯一DD合同。纯renderer/模式检查与这些运行证明分别记录，不能据局部检查宣称完整DD交付。

公共 unary 在 #1779 兼容保留 handler 的有效 JSON response，即使同时返回 error，也运输原 data 与安全 CommandError，ok=false；nil response 失败仍无 data，成功/version/panic/registry 行为保持。`runtime.status` 失败时原 handler 的有效 JSON null 也保留；调用方按 ok/error 判整体成功，不能只看 data。健康查询区分已观察组件unhealthy与无法执行：inactive Core返回ok=true/core_healthy=false，查询执行/取消/协议失败保partial+error。Bootstrap必须同时验证DB/Core健康，不能以查询成功冒管理成功。

领域 tracking [#21](https://github.com/wcyws/xui/issues/21)。[#1388](https://github.com/wcyws/xui/issues/1388) / [PR #1389](https://github.com/wcyws/xui/pull/1389) 完成 N01-F01 的 `xnode snapshot --json` CLI 子片，合同与固定验证见 [snapshot CLI task](workers/n01-f01-snapshot-cli.md)，协调 [#1387](https://github.com/wcyws/xui/issues/1387)。CLI 从既有 LoadAgentConfig 取得 IPCSocketPath，向真实 Unix 服务发送 command.xui/v1 请求，stdout 原样保留完整 CommandResponse NDJSON；只解析公共 envelope，不解码或重编码五源 data。ok=true 的内部 Unavailable、空值与分段错误保持；ok=false、配置/连接/读写/协议失败非零并诊断 stderr。成功不表示 ready，不计整项 N01-F01 或其5点完成。

PM 在集成固定 `b4cd491e84e8be6a5556a5a2201d6eea616b09ec` 独立运行 `go test -mod=readonly -count=1 -timeout=90s -v ./cmd/xnode`：16项顶层 PASS、0 SKIP、3.581s，Go1.25.0。真实 Unix→ServeCommands/registry→F08/F07、同库 migration/Meta node.id、running/CounterRepo、本地 PEM 安装→reader→collector 及缺 PEM 的独立成功段保留通过；精确大整数原字节和静态 binary/chroot 中固定配置、错误退出也通过。测试装配不是生产 RunAgent，没有创建宿主配置或替代 daemon。PM10/PM12 DTO、旧/解绑累计及逐行时间、LastResult.Time、五源非原子边界保持；无本片未完成债。

本轮正式 Worker `WORKER-PM01-1433` / thread `01a0d2c2-de83-78d2-9e7e-f2856fcbed34` 在 assigned detached `/work/xui/.worktrees/worker-pm01-1433-snapshot-agent` 以 actual Sol/high、danger-full-access/never、自有 capi 环境及 sudo 交付初版 `534c7563` 和一行测试返修 `b45c5982`；最终 turn `01a0d2cb-3aa1-7a20-abfd-59060f15ac1d` 自然 completed/error=null、工作树干净，PM 已按最终 head 验收并在 role-mailbox 接受交付。原 thread 的归档与独立树回收在产品 PR 合并后核对，并由 #21 保存最终回执。先前 CLI 子片 Worker `01a0bf9c-74f7-7d91-846b-5965b97877ac` 的归档和唯一旧产品分支 `codex/pm01-n01-f01-snapshot-cli` 收口证据仍见 #21；不恢复旧 Role。

本轮 integrating PM `PM01-1433` / thread `01a0d2be-2ea6-7430-8b34-41cef544c75a`，assigned `/work/xui/.worktrees/pm01-1433-snapshot-agent`，actual Sol/max、danger-full-access/never，capi 自有环境及 sudo 已核；领域 ownership 属于 PM01，Role/PR/分支状态以 live tracking 为准。先前 CLI 子片 integrating PM `01a0bf99-78de-77b1-9eb5-2d31bf8bab2f` 已随该片收口；历史文档清理 [#1311](https://github.com/wcyws/xui/issues/1311)/[#1312](https://github.com/wcyws/xui/pull/1312) 的原证据见 [复查记录](DOC_REVIEW_1311.md)，不作为当前派遣。

## 接口与任务证据

[固定提交证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM01/workers)仅用于按需核对原始实现与 PR 来源；当前领域任务导航如下。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [n00-f01-init-node-contract](workers/n00-f01-init-node-contract.md)
  - [n01-f02-load-agent-config](workers/n01-f02-load-agent-config.md)
  - [n01-f04-agent-health](workers/n01-f04-agent-health.md)
  - [n02-f01-listen-unix-socket](workers/n02-f01-listen-unix-socket.md)
  - [n02-f02-register-command](workers/n02-f02-register-command.md)
  - [n02-f03-handle-command](workers/n02-f03-handle-command.md)
  - [n02-f04-validate-command-version](workers/n02-f04-validate-command-version.md)
  - [n02-f06-recover-command-panic](workers/n02-f06-recover-command-panic.md)
  - [n02-f07-handle-agent-health](workers/n02-f07-handle-agent-health.md)
  - [n03-f01-open-state-db](workers/n03-f01-open-state-db.md)
  - [n03-f01-root-portable-test](workers/n03-f01-root-portable-test.md)
  - [n03-f02-migrate-state-db](workers/n03-f02-migrate-state-db.md)
  - [n03-f03-with-state-tx](workers/n03-f03-with-state-tx.md)
  - [n03-f04-get-meta](workers/n03-f04-get-meta.md)
  - [n03-f05-set-meta](workers/n03-f05-set-meta.md)
  - [node-install-foundation](workers/node-install-foundation.md)
  - [n00-f03-xray-service-1188](workers/n00-f03-xray-service-1188.md)
  - [n00-f03-agent-config-only-unit](workers/n00-f03-agent-config-only-unit.md)
  - [n01-f01-serve-agent-ipc](workers/n01-f01-serve-agent-ipc.md)
  - [n01-f01-production-snapshot-agent](workers/n01-f01-production-snapshot-agent.md)
  - [n01-f01-snapshot-cli](workers/n01-f01-snapshot-cli.md)
  - [n03-f02-slot-migration-composition](workers/n03-f02-slot-migration-composition.md)
  - [n03-f02-traffic-migration-composition](workers/n03-f02-traffic-migration-composition.md)
  - [n03-f02-v5-consumer-assertions](workers/n03-f02-v5-consumer-assertions.md)
  - [node-artifact-build](workers/node-artifact-build.md)

## 单运行状态 migration 交接（#1182）

PM08 已在 [PR #1184](https://github.com/wcyws/xui/pull/1184) 通过原 `migrations/node/slots.Definitions()` 追加 v6 单运行状态迁移，沿现有 MigrateStateDB 注册、排序和逐 migration 事务。已发布 v1-v5 身份/内容保持；PM01 的 migrate_test.go 同步最新版本/表断言。仅必要测试例外，不转移 runner ownership；精确合同与升级/回滚证据见 [PM08 唯一任务](../PM08/workers/running-state-1182.md)、[tracking #21](https://github.com/wcyws/xui/issues/21)。其他 node state/流量/策略数据必须保留。
