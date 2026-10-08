# Hysteria2 入站 typed masquerade

## 能力与正式责任

integrating PM `PM06-1865`，直属 `SUPERVISOR`；[Issue #1865](https://github.com/wcyws/xui/issues/1865)、[tracking #298](https://github.com/wcyws/xui/issues/298)。原始完整指派：`/work/xui/.local/supervisor-hysteria-masquerade-20261004/assignment.md`。本合同 v1 扩充原 C14-F08 已交两字段子集，保留其所有现有行为。目标为已有 Hysteria2 入站的八个 masquerade 字段经原 typed Draft/JSON 工作区 Save、同库进程与页面重开、Compile、原网页显式 Push 到固定官方 Core，并证明实际 HTTP/3 响应变化与原合法身份隧道保持。

PM 对领域/current/catalog、唯一 Worker、独立生产验收、唯一产品 PR 合并及完整资源收口单写负责。Worker `WORKER-PM06-1865` 只实现本内聚 provider/consumer 结果，返回连续产品提交与 `.local` 最小证据，不创建第二 branch/PR，不写 PM 文档或 catalog，不使用辅助 agent。初始选择 `gpt-6.1-sol/high`：已有跨层 transport carrier 和 typed renderer，普通有界类型扩充；难点与升档由 PM 按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)处理。

唯一产品 branch `codex/pm06-hysteria-masquerade-1865`；PM assigned `/work/xui/.worktrees/pm06-hysteria-masquerade-1865`，基线 `d16e4c6ca82b5ed721d699634aaa33ce3f844156`。Worker assigned `/work/xui/.worktrees/worker-pm06-hysteria-masquerade-1865`，detached 于包含本合同的冻结提交，由 PM 实际创建后在 Issue 记录准确 SHA/thread/turn/配置/列表回执。原箱 `/work/xui/.local/role-mailbox/state.sqlite3`；本人/上级标识分别为 `WORKER-PM06-1865` / `PM06-1865`，统一入口及首次核验/status、checkpoint、delivered/final 见 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。PM thread `01a10715-74f5-7aa2-898c-567752deac37`，Supervisor thread `01a10622-4c6a-7dc0-ba3e-b7c7925d6485`。

## 必读与真实调用链

从 assigned `docs/README.md` 唯一启动链完整读 USER_REQUIREMENTS/DELIVERY，再以本文件为 Worker route。读取 [PRODUCT](../../../core/PRODUCT.md) 的 P0/高级配置与用户身份/中心保存与节点应用，[CONFIG_FIELDS](../../../core/CONFIG_FIELDS.md) 的传输安全分层及 9.1 Hysteria2 入站，[ARCHITECTURE](../../../core/ARCHITECTURE.md) 的总体框架/单一生成路径/依赖方向；本次涉及完整 current 合同 C14-F01/F02/F03/F08、C17-F02/F03、C12-F10、C11-F04、C10-F02/F06、C02-F18/F20，按 catalog 定向核 CSV/MD，再取各 owning PM 的具体 task。C10-F02 镜像仅措辞不同、语义一致，不在本次授权 catalog 行内，保持原合同并给 PM 证据。Worker 不读/管理/等待 Zcode。

真实链为原网页 `texts.inbounds` → C02-F18 → C10-F02/F22 保存真实 Document → GET 同库重开 → C10-F06 同事务冻结 Document/PM04 Client 与 Binding → C11-F04 → C12-F10 → C17-F02/C14-F08 → C17-F01 final JSON/maps/Trace → 原网页 Deployments 显式 Push/同次 Frozen/revision/策略/Bundle → SSH/SFTP/CLI/UDS/Agent → 官方 Core。生产跨层已完整携带 `transport.Config`；不为扩字段改 API、持久服务或 DB schema。BuildHysteria2InboundIR 新增字段须复制原 Hysteria arm/masquerade/scalar pointers/headers map，renderer 产物与源 carrier 分离；不能只确认局部签名。

当前入站认证继续原 PM04 全局身份 `HY2Auth`/`XrayUserStatIdentity` 和独立 Binding，经真实 projection/`settings.clients` 到官方 Hysteria validator；入站 renderer 不输出 transport auth/共享口令，不更改资格、策略、账本或受控重载语义。原 #1865 未新增 Auth 的历史事实保留；[#1920](outbound-hysteria-auth.md) 新增共享 typed Auth 仅用于出站上游输出，入站可保存但不消费为第二认证来源。masquerade 只响应普通或未成功认证 HTTP/3 请求；合法 tunnel 仍沿原 auth/StreamDispatcher。

