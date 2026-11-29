# PM03 — SSH Transport & Node Bootstrap

- 建议波次：Wave 2
- 范围规模：20 个 Function ID / 65 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap。

## 边界

**负责：**
- `internal/controller/sshtransport`
- `internal/controller/bootstrap`
- `internal/controller/httpapi/bootstrap`（规划路径，当前尚未创建）

**不负责：**
- 节点业务对象建模
- Xray 配置编译
- 系统运维与 DD

## 输入与交付

**主要输入：**
- PM00 task/result contracts
- PM01 node package/layout contract
- PM02 credential/auth contract

**主要交付：**
- 实现 SSH/SFTP transport、连接池、远端原子操作和一键 Node Bootstrap。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **SSH 连接、执行与 SFTP** — C05-F01, C05-F02, C05-F03, C05-F04, C05-F05, C05-F06, C05-F07, C05-F08, C05-F09, C05-F10
2. **Bootstrap 计划与阶段** — C07-F01, C07-F02, C07-F03, C07-F04, C07-F05, C07-F06, C07-F07, C07-F08, C07-F09
3. **Bootstrap REST adapter** — C02-F15

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 1 | C02-F15 |
| C05 | 10 | C05-F01, C05-F02, C05-F03, C05-F04, C05-F05, C05-F06, C05-F07, C05-F08, C05-F09, C05-F10 |
| C07 | 9 | C07-F01, C07-F02, C07-F03, C07-F04, C07-F05, C07-F06, C07-F07, C07-F08, C07-F09 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task/result contracts
- PM01 node package/layout contract
- PM02 credential/auth contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## PM02/PM03 起步配合

