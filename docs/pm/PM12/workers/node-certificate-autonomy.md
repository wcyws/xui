# #2127 正常中心入口与 Node 业务证书自治

## 目标、职责与执行顺序

合同 v1.2，2026-10-20；保留 v1.1 按 Supervisor `sup2127-freeze-1885-v1` 冻结的公开入口与首次安装行为，本次补已获授权的外部资源和直接复用源码要求。产品 [#2127](https://github.com/wcyws/xui/issues/2127)，领域 [#1030](https://github.com/wcyws/xui/issues/1030)，周期 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6267200157)。本页是本能力唯一产品合同；Supervisor 的实现授权为 `/work/xui/.local/supervisor-certificate-autonomy-20261019/pm-assignment.md`，初始 SHA256 `ef5de55d6d24a269f5ae88ec59b400c59a759fbe1cfe538924f5c9f0a79a3001`。`sup2127-catalog1908-c06-f03` 的精确 catalog 补授权版本为 `8da779cb7e98704e06b269d376ee33d9f88ed510228ebd5901fabe077501211a`；本次 `sup2127-user-input20261020-resume` 对应当前授权 SHA256 `a61e00f376facbf9401b25cabff3ae8bf3a9cc40edbf3784c9929c950c883fc3`，初始冻结副本保留原事实。Reviewer [#2126](https://github.com/wcyws/xui/issues/2126#issuecomment-6267637541)及[精化验收](https://github.com/wcyws/xui/issues/2126#issuecomment-6267737672)提供来源，不是第二个实现合同或审批层。

唯一 integrating PM `PM12-2127`，直接上级稳定 `SUPERVISOR`；唯一正式 Worker `WORKER-PM12-2127` 直属 PM。PM assigned `/work/xui/.worktrees/pm12-node-certificate-autonomy-2127`，唯一产品分支 `codex/pm12-node-certificate-autonomy-2127`，源基线 `10a327be772a4b51889450cb68c428f504767615`。Worker assigned `/work/xui/.worktrees/worker-pm12-node-certificate-autonomy-2127`，从本合同提交 detached 启动并返回提交；同一结果只用本 Issue/分支/PR，不创建辅助 agent 或逐 Function 派工。

PM 使用 `gpt-6.1-sol/max`；Worker 初始选择 `gpt-6.1-sol/xhigh`：连续 owner 的短提交、外部 ACME 作业取消、文件恢复及当前限制须一起判断，采用允许升档，范围不扩大。两者 root 自有 HOME=`/root`、CODEX_HOME=`/root/.codex`，never/full；真实启动与取版回执落各自本任务 `.local` 和原消息箱。Role/权限/模型/并发/完成责任只取 [DELIVERY](../../../core/DELIVERY.md)。

1. Worker 沿下节启动链核真实环境、非空 turn/config/权限、detached/HEAD/允许路径及 cwd 过滤持久可见性，写本人 `worker-ready.json` 后普通 status 报 PM；缺项如实列出。共享调研目录与 Reference 只读。
2. **先完成最不确定接缝**：把候选提交接入实际唯一 owner，证明 DNS 作业等待期间原 tick/到期仍推进，活跃证书文件在停止窗口安装，实际重建继续当前限制；再以原 TLS Save/Compile/显式 Push 验证首次 consumer。外部授权未到可用真实本地 PEM 只证明安装/owner/Core 接缝，明确不证明 ACME 或公开信任。首个真实集成证据 checkpoint 给 PM 后继续，不等待批准。
3. 在同一结果中贯通正常页面、同库仓储/codec、Task/SSH、CLI/IPC、ACME、持久策略/每日检查、真实结果回读和退出。每完成可验证功能小步提交，同步任务事实；普通实现选择自主解决，反证原位修订本合同。
4. Worker 随完整结果交固定提交、实际路径、下文可运行材料/真实输出/限制，更新“Worker 执行材料”段，delivered 后自然 final。PM 独立审 spec/diff/provider/consumer 和材料输入断言，使用派前自选输入亲跑，返修仍交原未验收 Worker。
5. PM 完成唯一 PR 产品与 current/catalog 合并、原 Issue/tracking、Worker 验收/归档待办及必要资源交清后才向 Supervisor delivered。中间提交、安装、Ready PR 或开发完成均不等于整个目标交付。

本 Role 要求：功能优先、最短完整链；读取完整适用 spec，按版本复用已验成果；普通技术/检查点不构成审批。业务代码/fallback 删除仍须沿 Worker→PM→Supervisor 说明作用/原因/影响并取得用户授权。#2119/#2121/#2124 与 accepted 不重验/唤醒；#2121 expected7/log8 migration 复合失败及被覆盖的 pre-fix Worker executable 缺项保持原事实。#2124 原件仅按 `/work/xui/.local/inbound-delete/2124/PATH_MAP.md` 引用，不复制归档。

## 必读合同与真实 provider/consumer

从 assigned [docs/README](../../../README.md) 唯一链进入，完整读 USER_REQUIREMENTS、DELIVERY 适用正文及本页；做 Git/Role 动作前读取 GITHUB、WORKFLOW 对应章节。本文不能替代以下正文：

- PRODUCT：产品定义、P0、私钥/中心策略、保存与应用、两层限制、清零、Core、canonical AgentConfig、Node usage、不可违反边界；CONFIG_FIELDS 的 TLS/证书与计量；ARCHITECTURE 的总体框架、Node 组织、单一生成路径、注册与运行限制、依赖方向。
- PM12 current 及 [F05](N09-F05.md)、[F06](N09-F06.md)、[F07](N09-F07.md)；PM10 current 和 [连续 owner 输入输出/生命周期](../../PM10/workers/node-traffic-autonomy.md#完整输入输出与连续生命周期)；PM08 current 全部应用/恢复/公共结果语义及 [Restore API](../../PM08/workers/n07-f04-recovery-1672.md#冻结-api-与数据流)。旧任务的模型/派遣/停派不是 current 指令。
- PM00 Task/单 Dispatcher/退出，PM01 Agent/CLI/UDS，PM09 五段与安全扩展 parser，PM16 原 TLS 控件/Node detail，PM17 保存/冻结及 PM07 原显式 Push 的本题完整接缝；PM02 [DeleteUnused](../../PM02/workers/unused-node-delete.md#完整产品行为) 的同事务占用判定。
- 按下方 IDs 读取 active CSV/MD 完整条目和实际直接调用边。源代码先取 `internal/node/agent/{run,traffic_runtime,node_cycle}.go`、cert F05/F07、deploy Restore/Install、现 Task service/composition/SSH、CLI/IPC、原 TLS fields/typed Save/Compiler/Push，再按直接依赖展开。源图是合同，必须核真实注册及 caller。

已交边界：F05 验证本地 PEM/key/域名，产本次备份/替换材料并写同库 `cert.installations`；文件对与 SQLite 非跨介质原子，成功只表安装及记录。F07 只读真实 PEM DNSNames/NotAfter 与最近持久 **install** LastResult，错误及无记录合同不变。F07 已由 RunAgent→N10-F05→snapshot→SSH/parser→Node detail 消费，不能重复派“Agent 证书读侧”。旧 F06 仅 RestartActive leaf，保留它，完整受限恢复由本能力接入 owner 实现。

生产链为 Certificates→本域 REST/service/repository；Issue→原 Task/单 Dispatcher/共享认证 SSH→xnode→UDS/RunAgent→本地 ACME 候选→同一 owner/F05/当前限制重建；原 TLS 控件→typed Draft Save→同次 CompileFrozen/IR/Compiler→显式 Push/Apply 消费固定文件；独立真实证书操作结果→snapshot 安全扩展/parser→Certificates 正常读侧。永久领域 owner 不变。

## 中心保存、动作与安全投影

正常 `/certificates` 提供显式 Node、CF provider 创建/安全列表、hostname、证书 profile 保存/列表，Issue、手动 Renew、状态读取及原 Xray/TLS 工作区导航。保存仅持久化中心输入，重开从同 DB/key 读取；默认不选择真实域名、wildcard、CA 或生产账号。

新增 REST 请求字段在本域冻结如下，保持原 common envelope/DecodeJSON 的 unknown-field 处理，不增加别名：

| 原规划入口 | 请求与结果 |
|---|---|
| `POST /api/v1/cloudflare/providers` | `name, zone_id, token` 三个 required 非空 string；id 由本域生成。保存前用现 SecretCodec 加密 token；safe view 只返回 id/name/zone_id/has_token/时间，不能返回 token/密文/Payload。 |
| `GET /api/v1/cloudflare/providers` | 纯读安全列表；非 nil 空列表表示无配置，不执行 CF 请求。 |
| `POST /api/v1/hostnames` | required `node_id, provider_id, fqdn`；校验实际 Node/provider 和明确 hostname 关系。无 address/proxied 默认或 A/AAAA 操作。安全实体含 id/三个输入/时间。 |
| `GET /api/v1/hostnames` | 可用明确 `node_id`/`provider_id` filter；filter 必须实际生效，不保留被忽略的空 seam 冒充过滤。 |
| `POST /api/v1/certificate-profiles` | required `name, hostname_id, ca_directory, certificate_path, private_key_path`，optional `account_email`。Node/provider 从真实 hostname 关系取得并回读；显式 DNS-01，本轮不增加其他 mode。CA 为明确 ACME directory URL；路径为 Node 上固定绝对且互异文件路径。optional email 缺/null 代表未指定，不编造账号。 |
| `GET /api/v1/certificate-profiles` | 纯读安全列表，可按实际 `node_id` filter；返回策略及时间，不含 token/key。 |
| `POST /api/v1/nodes/{id}/certificates/issue` | required `profile_id`；核精确 profile→hostname→provider→Node 归属，冻结本次输入。返回原安全 queued Task，执行中先 policy apply、收到后才 issue。 |
| `POST /api/v1/nodes/{id}/certificates/renew` | required `profile_id`；显式管理员操作固定 force=true，不接受方便别名或隐式全部 profile。返回原 Task。 |
| `GET /api/v1/nodes/{id}/certificates` | 经原 SSH snapshot/parser 读真实 Node 事实并与中心策略安全关联，分别表达未取得/已保存/Node 已收/操作/安装/加载限制/各时间。GET 不签发、补策略、安装或重建。 |

required 字段缺/null/类型错误及无效值沿 common/domain invalid 失败；unknown-only 不变成有效输入。仓储保原参数 SQL、重复不覆盖、UTC 和错误 cause；读取按明确 ID 顺序，内部实体不直接作为公开 secret view。service 使用实际 Node/hostname/provider 关系，不从名称、列表首项或旧 opaque JSON 猜关联。新增 Node 引用使用 typed 持久列，与原 DeleteUnused **同事务**检查；不级联删除或清除策略。实际 SQL/索引/有限错误码由 Worker 依本域现行风格实现并在本页记录。

同一 caller DB/SecretCodec/NodeRepo/TaskRepo/registry/runner/Dispatcher/SSH manager 装配，不开第二库、pool 或 Dispatcher。Task kind 冻结为 `certificate.issue`、`certificate.renew`；C21-F06 和 Node `cert.policy.apply` 仅是 Issue 的内部策略接收步骤，不增加独立公开 REST、UI动作或独立policy Task。破坏性执行输入只存在本进程私有 admission，持久 Task payload 仅本域安全结果。九字段原样，通用页面继续视 kind/payload 为 opaque；本页可解释上述两 kind 的安全 DTO。token 不进入 Task、HTTP 返回、异常文案或日志；ACME 原始输出不直接转发公共日志。

Controller 一次启动 Dispatcher 前分类本域旧 queued/running 为 interrupted/unknown，保已记录事实，不从 payload 重建授权或重放。退出沿原 cancel→Dispatcher/在途 SSH 排空→共享资源关闭→caller DB 关闭。运输或回包丢失表示未知，不表示 Node 未执行；后续显式纯读事实核对，不自动重发。

## Node 策略、ACME 与每日检查

CLI 冻结为 `xnode cert policy apply --json`、`xnode cert issue --json`、`xnode cert renew --json`，JSON stdin 通过 canonical AgentConfig 的 socket 进入原 command envelope。policy 命令为 `cert.policy.apply`，payload 包含明确 profile_id/node_id/hostname/provider_id/zone_id/token/ca_directory/optional account_email/固定路径；issue 为 `cert.issue` 且只接 `profile_id`；renew 为 `cert.renew` 且接 `profile_id, force:true`。manual renew 不给 due-only 模式或隐式全部，内部 `RenewCertificates(now, profileID, force)` 给每日检查使用。复用 common response/原帧/失败 data 与非零退出语义，不修改 canonical AgentConfig。

Node 验目标身份，收到策略后原子持久 root-only policy/token 与自治安排；失败不报收到。证书根目录由 canonical StateDBPath 的父目录派生为 `certificates/`，目录0700/策略0600，每 profile 独立 ACME home/state/candidate；private key/account/domain state留 Node，不上传中心。重复策略不能解除 runtime blocked、重放 Issue 或清 ACME state；同 profile 固定路径与 F05 既有路径关联保持一致。普通路径/目录及本域私有 DTO 细节可据源码调整，影响外部请求时先原位改合同并同步精确版本。

采用 acme.sh 固定 `181425b3c8373ca23c0664948b97edf5ed84e9c5`。InstallACMEClient 只准备固定 client/dns_cf；可按已核原始脚本 hash下载，不执行裸安装 cron/auto-upgrade。每 profile 用明确 server、DNS-01/token/zone、独立 account/domain state；Node 本地生成业务 key/CSR。新候选只写 profile 私有工作区，不给 acme.sh 有效 TLS 目标路径/reloadcmd/deploy hook。固定 dns_cf 的 token+ZoneID 会写 domain conf，须维持 root-only 及 profile/provider隔离。CA/DNS失败保真实 code/phase/退出事实，不更换有效文件。

Agent 生命周期内立即检查一次已收策略，随后实际24小时 cadence每日检查；timer/作业由 RunAgent 持有，policy与ACME state跨Agent重启恢复。内部显式 now 用于 due/skip 判定；真实 `Le_NextRenewTime`/实际 ACME状态决定 due，手动指定 force 另列。未安装/未签发 profile、缺真实状态与 not-due 分开，skip不是一次签发成功。acme.sh not-due仍可能补安装/reload，候选隔离使它不能绕过 owner。执行共享真实 renew 路径，明确记录 trigger=manual/daily；不因“中心离线”依赖中心补发，Node仍需CA/DNS网络。

DNS传播/CA网络/候选生成在短 live 提交之外进行；每 profile 不并发生成互相覆盖的候选，同一 Agent 作业有有限超时和取消。取消停止并等待本次 shell/子进程，拒绝取消后的候选提交；RunAgent 关闭 DB 前取消排空证书作业、owner及handlers。profile/结果持久写有一个明确本域写者，不能从新 goroutine 无序覆盖 F05 单 key 或有效文件。

## 同 owner 安装、当前限制与恢复

提交回 `trafficRuntime.run` 的同一连续 owner，先按真实运行状态和实际路径消费区分首次安装与活跃更新。活跃更新/重建时重新读取当前策略/准确计数/时间、真实保留 source、实际 Core binding/API 与实际 TLS文件消费；缺source/配对/当前限制证据真实失败。不复用DNS前的Plan或旧boot收据，不建第二Core锁/watcher，保current A/最近B/本地expiry、cycle/lifetime/raw与原immutable source，不以旧Bundle额度授权。

无活动Core，或首次固定文件尚未被正在运行Core消费时，由真实运行/路径事实确认后，owner可直接调F05安装，结果为installed/unloaded；这条安装分支不要求已有confirmed source或运行收据，避免先签发与随后TLS Push循环依赖。运行/路径事实未知仍保持未知，不能借缺source重建全部用户。管理员随后在已有 TLS 控件明确输入同一路径，经原 Save→Compile→显式 Push加载。此动作不修改 Draft、Profile resolver、Bundle或自动 Push，不把安装当加载。

活跃 TLS 文件更新要在同一 owner中安排实际 Stop/零PID→F05安装→PM08受控当前限制重建/完整F05 的窗口，防止Core热读两次rename中间对。保原用户 `oneTimeLoading/ocspStapling` 和0600 key，复用 managed root Core 部署。只有本次实际重建/当前施限完成才形成新窗口；cert动作不延续原Push的confirmable成功、不能把旧unknown Push改applied。具体最短调用组织由Worker按现 `pairedSource/checkWindow/rebuild/recoveryWindow`及Restore/Install原语实现；旧F06 restart leaf与F05/F07 API不变。

失败保留本次安装材料、文件替换/持久化/运行/限制各事实和原cause。按本次 F05 Recovery恢复真实旧文件/原mode，再按**当前**限制做必要受控恢复；没有旧目标则如实表达，不能造旧安装。恢复成功仍是本次操作失败；恢复失败或未知保真实partial/unknown。沿现bounded recovery/blocked规则，timer、cert重试和重复策略不能解除blocked或每tick重启；只对新证据足够的独立原Push使用既有解除条件。F05最近install记录不改造为renewal成功或跨文件/SQLite原子回滚保证。

## 持久结果与读侧

PM12在Node本域持久安全独立操作结果，至少包含 profile/node、policy收到时间、本次 operation/trigger/start/end/outcome、ACME退出/skip/失败phase、安装事实、是否请求加载、本次source/revision/boot关联、实际施限/恢复结果与观察时间。仅记录真实发生步骤；缺结果/null/unknown保持。公开错误只有限安全码/phase，不输出token、业务key、认证JSON或ACME原始输出。结果类型与实际wire在Worker实现时补“Worker执行材料”，与API_COMMANDS同步。

原 `certificates` 五段之一仍为F07 DTO/语义；新增独立可缺 `certificate_autonomy` snapshot段，采用既有value/duration_ns/error形状与安全parser/observation view。不能用NotAfter、PID、旧success或install时间补造续签/加载事实，不能把历史receipt当当前在线/已施限保证。缺新段明确未取得，错误不污染原五段/health/confirmation/cycle/online。正常Certificates页面区分中心保存、Node收到、最近真实操作、文件当前事实、当次加载/限制与源/观察/中心接收/读取时间。

## 精确写范围与单写者

Worker只改以下本能力必要文件；新增文件名在下面冻结，相关测试为同名 `_test.go`/`.test.ts(x)`及点名既有测试。需要其他文件先给PM实际反证，PM在本授权内原位调整，不另建leaf。F05/F07生产文件和旧F06 leaf只读。

```text
internal/controller/certificates/{types.go,service.go,tasks.go,status.go}
internal/controller/store/cloudflare/repository.go
internal/controller/store/certificates/repository.go
migrations/controller/certificates/migrations.go
internal/controller/httpapi/certificates/handlers.go
internal/controller/app/{controller.go,migrations.go,start_controller.go}
internal/controller/httpapi/router.go
internal/controller/store/nodes/{delete_unused.go,delete_unused_test.go}
internal/node/cert/{acme.go,policy.go,renewal.go,renewal_state.go,restore_files.go}
internal/node/ipc/certificates/handlers.go
internal/node/agent/{run.go,traffic_runtime.go,certificates.go,certificates_owner.go}
internal/node/metrics/node_snapshot.go
internal/node/ipc/telemetry/snapshot_handler.go
internal/controller/telemetry/{parse_node_snapshot.go,observation_view.go}
internal/controller/nodes/get.go
cmd/xnode/{version.go,cert.go}
web/src/{App.tsx,pages/index.ts,pages/CertificatesPage.tsx}
web/src/features/certificates/{CertificatesManager.tsx,types.ts}
web/src/api/{ApiClient.ts,types.ts,restApiClient.ts,unavailableApiClient.ts,mockApiClient.ts}
tools/certificate-autonomy-proof/{README.md,proof.py,browser.mjs,node-proof.sh}
docs/pm/PM12/workers/node-certificate-autonomy.md (Worker仅维护执行材料/实际接口与来源，行为修订先报PM)
```

既有 co-located 测试只因新增能力补对应断言/fixture；新集成入口允许 `internal/node/agent/certificates_integration_test.go`、`internal/controller/app/certificates_integration_test.go`及 `cmd/xnode/cert_test.go`。测试名不构成扩大目录权限。若同域实际文件组织更短，可由PM精确改本名单。

新 Controller migration前向使用当前未占的3011/3012/3013分别创建provider/hostname/profile；合入前再核真实已用集合。保旧3008/task_logs、3009/node_proxy_probes、3010/node_traffic_history以及全部旧migration身份/SQL。Node策略/结果复用本域文件/现Meta，不修改Node schema/AgentConfig。

PM单写领域README和同PR current/catalog，Worker交精确变化/实际直接边。允许PM改：PM12 README、本页；PM00/01/02/08/09/10/16各README的本题接缝及PM02原unused-node-delete新引用；STATUS对应证书缺口/owner、ARCHITECTURE对应同owner/装配事实。PRODUCT/USER_REQUIREMENTS/DELIVERY/routes不改，PM07/17只引用。

Catalog仅核心 C01-F50/F51/F52/F54/F55/F56、C21-F01/F02/F05/F06/F07/F08/F09/F12/F13/F14、C02-F46/F47/F48/F65/F66/F67/F68/F69/F70、N09-F01/F02/F03/F04/F06、N02-F13/F14、C29-F12，以及实际共享 C00-F03/F04/F05、C01-F09、C02-F01、C03-F03、C22-F03、N01-F01/F03、N02-F03/F08、N07-F04、N10-F06。CSV与FUNCTION_CONTRACTS同步实际 responsibility/input/output/state_contract/calls/called_by_or_actor/debug_event/test/paths/active_worker_task；本域新增name可按签名细化，共享既有name不重命名。C06-F03 额外只允许 calls 增加 C21-F06/F07/F08、MD Calls 与三条 edge；对应同一 Service.HandleTask 的 policy/issue/renew 分支，不画 enqueue→policy 的同步调用或虚构独立 Go 方法。其余 C06-F03 字段/原 calls 和产品不改。仅实际直接边，两端及active_call_edges一致；已交provider只因新增直接caller更新边，不改冻结合同。永久owner/module/points/kind/active_owned_paths不重分。API_COMMANDS仅本域REST/Node命令与真实扩展；module map仅事实/直接依赖；Reference manifest仅实际变化版本/采用说明。

共享冲突键：continuous Node owner；xray.service binary/config/API/boot；policy/固定文件对；当前限制/计数；Controller migration/codec/Task退出；Node引用；Web API；catalog直接边。Worker为产品单写者，PM同时只写自己索引/独立材料，交回后再集成；本页交替写。VM初始由PM仅只读preflight，正式写入由PM显式交Worker，独立验收前Worker交回；不并发操作同VM。共享调研目录只读，其他Role未提交diff/全聊天、治理memory/capi认证和保全资源不读写。

## Reference 与旧成果保全

两人各自实读所用固定源，记录commit/path/hash与采用拒绝，不复制Reviewer结论当本人阅读：

现成源码能直接采用则原样采用并最小适配，保留许可证与出处；不能以“参考过”代替复用。继续新增实现/修复前，先在本页给简明 `upstream commit/path → 当前文件/行为 → 原样复用、最小适配或必要新增理由` 对照，聚焦实际改动，不建第二合同或大台账。固定 acme.sh/dns_cf 已是下载、核 hash 后直接运行的上游字节，不为形式重写；XUI 自有仓储/Task/registry/owner 接线是否有可直接复用实现，须按实际源码说明。必要业务删除仍沿原用户规则，不从复用偏好推导删除授权。

- acme.sh `181425b3c8373ca23c0664948b97edf5ed84e9c5`：`acme.sh` initpath/domain/account、issue/renew/skip/install；`dnsapi/dns_cf.sh`全文。共享只读 `/work/xui/reference_projects/acmesh-autonomy-20260912`。采用独立持久domain state/DNS-01/真实due与force；拒绝裸cron/auto-upgrade/reloadcmd。固定脚本SHA256 `b81542b4a05efa88638c727ff7185a44d996a3840c0e7d15b2200b8628301b51`，dns_cf `9628ee8238cb3f9cfa1b1a985c0e9593436a3e4f8a9d65a6f775b981be9e76c8`。
- Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`transport/internet/tls/config.go:96-139`及`infra/conf/transport_security.go:248-297`；采用真实热读/oneTimeLoading边界，原证书路径消费者不改。
- lego `30c97b159cd7c595b01fdddecec41507cc8f75e3` reader/writer作为文件与resource分别失败/实际PEM事实对照，不换ACME框架或引入PFX/扫描。

- X-Panel `2448d1bcbe2056e3014a6fef38ad095755fd1dd2`固定原件在共享调研目录，见 `reviewer-reference-xpanel-index.json`；实读`x-ui.sh:1406-1550`及TLS form。只采用显式域名→签发→固定路径可分步流程，拒绝打印key、自动wildcard/CA、chmod755和面板HTTPS自动重启。

本次源码复用核对如下。上游完整 pin 取上列；B 为原 XUI `97c40df84728976ff946b5170069e44c1802aa1f`。PM 已本人核当前 ACME 调用、固定 license hash 及八个原 Task/SSH/registry/F05/F07/Restore 文件的 B/当前 blob 相同；前次实际读过且 pin 未变的 Xray/lego/X-Panel 源按版复用。Worker 本人逐项源码材料为其 assigned `.local/certificate-autonomy-2127/frt-20261020/source-reuse-prep.md`，PM 核对原件为 PM assigned `.local/certificate-autonomy-2127/external-frt-20261020/pm-source-reuse-check.json`。

| 上游 commit/path | 当前文件/行为 | 复用或必要适配 |
|---|---|---|
| acme.sh `181425b3`：`acme.sh`、`dnsapi/dns_cf.sh` | `internal/node/cert/acme.go` 固定下载/hash/执行；key/CSR/ACME/DNS TXT 与本次 content 清理由原脚本完成 | 原样源码执行，没有 Go 重写协议。补同 pin `LICENSE.md`（SHA256 `3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986`）到既有下载表，保 GPLv3/出处，不改脚本。 |
| 同 pin `_initpath`、issue/renew/domain conf；lego `30c97b15` storage reader/writer | `cert/acme.go` 调脚本持久 account/domain state；`policy.go/renewal_state.go` 管本域收到/attempt/check | ACME state 直接交脚本；Node/profile 绑定与安全结果为必要 XUI 适配，私有 JSON 复用 F05 的 `stageFile`。lego 的逐文件 WriteFile/resource 不具有本题 Meta/owner/恢复合同，未复制。 |
| 同 pin renew/force/exit2；X-Panel `2448d1bc` 的 `x-ui.sh:1406-1550` | `cert/renewal.go` 与 `agent/run.go` | 真实续签仍是原 `--renew`；due/skip 分离、24h timer/进程组取消排空接现 Agent 生命周期。X-Panel 的安装/cron/面板重启不适合 Node 当前限制提交，没有照搬。 |
| B `controller/tasks/{dispatcher,registry}.go`、`controller/sshtransport/{manager,run}.go`、`node/ipc/common/command_registry.go` | `controller/certificates/tasks.go`、cert IPC/CLI | 直接调用原队列/SSH stdin/registry/UDS，只新增 policy→issue 顺序、私有冻结输入与安全结果适配；不再造平台。 |
| B `node/cert/{install_certificate_files,get_certificate_snapshot}.go`、`node/deploy/restore_confirmed_config.go`；Xray `5ca6f4b7` TLS hot-read/Build | `agent/certificates_owner.go`、原 traffic owner | 直接调用 F05/F07/Restore；必要桥接让活跃文件在停止窗口提交并按当前限制恢复。上游面板 restart 不含本合同，不改 loading flag 或另造 watcher/锁。 |
| 旧七 PR 固定 head/blob（下表）；B 原 DB/Tx/SecretCodec | `store/{cloudflare,certificates}`、本域迁移 | 旧参数 SQL/UTC/有序 Scan 最小适配 typed 关联、实际 filter 与新3011-3013；直接使用原 codec/事务。旧 payload 与占用版本不能直接沿用，未采用 #253 不删除。 |
| X-Panel `2448d1bc` 的 `web/html/form/tls_settings.html`；现 XUI React/ApiClient | `CertificatesManager.tsx`、原 TLS 工作区 | 直接用现组件/API；上游 Vue/Go-template 没有本题 Node/provider/profile/Task React consumer，必要新增本域薄 UI，TLS Save/Compile/Push 原样消费。X-Panel 仅流程对照，未复制代码。 |
| B snapshot wrapper/F07；Xray `5ca6f4b7` 正常可执行客户端 | 独立 `certificate_autonomy` 与外部 TLS 证明 | snapshot/SSH 原出口直接用，安全段为必要投影，不能暴露原 ACME secret conf。外部转发证明直接用该固定 Xray 客户端，不再新增 VLESS wire 实现；旧局部 proof helper/raw 保留。 |

本步没有发现上述固定源可原样替代 XUI 专用 Task/owner/安全 DTO 的实现，结论限这些已读源。复制到运行机时须给 acme.sh/dns_cf 随附同 pin GPLv3，给固定 Xray 可执行文件随附同 pin MPL2.0。只作对照的 lego/X-Panel 不虚称代码采用，不为形式重写现有正确复用。

旧七PR按当前需要适配参数SQL/不覆盖/UTC/列表成果，记录原PR/head/blob与差异，不整栈merge/cherry-pick。原固定heads依次：#247 `25207addea74b2e9267469999ea78d0bf4a46593`，#249 `2f71c6faa0c6fbd3a7e8ef851234e963aa724d2e`，#251 `c8c0ee0511f655f8e410e1bd80f41ea5149f1c15`，#253 `a6fc94b387f152d61519c6e5bfca8657c913bdeb`，#255 `66b90f51d75e975ea88af301ec7a2136f4e86b24`，#257 `0e662e29d531721d4a5ab72471665273cc07fc04`，#259 `683feba7adbab72ecbb5732fb44991419ac7ad10`。详细八文件blob见共享 `reviewer-old-stack-index.json`，Worker对实际采用文件核Git原字节并写承接表。

旧实体opaque Payload/空filter未证明typed关系或加密，旧3008/3009/3010冲突，必须按本合同适配。#253 UpdateHostname不在本轮：保留其PR/分支和唯一成果，不关闭/丢弃。旧七PR本轮均先保留，未来清理须证明唯一成果完整承接。C01-F53、C21-F03/F04/F10/F11（DNS A/AAAA/proxy/绑定向导）仍由后继PM12/PM16拥有；Relay、通用Profile resolver、ControllerHTTPS、Bootstrap重写和全局P0重选均不扩入。

## Worker材料、PM独立亲跑与完成证据

Worker提供 `tools/certificate-autonomy-proof/README.md` 与最小必要driver：正常生产build/Controller/SPA/原授权VM/官方Core，明确参数、前提、每步期望与实际raw路径，输出安全结果和限制。复用已有生产/浏览器入口，必要新材料仅上述proof工具和本人 `.local/certificate-autonomy-2127/`；不另造fake ACME实验室。材料能够分别运行不依赖DNS的owner接缝、正常页面保存重开和获授权后的完整外部链。Worker完整审材料source/input/assertion，并实际执行其能执行部分；未执行项保持真实缺项。

PM派工前独立输入封存于 assigned `.local/certificate-autonomy-2127/pm-independent-inputs.json`，SHA256 `7a411c845272544382697e7deb9d1c46109ea282c0a63adc7474cf73a2c4226d`：新PM DB/key/浏览器，Pine显示名，固定 `/var/lib/xui/certificate-proof/pm12-2127/pine/{fullchain.pem,key.pem}`，允许/拒绝/到期三个不同literal身份，原A=4194304/sum_in_out，后改A=0，独立TLS/API端口24437/18437及marker。这份派前封存记录形成时尚未取得域名授权，保留原输入和当时未执行项，不回写封存文件。2026-10-20 原用户链已授权唯一 hostname `frt.cc.cd`；当前外部亲验以 assigned `.local/certificate-autonomy-2127/external-frt-20261020/pm-independent-inputs-frt.json` 预选输入及执行前 addendum 为准，在同一 hostname 下使用独立 PM DB/key、Node StateDB、profile、身份、路径和端口，与 Worker 分时执行，不复制其 PASS。只走最小能力路径，不要求不同 hostname 或旧全矩阵/full12。

最小证据：

1. 正常Certificates明确Save→同DB/key新Controller与浏览器回读安全策略，Save零远端执行，token不在HTTP/Task/log，中心无业务key。
2. 正常Issue→原Task/认证SSH→真实CLI/UDS/Agent/acme.sh DNS-01/CA→F05；已有TLS控件Save/Compile/显式Push后，新真实TLS leaf指纹等于安装结果，允许用户新连接得到marker。只看PEM/PID/exit0不够。
3. DNS等待期间tick/到期继续，commit消费等待后最新限制。一组已知拒绝/expiry与NodeA耗尽，在证书更新受限重建后仍拒新业务，Agent/API可管理；准确cycle/lifetime/raw与source保留。
4. 中心停止后共享真实renew执行及安装/受限加载；Agent重启保policy/ACME state，中心回连读真实结果。manual force、公开now的due/skip和daily timer生命周期/实际接线分别取证。按Supervisor精化，不等数周自然到期；明确这些不是观察到生产墙钟证书自然due事件，force/改next-renew/fakeCA不充当该事件证据。
5. 一个必要真实安装/重建失败证明本次旧文件恢复、当前限制及原失败/partial。新路径取消/排空、同库重开及旧Task unknown不重放取必要证据，无故障穷举。

已有F05/F07/Apply/流量/TLS的未变产品按版复用，Worker交affected tests/build/真实接缝证据，PM只亲跑所需完整路径/关键转换；文档only后不重跑产品。

当前外部输入已取得并由 PM 实核：唯一 hostname `frt.cc.cd`、匹配 CF zone 及账户级 Bearer token 的实际认证/权限来自受限 `/work/xui/.local/user-resources/certificate-frt-20261020/authorization.json`，凭据仅按该入口引用读取，秘密不输出。原缺输入 blocked1911 及先前未执行记录保留为历史，不再构成当前执行 gate。未指定测试 CA 沿明确标准 ACME staging并标测试信任链；optional account_email 未指定，不编造账号或索要新增输入。新机 `154.36.144.141` 的已有 x-ui/443 服务必须保全，本能力使用独立 Agent/Core/端口；PM 与原 Worker 按明确逐机交权在同 hostname 下独立状态分时亲验。原 `10.1.2.22` 仍由 PM 单写保全，其入口为 [用户原记录](../../../archive/2026-10-12_USER_NODE_TEST_VM.md)及受限 `/work/xui/.local/user-resources/node-test-vm-20261012.json`。仅改本 hostname 所需 DNS-01 TXT，不改无关 DNS；Node egress/解析由本任务实核，不要求用户另备同类环境。

普通等待在原消息箱登记原Role/thread、具体依赖、解除条件/owner与下一动作后自然结束；事件先attention，held结束，事项完成才handle，验收后close。工具 `/work/xui/tools/role-mailbox/role-mailbox`，共享DB `/work/xui/.local/role-mailbox/state.sqlite3`，root socket `/root/.codex/app-server-control/app-server-control.sock`；创建结果未知只核原ID，不重建。原目标未完不得delivered/accept腾槽。

## Worker 执行材料

以下至“Worker 2026-10-20 真实外部链与资源交回材料”之前为 2026-10-19 本地阶段的执行历史，保留当时成果、失败及未执行项；当前授权和完整外部证明取本页相应正文。

Worker `01a1544c-f4ea-7870-a556-ce218f2a7789` / turn `01a1544c-f5b6-7571-baad-6f10ec5cd0e4`，实际 Sol/xhigh、never/full、root自有环境；精确启动、原detached97c40df8、已集成v1.1 a9c9735f、本人turn_context及cwd过滤持久列表在 assigned `.local/certificate-autonomy-2127/worker-ready.json`。global config默认Astra/high与本turn显式覆盖值分列。

首个接缝实现：`trafficRuntime.run` 接受已生成候选的短提交，真实运行/路径分类，活跃消费时Stop/零PID后F05安装，重读source/当前限制/准确counter并经原Restore重建，产生不confirmable的新窗口；失败使用本次F05备份恢复文件/原mode并有界恢复当前限制。原F05/F07/旧F06 API与产品文件未改。Node策略/作业与原CLI/UDS注册在同RunAgent，独立`certificate_autonomy`沿原wrapper组合；中心消费仍在实现。

2026-10-19首个真实集成证据：PM交清原VM单写者后，本地真实PEM `cedar.invalid` 经生产owner/F05首次安装为installed/unloaded；原正常Controller typed Draft Save→Compile→显式Push消费固定路径；随后新候选在同owner停止窗口安装/受限重建，真实TLS leaf SHA256 `ef07f55575551e7f7c4cef163416dd9f58c934c0fe409576f309ad36260f0115` 与当前安装PEM一致，允许身份新连接取得marker，B0身份无marker。活跃更新之后没有再Push。raw在本人`.local/certificate-autonomy-2127/{owner-active.json,tls-saved.json,tls-compiled.json,tls-push-task.json,tls-marker.json,current.pem}`；原VM保全/本次输入在`/var/lib/xui/certificate-proof/worker-2127/`。测试入口`TestCertificateOwnerVM`运行真实owner/原DB/官方Core，普通Agent由driver停止并在结束后启动，不引入并发owner；它不是ACME调用。

证明边界：使用本地自签PEM及明确的本次客户端信任，只证明owner/Core/TLS接缝，不证明DNS-01、CA签发或公开信任。首个marker准备遗漏显式Freedom loopback allow而失败，已仅通过原typed Save/Compile/Push修正fixture；之后新候选的指纹/正负连接独立重验通过。VM原磁盘满，标准`apt-get clean`清下载缓存后继续，原DB/config/unit和精确二进制已保全，未清旧Role证据。expiry/A耗尽、准确counter/source保全、必要真实失败恢复、正常Certificates/Task/SSH及外部自治全链仍在实现/待证，不能把本检查点当交付。

本人已读固定acme.sh initpath、issue本地key/CSR/DNS、renew/skip/install及dns_cf全文；同pin的lego writer/reader/PEM list、固定Xray TLS热读/Build、固定X-Panel显式DNS流程与TLS表单。采用Node本地state/候选隔离/真实文件事实，拒绝裸cron/upgrade/reloadcmd、默认wildcard/CA及key输出。固定head/blob/hash来源按上节共享索引核读，旧仓储原字节承接表随实际适配补齐，不预写采用。

PM首接缝审阅后的恢复修正：Node `result.json` 现在只保留三个有界事实 `last_attempt/current/last_check`，分别投影为安全 snapshot 的 `last_operation/current_operation/last_check`。due 判断先于实际 attempt；not-due/acme skip 不覆盖最近实际 issue/renew 的 commit/recovery；进程中断的 current 保留为 unknown，不重放旧作业。真实本地错误域名 PEM 经 F05 拒绝后，重开服务再作公开 now 的 not-due 检查仍能回读该失败及安装事实；此测试合成 domain 时间只验证状态分离，不冒充真实 CA due。证书 policy/result 恢复失败记录固定诊断并使本域 unavailable，原 Agent registry/五段 snapshot/health/独立 Apply 继续启动。对应 `TestDailySkipAndRestartPreserveRealFailedAttempt` 与 `TestCertificateRecoveryErrorKeepsOriginalAgentCommands` 通过；原持久 snapshot 启停检查通过。

中心/SPA 实装：同 caller DB/SecretCodec/TaskRepo/Dispatcher/SSH manager 注册本页九条 REST；三个 Save 是纯本地保存，Issue/renew 返回原九字段 Task（202），只有 `certificate.issue/renew` 两 kind。私有 admission 保存冻结 token，持久 payload 为 `{node_id,profile_id,outcome,phase,error_code?,policy,operation}`，中断分类为 failed/unknown 而不重建 admission。`policy` 仅收到 receipt，`operation` 为上述 Node 安全事实。`GET .../certificates` 返回 `{node_id,saved_profiles,installations,installation_error,autonomy,autonomy_error,received_at,read_at,error_code}`，其中 installations 保原 F07 DTO；读操作只执行原 snapshot。新增段失败/身份不配对只降级本段。

新 migration 为3011/create_dns_providers、3012/create_hostnames、3013/create_certificate_profiles；provider token 在原 codec 下加密，hostname 显式 Node/provider FK，profile 以 hostname/node 复合 FK 固定归属。DeleteUnused 在原事务增加 hostname/profile 两类占用。前向迁移/重开测试对应记录现在25条、最高3013，旧3008/3009/3010身份和SQL未变；这不是重验或改写 #2121 的原失败事实。

正常生产 build 与真实 SPA 已运行：`.local/certificate-autonomy-2127/{xpanel-controller,controller.db,controller-key}` 为同一 DB/key 入口，浏览器材料 `browser-evidence/` 及 `browser-evidence-second-controller/` 含三个保存响应、fresh-browser回读与截图。输入为明确的无授权 fixture token、`cedar.invalid`、明确标准 staging URL 与 Node 固定路径；没有发送 DNS/CA 请求。Save 只产生三个 POST保存请求，HTTP无token/密文，password field保存后清空；生产 Controller 重启后原 rows 仍在。实际 VM 新二进制 SHA 与原二进制保全见后续资源清单；真实 snapshot 有自治空列表及正常 health，不用dev marker猜源码。

旧成果承接（完整 head 取上节固定 heads，实际 Git 原字节与索引比对在本人 `old-adoption-blobs.json`）：

| 原PR | 实读采用 blob（repository 除注明外） | 当前适配/保全 |
|---|---|---|
| #247 | `d91e5fd930943af386d2b90f2db12c1c06491c6b`；types `9649817f3bf7643ebe9803a5e06b8364f80ed7a3`；migration `12aa72161246bd4c00cb57e2fd5cd70de3ae6106` | 参数 INSERT/不覆盖/UTC；改为 typed zone+加密token，不复用旧3008 |
| #249 | `e1901a81fd2a67d43ed634e86caeb91bfa8fe487` | 安全有序provider列表 |
| #251 | `d3309162cc3349610e56d9de0b031eb7918496ff`；types `24c14f437dad6608a8481fd871100836047ab82e`；migration `da1692baad9b602522a6349e399b6f9d70e3272c` | typed hostname→Node/provider关系，不复用旧3009 |
| #253 | `0a2c7c67008d5b5fcab2a87fe21cf5bb4feeefac` | UpdateHostname未承接；原PR/branch保留，不合入或清理 |
| #255 | `cdc4255dccb73592ef0760258b9835771a0b6dc0`；types `069a77f81e486625bee8b2ddf206a2add8f81a3e` | 有序hostname列表；实际应用node/provider filter |
| #257 | `c8d3595c2a0cad991d92de3585cf0d5c927f07a4`；types `e0c7fdc5b9ae37fe3942960d55b71e7d6f12b150`；migration `7e62a31da68661ef7e5c359855995fbde0481bc5` | typed profile/FK与明确CA/路径，不复用旧3010 |
| #259 | `986c72e03361930f57f37adf466ed7dc6d9fffa6`；types `b1890812c411d905d8588471a03254b6cd2f63e6` | 精确Node filter/有序profile列表，拒绝opaque Payload |

新增直接装配边供PM同步：BuildController→新CF/profile repository+certificates.Service→原codec/NodeRepo/TaskCreator/Dispatcher/SSH transport；router→certificate handlers→Service；StartController→本域RecoverInterrupted；Service.HandleTask→原transport.Run→正常CLI；status→原ReadNodeObservation→ParseNodeSnapshot；Node detail saved projection→独立自治段。没有独立 policy REST/Task 或第二Dispatcher，TLS Draft/Compile/Push源链未改。affected HTTP保存/重开/占用、前向迁移与router fixture、新段失败隔离测试及Web production build已通过；外部完整Issue/renew仍受原输入gate。

后续真实 VM 材料补齐（仍无外部授权）：中心停止期间，本地候选等待18秒跨过 Node 收到的明确 expiry；正常 owner tick 继续，之后提交使用当前限制。`owner-expiry-mapped.json` 的 source 前后 SHA相同，施限回执为 allow允许、B0/quota_exhausted拒绝、expiry/expired拒绝；新连接实际 marker 正负与叶指纹一致。原 fixture 曾漏掉既有统计来源ID，原collector真实报 node_reconcile（未改计数）；经原 Save/Compile/Push补留原scope映射后，raw tick为complete、原Node方向lifetime121373/120710及cycle242083保留，之后候选更新没有额外Push。保留原不充分材料，正式计数证据采用 `owner-expiry-mapped.json` 与其 `*-checked.json`。

`owner-persist-failure.json`：本次SQL触发器在两文件真实替换后使F05持久化失败；本次备份真实恢复旧字节/0644与0600，RuntimeRecovery按当前B0/expiry恢复complete，原操作仍失败，source与准确counter保留。`owner-a0.json`：候选等待后同owner收到A=0，更新重建的实际回执删除业务inbounds，三身份新连接均connect_refused，Agent DB/Core管理health正常；这时没有TLS leaf观测，材料不补造指纹。`owner-blocked.json`：另一次本次恢复施限失败留下partial/blocked；去掉故障后重复策略、后续tick及证书重试均不旁路，重试为owner_blocked且未开始F05。测试首次故障误碰owner启动tick，原失败 `owner-blocked-prebarrier.*` 保留；入口已先经owner读请求等真实初始tick结束，再只给本次恢复注入故障后通过，不把初始失败当产品通过。

真实正常命令材料：`policy-receipt.json`、`policy-reopened-snapshot.json` 为正常xnode policy apply→UDS→Agent持久收到并重启后立即daily skip；policy0600。中心 `task-policy-failed.json` 是正常Issue Task→原认证SSH→CLI/UDS，按预备的固定路径不配对真实失败在policy阶段，未调用ACME；共享SSH非零退出仍带有效Node失败data，consumer已保留已知失败与原cause，只有丢失/无效回包为unknown。`center-facts.json` 为纯GET回读。VM安装固定client只下载核hash的acme.sh/dns_cf并执行--version（v3.1.5）；`acme-client-prepared.json` 两hash与固定Reference一致、脚本0600，不接触DNS或CA。

本次最终可运行材料在 `tools/certificate-autonomy-proof/{README.md,browser.mjs,proof.py,node-proof.sh}`。新增必要验证：not_installed/not_issued/state_unavailable/not_due分开；公开now只判断实际domain时间；实际shell及其child整组取消/收集，取消后的晚到本地候选不提交；域恢复损坏时原health provider与Apply验证确实可达。局部测试fixture无managed Core时仍保原core-unhealthy事实，不能将其写成Core healthy。最终二进制/VM资源及交回权以本人 `.local/certificate-autonomy-2127/worker-result.json` 为准。真实外部DNS等待、CA issue/renew与共享真实renew完成仍未执行；不能把本地候选等待/合成domain时间/force当自然生产due或公开信任。

最终产品字节固定在 `4a75eab412bcb9a30f912979a42c5362a585e215`，干净工作树构建的正常xnode/Agent/Controller与原VM二进制hash见 `binary-manifest.json`。同head构建的真实owner入口再次运行，`owner-final-4a75.json` 保留非零raw基线及准确lifetime/cycle、source；`tls-final-4a75.json` 新叶SHA256 `154601f573a2bbd935af34efb854bfd0c95e2c14ad7f9b244c6955b351f5821f` 与当前文件相同，allow新连接有marker、B0/expiry无marker。原A0证据之后仅用原Node A接口恢复A=33554432，没有额外Push；实际新连接产生的后续delta在 `final-runtime-facts.json`/最终交回状态中单列，不能把早先242083当最终冻结读数。保留旧counter来源标签是当前VM后续独立fixture的必要前提。

正常生产Controller同DB/key实际重启分类旧queued Task的raw为 `controller-restart-unknown-task.json`（显式SQL准备一条旧进程queued fixture）；结果failed/unknown，payload为process_interrupted，无Node重放。最终正常SPA纯GET真实Node事实见 `browser-final-facts.{json,png}`，无JS page error，Node两策略分别显示not_installed/state_unavailable，不补造实际ACME操作或加载成功。Worker本地Controller已停止，Node仍正常运行其owner/timer。

材料退出修正仅改proof/test：VM driver收到信号时先取消并收集独占测试owner，再重启正常Agent。`owner-interrupted-check.json` 是真实SIGTERM定向证据：driver143、owner context canceled、有效文件字节未变、Agent恢复active。正常产品二进制未改变；相应脚本与测试入口给PM从最终提交重建。用于关键raw的实际旧proof可执行文件另存本人 `.local` 并列hash，不拿后来重建的二进制冒充旧执行。此修正不重跑旧产品矩阵。

VM最终交回清单、单写者交回时点、当前NodeID/source/统计映射/端口/策略/进程、原备份及必要恢复入口、各材料实际执行与缺项统一在 `.local/certificate-autonomy-2127/worker-result.json`。2026-10-19 此次交回时完整外部链尚未执行，当时缺用户授权hostname、CF zone及token受限文件/实际权限。该历史缺项随后由原用户链解除，原 Worker 在同任务继续实际 Issue/renew，见下方 2026-10-20 原件。未指定测试 CA 沿明确标准 staging，optional account_email 不构成新增 gate；未新建 Role/分支/PR。

材料保全补注：`current.pem` 只代表最新读取的公开PEM；首checkpoint叶与expiry恢复叶、A0叶另存 `first-owner-leaf.pem`、`expiry-recovered-leaf.pem`、`a0-installed-leaf.pem`，从本次F05保留的公开证书备份取回并按原raw SHA独立核对。最终叶另存 `leaf-final-4a75.pem`。私钥均留Node。最终owner实跑二进制 `agent-proof-runtime-4a75.test`（e160ddad…）和中断实跑/最终可运行 `agent-proof.test`（4bf2030a…）分列，不以覆盖文件冒充原执行；首checkpoint旧test二进制没有保留，固定source/raw与上述公开叶仍在，最终相同接缝已以4a75固定产物重跑并完整保全。该缺项不回写其他Issue的历史事实。

### Worker 2026-10-20 真实外部链与资源交回材料

新版授权输入已到；本轮按 PM 明确交权仅操作 `154.36.144.141` 和 `frt.cc.cd` 本次 DNS-01 TXT，未访问 `10.1.2.22`。原源码复用对照先行，本次产品最小改动提交 `caedd2d60a8ca91fa9e2ce9d5536ca19aa3c2c4d`：既有下载表附同 pin LICENSE.md/hash，两脚本不改。三个源 hash 实算匹配，证书包仅编译检查；新正常 CLI/Agent 由干净该提交构建，SHA256 分别 `2452bc2bde68f615e937982e4230134a421cf3b2dec99481cf75fb340223f885`、`7ee587b66b275c6ab41d09791adf0a3e0cb90317acc6d5216fe6e4cb5c9c012c`。未变 Controller/Web 与旧聚焦/owner/F05/恢复矩阵按版复用，未重跑。

本轮实际 raw、驱动/输入/期望与限制统一在本人 `.local/certificate-autonomy-2127/frt-20261020/RESULT.json` 和 `RUN.md`，当前资源在 `resource-current.json`；旧失败/错误工具 raw 保留。新机通过原正常 HTTP Credential/Node 创建身份，再以正常 CLI init 和既有 InstallInitialCore/unit provider 作最小安装准备，不声称新增 Bootstrap 能力。原 x-ui PID618、其捆绑 Xray PID733/443 及配置 SHA256 `0fbcff85a6992f0c7a803abc18a267fe1262622db53de36a2685755954d30128` 前后保持；本题新 Agent/xray.service/API10085/TLS24445/marker18445 独立。

真实 SPA 三项 Save、fresh browser、同 DB/key Controller 重开回读完成，Save 零 Task；真实 token/SSH key 仅从授权入口入内存/正常 codec/SSH stdin，未复制到输入文件、日志或公开返回。页面显式 Issue Task `9f80a07fe96d3d39e5727c1df7e2fcda` 经原认证 SSH/CLI/UDS/固定 acme.sh 得到 HTTP `succeeded`，Node 真实操作 `01:25:15.314305766Z`—`01:25:53.887749768Z`、ACME exit0、首次 F05 installed/unloaded。实际观察到 `_acme-challenge.frt.cc.cd` TXT，本轮末为空；原 A=154.36.144.141/proxied=true/TTL1 保持。

已有 TLS 控件实际 Submit→Save Draft→Compile saved Draft→显式 Push，Task `67ac9a5823ae26ff2433d1d84962994a` 为 `succeeded/applied`，revision `2698502acd093ce27b87bc5144af8703`。新连接由固定官方 Xray 客户端（SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，随附 MPL2.0）与 curl 经显式 SOCKS/空 --noproxy 转发到 Node loopback marker，无新增 VLESS wire 实现。首次叶 SHA256 `f3a7e7b1fa09bb2414a7928f4e15a9a7140b261ba28e4154dbfcea0bdaf330ee` 与安装一致；允许及未到期身份有 marker，B0 无 marker且不在运行用户集。CA 为明确 staging；按实际 issuer Baloney Bulgur YE2，从官方 staging 页面取 Yearning Yucca Root YE，仅此测试客户端显式信任；首次及续签完整链/hostname 验证成功，不声称公开生产信任。

Controller 已先排空停止，正常 `xnode cert renew --json` 的 force:true 调用同一真实 renew：`01:31:06.651734768Z`—`01:31:18.506174774Z`、exit0、installed/loaded、受限重建 complete。真实 CA 作业 running/旧叶未提交时采到 tick 从 `01:31:03` 推进至 `01:31:13`，当前 confirmed decisions 已将 `frt-worker-expire` 判 expired；01:31:18 提交仍按当前 B0/expiry 拒绝。source SHA256 `5cddd3a00f6f703bcdeb3b5ed06ea5c47a28beee8a192ccc02912c78b40db24a` 不变，无新业务连接区间内全部 scope 方向 lifetime/cycle 相等（Node594/434、cycle1028），raw/boot 重基事实保留。续签叶变为 `0b65dbb70bcc68ad81a08cc9aec2979a16b5508e16d274b76e7dbbc1ed18627a`，更新后没有再 Push；实际允许身份 marker 成功，B0/expiry 均无 marker且从重建运行用户集排除，同监听 TLS 链仍可验证，负例不以网络失败单独推认证拒绝。

Agent 在中心仍离线时正常重启，16个 policy/account/domain/私有状态文件 hash 保持；startup `daily/not_due` 单列，最近真实 manual renew/commit 仍可回读。中心同 DB/key 重新启动后，正常 Certificates GET/页面纯读显示真实 renew success、install、加载/施限历史与独立 skip，无写请求或 JS error；Agent 重启后新连接正负仍正确。force、公开 now 的既有 due/skip、24h timer 生命周期/共享真实 renew 与生产墙钟自然 due 分别陈述，本轮不伪称观察数周自然到期。期间当前限制来自实际运行回执，磁盘 config 用户列表不能替代动态 API 施限事实。

交回时本地 Controller/SSH续签/官方客户端均已排空，Node 当前作业为空，正常 Agent/Core 与 Worker marker 保留，未留故障 trigger；业务 key/account 留 Node，F05 本次备份和一致 SQLite backup 保全。最终 Node/状态/配置/unit/端口/策略/映射/准确方向计数/raw/boot/证书/state/备份/进程与各观察时间以 resource-current.json 为准，区间外实际新连接产生的 delta 单列，不把早先1028冒充最终读数。新机和 DNS 执行权只以本次 RESULT.json 与原消息箱明确交回时点为准，旧1894仅历史；PM随后用其独立 profile/状态分时亲验，不复制本 Worker PASS。完整 Worker 结果供 PM 固定 head 独立验收，不代表 PR 已合并或 PM 已验收。

### PM 独立亲验与剩余边界

原 v1.1 公开产品行为、Issue/分支/PR和唯一 Worker 保持，当前 v1.2 仅补本次授权和复用约束。PM 以派前封存的 Pine 输入、新 DB/key 完成正常 Certificates 三项 Save、同 DB/key 新 Controller/浏览器纯读回读及首次未消费文件安装；原 TLS 编辑器 Save/Compile/显式 Push 实际应用 revision `00b8a8ad77ade6be8675d5e114dea2c0`。局部 40 顶层/61 含子测试事件与 Web production build 按未变产品字节复用，不重跑旧矩阵。材料分别在 assigned `.local/certificate-autonomy-2127/pm-independent/`、`pm-fixed-focused-tests.jsonl` 和 `pm-binary-manifest.json`。

同 Role 继任亲跑的剩余本地链入口为 `.local/certificate-autonomy-2127/pm-independent-successor/result.json`，含源版本、原输入、实际二进制和逐项 raw/hash：

- 正常已应用 Pine TLS 的新连接叶与真实安装 PEM 一致；允许身份取到 marker，B0 身份取不到。新本地候选等待跨过明确 expiry，提交后仍按当前 B0/expiry 重建；无后续 Push，新叶与安装文件一致，允许身份成功、拒绝/到期身份无 marker。
- 另一轮等待期间，在提交前独立读 Node DB：计数 tick 时间已推进、expiry 已拒绝、目标文件仍旧字节。随后本次 F05 在两个真实文件替换后遭 SQLite 持久化拒绝，恢复本次备份旧字节/0644 与0600，再按当前限制恢复运行；原操作仍 failed。恢复后的实际 TLS 叶和三个身份正负连接一致。
- 等待后同 owner 收到 A=0，再提交候选并完成当前限制重建；三个新连接均 connect_refused，无 TLS 叶观测，Agent/DB/Core 管理健康。各 owner 区间 source 与准确方向 lifetime/cycle 相等；区间外真实连接的新 delta 单列，未清账。driver 退出后恢复正常 Agent，不并发 owner。
- 原 Worker 修复了错误 proof 终态并提供共用 GET-only `task-wait`。PM 用正常 Controller、原 DB/key 和原已成功 Push Task `5df1b5e4c86dacfd310a1a6a34afb8ee` 实际调用：HTTP `succeeded`、DB `success`，九字段与原 GET 完全相等、退出0、零新 Task。旧内部拼写 loopback 认可已撤回，原错误 raw 保留；产品 Task wire 未改。原生产 SecretCodec 对同库保存的测试 token 回解匹配，秘密不输出。

这些是本地自签 PEM/owner/Core/真实 HTTP 的局部亲验，不证明 DNS-01、CA 签发、外部续签、真实 DNS 等待或公开信任。Pine 阶段当时未执行的真实策略/ACME state 重启、中心离线共享 renew 及中心回读现由下述独立 frt 外部链证明；旧输入和未执行原件不回写。公开 now 的 due/skip、daily timer 接线与生产墙钟自然到期仍分别陈述。

2026-10-20 原用户链已提供精确 hostname `frt.cc.cd` 和新测试机，受限入口 `/work/xui/.local/user-resources/certificate-frt-20261020/authorization.json`；原 blocked1911 的缺输入前提解除。PM 只读 API 已核账户级 Bearer token 为 active，精确匹配 zone `frt.cc.cd`、ID `243ef87eab295c54686e4682ac2e1639`，权限含 DNS read/edit；用户级 verify 的401保留，不能据此误报凭据无效或改用猜测 email/Global API Key。仅授权该 hostname 所需 DNS-01 TXT 与清理，不动原 A/AAAA/proxy/无关记录，未指定 CA 继续明确 staging。

PM 已只读核新机现有 `x-ui.service` 及443 Reality服务，须保持其配置/进程/端口；本能力使用独立 XUI Agent/Core 服务与未占端口，不重置用户服务。Worker 与 PM 已按明确逐机交权在同一授权 hostname 下以独立预选输入/状态分时验证，不索要不同域名、不复用 Worker PASS；Worker 明确交回后由 PM 单写，两机均无 Worker 在途操作。PM 新输入与只读原件入口为 assigned `.local/certificate-autonomy-2127/external-frt-20261020/`。

原 VM 最新保全入口仍为 `.local/certificate-autonomy-2127/pm-independent-successor/resource-current.json`：正常 API 已恢复正 A=4194304、保留 B0/已过 expiry，实际 TLS 允许/拒绝正确，Controller 排空停止，原计数/备份/source 不清。同一任务的 PM 独立真实外部链现已完成如下；完整 fixed-head 判断、PR 合并与 Worker/资源精确生命周期由 PM 落原 #2127/#1030 和消息箱，不以 checkpoint 或旧局部证明代替最终交付。前任安全交回与原失败事实留原 Issue/消息箱及 `.local/certificate-autonomy-2127/pm-handoff.json`，不作为当前停令。


2026-10-20 PM 独立外部亲验使用执行前预选 `pm-independent-inputs-frt.json`（SHA256 `a13d68b83947ea9151027148d2e2b9edb6b6fbca15436a348ae671f3880d75d6`）及 `pm-execution-addendum.json`（`75dc3586338cae362201daf8d03b3e446e7466a71361708dd361804a96f5581b`）。产品为 `caedd2d60a8ca91fa9e2ce9d5536ca19aa3c2c4d`；PM 从干净源码独立构建正常 Controller/CLI/Agent，实际 hash、逐步命令/输入/期望、原始回包和限制统一在 assigned `.local/certificate-autonomy-2127/external-frt-20261020/RESULT.json` 与 `RUN.md`，未复制 Worker PASS。与 Worker 分时使用相同授权 hostname，独立中心 DB/key、Node `af039415af5fd9d9180c38cd2805a0c5`、Node StateDB `/var/lib/xui/certificate-frt-2127/pm/state.db`、profile `8fb358ed015225c4b4a14c72a62fc3db`、三个预选身份及 TLS24447/marker18447。

- 正常生产 SPA 三项 Save 仅三 POST、零 Task；同 DB/key 新 Controller 与新浏览器重新读出真实策略，token 输入清空、回读不含凭据。中心无业务私钥；token/SSH key 只从授权文件引用进入内存及正常 codec/SSH，Node 私有 state 保留本机。PM 的 init 首次保护拒绝覆盖 Worker 配置，原件/失败保全后移开本题已有配置，再以同一 Node ID/独立 StateDB 正常 init 成功，未重置用户服务或已有计数。
- 为观察首次真实 DNS 等待而先用正常 typed Save/Compile/Push 建立独立 loopback 流量 source，未配置 TLS 文件、未提前安装证书。页面 Issue Task `16b3644db4ba20a593e9bdf9f6987dbe` 保原九字段、HTTP `succeeded`，真实 Node Issue `02:07:13.078122957Z`—`02:07:50.858258506Z`、ACME exit0、首次 installed/unloaded。PM 直接 GET 观察到本次 TXT；当前 Issue running、目标文件仍不存在时，tick 推进且当前 confirmed decision 已从允许变 `expired`。不把收到的静态 eligibility 值冒充到期时的当前 decision。
- 既有 TLS 控件实际 Submit→Save Draft→Compile→显式 Push Task `5c5c1fedf8ab3f4181b669d341f14c54` succeeded/applied，revision `028d2054524122ec63dffdaf5adef093`。固定官方 Xray 客户端及 curl 经显式 SOCKS/空 --noproxy 到 PM marker；初始新叶 SHA256 `9a6a90cd0aa6ea5ac4caf7e7bc7821dd46f596d9d6eb711fac1530f68c247f4c` 等于安装叶，allow 成功、B0/expiry 均拒绝，结合实际当前限制及受限用户集判断。实际 staging issuer 为 Artificial Amaranth YE1，官方 Yearning Yucca Root YE 仅作该测试客户端显式信任，完整链及 hostname 验证成功。
- 中心正常 SIGTERM 排空停止后，正常 `xnode cert renew --json`/force:true 执行共享真实 renew，`02:10:02.945108475Z`—`02:10:14.747300754Z`、exit0、installed/loaded、当前限制重建 complete。真实 CA running 且旧叶未提交时，tick 推进、expiry 从允许变 expired；提交仍按当前 B0/expiry 拒绝。无新业务连接区间各 scope 双向 lifetime/cycle 严格相等（Node459/223、cycle682），两份 immutable source hash 保持。续签叶变为 `a8de84c7738978244577106eef9321ff7214282b42506061006096a1593f3e1d`，之后没有再 Push；官方客户端仍 allow 成功、B0/expiry 拒绝。续签可能复用有效 ACME authorization，不宣称该次独立发生 DNS 传播等待；真实 TXT 等待证据来自首次 Issue。
- 中心仍离线时正常重启 Agent，16 份 policy/account/domain/私有 state 的 hash/mode 保持；立即 daily/not_due 单列，最近真实 renew 不被 skip 抹掉，当前无作业。重启后新连接仍验证续签叶与正负结果；同 DB/key 新 Controller/新浏览器正常 Certificates 纯 GET 于 `02:12:43Z` 回读真实策略、F07/install、renew/加载施限历史、skip 与原时间，零写、零 JS error。公开 now 的既有 due/skip、24h timer 生命周期及共享 renew 实际接线按版复用；没有观察数周生产墙钟自然 due，也不以 force/改时钟冒充。

当前资源原件为 `external-frt-20261020/resource-current.json`：两台正常 Agent/Core 保留；PM/Worker 临时 marker、官方客户端及本地 Controller 均停止/排空，无故障 trigger、queued/running Task 或当前证书作业。新机 x-ui PID618、bundled Xray PID733/443 及原配置 hash 保持；本次 TXT 已空，A/IP/proxy/TTL 未改。Worker 独立 StateDB 原累计保留，PM 后续真实连接 delta 单列最终 Node1377/669、cycle2046，不把续签区间682冒充最终值；原 VM 准确计数/source/原备份未清。PM 当前配置、两份 Node 一致 SQLite backup、本次 F05 证书/key 恢复材料与所有私有 ACME state 留 Node、0600 原件与失败 raw 保全。产品独立验证通过，精确最终 head、合并、Role/Git/资源交接终态见原 #2127/#1030。