## 精确输入、输出与 presence

保留 `HysteriaSettings.Version uint32`、`UDPIdleTimeout uint32` 和其原 JSON 命名；新增 `Masquerade *HysteriaMasqueradeSettings`，persisted tag 为 `Masquerade,omitempty`。新增结构的字段和 persisted/output 命名如下，wire 产物可使用同形独立 typed JSON 结构，不用 opaque RawMessage 或 map passthrough：

| Go 字段 | 类型 | persisted key | Core key |
|---|---|---|---|
| Type | `*string` | `Type` | `type` |
| Dir | `*string` | `Dir` | `dir` |
| URL | `*string` | `URL` | `url` |
| RewriteHost | `*bool` | `RewriteHost` | `rewriteHost` |
| Insecure | `*bool` | `Insecure` | `insecure` |
| Content | `*string` | `Content` | `content` |
| Headers | `*map[string]string` | `Headers` | `headers` |
| StatusCode | `*int32` | `StatusCode` | `statusCode` |

所有新增字段 `omitempty`，未提供/null 解码为 unset；显式空字符串、false、0、空 headers `{}` 保留。masquerade 未提供/null 省略，显式 `{}` 保为 `{}`，不自动 seed type 或清除非当前 type 的字段。Go/JSON int32 自身拒绝非整数或溢出；仅 JSON 语义保真，不承诺空白字节不变。输入不 trim/case-rewrite、不补 Core default。Clone 保指针与 map 的值/presence，包括明确 map 空值，不别名原输入或重复 renderer 输出。

`HysteriaSettingsJSON` 保原 `version` 与 `udpIdleTimeout`，新增可选 `masquerade` typed JSON object。原 Version 必须2；timeout 0→60 **仅输出**，原 typed Save 的0保持；2..600保持。未配置 masquerade 的两字段 JSON 与旧 inbound/outbound 完全相同。

## 最小验证与 side 边界

renderer 保 `ValidateTransport(KindHysteria, config)` 优先，其后校验原 side；任何失败为原 typed DomainError/zero output，context 只给 side/path/validation_code，不输出输入内容、URL、headers 或凭据。新 finding 用 transport 命名空间与准确 `config.hysteria.masquerade.<field>` path，原稳定 Code/Path 排序保持。

- Type unset/空/`404`/`file`/`proxy`/`string` 合法；比较按官方 `strings.ToLower`，保 authored 拼写、不 trim。未知 type 返回稳定 finding。
- file 要求明确非空 Dir；不探测目标 Node 文件、不要求绝对路径。文件由 Node 的 Core 进程读取，目标已有目录/权限为显式前提；不自动创建、部署或分发文件。
- proxy 要求明确 URL，`url.Parse` 成功、scheme 为 http 或 https、Host 非空；这是可运行 ReverseProxy 的基本输入，不做网络/证书预检、白名单或重试。RewriteHost/Insecure 按官方值消费，false 明确保留；不可达目标保官方502。
- string 允许未提供 Content/Headers 与空内容；StatusCode unset/0为Core默认200，非0仅接受实际 pinned HTTP/3 writer 支持的100..999。1xx由Core先发informational header、写body时补200，204/304按HTTP语义不发送body；不照抄面板599上限或擅改值。StatusCode只在string分支校验；其他分支保留未消费值，不自动清除。
- 不复制 headers 全validator、探测文件/URL、自动修正类型或恢复历史兼容。JSON 未知字段沿工程现有忽略惯例，不声明 `xForwarded` 支持。
- 新 masquerade 为入站字段。`SideOutbound` 收到非nil Masquerade（包括空对象）明确返回 `transport.hysteria_masquerade_side_unsupported`，path `config.hysteria.masquerade`；不静默丢弃或输出未消费值。原 #1865 无masquerade出站的两字段兼容证明保持；新增上游 Auth consumer 取 [#1920](outbound-hysteria-auth.md)，其缺省/空 Auth 仍保持旧输出，本入站 masquerade 合同与历史证明不扩。compiler共享消费者测试须证明该边界与失败零产物。

普通类型/内部clone组织由Worker择优，若观察与本冻结冲突给PM原假设、真实证据、影响和最小调整，继续其余独立部分；仅真实授权/产品/ownership冲突沿PM→Supervisor。无获准未完成债。

## 精确单写 allowlist