- PM02 提供 `CredentialRef` / `AuthMaterial`，PM03 不读取 Controller Repository 细节。
- PM03 提供 `Dial/Run/Ping` interface，PM02 的连接测试直接消费。
- 两个 PM 按各自 Repository/transport 边界协作；并发和 Session 安排统一按 [DELIVERY](../../core/DELIVERY.md#全局并发规则)执行。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Bootstrap 安装结果 | `XTLS/Xray-install` | 观察目录、systemd 和安装幂等；SSH transport 自行实现 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- [#2165 已有Node Core安装](../PM07/workers/normal-core-update.md#httptasknode-安装)复用原authenticated/trust C05-F04 Run（stdin及完整分离stdout/stderr回包，非实时RunStream sink）与一次Task Dispatcher，private frozen plan经stdin交本题 `xnode core install --json`；native架构在Node自下载固定官方archive、执行前校验。安装不更新CLI/Agent、不Stop/Save/Push；旧command不支持与反馈/receipt失配按真实阶段失败/partial/unknown保留。正常Node须先有本题正常release脚本构建的CLI/Agent；PM用该正式产物独立核真实stdin/SSH exit0与原Task生产链，旧端unsupported和unknown不重放边界保持。

- Bootstrap二进制由节点自行下载并校验，按已决 `amd64`/`arm64` 产物选择；PM01提供构建产物，PM03通过远程命令执行节点侧下载/校验，不将SFTP上传改为Bootstrap主流程。 [#2184当前最小下载前提](workers/bootstrap-managed-node.md#3-可信资产与正式发行次序)在原环境/安装冲突/staging检查后、第一固定资产下载前检查curl与默认HTTPS CA库，两者齐备零APT，任一缺失仅一次Debian apt-get update/install curl ca-certificates；stderr保存包管理输出，已知失败原download阶段单安全receipt停止，未知与不重放/HTTPS-digest边界保持。PM14 integrating沿唯一PR2186维护本次下载接缝与证明，永久owner PM03不变。

- Bootstrap只完成节点接管和运行基础，配置由中心保存并经 PM07显式 Push；SSH/SFTP是传输，不反向把节点手工配置合并回中心。 已管 .20／官方 1.14.6 到管理 .21 从固定 .32 显式受理独立更新，沿原可信下载、同一 SSH 配对、节点实际组件与在役 Core 核验；管理专用目标不参与初始化。 [已管节点更新步骤](../PM07/workers/sing-box-2271.md#已管-1146-节点的线上额度接收)
- 断连要保留真实执行结果或未知状态；上层用 PM09读取实际运行配置标识核对，不能把传输成功当应用成功，也不自动重放危险操作。
- 首次 SSH 接入自动记录 host-key；key/endpoint 变化后的 re-accept 必须经 UI 确认；普通工具、连接实现和生命周期细节由 PM在已知合同内收敛。

## 当前能力任务 #1813

唯一[Bootstrap可信固定发行与真实管理闭环](workers/bootstrap-managed-node.md)，[Issue #1813](https://github.com/wcyws/xui/issues/1813)、[产品PR #1814](https://github.com/wcyws/xui/pull/1814)、tracking #269。已有Node/SSH经HTTP Task，节点从固定PUBLIC `wcyws/xui-releases`精确版本自下载并验digest，以同源canonical配置/原身份和新counter安装启动Core/Agent，fresh health/snapshot通过后Task才成功。源码保持私有；源码H与公开metadata R分别冻结，发行说明与证明见唯一任务。

PM已在隔离Debian12 amd64真实systemd验证公共[v0.1.2正式发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.2)的真实HTTP→下载→安装→managed终态，以及之后显式Draft/Client/Binding/A/B→原Push applied接续。两架构编译/选asset，实跑仅amd64。首次管理不生成业务Draft/A/B或revision、不Push，缺source仍unavailable；既有未知安装不覆盖，安全停止态同plan重试保原counter，启动后未知不重放。正式Worker及产品merge/资源生命周期精确状态取Issue终包，不以构建或202推定完成。

权限纠偏已由[#1815](workers/bootstrap-cli-mode.md)/PR1816补齐：[v0.1.3正式发行](https://github.com/wcyws/xui-releases/releases/tag/v0.1.3)在同次真实HTTP/systemd验收中逐项断言CLI/Agent/Core0755、配置0600及managed终态。仅新建CLI显式chmod，原Push证明复用。v0.1.2在umask077下CLI0700及PM合并后才发现权限遗漏的事实保留；旧版本资产不变，未增加已有安装修权限能力。

[#2184 DD](../PM14/workers/dd-reinstall.md)已接私有两固定Core版本plan与原Task内联ExecutePlan；原安装Core在精确unknown时，经原锁内fresh归属/代际/配置确认后只完成未执行的Agent管理尾段，不重放Core启动、不改旧unknown。纯renderer与自有两unit0644边界见[本合同](workers/bootstrap-managed-node.md#2-初始输入与唯一来源采用现-compiler-的空业务-typed-输入)，该版公共 Bootstrap 的 Xray 入口限 26.7.28；当前固定可用配对见下。DD采用同[v0.1.6正式发行六资产](https://github.com/wcyws/xui-releases/releases/tag/v0.1.6)，Hccb31c88/Rf155ad28；正常最终系统、匹配管理和Restore首次B0已有PM独立证明，完整证据与发行/合并/生命周期记录只取DD任务，不由managed单项推完整交付。

正常 sing-box Bootstrap 显式提供 1.14.4／Node v0.1.7-pm07.13、1.14.5／Node v0.1.7-pm07.16 和 1.14.6／Node bootstrap-v0.1.7-pm07.20。三个配对复用同一可信固定发行、原 Task、节点自下载和 systemd 管理安装；.4 历史明确失败重试沿原冻结输入。 [#2307 实机与固定发行](../PM07/workers/sing-box-cold-bootstrap-2307.md) · [1.14.6 固定包实测](../PM07/workers/sing-box-2271.md#固定-31-的-sing-box-1146-冷初始化)

## 当前状态

2026-10-03核对实际源码与独立验收；下列边界按当前接口和消费者记实，具体生命周期取原任务终包。

- [长期 tracking #269](https://github.com/wcyws/xui/issues/269)；文档整理已随 [PR #1304](https://github.com/wcyws/xui/pull/1304) 合并，逐文件证据见下方 DOCUMENT_REPAIR_1303。当前指派取[STATUS](../../core/STATUS.md#当前协调与工作方式)和消息箱；旧文档批次不构成停派要求。
- C05-F01/F03 已交付 authenticated Dial 与 per-node eviction/Close；C05-F02 连接池已被 Run、RunStream、Upload、Download 实际消费。Controller 将 Run 接入 Node SSH 测试与内核列表 HTTP，将 CloseConnection 接入 Node 更新；不能再称 pool 无生产 consumer。连接池借用及发布已核同DB Node/trust snapshot，逐Node generation拒绝失效后的late dial。显式测试先invalidate，确认复用uncached观察并在CAS提交后失效；见 [PM02 Node管理任务](../PM02/workers/node-onboarding.md)。同ID认证保存后的 [#2003来源与接线](../PM02/workers/credential-invalidation.md#唯一结果与行为合同)复用该唯一manager/C05-F03：全部精确关联Node逐一失效，后续正常Run经原ResolveAuth读新持久认证；不改pool实现、host trust或其他Node，close失败不回池，已借出命令/unknown边界保持。Controller退出先解除该实际绑定再关manager。[#2026](../PM13/workers/node-reboot.md)复用该manager的原认证/已记录host-key信任，RunStream恰一次标准reboot后精确CloseConnection失效旧generation，原Run只读boot/SystemInfo有界恢复；close detached socket报错不回池，也不是重启失败/成功证明。没有重trust、第二命令或Ping平台；完整健康检查/失效重连目标尚未实现，C05-F08…F10仍待实现。
- C07-F02 已经消费 Run；C07-F04/F06 已经消费 RunStream，分别执行环境探测、目录创建和状态初始化。#990/#993 已合并，对应 Function Issue 已关闭。C07-F09与Bootstrap HTTP已由#1813接现单Dispatcher；恢复只分类本kind旧任务unknown，不重放。流式sink不表示Task实时日志已接通。 [#2035](../PM13/workers/system-upgrade.md)复用原认证/trust的RunStream执行前后只读dpkg、一次固定两模式apt及可选needrestart kernel probe，升级实时双流沿原sink/Feedback；缺退出仍null，不把CommandResult零值作0、不重连重放，pool/Close/SSH生命周期未扩展。 [#2044有限网络调优](../PM13/workers/network-tuning.md#worker交付与pm独立亲验)与[#2046明确组件清理](../PM13/workers/provider-cleanup.md)复用同manager/原认证-trust的Run/RunStream：调优定向三个键与marked自有file，清理Run只读实际OS/准确unit与包归属/传播/APT计划及after，RunStream一次标准stop和remove/临时actual V3范围hook。真实工具双流、ExitError非0与缺exit/null分别交各producer/原Feedback，不把零值作0、不自动重连重放。stop后与remove后分别真实观察，包已拥有且移走unit的实际消失不冒SSH失败；真正不可确认保partial/unknown。原pool/Close/SSH取消排空生命周期不扩展，无Node IPC/第二执行平台，调优旧证明按其版本复用，清理独立证明取唯一task。
- 通用 SFTP Upload/Download 已交付。现行 catalog 已删除 C07-F03→Upload 的旧边；Bootstrap 的 xnode、Agent、Xray 二进制目标是节点自下载并在执行前校验。旧init仍可接收节点本地产物；#1813正式组合经SSH令Node自下载四资产中本机架构的CLI/Agent及官方Core，先验digest再执行，不以路径参数替代校验。
- [Node完整恢复 #2139](../PM14/workers/node-recovery.md)直接消费同一认证pool的Run/RunStream/Upload/Download。完整包WAN上传仅原copy点调用固定`pkg/sftp v1.13.11`有界并发原语，保context/cause/错误阶段/Close和原池；Bytes是真实读取量，错误时可读满，只有copy与远端Close均成功才成功。原Task/包关联、断连只读核对及同Node目标信任更新保持；不另SFTP栈、重试或升级依赖，不把管理基础的初始化零累计直接当恢复。
- Agent unit保持canonical无参数ExecStart；#1813新组合把同次Core/API传入PM01 writer，并用root及After/Wants Core完成首次实际启动。旧C07-F06/公开init缺新增输入时保持旧状态/安装合同，不冒完整管理成功；版本fallback与原counter保留。
- C07-F02 当前五命令识别 Debian 12/13、内核、架构、systemd 与 UID；磁盘/内存/端口仍是 catalog 有效目标而未实现。识别 arm/386 不意味着允许发布或安装；P0 仅 amd64/arm64，下载前拒绝其他架构的责任仍在节点部署链。

本批逐文件范围、验证与精确交接见 [DOCUMENT_REPAIR_1303](DOCUMENT_REPAIR_1303.md)。普通领域产品缺口保留在本页与对应 task，不以删除目标掩盖实现差距。

## 接口与任务证据

全部本地任务说明由此进入。正文保存有效接口与原版本验证证据；后续开发仍从唯一启动链 fresh 核对，不恢复旧分支/派遣指令。

| Function | 技术说明 |
|---|---|
| C05-F01 | [SSH Dial](workers/C05-F01-SSH-DIAL-184.md) |
| C05-F02 | [Authenticated pool](workers/C05-F02-CONNECTION-POOL.md) |
| C05-F03 | [CloseConnection](workers/C05-F03-CLOSE-CONNECTION-270.md) |
| C05-F04 | [Run](workers/C05-F04-RUN.md) |
| C05-F05 | [RunStream](workers/C05-F05-RUN-STREAM.md) |
| C05-F06 | [Upload](workers/C05-F06-UPLOAD.md) |
| C05-F07 | [Download](workers/C05-F07-DOWNLOAD.md) |
| C07-F02 | [ProbeBootstrapEnvironment](workers/C07-F02-PROBE-BOOTSTRAP-ENVIRONMENT.md) |
| C07-F04 | [InstallNodeLayout](workers/C07-F04-INSTALL-NODE-LAYOUT.md) |
| C07-F06 | [InitializeNodeState](workers/C07-F06-INITIALIZE-NODE-STATE.md) |
