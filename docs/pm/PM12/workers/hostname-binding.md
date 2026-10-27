# 已有 TLS 入站域名、证书绑定与同源客户端导出（正常材料前提已纠正，完整能力未交付）

能力 tracking：[PM12 #2204](https://github.com/wcyws/xui/issues/2204)。唯一 integrating PM：PM12-2204，直属 SUPERVISOR。唯一 Worker 任务 [#2205](https://github.com/wcyws/xui/issues/2205)，thread 与实际提交在正式创建后原位补录。永久领域 owner 与 Function ID 不变。产品分支 `codex/pm12-hostname-binding-2204`，基线 `a3830b4c1f6dd6fce62fb80bd07babb033fc7dd1`。本任务整体覆盖保存、回读、Compile、正常客户端消费和必要材料，不以首 checkpoint 代表交付。

唯一产品 [PR #2206](https://github.com/wcyws/xui/pull/2206)。正式 W12-2205 已从修正版 `17abe80973bf68cd3b4d1c614c56129f51341d5f` 创建 detached tree `/work/xui/.worktrees/w12-hostname-binding-2205`：thread `01a17bd4-bd9a-7f92-8526-b9f18d4cbcfb`、非空 turn `01a17bd4-bde3-7562-ae9a-f9be53d2ee73`，实际 sol/high、never/full、可见 cwd/非 ephemeral与原turn_context已核；Worker实际fetch/read/integrate修正版回执已得。创建请求/结果与PM启动核验只引用 PM `.local/hostname-binding/worker-request.json`、`worker-result.json`、`worker-startup-audit.json`，Worker自己 `startup.json`；实现、PM接受和归档尚未由此成立。

当前状态：PM3078 唯一同任务继任已实际接手并完整独立核 spec/原链，明确纠正正常材料前提：正常 Compile 输入必须有合法 Tag，HY2 必须显式提供独立 `protocol_config:{"version":2}`；空 Tag 另行验证保存保值及原 Compile 拒绝零产物。PM rev3 两个独立 case 已另版封存，旧版及失败不改，尚未亲跑或声称正常完整集成。原 W12-2205 已安全交回且原 turn 自然 completed/error=null，沿原3074安排唯一同任务继任，完整能力未 delivered/accepted，产品 PR2206 仍为 Draft。保存保原 Tag 的合同及 compiler/身份边界不变，具体版本和本任接续点见下方材料段与末尾当前继任区间。

## 适用合同与完整结果

直接适用 `docs/user/USER_REQUIREMENTS.md` 全文、`docs/core/DELIVERY.md` 的任务决策/PM-Worker/检查点/区间与交接、`PRODUCT.md` 的产品部署/P0/身份/保存应用/TLS/非目标、`CONFIG_FIELDS.md` 的完整 P0/TLS 字段、`ARCHITECTURE.md` 的总体/依赖/单一生成/证书链，以及 `GITHUB.md`、按动作读取的 `CODEX_ROLE_WORKFLOW.md`。函数原合同取 catalog 源 CSV 与 `FUNCTION_CONTRACTS.md` 的 C21-F10、C10-F02/F06、C12-F01、C24-F01/F09、C29-F12/F15、C02-F01/F55 和下列直接 provider；原值复制与 #2201 的已完成合同继续成立。

管理员在正常 Certificates 页面明确选择同 Node 的已保存 hostname、匹配的已保存 Profile 和一个已有合法 P0 TLS 入站，预览变化后确认保存。服务真实读源，只改所选入站的公开连接地址、客户端 SNI 和明确选择的服务端证书条目，提交原 Patch 的完整 Inbounds 列表。新 Controller/browser 使用同 DB/key 重开后，正常界面可读、可再次绑定/编辑；原 Compile 消费服务端证书文件。正常 Clients 页面明确选择配置来源及绑定地址模式，原 exporter 从同一来源取地址/SNI，沿原文件/Blob 交付。保存不执行 Push；配置文件、证书签发、实际应用与网络连通分别成立。

## 输入、输出与保留范围

附属接口 `POST /api/v1/nodes/{id}/inbounds/{inbound_id}/hostname-binding`，正常 common JSON/envelope；请求 `{hostname_id, profile_id, certificate_index}`，三个成员均须明确，`certificate_index` 是整数，省略/null 不等于零。成功返回原保存后的完整 `drafts.Draft`，HTTP 200/no-store；真实不存在/非法选择/保存失败沿原错误 mapper，不造 Task、候选保存或成功值。

服务 `BindHostnameToInbound(ctx, nodeID, inboundID, input) (drafts.Draft, error)` 使用真实 Node/GetHostname/GetProfile，校验 hostname.NodeID、Profile.NodeID、Profile.HostnameID 与本次选择完全匹配，不默认挑第一 Profile，不解密 CF token，不读 CF/DNS/ACME 或 SSH。

合法目标是原 P0 组合中的 VLESS RAW/XHTTP/WS/gRPC + TLS，或 Hysteria2 + Hysteria(version=2) + TLS；复用原 `ValidateTransport`、`ValidateSecurity(..., SideInbound)` 和原纯值复制的目标检查。不将 None/REALITY 或内部 Relay 转成 TLS，不更改协议/transport 以凑合法目标。原高级配置/renderer 能力限制仍成立。

三个绑定值的真实含义：

- `InboundConfig.advertised_address`：本次 hostname.FQDN 的独立保存值，供显式客户端消费；不是 SSH `Node.Host` 或入站 `Listen`。
- `Security.TLS.ServerName`：本次 hostname.FQDN，表示客户端 SNI；入站 renderer 本来不输出 runtime serverName，不能以保存此字段代替客户端消费。
- `Security.TLS.Certificates[certificate_index].CertificateFile/KeyFile`：明确 Profile 的两个原保存文件路径；不保存 token/PEM，不证明文件已签发/安装或客户端信任。

`certificate_index < len(Certificates)` 只允许选原 Usage 为 `""` 或 `"encipherment"` 的服务端条目，只替换该条目的两文件路径，保留其 Usage/OCSPStapling/OneTimeLoading/BuildChain。`certificate_index == len(Certificates)` 明确追加一个 Usage=encipherment 的新服务端条目。负数、越界、选择 verify/issue 等其他用途失败；不清空无关证书。UI 将现条目和“追加服务端证书”作为明确选项，预览原值/新值，Cancel 零 POST。

原纯值 `inbound.InboundConfig` 与 `drafts.InboundConfig` 同形增加可选 scalar `advertised_address`，直接类型转换与 `CreateInbound` 的完整 Source/deep-copy 保持。空值/旧文档兼容；此客户端元数据不进入服务端 neutral IR/监听输出。原 `FrozenCompilation.Draft` 保留完整值，无第二 DB/schema/resolver 或后台 Profile 跟随。再次保存源 Profile 不偷偷更新已有入站，重绑必须再次明确确认。

除上述三值外，只改所选入站；完整 Inbounds 列表、原 ID/tag/listen/port/profile_refs/default_outbound_id/traffic_policy_ref/protocol_config/UIOnlyFields/transport/sockopt/final_mask/XMUX 与其他 TLS 成员保持，非目标入站保持。Outbounds/Core/RawPatch 不传 Patch，沿原 nil=保留；原 Client/Binding、A/B、revision/history/applied 指针、Node.Host 保持。无业务代码删除授权。

## 真实调用链与事务分界

正常 Certificates UI → 原 RestApiClient/common router → certificates handler → C21-F10 → C01-F07/GetHostname(C01-F54)/GetProfile(C01-F56)；同库既有 TxRunner 创建 caller-owned 真实 `*sql.Tx`，C01-F21/GetTx 在短只读事务读已存在 Draft，不用 nil、不初始化目标。事务结束后验证/纯复制，C12-F01 返回完整独立所选值；只替换完整列表中所选位置，随后原 C10-F02/Patch standalone 保存并回读实际保存值。

读取短事务与随后 Patch 是分开的原调用；Patch 自己的 GetOrCreate/Save 事务及版本行为不变，不承诺跨调用原子性/CAS/防并发覆盖，不新造事务、锁、重试或乐观写机制。验证失败不发 Patch；真实 Patch 失败返回真实 cause，不洗掉失败。用户仍在一次明确保存操作内完成值应用。原 CreateInbound 对空 Tag 会补 ID；F10 在取得其完整独立副本后恢复目标的原 Tag（包括空字符串），不借绑定改写 Tag，也不更改原 CreateInbound 的默认行为。

原 typed Save/同 DB-key 回读 → C10-F06/CompileFrozen 的只读 snapshot → BuildNodeIR/唯一 Compiler/原 SideInbound TLS renderer（证书路径输出，SNI 入站不输出）→ 原完整 Frozen.Draft 和 Compiled。C10-F06 applied get-only 读旧不可变 Frozen；它不 Compile 当前 Draft、不补默认保存源。C10-F03 是 Replace，与本题 Compile 不混用。

## 正常客户端消费与原边界

原 export 请求 `source=applied|saved_draft`、format 和显式端口继续成立。每个原 Selection 增加可选 `endpoint_source`：省略/`manual` 保持原 `advertised.host` 与 `tls.server_name` 手填；`hostname_binding` 是用户明确选择从所选配置取绑定地址/SNI。绑定模式仍要求本次 `advertised.port` 1..65535，不由入站监听或 Node 猜 NAT/公开端口；请求中的手填 host/server_name 必须为空/省略，非空冲突失败，不混合来源。原可选 pin 仍是明确客户端输入，不从服务端证书文件猜 pin/信任。

C02-F55 → 原 C24-F09 → 一次 C24-F01：原 Client/完整 Binding/B/A/observation 读侧不变；选 `saved_draft` 仅一次原 CompileFrozen，选 `applied` 仅一次原 C10-F06。绑定模式从这一次 `frozen.Draft.Document.Inbounds` 的同 inbound_id 取 advertised_address/TLS.ServerName，同时使用同一 Frozen.Compiled 的 final runtime/member 做认证和原限制判断。不能用当前 Draft/页面显示/hostname/Profile reader 填 applied 缺值；缺绑定值或来源非 TLS 明确 blocked、artifact=null，不 fallback。raw_patch 使最终安全不同也不能越过原 renderer。

随后原 F04/raw、F05/base64、F06/native、F07/ZIP、F08/preview 与原 Blob 消费同次 PreparedEndpoint/原 content，Web 不生成 URI/JSON 或增加下载 POST。source、模式、目标、Node/API、Binding/身份及有关输入变化沿原失效链取消旧预览/集合；pending 与迟到回包不得写入新目标。UI 保留原手填缓冲，切回手填继续编辑，明确绑定模式下不显示当前 Draft 作为 applied 真值。

原认证只来自所选 final compiled/member，当前 Client/Binding、身份变化、独立 A/B、known runtime 限制及 unsupported/null-artifact 规则原样保留。原 exporter 对 TLS min/max/cipher/verify 等未支持成员、协议/transport 子集和 native 单连接限制仍成立；合法绑定保存不意味着所有高级配置都可导出。不得删这些值、放宽 renderer 或改源来凑文件。

## 首接缝与 Reference 复用

首依赖实际调用材料只在 PM `.local/hostname-binding/seam/`：原 migrations/SQLite/repos/TxRunner、`CreateInbound`、原完整列表 Patch、关闭重开同 DB/key、CompileFrozen、真实 revision repository/applied reader 和原 exporter。先核新 scalar 通过纯复制/JSON 保存/Frozen 且地址与 SNI 来源隔离，随后展开 F10/UI。用于 applied 隔离的 revision/pointer 是明确的只读导出 fixture；不声称真实 Push/Node runtime。实际结果与边界在完成后补录，未运行不写 PASS。

首实调用已完成：`seam/main.go` 与 `seam/run-1/` 原件证明 real caller-owned GetTx 短事务先结束、CreateInbound 深副本保 scalar/证书 slice/transport map、原 Inbounds-only Patch 保其他组和非目标、同 DB/key 重开完全同值、CompileFrozen 证书路径输出且入站不输出 SNI、旧 immutable fixture 的 applied 地址/SNI 与后来 saved 两值隔离、原 manual 地址/SNI/不同公开端口保持。`actual-save-failure.json` 保原 standalone Patch 的 SQLite RAISE(ABORT) 1811 cause，失败后 Draft 不变；无跨调用原子性声明。原三个受改包 inbound/drafts/export 回归通过，完整原输出在 `seam/regression.log`。首代码只实现两 typed scalar 和原 F01 的显式来源消费，F10/API/UI/正常浏览器及完整 PM 验收尚未完成。

实际读源码并直接复用 XUI 的 saved readers、CreateInbound、Patch、Frozen、renderer/exporter，不移植第二生成或身份系统。Reference：

- 3x-ui `internal/sub/service.go` fixed `2730e4d071ae7d05225d44930463fccfa89b630e`，latest HEAD `c621ba9014a6aa21fd7c9ecf45655e44e24ebf13`：完整 resolveInboundAddress、genVlessLink、applyShareTLSParams；公开 authority 与 TLS SNI 分别消费，证书文件不进链接。相关最新差异包括 VLESS encryption/REALITY hybrid 与 TLS cipherSuites，resolveInboundAddress 未变；不引入其地址 fallback 或拓宽本项目 exporter。
- remnawave/backend `HostsEntity`、hosts service create/update、resolve-proxy-config.service 的 resolveSecurity/resolveFinalServerName/buildResolvedProxyConfig，fixed `b22970cc88481a7e278b5767721672a18f8b2ada`，latest `52321390ac4efe04a610811446d87335f1d10a93`；三相关文件 fixed/latest 相同。address 与 sni 分开进入客户端，绑定 Profile 不等于监听；不引入它的 Hosts DB、覆盖/随机/fallback 行为。

实际相关函数摘取与 diff 只在 PM `.local/hostname-binding/reference/`，原 checkout/ref 不改变。外部实现的字段含义用来核范围；本题适配是在现 XUI source/frozen/renderer 接缝中直接消费。

## 唯一 Worker 与最小材料

Worker 对本完整结果实施服务/API/正常 UI/consumer，必要单元/组件/合同测试及可运行关键路径材料；不分后台 helper 与 consumer 两个未收口任务，不接第二能力。正式创建前 PM 发布实际 freeze commit，Worker fetch/read/integrate 回执，核实际 thread/非空 turn/model/effort/never/full/可见 cwd/HEAD/allowlist 与自己的 work_interval。无辅助会话、无新 daemon/auth。

Worker 允许 tracked 路径（必要集合，不要求逐一修改）：

```text
internal/controller/certificates/bind_hostname.go
internal/controller/certificates/bind_hostname_test.go
internal/controller/certificates/service.go
internal/controller/certificates/types.go
internal/controller/httpapi/certificates/handlers.go
internal/controller/httpapi/certificates/bind_hostname_test.go
internal/controller/app/controller.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
internal/controller/drafts/types.go
internal/controller/drafts/hostname_binding_test.go
internal/xraymodel/inbound/create.go
internal/xraymodel/inbound/create_test.go
internal/controller/export/types.go
internal/controller/export/endpoints.go
internal/controller/export/hostname_binding_test.go
internal/controller/httpapi/export/static.go
internal/controller/httpapi/export/static_test.go
web/src/features/certificates/types.ts
web/src/features/certificates/CertificatesManager.tsx
web/src/features/certificates/HostnameBindingEditor.tsx
web/src/pages/CertificatesPage.tsx
web/src/features/export/SubscriptionExportDialog.tsx
web/src/features/export/SubscriptionExportDialog.test.tsx
web/src/features/export/AllClientsExportDialog.tsx
web/src/features/export/AllClientsExportDialog.test.tsx
web/src/pages/ClientsPage.tsx
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/index.ts
web/tests/HostnameBindingEditor.component.test.mjs
web/tests/ClientsPage.component.test.mjs
web/tests/restApiClient.contract.test.mjs
docs/pm/PM12/workers/hostname-binding.md
```

Worker 仅自己的 detached worktree 单写代码与该树 Task 结果段；PM 单写产品分支和 current/catalog，Worker 不改 owner/别的任务/accepted 能力。除上述文件以外的具体必要适配先报 PM→SUP。正常 build/deps 与如下材料均在自己的受限 `.local/hostname-binding/`。

必须随交付提供 `prepare.go`、`run.mjs`、`input.json`、`expected.json`、`README.md`，以及每次成功/失败原件目录 `runs/`（可给实际绝对原址引用，不逐层复制 bundle）。prepare 使用现同库 migrations/repos 创建隔离 Node/Client/Binding/A-B 与合法既有 TLS fixture；runner 使用新构建生产 Controller/真实 REST/正常浏览器：正常保存 provider/hostname/明确 Profile、选择已有目标/证书条目、Cancel 与确认、保存后比较完整配置；停止旧 Controller 后新 PID/浏览器用同 DB/key 回读/继续操作，Compile 看原证书输出；正常 Clients 按两来源导出并下载原 Blob。runner 接受独立输入/字面预期，不从本题产品逻辑反算 oracle。

Worker 的两实际协议分支使用 VLESS XHTTP + TLS 和 HY2 Hysteria2 + TLS(h3)，不同 hostname/明确第二 Profile/服务端条目与追加条目，至少一次保无关证书 flags/其他组；原 unsupported 高级成员按原结果检查即可，不重跑所有旧字段/历史矩阵。saved→旧不可变 revision fixture→再次绑定新 hostname/Profile 后分别 applied/saved 导出证明没有混源，旧手填不同 host/SNI/公开端口保持；missing binding、非法 Profile 或非服务端条目及一次真实保存失败证明状态不被假改。

PM 的有效正常独立输入/字面预期为 PM `.local/hostname-binding/pm-input-rev3.json`、`pm-expected-rev3.json`：VLESS WS + TLS 和 HY2 Hysteria2 + TLS，所有原编译所需 Tag 合法，HY2 另有明确 `protocol_config:{"version":2}`；仍不同于 Worker 的 XHTTP+HY2、Node/Client/域名/Profile/路径/端口/配置值。绑定前已有合法 Tag，保存后精确保持原值，不能由 runner、F10、preview 或 compiler 隐式补 Tag/协议对象。PM 先独立对照 spec/diff/真实 source、脚本断言及失败边界，再亲跑 Worker 材料，使用自己的 DB/key、新 Controller PID/独立浏览器和正常上述链；至少 raw 两分支、一次 base64/native 和正常集合/ZIP保消费新模式与原字节。无需 VM/CF/DNS/ACME/网络或旧 #2201 runner，不以 test PASS 文本代替观察。

空 Tag 保值不取消：Worker 用另版独立 case 验证正常绑定保存/同库回读完整保原空 Tag，随后原 Compile 明确拒绝且零产物；不要求该不合法编译输入完成正常 source/Blob/ZIP。PM 对应输入/字面预期为 `pm-input-empty-tag-rev3.json`、`pm-expected-empty-tag-rev3.json`，只在正常 rev3 上明确令 WS Tag 为空并另标 fixture_id；预期是 `compiler.CompileInbounds` 的 `xray.compiler.inbounds_invalid`、精确 `inbound_id=pm12-ws`/`inbound tag is empty`、零 compiled 结果且不创建 immutable revision。Worker 必须同时交这两个明确 case 的必要可运行入口，不暗修输入、不改 oracle、加 tag fallback 或放宽 compiler/身份。

首派前封存 PM input `5b43c604c877aee2f6aaf92c649265d57e70ed3ccf40fe26c4d3e0b445f45e24`、expected `c2e1a18eb27234f18f510fc5f6904a463cb3e8965dfd373328ac1c806b238a17` 与原 `pm-input-seal.json` 完整保留。原 rev2 根据 `sup2204-firstfreeze3067-correction` 只设 WS 空 Tag/保值预期，其 input/expected/seal 原件继续保留，但空 Tag 与遗漏 HY2 协议对象已使它失去正常 Compile fixture 前提；不得再用它要求正常成功。rev3 正常业务输入相对 rev2 仅恢复 v1 已有明确 `pm12-ws-tag`、补 HY2 协议对象，预期仅相应改字面 Tag/保值项，fixture_id 标记新版本，其他地址/SNI/证书/完整配置/认证/端口/source/文件预期保持。另版空 Tag 支线只断言保存保值和原拒绝。四项 hash 与旧六项保全 hash 见 `pm-input-seal-rev3.json`，差量依据见 `pm-input-rev3-delta.md`，均未运行。runner 参数仍为明确 input/expected/独立运行目录，采用该文件的 Node/clients/源/Profile/完整 document/绑定/导出参数，Worker 自选不同业务值的同形另版输入，不拿 PM 输入当自己的验收。CF token 只是在正常源保存流程中使用的本地 opaque fixture，未验证或用于外部 API；不声称 CF 成功。

若证明入口必须新增/大改，按 DELIVERY 判断合同遗漏/Worker 缺材料/PM 自身探针错误；前两项由同一未验收 Worker 原位补交，PM 不先 accepted 后另开长期验证实现。

## 文档、catalog 与精确边

PM 在同一产品 PR 原位维护 PM12 README/本 Task、PM15 README/static-links 的新增消费与原边界、PM16 README 的正常入口、PM17 README 的 typed/Frozen；STATUS/ARCHITECTURE/API_COMMANDS/REFERENCES/reference_manifest 仅本题实际合同与来源。全部文档授权、原包和永久 owner 的入口是 SUP `pm-assignment.md`（SHA256 `9fc47640f7b06f0284bb5fdac7242fa95b4e2938ce51e0b591865597b176d5e0`，补授 instruction `sup2204-catalog3065` 已 handled，纳入本 Task 首版本）。

CSV 与镜像同义更新限 C21-F10、C10-F02/F06、C12-F01、C24-F01/F09、C29-F12/F15、C02-F01/F55 的本题 signature/input/output/responsibility/calls/caller/debug/test/paths/active_worker_task/state_contract 及镜像对应项；ID/owner/kind/points 不动。C01-F54/F56 仅 caller 增 C21-F10。3065 补授 C01-F07、C01-F21、C14-F03、C15-F02 也仅 caller 增 C21-F10，provider 代码/input/output/state 与其他永久字段不动。

按真实直接调用增加且不重复以下边：C02-F01→C21-F10；C21-F10→C01-F07/C01-F54/C01-F56/C01-F21/C14-F03/C15-F02/C12-F01/C10-F02。C29-F12→C02-F01 是现 UI/API 附属链，核已有边不重复；不把 Web→Go service 或 constructor 注入列为直接业务调用。C24-F01 内对同次 Frozen 的元数据消费仅更新合同，不另造 reader/传递边；原 C24-F09→C24-F01、F01→C10-F06 和所有原 renderer/export 边保持。

## 原 PM 区间、续任与收口

PM 首动作核对创建请求/结果与原用户任务，三字段一致，启动自证在 PM `.local/hostname-binding/pm-startup.json`。完整原区间为：

```json
{
  "scope": "只完成#2204正常已有合法P0 TLS入站域名证书绑定与客户端消费完整能力：完整spec/真实provider-consumer冻结、关键接缝、唯一Worker实现和最小材料、本人独立正常路径验收、唯一产品PR/current/catalog及Worker/资源收口。首完整冻结及关键依赖先checkpoint，不接第二能力。",
  "end_condition": "本能力完整交付并交清必要生命周期/资源后，在接受第二能力前复议；或先来的真实合同/owner反证、材料或返修增长、上下文负担、安全交回时按DELIVERY三依据复议并保留同任务接续。不能因目标未完无限滚动。",
  "review_triggers": "保存/不可变源/导出consumer语义反证、关键业务或精确路径冲突、非必要状态或验证材料增长、资源单写者冲突、用户新约束、上下文与职责偏移。"
}
```

首 checkpoint 不取消完整目标，不等待普通 ack 作为审批。

本次上下文恢复的有界续任：到首完整冻结/关键接缝 checkpoint。连续性收益是刚核的两同形 typed carrier、原深复制/短 GetTx→standalone Patch 和单 Frozen export 的同一设计需要一次真实闭环，立即换任会重复这些尚未运行的关键接口核对；当前可靠证据为原 cwd/branch/HEAD 干净、指派 hash 与 3065 权限明确、无 Worker/在途写入、没有把正常 F10/UI 或 applied 运行称已通过，旧 accepted/资源边界仍完整；失效点是此 checkpoint，或此前必要路径、source 语义反证/材料明显增长。到点重新判断本任下一小段，不以“目标未完”无限续任。

首 checkpoint3067 后的本次有界续任到唯一 Worker 的首次正常完整服务/API/源消费集成回执，并完成同一产品 PR 的 current/catalog 接线说明：连续性收益为已运行的真实保存/Frozen 接缝、刚封存的独立业务输入与完整 source/cert 合同需要直接转换为唯一 Worker 可执行的生产路径，立即换任会重核这些同一状态上的真实限制与材料参数；可靠证据为 f5e1b449 首冻结已发布、真实保存失败原件和 source 分界明确、SUP3067 定向核对肯定完整目标且编号/空 Tag 修正先于 Worker 依赖、原 sol/max 与路径权限/无旧资源操作保持。失效点是该首次集成回执，或此前接口/材料/返修增长、关键语义/owner 反证与上下文负担；到点再次复议，后续 PM 独立验收仍属原完整 #2204，未预写通过或 accepted。

Worker 初始配置选 DELIVERY 默认 `gpt-6.1-sol/high`：完整目标已核、真实关键接缝已运行，剩余是成熟 provider 的有界服务/API/UI适配及原入口最小材料；PM 保持已核 `gpt-6.1-sol/max`。Worker 的 create/start 分别明确 model/effort，实际原 thread 配置另核；不自动降档。

Worker work_interval 在创建请求写明：只交本完整绑定/正常消费的实现和上述最小材料；合同实现/成功失败原件交 PM 后自然 delivered/final，或更早的材料增长/关键合同反证/上下文不可靠安全 decision 交回；不接第二能力、不自行续新片，不把 failed/idle/turn complete 当交付。

PM 按首冻结、Worker 真实集成、PM 独立能力集成 checkpoint 报告结论/边界/原件入口。完整能力才 delivered；原 Worker 完成交付后 PM 独立验收、合并唯一产品 PR、报告准确 current/catalog 版本和生命周期/资源。需要同任务换任用 decision 保留 Issue/branch/目标，不提前 accepted 腾槽。

秘密与所有 DB/key/input/run 只在各自 mode700/600 的 `.local/hostname-binding/` 原址；同目录保失败和成功，不逐层打包。无必要新增云/VM；现通用资源授权按 current 全文适用。c002、PM17、旧 CF-DD、#2201 两树的 DB-key/input/run/bundle/指定 refs/正常 Agent-Core 全保留；archive/writer=null 不授权删除或证明 VM idle。本题 Worker detached tree 只有实际无在途 writer、必要材料 custody/引用与验收交清后按 GITHUB/WORKFLOW 精确收口，不删除本 PM assigned 树。

## PM3078 原反证与安全交回（原件保留）

本任区间未扩大，完整 #2204 目标不变。原有续任依据的提前失效点已发生：Worker 首正常材料出现真实 Compile 反证，PM 发现首冻结混淆了“F10 不改原 Tag”与“空 Tag 是合法编译输入”。`CONFIG_FIELDS.md` 的 P0 入站合同明确“缺所需身份/tag 或矛盾对应失败且零产物”；原 `internal/xraymodel/compiler/inbounds.go` 的 `validateInboundIdentity` 在 Tag 为空时直接返回 `xray.compiler.inbounds_invalid`。Worker `runs/w12-3/freeze-22.log` 是实际失败原件，保存/Cancel/完整保值成功不能替代 Compile/source/Blob/ZIP 验收。不得据此声称必须增加 runtime Tag fallback、改变原身份 Binding 或拓宽原 compiler owner。

另一项实际输入错误是 PM 原始和 rev2 的 HY2 缺 `protocol_config:{"version":2}`。原 `internal/xraymodel/inbound/hysteria2.go` 的 `parseHysteria2ProtocolConfig` 必须收到仅含整数 version=2 的明确对象；transport 的 Hysteria version 不替代它。Worker `runs/w12-2/freeze-22.log` 保留第一次真实失败，其后只纠正自己的输入并保留旧原件。PM 的两版封存输入/字面预期尚未改动或亲跑，不得由 runner 隐式补协议、修改 oracle 或抹去失败。原入口与 hash 仍在上述材料段。

本次决定为同任务安全交接：连续性收益不足以支持继续实质实现、验收或新增派遣；原理由依赖的“正常合法 fixture”已不可靠，原接口/材料需重新核合同，立即修复或升档也不取消已发生的理解偏移。PM 仅核原来源、已发请求和单写者、保全成果并沿 PM→SUP 交回。SUP 指令 `sup2204-pm3078-safe-handback` 已明确不要求前任继续产品裁决、修复、验收或 merge，不撤销 PM3078/Worker3074；前任不再判断修正方案或创建 Worker 继任。下一可观察接续点是 SUP 创建唯一同任务 PM12-2204 继任，新任自己核完整 spec/合法输入，承接唯一 W12-2205 的原交接记录并管理原完整目标。

Worker 原交接决定为 mailbox3074，未创建继任、未验收。安全快照为 `63d32d30ca14eea5a3a61c21226decd712daeefd`，冻结 `17abe809` 为祖先，detached tree 干净；原 thread `01a17bd4-bd9a-7f92-8526-b9f18d4cbcfb`/turn `01a17bd4-bde3-7562-ae9a-f9be53d2ee73` 于本次 fresh 核验为 idle、completed、error=null，实际 sol/high，未将自然终态当交付。Worker 代码尚未集成产品分支，正常保存/Cancel/保值、六包 Go/Web build/export 单测为 Worker 已报结果；PM 尚未独立亲验这些新实现。完整 Compile、关闭重开、两来源正常 Blob/ZIP 与 PM 产品验收/merge 仍待完成。

Worker 的 `handoff.json`、`README.md`、`prepare.go`、`run.mjs`、`input.json`、`expected.json` 与每次失败/成功原件，均保留在 `/work/xui/.worktrees/w12-hostname-binding-2205/.local/hostname-binding/` 原址；PM 首接缝/Reference/封存输入及本次原请求和移交只在自己 `.local/hostname-binding/`。catalog/current 的已写但尚未发布集成草稿与其精确 diff、当前 Git 状态，以及现有请求/进程/端口和控制权事实，统一在 PM `/work/xui/.worktrees/pm12-hostname-binding-2204/.local/hostname-binding/pm-handover.md` 原址注明，不把草稿当接受结果。子链创建/换绑/归档/资源收口由唯一 PM 继任负责，SUP 不越级管理 Worker；原两树与 daemon 保留，无新增云/VM，不删除业务代码或保全材料。完整正常 Compile、关闭重开、同源 export/Blob/ZIP、PM 独立亲验与 merge 均仍未完成。

## 当前 PM3078 唯一继任区间与下一接续点

正式 PM12-2204 已沿 SUP 唯一 result 换绑为 `01a17bf3-395c-7971-adc5-76f302e6a8b0`，parent 仍为稳定 SUPERVISOR；原 PM 已归档，3078/接管报告3084已由 SUP 本人处理。原 Worker3074决定不取消，原 detached 快照与受限材料保全、尚未集成产品，由本 PM 独占管理唯一同任务继任；SUP 不联系或验收 Worker。当前创建者明确的本任三字段为：

```json
{
  "scope": "沿PM12-2204唯一同任务接替3078，保持完整#2204已有合法P0 TLS入站域名证书绑定与同source正常Clients原文件导出目标。先完整核首正常材料的空Tag编译与HY2 protocol_config反证、保存保值/合法正常Compile的边界，保留原输入及失败后冻结最小正确材料；实际换绑后接管唯一W12-2205既有交接3074并依原创建权安排其同任务继任，管理原树/原PR2206的完整实现与材料。产品集成、独立亲验、merge和Worker/资源收口仍由本PM负责，不拆新能力。",
  "end_condition": "本任先到合法正常材料前提/原合同最小纠正已发布并由唯一原Worker链实际取得，且取得首次完整正常服务/API/保存回读Compile/同源Blob集成checkpoint的可交清点；到该点在进入独立全能力验收前按DELIVERY三依据复议。若更早发生关键反证/owner或路径冲突、证明材料/返修增长、上下文负担或安全交回，同样复议并沿原链安排接续。完整能力目标保持，不因未完无限续任，不提前delivered/accepted。",
  "review_triggers": "空Tag保存与正常Compile、HY2协议对象、Frozen同源及最终认证语义不符；发现必须改compiler/identity或范围外路径、单写者冲突、原请求unknown；证明材料/返修明显增长、用户新约束、上下文或职责偏移。首完整正常集成点到界，扩段须先由SUP决定。"
}
```

本次复核仍在原区间：完整 spec/实际 CreateInbound→Patch→Frozen→BuildNodeIR→原 compiler/renderer/exporter 已核，两项反证的根因都是正常输入前置，最小纠正留在另版输入/本 Task 内，不改 compiler/身份或新增权限。连续性收益是已核原安全包、原 Worker 快照/脚本和两个独立 case 可直接形成原3074唯一接续；可靠依据为精确指派/allowlist、原输入与草稿 hash 未变、旧 turn 自然 completed/null/空队列、题内进程端口退出及实际换绑。下一接续点为发布该最小正确材料、原 Worker 实际 fetch/read/integrate 并取得首完整正常 service/API/同库回读 Compile/同源 Blob 集成 checkpoint；该点即本任到界，进入独立全能力验收前先向稳定 SUP 给三依据，由 SUP 决定扩段。更早出现新关键反证/owner-path冲突、证明材料或返修增长、上下文不可靠则提前安全交回，不因未完/下级active无限续任。原完整能力及最低材料保持，未宣称产品交付或 accepted。

## 原 Worker 63d32d30 署名结果保全（历史，当前合同以 PM 发布版为准）

## W12-2205 实施与当前核验

启动自证在 Worker `.local/hostname-binding/startup.json`：创建区间三字段与直接指派一致，实际 capi 自有 HOME/CODEX_HOME、sol/high、never/full、非空 turn 与 assigned detached HEAD 已核；所读冻结及实际集成 HEAD 均为 `17abe80973bf68cd3b4d1c614c56129f51341d5f`。当前只写本 Task allowlist 与本树受限材料；不创建辅助会话/branch/PR，不接其他能力。

直接复用真实 Certificates saved readers、同库 Transactor/GetTx、CreateInbound 完整深副本及原 standalone Patch；F10 在独立副本恢复原空 Tag，其他 caller 补 Tag 默认保持。首正常生产浏览器已保存 provider/两 hostname/明确第二 Profile、对 XHTTP+HY2 分别替换/追加并确认保存，Cancel 零 POST、完整配置/空 Tag/其他表保值通过；原件 `runs/w12-2/`。未写完整 consumer/重开/Compile/全部材料通过。六个相关 Go 包与生产 Web build 已通过，日志 `runs/build-first/`；早期缺 SPA staging/计数及 TypeScript 修正前失败原件同时保留。

首材料反证：本 Worker 初始 HY2 fixture 漏 `protocol_config:{"version":2}`，保存成功后真实 CompileFrozen 拒绝 `xray.inbound.hysteria2_invalid(path=protocol_config)`，失败原件 `runs/w12-2/freeze-22.log`。Worker 修正自己的 fixture 输入后继续，旧 DB/key/input 不改。PM 派前 rev2 独立 input 的 HY2 目标同样缺该协议 payload；原输入只读，需 PM 核输入与原 provider 合同后决定其独立输入修正，不能由 runner 隐式补协议配置或从产物反算 oracle。

本次材料反证触发区间复核，仍属原 #2205：有界续任到首完整正常服务/API/UI/source 集成 checkpoint。连续性收益是刚运行的完整列表保值与同 key 重开/immutable-source 适配共享当前真实保存值和已写 runner，立即交接将重复这条尚未完成的读源/consumer 核对；可靠证据是启动/allowlist/owner明确、五合法 TLS 组合保存测试与原源码复用已核、首正常保存原件完整、失败仅 fixture 缺明示协议 payload 且未冒 Compile 成功、旧 accepted/资源未触碰；失效点是该 checkpoint，或此前再次出现源/保值关键反证、必要路径冲突、材料明显增长或上下文不可靠。到点再次反思，不以未完无限续任；PM 独立 input 纠正保持直属链。

### 本任安全交回：空 Tag 的正常 Compile 路径反证

自己的 HY2 输入显式补 `protocol_config.version=2` 后，`runs/w12-3/` 正常浏览器保存/Cancel/完整列表与空 Tag 保值再次通过，但原 CompileFrozen 明确拒绝 XHTTP 空 Tag：`runs/w12-3/freeze-22.log` 为 `compiler.CompileInbounds: xray.compiler.inbounds_invalid: inbound tag is empty (inbound_id=w12-xhttp)`。真实 `internal/controller/drafts/preview.go` 的 `projectInbound` 传递 `persisted.Tag`；原 `internal/xraymodel/compiler/inbounds.go` 与 `minimal_routing.go` 拒空 Tag，且后续 Binding/export 依赖同一 runtime tag。此处未通过 Compile、immutable source 或完整 export/ZIP，不把原失败冒充通过，也不借 CreateInbound 自动补 Tag 改保存值。

这同时触发原续任依据的“关键反证/必要路径冲突”失效点；压缩恢复后复核仍然成立。原任务要求保 saved 空 Tag 与正常 Compile/export 完整闭环，而必要 runtime 投影/编译适配不在 Worker 精确 allowlist，普通组件补测不能解除关键依赖。没有充分依据继续扩段，按 DELIVERY 登记同任务安全交接，停止新增实现与验证，只整理已发请求、原件与单写者交回。请 PM→SUP 定向核上述真实路径，确定保存值保持不变时 runtime tag 的合法适配位置及必要路径授权，不能删除空 Tag 要求或用修改 fixture 的 Tag 绕过。

下一接续点：唯一同任务继任先核 PM 的明确裁决/新增必要路径与有效冻结；复用本树 typed scalar/F10/API/UI/真实保值成果，在原生成链解决空 Tag 的 runtime tag 与 Binding 一致性；随后补必要 UI/API 测试并用独立新 runRoot 跑完整重开、原 Compile、不可变 applied/saved 正常 consumer 与原 Blob/ZIP，保全部旧失败原件。PM 原 rev2 HY2 输入缺明示协议 payload 的 decision3072 仍待 PM 自己处理，不由 runner 隐式修正。

交回保留原 W12-2205/#2205、parent PM12-2204、assigned detached 树与完整目标，不新建能力、产品 branch/PR 或第二 Worker。启动配置/创建字段见本树 `startup.json` 和 PM 原 `worker-request.json`/`worker-result.json`；材料原址为本树 `.local/hostname-binding/`，现 runner 尚未完整通过。当前没有辅助会话、子链或已转交的产品执行权；收尾仅保全、记录现有进程/队列和本树可继续状态，完整目标不标 delivered/accepted。

直属报告 decision3073 与同任务 request-handoff3074 已落库，PM 通知队列 `01a17be2-24e0-7292-9ec7-58682c5adb52` 当前 queued，不冒已读或接受；3072 仍是原 PM fixture 输入问题。收尾定向读自己的 inbox/instructions 均为空。新增 export 单元测试 `runs/build-first/export-binding.log` 已通过，未新增未运行的 UI 测试当通过证据。受限材料 `README.md` 已补实际构建/运行命令、原件与已验/未验边界、同任务接续点；prepare/controller 可执行 700，入口/JSON/README/全部 runs 文件 600、目录 700，DB/key/input 原址保留。

单写者/执行权交回证据：本任未创建产品 branch/PR、子链或辅助会话；最后定向进程核验无本题 Controller/prepare/browser/runner/构建在途，assigned cwd 的两个 node 是原 MCP 服务，原 daemon/MCP 未停止。收尾只提交本树 allowlist 的当前实现快照与本结果段，受限材料不进 Git；自然 final 后原 turn 不再写业务。PM 按原 #2205/W12-2205 创建权安排唯一同任务继任，继任先核实际 HEAD/冻结与关键路径裁决再承担单写者；完整目标、待测试/待验收和所有旧资源保持。

## W12-2205 3074 继任实际结果（当前）

同一 unique request/result 已换绑到独立非fork thread `01a17c1d-a251-7712-addd-3d67f7cf64d4`，正式parent仍PM12-2204，native parent/fork均null；sol/high never/full、原assigned detached及旧自然completed/null/空队列与归档complete已核。实际fetch/read当前Task576a717c及完整适用spec，三个已发布docs集成到e057003c，两侧原件与63署名结果保全在successor3074/docs-originals，本页保全段不作当前实现裁决。

复用63快照的真实F10/handler/root/UI/Frozen消费；新增正常生产路由五合法TLS目标/index presence/common错误与真实保存失败测试、组件Cancel/append/失效/迟到结果/原手填/同Blob及ZIP请求失效检查。六Go包除首次新增HTTP测试探针未提供SPA的失败外均通过，该探针补实际SPA后HTTP包通过；组件初次探针使用错Node/未定义signal已按实际REST签名修正，后来两次通过。失败日志原件保留，不改产品语义。ZIP请求摘要现在明确hostname_binding模式、所选source和public port，不从空manual host或当前Draft拼地址。

新材料仅在本树受限`.local/hostname-binding/material-rev3/`：独立正常XHTTP+HY2合法Tag与独立exact version=2协议对象、另版空Tagcase、复制适配原prepare/run及字面expected/README/hash；支持PM两个rev3输入/预期和新runRoot，不改原材料。正常完整生产运行与空Tag运行仍待执行；原63/PM seam不冒产品验收，compiler/身份未改，无外部云/VM/Push。首次完整正常集成按本任区间checkpoint与三依据复核。

本次上下文恢复复核：仍在原正常集成checkpoint之前，正常新run已完成两阶段绑定保存、独立Controller/browser同库回读和原CompileFrozen的readonly applied fixture，未完成正常编辑Compile/Blob/ZIP。连续性收益是当前sealed runner、页面与同源快照的具体执行链可直接核折叠组探针并继续，立即交接会拆断这条尚未收齐的consumer证据；可靠依据是当前576a完整合同/allowlist和两case封存未变，compiler/identity未改，空Tag旧样例仍仅作保值而不作正常Compile输入，失败明确是原UI折叠组未展开。决定仅有界续到首次完整正常checkpoint，或探针之外的新关键语义/owner-path反证、返修明显增长时提前交回；不以未完自动滚动。失败worker-normal-1原件与当前无残留题内写者保留。

### 首完整正常集成 checkpoint 与本任有界接续

material-rev3/runs/worker-normal-4/result.json 真实passed：三独立Controller PID/browser，同DB/key原界面保存/重开/再绑定/编辑/原Compile；XHTTP+HY2的applied与saved_draft raw、base64、两个native及正常二Client ZIP均实际下载，同次artifact原字节一致，读侧保原其他表，真实SQLite保存失败500且原Draft/确认保状态。只读applied fixture来源于原CompileFrozen/revision，不冒Push/Node运行。前三个失败run保原：折叠组未展开、native探针误用旧vnext/servers结构、ZIP添加中reload丢本地集合；仅另版runner探针修正，字面输入/预期与产品语义未改。进程closure-audit.json核三Controller已退出，无本题runner/browser写者。必要API五合法TLS目标/mandatory index/common错误/失败、组件Cancel/失效/迟到/同Blob与ZIP模式摘要，以及原保存/export回归和生产Web build已通过，失败与通过日志均原址保留。独立空Tag新版case尚未运行，PM独立验收/产品集成/merge均未进行。

本任区间/触发：首次完整正常集成checkpoint，原完整Task仍缺独立空Tagcase和最终材料交清。决定有界续到这一个封存拒绝case与最终交付，不扩第二能力；连续性收益是相同已验证入口/同库重开保值与原Compile路径可以直接运行已另版封存的空Tag支线，立即交接会重复这一具体runner和原错误契约核对；可靠依据是当前576a合同/allowlist和四literal seal未变，正常成功与三个探针失败边界清楚，compiler/身份未改、无旧空Tag正常成功前提、实际全部正常Controller已退出。明确失效点为一次空Tagcase及README/hash/代码/原件控制权真实交PM后的delivered/final；若该支线发生新语义/owner-path反证、证明返修明显增长或上下文不可靠，立即沿原同任务链交回，不再滚动续任。本checkpoint同步向直属PM提交反思，不以普通ack作审批；PM进入独立全能力验收须由稳定SUP决定其扩段。

### 最终 Worker 完整交付（PM 尚未验收）

同一新版入口的独立emptyTagcase `material-rev3/runs/worker-empty-1/result.json` 真实passed：两个新Controller PID/browser，同DB/key绑定保存/回读完整保空Tag；原HTTP Compile失败无final JSON，原CompileFrozen精确 `compiler.CompileInbounds/xray.compiler.inbounds_invalid/inbound_id=w12r3-xhttp/inbound tag is empty`，整个FrozenCompilation零值、revision数不增，SQL其它状态保值。两正常case input/expected hash未改，原9份startup/handoff/script/input/README/binary等hash复核全部相同，全部旧runs/PM材料不动。五成功运行Controller PID现均不存在，final-process-audit.json无本题runner/browser/prepare/Controller；原daemon/MCP继续正常保留，不以此证明VM idle。

完整Task的F10/API/正常UI/同source exporter原实现、必要五合法P0 TLS API/index/失败测试、组件Cancel/失效/迟到/Blob/ZIP测试和两case最小可运行prepare/run/input/expected/README/delta/hash及所有成功失败原件在原assigned detached树真实交直属PM12-2204。材料绝对入口 `/work/xui/.worktrees/w12-hostname-binding-2205/.local/hostname-binding/material-rev3/README.md`，最终delivery.json给完整HEAD/Task576a/current-catalog576a/代码差量及hash。当前原合同、compiler/身份/高级unsupported、manual缓冲/端口、完整保存保值、单Frozen来源、所有非目标与资源边界均保持。正常applied仅readonly fixture，不冒Push/Node运行。未将Worker测试或旧63快照标PM接受；PM用独立rev3两case、自己的新DB/key/runRoot亲验、集成唯一产品branch/PR2206、接受/merge及正式资源收口。

本任有界接续点已到：独立空Tagcase与完整入口/原件/当前代码/进程控制权交清后按原生命周期delivered并自然final，不再开始新段或等待普通ack。无辅助Role/新daemon/branch/Issue/PR/云/VM，无业务代码删除；Worker停止写入，剩余仅PM独立全能力验收/产品集成/merge/归档及资源尾项，由PM在稳定SUP已决定其区间后执行。