Worker 可修改以下产品文件；注明必要条件的文件只有证明 carrier/消费缺口时才修改，多数已有路径不需改：

```text
internal/xraymodel/transport/transport.go
internal/xraymodel/transport/validation.go
internal/xraymodel/transport/hysteria.go
internal/xraymodel/transport/hysteria_masquerade.go             (新增类型/clone/最小校验)
internal/xraymodel/transport/hysteria_masquerade_test.go        (新增)
internal/xraymodel/transport/hysteria_test.go                   (旧合同仅必要适配)
internal/xraymodel/transport/hysteria_external_test.go          (仅必要真实caller证明)
internal/xraymodel/inbound/hysteria2.go
internal/xraymodel/inbound/advanced_clone.go                    (仅新增Hysteria拷贝)
internal/xraymodel/inbound/hysteria_masquerade_test.go          (新增)
internal/xraymodel/compiler/inbounds.go                        (仅真实输出必要接入)
internal/xraymodel/compiler/outbounds.go                       (仅共享类型兼容)
internal/xraymodel/compiler/hysteria_masquerade_test.go         (新增)
internal/controller/drafts/hysteria_masquerade_integration_test.go (新增实际链)
internal/controller/drafts/types.go                           (仅已有carrier必要适配)
internal/controller/drafts/document.go                        (仅已有carrier必要适配)
internal/controller/drafts/replace.go                         (仅已有carrier必要适配)
internal/controller/drafts/frozen_compilation.go              (仅已有carrier必要适配)
```

PM 单写文档 allowlist（只本能力新增接口/可用性/证据，不改永久owner/points）：

```text
docs/pm/PM06/README.md
docs/pm/PM06/PLAN.md
docs/pm/PM06/REFERENCE_NOTES.md
docs/pm/PM06/workers/hysteria-inbound-masquerade.md
docs/pm/PM06/workers/C14-F08.md
docs/pm/PM06/workers/c14-f03-validate-transport-337.md
docs/pm/PM06/workers/c17-f02-stable-identities.md
docs/pm/PM06/workers/C17-F03.md
docs/pm/PM05/README.md
docs/pm/PM17/README.md
docs/pm/PM16/README.md
docs/core/STATUS.md
docs/core/ARCHITECTURE.md
docs/catalog/active_function_ownership.csv
docs/catalog/FUNCTION_CONTRACTS.md
docs/catalog/active_call_edges.csv
```

CSV/MD仅 C14-F01/F02/F03/F08、C17-F02/F03、C12-F10 的 input/output/responsibility/state_contract/test/paths/active_worker_task/calls 字段；call edges仅实际变化边及reverse。现有调用边无变化就不改。产品与必要current/catalog同一PR。Worker证据只写本 assigned `.local/` 或 `/work/xui/.local/pm06-hysteria-masquerade-1865/worker/`，普通工具/缓存全部归本任务，不执行或改写旧fixture/VM。无web/security/rawpatch/身份策略/runtime/deployment/go.mod/go.sum、通用规则或用户产品文件修改权限。无业务/fallback/compatibility删除授权，原404与所有旧行为保留。

## Reference 已核依据

