# XUI 当前状态

- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

本文件只保存当前工作锁、阶段、真实 blocker、下一步和仍会立即消费的能力摘要。Function 的完整完成
记录由 PM current、Issue/PR 和 Git 历史保存，不在这里重复。

## 当前工作锁

- 2026-09-09 用户再次指出 Supervisor 在阶段汇报后自动停顿，已触发正式换届：当前 Supervisor 冻结新增
  调度，等待既有 Reviewer 返回后归档。该 fresh Reviewer 从 `c9d11999083339653eb2829c1c2708c3c2129dc3`
  比较 544 Functions / 654 edges / 1605 points，结论为
  `STOP_NO_UNIQUE_DISPATCHABLE_FUNCTION_AFTER_C02_F11`。最高价值前沿是 Task-list Web production adoption，
  但 catalog 没有承接 C02-F76 的 PM16 consumer Function；C29-F01/C29-F10 已收口且不得冒充复用，Web Task
  模型与后端九字段 wire 也未冻结映射。继任 Supervisor 必须 fresh 接管后处理这一精确产品/ownership 裁决，
  不从旧候选直接派发；用户无需再次发送“继续”。Zcode 四类执行态均为空，5 个 Reserve 均未触发。
- 2026-09-09 新 Supervisor `01a0837f-e403-7bd1-a26b-f66ad36cf9f3` 已从 clean detached
  `dbed49483b1b5fcf5dcd3757fa83c751a7505dad` 完成 fresh gate 并归档前任；无 PM/Worker 在途。新的隔离合规
  Reviewer `01a08383-c93a-78d2-8c1a-53b6bd9e995a` 从同一 fresh main 全局比较 544 Functions / 654 edges /
  1605 points 后已归档。结论为 STOP：没有其他同时满足依赖闭合、合同冻结、真实 adoption 与无冲突的唯一
  leaf；最高价值前沿 PM02 `C02-F11 HandleUpdateNode(w,r)` 的全部 provider 已实现且无 live claimant。用户
  随后确认显式 JSON `null` 必须拒绝，并要求字段名先核对其他项目、尤其 Xray/sing-box，禁止自行编造。主源
  核验确认代理配置与节点 SSH 管理不是同一语义，因此 PATCH 已冻结为 `alias`、`host`、`ssh_port`、
  `credential_id`，与 XUI Node read wire、前端 DTO、持久层和 UpdateNode patch 一致；完整合同与证据见
  [`PRODUCT.md`](PRODUCT.md#node-修改合同) 和
  [`NODE_UPDATE_FIELD_RESEARCH.md`](NODE_UPDATE_FIELD_RESEARCH.md)。PM02 随后通过 Issue #1131、PR #1132
  交付 C02-F11：production `PATCH /api/v1/nodes/{id}` 已按 presence DTO 接通 C03-F02、真实 SQLite 与条件
  SSH connection cleanup；final head `48feecf6b0ce180ec0d29c2b9a27193d29ceee3d` 合并为
  `d7ce0ca13dd9bef7bd7375e513e13acea26a268c`，PM current closeout 为
  `9fe9b6eaf5bed17839dcee17ebfc7e42b6a4b28f`。Issue、唯一 Worker、分支与 worktree 均已收口；下一 Function
  必须从 fresh main 全局比较。Zcode fresh 执行态四类队列均为空，5 个 Reserve 均不匹配本链。
- 2026-09-06 Supervisor 换届已完成，连续主线调度已恢复。C27-F01、C17-F03、C25-F04、C02-F50 与
  C29-F13 均已收口；PM13 重复 tracking #1075 已关闭，README 与 live tracking 统一使用 #1076。下一项仍须
  每轮 fresh 核验 Role/GitHub/code/catalog/Zcode 并全局排重，不从本段直接派发。
- 2026-09-07 Supervisor 换届与 C28-F04 主线已收口。继任 Supervisor 从 clean
  `7fbe0a70d3e02574bec88b8e0e5670998d444fa5` 完成 fresh gate 并归档前任；PM09 随后通过 PR #1115 交付
  `C28-F04 GetRecentTasks(limit)`：复用 C06-F09 的默认倒序完整 Task 结果，成功时按 caller 已校验的正
  `limit` 截取，provider 同时返回 items/error 时保持 items、exact error 与 cause。Issue #1114 已关闭，
  PM/Worker、分支和 worktree 生命周期已收口。C28-F01 仍缺可信 persisted Snapshot provider，不能借该
  Task seam 改写 readiness-only Summary 合同。随后 fresh Reviewer 从 `51b6128335375b313dee9cc648aad5cb2e62802a`
  比较 543 个 active Function、653 条 edge 及 live Role/GitHub/code/Zcode，确认当前没有可签发的唯一下一
  Function：catalog 与代码均没有承担 C28-F04 HTTP/UI adoption 的 consumer Function。用户于 2026-09-08
  裁决由 PM00 通用 Task-list API 承接，Dashboard 复用该接口，不新增 PM09 dashboard recent-tasks endpoint，
  也不扩大 C28-F01/C02-F58 readiness-only Summary。catalog PR #1119 随后分配 C02-F76，PM00 已通过
  PR #1121 交付通用 `GET /api/v1/tasks?limit=N`：`limit` 必填且须为正整数，非法输入返回 HTTP 400 且不调用
  provider；成功路径完整保留 Task 顺序、九字段与 opaque payload，仅在 HTTP wire 映射 `success` 为
  `succeeded`，production chain 已闭合至 C28-F04 → C06-F09 → C01-F34 → SQLite。Issue #1120、唯一
  Worker、分支和 worktree 生命周期均已收口；下一项仍须从 fresh main 全局比较后选择。
- 用户已于 2026-09-01 明确发送“继续”并解除换届期间的暂停；恢复产品调度时先创建 fresh Reviewer
  全局排重，不从上一轮候选直接派发。除 current 已明确的用户裁决点和停点外，当前及后续继任 Supervisor
  均自动继续，无需用户重复确认。
- PM00 C01-F27 `TaskRepo.Create(ctx, task)`、C01-F28 `TaskRepo.Get(ctx, taskID)`、C01-F29
  `TaskRepo.UpdateStatus(ctx, taskID, status, phase, progress)` 与 C06-F01 `CreateTask(kind,nodeID,payload)` 已
  分别由 PR #1061、#1065、#1069、#1063 合入；对应 Issue #1060、#1064、#1068、#1062 已关闭，分支与
  Role lifecycle 已收口。Controller 现具备真实持久化 queued Task 的创建、读取和 caller-supplied 状态更新
  leaves；C06-F04 尚未实现，catalog `success` 与 web `succeeded` 的 cross-surface drift 必须在真实 Task API
  接入前收敛。C06-F02 已交付 caller-owned process-local handler registry，重复 kind 明确失败
  且保留原 handler；C06-F03 已在其上闭合单次 `Get → running → handler → success/failed` 执行与持久化，
  handler 失败保留原 cause；C06-F10 已通过 C01-F28 提供完整持久 Task 的只读 service seam。C02-F56 已将
  该 seam 接入 production `GET /api/v1/tasks/{id}`：返回完整九字段 Task 与 opaque payload，只在 HTTP wire
  DTO 映射 `success` 为 `succeeded`，并由真实 repository/reader composition 与 router 提供用户可达路径。
  C01-F34 已由 PR #1110 交付 Task repository list：按 bounded node/kind/status 过滤，完整保留九字段、nullable
  NodeID 与 opaque payload，并按用户裁决的“最后更新时间”使用 `updated_at DESC, id DESC`。C06-F09 已由
  PR #1112 交付其只读 service seam，完整保留 provider 顺序、结果和同时存在的 error identity。C28-F04 已在
  该 seam 上提供 recent truncation，C02-F76 已将其接入通用 Task-list HTTP API；Dashboard UI 与
  events/log/artifact/cancel/retry/scheduler 仍未实现。
  公共文档责任与 Zcode 核验流程已由 commit `bf56baf` 收敛，PM00 历次 task
  evidence 与 tracking #17 已完成最终态整理；下一 Function 仍须每轮 fresh 核验 Role/GitHub/Zcode、catalog、
  依赖与代码调用边后选择。
- 正式 Role、Session、用户、worktree 和 Active 状态是动态事实，接管与每次调度前必须 fresh 查询；本页不保存可漂移的 Session 清单。
- C25-F01 `GetSystemInfo(nodeID)` 已交付真实 Debian 节点系统信息读侧：通过 C05-F04 `Run` 按固定顺序读取
  OS ID/version、kernel、architecture、package name/version 与 systemd service unit/load/active/sub；任一
  必需命令、解析或取消失败返回零结果和保留 phase/cause 的 typed error，不使用 partial、retry、fallback、
  cache 或 Snapshot 第二数据源。C25-F04 已通过同一 Run provider 交付 Debian 12/13 可用内核读侧，C02-F50
  已将其接入 production `GET /api/v1/nodes/{id}/system/kernels`，C29-F13 已在 production `/system` 提供
  persisted Node 选择、只读刷新与内核列表展示；安装、升级、重启和其他 system operations 仍未实现。
- C16 Sockopt provider 链已交付 normalization、validation 与 typed renderer；C05-F02 已交付最小
  authenticated connection pool，C05-F04 已在其上交付非交互式远程命令执行，C05-F05 已交付实时分流
  输出，C03-F06 已通过 Run 接通 persisted Node/Credential/host-key 的真实 SSH 测试链，C07-F02 已成为 Run
  的 Bootstrap caller，C02-F13 已把 C03-F06 接入真实 HTTP route/composition，C07-F04 已成为 RunStream 的
  首个真实上层 caller，C07-F06 已通过 RunStream 接入真实 `xnode init --json` provider；C03-F05 已接入
  persisted Node list provider，C02-F08 已把该列表接入生产 HTTP route/composition，C29-F02 已把真实列表
  接入 production SPA 的 Nodes 页面；N00-F03 已生成无 CLI 参数的 config-only agent systemd unit。
  其下游是否 Active、Ready 或已收口仍只认 fresh Issue/PR/Role/代码与 owning PM current，不从本页恢复
  动态结论。
- 实现只在 assigned worktree；共享树仅作 fresh 只读核验。PM 可按职责检查/回收自己的 Worker worktree，Supervisor 只查高层 metadata；具体边界见 `DELIVERY.md`。

## 当前 blocker 与下一步

- 2026-09-08 用户补齐 Node 修改合同后，replacement fresh Reviewer 从
  `61aa31d2a154362021c074f929d099d1e9834a38` 全局比较并唯一推荐 PM02 `C03-F02 UpdateNode(nodeID, patch)`。
  PM02 已通过 PR #1126 交付 public NodeUpdater seam：空 patch invalid；固定 Get → presence merge → Update；仅
  Host/SSHPort/CredentialID 实际变化时在持久化成功后清理一次旧 pooled SSH，Alias-only/显式同值不清理；
  Get/Update 失败保留 exact error，close 失败仍返回已持久化 Node 与 nil error，并记录不泄密 warning。
  真实 SQLite close/reopen persistence 已验证；本 Function 不包含 HTTP，未来 C02-F11 必须区分 JSON 字段缺失
  与显式 null。Issue #1125、唯一 Worker、分支和 worktree 生命周期均已收口。2026-09-09 Reviewer 对
  C02-F11 的后续判断因越界读取 memory 失去派发资格；继任 Supervisor 须从 clean current 重新完成 fresh
  全局比较，并先确认上述 wire 合同是否确为唯一 blocker。
- C01-F03 `BackupControllerDB(dest)` 已交付打开中 WAL-mode Controller SQLite 的一致性 Online Backup：
  snapshot 包含 current migrations 与已提交 WAL-only 业务行，备份后的源写入不进入目标；既有目标保持不变，
  调用创建后失败的 partial artifact 会清理，源 DB 始终由 caller 持有。它已成为 PM14 C27-F01 的唯一 DB
  provider。C27-F01 已交付内部 backup Artifact service：每次创建唯一临时输出并恰好调用一次 C01-F03，
  返回可读 SQLite snapshot 的 path、稳定下载文件名与 media type；失败返回零 Artifact、保留 cause 并清理
  本次临时目录。artifact registry、Task、HTTP 与 UI consumer 尚未实现，下一次恢复仍须由 fresh Reviewer
  与全部 leaf 比较，不从本页直接预派。
- SSH host-key、最小连接池、非交互命令执行、实时分流输出与首个 Bootstrap consumer 已收口：`C05-F02 GetConnection`
  只把通过按 Node 持久 `HostKeyProvider` 验证的 authenticated connection 纳入 pool；`C05-F04 Run` 在共享
  连接上为每次调用创建独立 session；`C05-F05 RunStream` 复用同一 pool 和独立 session，通过 typed
  `stdout|stderr` sink 串行实时送达并返回完整分离结果；`C07-F02 ProbeBootstrapEnvironment` 通过 Run 按
  固定顺序完成五项只读探测并产出 PM01 `EnvironmentReport`；`C07-F04 InstallNodeLayout` 通过 RunStream 用
  一条幂等命令创建 PM01 current 的七项 XUI layout，并原样转发 typed 输出；`C07-F06 InitializeNodeState`
  通过 RunStream 调用 `/usr/local/bin/xnode init --json`，校验完整 JSON 结果与期望 NodeID，接入 N00-F01
  state DB/meta provider。N00-F03 生成的 `xnode-agent.service` 现只执行无参数 Agent binary，`xnode init`
  不再接受 `--uds-socket`；Agent socket 等配置只来自 `/etc/xui/agent/config.json`，无 CLI fallback。现有
  `xnode init` 同时执行 detect/layout/state/agent/unit/daemon-reload，这是既有 provider 副作用，不代表
  C07-F05 或 C07-F09 已完成。C07-F09 现已有 C07-F02/C07-F04/C07-F06 三个真实 provider，
  但仍缺 C07-F01/F03/F05/F07/F08 与真实 C06-F01 Task provider；C07-F05 还缺跨 PM 的 Xray/cert unit/timer、
  初始 Slot 和 Snapshot verification 合同，并须明确其与 C07-F06 现有 `xnode init` unit 副作用的唯一责任边界。
  因此一键 Bootstrap 用户链仍未闭环。下一次 fresh Reviewer 必须在上述 provider/合同恢复后全局比较唯一
  ready leaf，不得从本页预选。keepalive、retry/
  backoff、health、dead-connection eviction、concurrent-miss coalescing 与 output limits 仍未冻结，不得顺带
  发明。
- `C03-F06 TestNodeSSH` 已通过窄 Run seam 消费 C05-F04：对 exact non-empty NodeID 依次执行 `true`、
  `uname`、读取 `/etc/os-release`，在 persisted Node/Credential/host-key 与 authenticated connection 上验证
  DNS/connect/auth/command 阶段并保留底层 cause；`C02-F13 HandleTestNodeSSH` 已将其接入生产
  `POST /api/v1/nodes/{id}/test-ssh`，以安全 typed envelope 返回四阶段与文本结果，production composition
  使用真实 Node/Credential/Auth/HostKey/ConnectionManager/Run providers，并在 Controller shutdown 关闭连接池。
  catalog 当前把 C04-F04/C05-F01 泛列为 C03-F06 direct callees，实际 direct provider 是 C05-F04，其余为
  transitive；同时 C02-F13 仍泛列无业务 body 的 C02-F02 decoder。两项均为非阻断漂移，只在获授权 catalog
  文档集成时整理，不混入产品 PR。C05-F06 `Upload` 已在同一 authenticated pool 上交付真实 SFTP exact-path
  上传，返回 bytes/duration/rate；失败保留 partial bytes 与 `SSH_UPLOAD` phase/cause，取消不关闭 pooled SSH。
  最新产品裁决已否定 Controller 为 Bootstrap 上传节点二进制，因此它不再是旧 C07-F03 语义的 provider；
  仍可供其他明确文件传输 consumer 使用。C05-F07 `Download` 已在同一 pool 上交付真实 SFTP exact-path
  下载，保持 remote/local/copy/cancel/remote-close 的 `SSH_DOWNLOAD` phase、partial local bytes 与 pooled
  connection；它与 C05-F04 已闭合 PM14 C27-F03 的直接 provider，C27-F03 尚未实现。上传和下载均不得
  顺带发明 transfer retry、mkdir、atomic rename、output 或 fallback 合同。
- `C03-F05 ListNodes` 已通过窄 repository seam 恰好调用一次 C01-F10，返回只含七个持久字段的 PM02
  `[]NodeSummary`，保持 ID 升序、非 nil 空列表与原始 error/cancel；不伪造 online、health、latency、region、
  Xray version 或 Snapshot 数据。`C02-F08 HandleListNodes` 已将其接入生产 `GET /api/v1/nodes`，统一
  envelope 的 data 只含相同七个持久字段，并保持 ID 顺序与非 nil 空数组；production composition 使用真实
  SQLite repository。`C29-F02 NodesPage` 已沿
  `C01-F10 → C03-F05 → C02-F08 → restApiClient.listNodes → useNodes → NodesPage` 完成 bounded production
  consumer：同源请求只取并展示七个持久字段，保持 provider 顺序与所有持久行，不推导或展示
  Snapshot/health/online/offline。catalog 的 DecodeJSON/body/filter/Snapshot 描述及缺少 C01-F36 edge 与
  current 代码不一致；该非阻断漂移只在获授权 catalog 文档集成时整理，不混入产品 PR。C28-F01/C28-F02
  仍缺真实 Snapshot provider；下一次 fresh Reviewer 必须与全部 ready leaf 一起比较，不因 UI 看似简单而预选。
- C09-F11 `GetClient` 已通过窄 service seam 恰好调用一次 C01-F12，完整返回 persisted `GlobalClient`，
  原样透传 provider error/cancel，并只记录 opaque `client_id` 的 `CLIENT_GET` debug event；C02-F27 已将其
  接入生产 `GET /api/v1/clients/{id}`，读取 exact path ID、保持 provider/writer error，并通过统一 envelope
  返回完整八字段 `GlobalClient`。
- C13-F06 已交付 typed VLESS relay outbound：单一 landing endpoint、对应 RelayLink 的系统内部 service
  UUID、RAW、REALITY 与 FinalMask；builder 先真实调用 C13-F12，不复用 GlobalClient/ClientRef/email，
  失败保持 zero output typed no-leak error，成功保持确定性、输入不变且不 alias typed seams。C11-F04 现已
  获得全部 catalog direct callee implementation，但尚未实现或启动。完整范围见
  [`PRODUCT.md`](PRODUCT.md#中转入口身份与内部凭据)。
- C11-F04 的剩余缺口是技术 seam/ownership 收敛，不是用户裁决：现有 `ir.NodeIR` 仍只承载旧 resolved
  形状，而 inbound/outbound builders 各自返回 typed IR；C12-F09 又只接受普通 `GlobalClient`，不能承载
  landing inbound 的内部 relay service identity。PM05 负责唯一 NodeIR aggregate/build seam 和 fingerprint
  输入，PM11 提供 RelayLink/internal credential resolution，PM17 只消费；不得把 service identity 塞进
  `GlobalClient`。完成这一 bounded provider/consumer 对齐前不启动 C11-F04。
- C15-F03 已交付 side-filtered typed TLS renderer；`allowInsecure` 行为按
  [`PRODUCT.md`](PRODUCT.md#tls-allowinsecure-与-pinned-xray-映射) 的 pinned version mapping 执行。C12-F09/F10
  已为共享 inbound carrier 补齐并保真复制 typed Sockopt/FinalMask/XMUX；C17-F02 `CompileInbounds` 已由 PR
  #1074 交付 ordered VLESS/Hysteria2 final inbound JSON，组合 C14 transport、C15 security/VLESS encryption
  与 C16 Sockopt/FinalMask/XMUX renderers，失败返回 nil output 和带 `inbound_id` 的 typed error。C17-F03 已
  交付七类 P0 outbound final JSON，保留顺序与真实 Encryption/Flow、Sockopt/XMUX/Mux carriers，并通过 pinned
  Xray config-test；C17-F01 仍等待完整 NodeIR 和其他 compiler callees。C23-F09 等待 C17-F01，N05-F01 再等待
  C23-F09 → N08-F04 → N03-F23/N03-F24 的真实链路。
- N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。PR #1036 已交付真实 Unix socket
  多连接 `ServeCommands(ctx, listener, registry)` accept→dispatch 循环、取消清理和单连接失败隔离；它与现有
  Listener、registry、AgentHealth handler、单连接 dispatch 仍不能代替缺失的 `cmd/xnode-agent`
  composition/startup 和用户可达 Agent IPC。
- PM12 N09-F06 已由 PR #1032 交付 `ReloadXrayAfterRenew(ctx)`：一次调用 PM08 N04-F04
  `RestartActive(ctx)`、忽略非必要 RuntimeStatus，并原样透传 provider 错误；它不读写证书文件，也尚未接入
  N09-F03、N09-F04 或 Agent composition，因此只关闭证书续签链的一个真实 adapter 前置。
- N04-F02 `StartSlot` 缺 CoreSlot 到 systemd environment/symlink 的 exact mapping、启动失败恢复旧 Active
  Slot 的原子边界与 rollback 合同；N02-F09 outer deployment caller 也未实现。
- `active_function_ownership.csv` 的 C16-F04 `called_by_or_actor` 仍泛写 `Xray compiler`；active edge 与代码
  的直接事实是 `C16-F01 → C16-F04`。它不阻断当前产品主链，下一次 C16/C17 catalog 文档集成时由获授权的
  Reviewer 按 PM06 领域事实整理，不混入其他 PM 产品 PR。
- 最新 Reviewer 已收敛旧 C07-F03 应保留 Function ID、改为节点侧
  `AcquireVerifiedBootstrapArtifacts(plan)`，通过 C05-F04 在 Node shell 运行下载/校验脚本，不再调用
  C05-F06 Upload。用户已裁决 P0 支持 Linux `amd64` 与 `arm64`，并由节点脚本用 `uname -m` 自动识别、选择
  对应 asset；平台判断不再是卡点。Xray 官方 release 已有精确 tag/arch asset 与 SHA-256 校验路径；XUI
  已由 PR #1028 提供版本化 Linux `amd64`/`arm64` `xnode` 产物和双项 `SHA256SUMS` 的 bounded build seam；
  完整 Release 仍缺真实 `cmd/xnode-agent` 入口、agent 产物及 release workflow，不能假装节点已可下载。
  这些属于待实现的技术 provider，不是产品未决。下一位 fresh Reviewer 应全局排重后选择其唯一可交付
  前置，再接完整 release 与 C07-F03 节点下载/校验链。详见
  [`PRODUCT.md`](PRODUCT.md#节点自下载与执行前校验)。旧建议和本页 Function 名称都不是跨轮授权。

## 当前能力摘要

- Controller：真实 SQLite、打开中 WAL-mode DB 一致性备份、Repository、按 Node 持久 SSH host-key trust provider、最小 authenticated SSH
  connection pool、用户可达的持久 Node 列表 API 与 production Nodes 页面、非交互远程命令执行、用户可达的 persisted Node SSH
  测试 API、真实 SFTP exact-path 上传/下载、实时 stdout/stderr 分流、真实 Debian 节点系统信息读侧、Bootstrap environment probe 与远程 XUI layout 安装、通过
  `xnode init --json` 的远程 Node state 初始化、
  HTTP/API/SPA、HTTP/HTTPS lifecycle、compile-time embedded SPA 和 production binary smoke；一键 Bootstrap
  编排尚未闭环。
- Node：state DB/meta、Bundle inspect/validation/extraction、基础 IPC leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；可重复生成带版本的 Linux `amd64`/`arm64` `xnode` 产物及双项
  SHA-256 manifest，但尚无 `xnode-agent` command、完整 Release、Agent runtime 或 deployment 主链。
- active catalog：544 Functions / 1605 points；保守完成 132/544 Functions、355/1605 points。
- Zcode 已启用且异步：Codex 主线不等待；动态队列只 fresh 查询。

## 维护规则

更新状态时先删除已经不再消费的流水和重复描述，再写当前变化。已落实且仍需追溯的详细证据留在 PM、
Issue/PR、Git 或必要 archive；完全作废且无追溯价值的内容直接删除。具体责任见
[`DELIVERY.md`](DELIVERY.md#文档责任)。