PM 实读且共享 checkout 干净：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_method.go:747` 完整 Masquerade/HysteriaConfig/Build 与 `transport/internet/hysteria/{config.proto,hub.go,dialer.go}`；`hub.go` 的 AuthHTTP→validator→StreamDispatcher 与 fallback handler说明认证和HTTP3分支独立，dialer只读取Auth而不消费masquerade。Core Build映射八字段并将timeout0渲染60；Listen按lowercase Type选择404/file/proxy/string。实际HTTP3依赖为 apernet/quic-go `6c6cc9bcb716`，其 `http3/response_writer.go` WriteHeader接受100..999，原始定向读取副本在本题.local。

3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/schemas/protocols/stream/hysteria.ts`、`frontend/src/pages/inbounds/form/protocols/hysteria.tsx` 仅采用字段组织；不采自动seed、type切换删除、另一个Auth或pinned Core不存在的xForwarded，不照抄其statusCode范围。详细取舍见 [REFERENCE_NOTES](../REFERENCE_NOTES.md#hysteria2-masquerade)，共享Reference只读，无新manifest ID。

## 足够完成的证据与收口

Worker 最小证明：typed eight字段与presence/headers往返；默认无masquerade的原JSON/timeout语义；真实C12-F10原输入和输出/重复renderer隔离；同库真实Draft Save→关库重开→PM04身份/Binding→CompileFrozen→BuildNodeIR/Compiler完整产物含八字段/maps/Trace。代表性未知type、不完整proxy/file、string非法status及outbound非nilmasquerade错误零产物足够，不做穷举或全局矩阵。可复用现测试真实fixture/provider，以新增本题集成测试覆盖必须链；不运行旧.local/VM。运行受影响transport/inbound/compiler/drafts包与必要build、gofmt/diff-check，已通过且无新变化不扩大测试。首次真实集成证据report checkpoint，返回提交/路径/命令/log/反证与所有资源映射后delivered并自然final，交PM验收。

PM 独立使用fixed产品代码正常production executable嵌入SPA、真实SQLite和新隔离Node。原JSON编辑string→Save、真实SQL失败保本地输入代表例、同库进程新页面重开、Compile只读/零隐式SSH，再原网页显式Push；HTTP3实际status/header/body由新配置变化，Push前旧响应保持。对file新准备目录真实内容、proxy新HTTPS上游及rewriteHost/insecure各选必要正负控，默认未配置404保持；各分支合法Hysteria2身份新隧道可用、错误身份不得取得隧道。预备TLS文件、Node/current身份Binding/A-B、system-manager隔离明确披露；不宣称TLS/Profile/file deployment/宿主systemd/专用表单已交。

PM形成能力集成checkpoint后无blocker继续独立review和唯一PR合并；核fixed/tested/review/merge产品blob一致，收口Issue/tracking和current。核Worker自然completed/error=null/final，accept、精确archive及archived列表读回。全部新attempt/DB/cache/bundle/空目录/raw symlink/外部工具副产物以机器manifest和小映射保全，Worker全部detached Git对象用完整bundle校验后正常回收干净树。PM原assigned树交Supervisor，shared/旧.local/ref/bundle/c002/1498/VM/PRIVATE/public H-R与独立1856、维护1821/1840/1842保持，旧accepted Role不重启。全部能力和尾项完成才PM delivered/natural final，管理者仅等下级时自然结束turn。

## PM 独立验收与交付

固定 Worker `c19e84616fc13722fa26f1083cb7e1951f6d4169`，PM 接入 `78e5bf35e14c6e64479dc59f7cde57ad03f75353`；9个产品文件 blob 完全相同。Worker只新增typed对象、clone、基本检查、renderer和C12-F10必要复制；原Draft/HTTP/Compiler载体已完整携带，无这些生产路径、Web、API、DB schema或依赖改动。PM逐文件独立审查实现与全部新增测试，独立运行四受影响包通过，正常生产 Controller 构建通过；`fixed-tested.json`保存源码blob与实际生产binary/embed digest。唯一PR、最终review/merge head及Worker/Git/资源事实取 [#1865](https://github.com/wcyws/xui/issues/1865)终包，不以本文预写未来尾项。

真实 Worker/PM集成使用原HTTP PATCH→迁移后SQLite/Draft→关闭并重新打开同一个DB→原GET→同次PM04身份/Binding→CompileFrozen/BuildNodeIR/Compiler→完整final Config/JSON/maps/Trace及原HTTP Compile。八字段、非当前type字段、显式false/0/空headers与对象presence保持，原timeout0保存而仅输出60；代表无URL proxy失败为零整体产物且保存值/DB保持。新对象/scalar/map与source和重复输出隔离，原认证/default/未配置outbound保持、non-nil outbound masquerade明确typed finding。

PM新生产证据根 `/work/xui/.local/pm06-hysteria-masquerade-1865/runs/m-1765489299`，全部只运行本题新工具/资源。正常production executable嵌入SPA，真实14 migrations/SQLite/Node/SSHtrust/current PM04 Client/Binding/A-B。Playwright只操作原网页JSON textarea、Save、Compile、Open explicit Push与手动Refresh，无API interception/mock或最终JSONmasquerade注入。真实SQL trigger使第一次Save500，local四组/metadata和中心14表/Node DB/runtime/SSH计数保持；恢复后原PATCH只提交inbounds。Save只改Draft、Compile只读、原applied不变，零隐式SSH/Apply；真正关闭Controller并以同库同key重新启动，关闭页面后新页面GET和Compile八字段完整。

七次原网页显式Push实际202/Task→同次Frozen/revision/策略/Bundle→SSH/SFTP→CLI/UDS→真实Agent/官方Core→整体succeeded/applied。每次Save/Compile后、Push前旧HTTP3响应保持，实际Push后行为如下：

| 原typed配置 | 实际HTTP/3响应 |
|---|---|
| 原未配置masquerade | 404与原`404 page not found` |
| string全八字段，status201 | 201、`X-Masquerade:first`/空header、`masquerade-one`；无关Dir/URL和false保输出 |
| string status0 | 原保存0/输出0，实际200、第二header和`masquerade-two` |
| file，新目标目录`site/probe` | 200、真实`prepared-file-1865`内容 |
| proxy，新self-signed HTTPS，insecure=false | TLS证书校验失败，官方502/空body |
| 同proxy insecure=true/rewriteHost=true | 200、上游header与实际上游Host、`/base/probe` |
| 同proxy rewriteHost=false | 200、保原`front.masq.test` Host、`/base/probe` |
| 再次unsetmasquerade | 原404恢复 |

所有响应由实际HTTP/3 QUIC客户端读取，探针信任明确准备的server CA，未跳过入口TLS。含原baseline的8个配置分别启动新官方Hysteria2客户端进程：每个合法PM04身份经原validator/StreamDispatcher返回真实TCP marker，错误身份每次不得取得隧道。身份/Binding、A/B、已入账历史/水位与原Bundle保留，成功Push仅推进应用引用、不修改已保存version/time。官方Core SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`、版本`26.7.28/5ca6f4b/go1.26.5`独立核验。

明确前提：新隔离Node DB/meta/counter/service/API、SSH credential/trust、current Client/Binding及A/B1GiB由工具准备；TLS PEM文件与入口probe CA、原baseline Push/history、file目录和新HTTPS上游均明确准备。固定Core默认Freedom阻断私网；本次marker仅由已有typed Freedom规则准许精确127.0.0.1/32 TCP端口，不改身份/认证或产品默认。`proot`和本Node systemctl/busctl工具只隔离宿主daemon，实际Core进程/proc/API/Stats与生产CLI/Agent仍运行，不证明宿主systemd/Bootstrap、TLS/Profile管理或文件分发。

全部失败/预备/成功attempt保全：production-01在默认404与原身份成功认证后，因工具未准许私网marker失败；按真实Core反证只修新工具前提。production-02新隔离baseline默认404/合法与错误身份通过；production-03上述完整新生产终验21.15秒通过。早期本地proof编译遗漏unused import/overlay路径的真实日志保留；无产品返修、旧角色重启或旧fixture/VM运行。PM实际最小命令：

```sh
source /work/xui/.local/pm06-hysteria-masquerade-1865/env.sh
XUI_HYSTERIA_EVIDENCE_DIR=/work/xui/.local/pm06-hysteria-masquerade-1865/proof/independent-packages \
  go test -count=1 ./internal/xraymodel/transport ./internal/xraymodel/inbound \
  ./internal/xraymodel/compiler ./internal/controller/drafts
./web/build-production.sh
# 固定产品提交接入后，正常已构建的同一SPA无变化，重新go build实际Controller。
go build -o web/xpanel-controller ./cmd/xpanel-controller
go test -overlay /work/xui/.local/pm06-hysteria-masquerade-1865/production-overlay.json \
  -c -o /work/xui/.local/pm06-hysteria-masquerade-1865/proof/production.test ./internal/controller/app
XUI_PROOF_HEAD=78e5bf35e14c6e64479dc59f7cde57ad03f75353 \
  /work/xui/.local/pm06-hysteria-masquerade-1865/proof/production.test \
  -test.run '^TestHysteriaMasqueradeEmbeddedSPAOriginalPush$' -test.v -test.timeout=8m
```

overlay仅新增/复制本地`_test.go`工具，不改正常production executable或产品源码；旧已accept工具只读复制依赖/helper，不执行旧测试函数。主要持久证据：根`fixed-tested.json`/`independent-production-acceptance.json`；`proof/independent-packages/packages.log`、`proof/attempt-production-03/production.log`；新run的`production-proof.json`/`browser-proof.json`/`browser-network.json`/两截图、`compiled-*.json`/`official-check-*.log`/`completed-*.json`/`HTTP3-*.json`/新DB与Bundle。全部资源机器manifest、小映射、完整Git bundles与自然final/验收/精确archive/normal回收读回由本PM在原Issue收口；PM原assigned树交Supervisor。专用表单、出站、TLS/Profile及文件分发仍后继，无获准未完成债。
