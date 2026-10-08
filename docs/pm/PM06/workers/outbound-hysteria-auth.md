# 已有 Hysteria2 出站上游认证与四字段表单 — #1920

## 结果与唯一责任

合同 v1。原始完整产品 assignment 为 `/work/xui/.local/supervisor-wireguard-form-20261008/next-product-assignment.md`，只读，PM/Worker 必须完整实读；本文件冻结普通交互、材料和亲验安排，不代替原来源。

integrating PM `PM06-1920` 直属 `SUPERVISOR`，唯一 Worker `WORKER-PM06-1920` 直属本 PM。任务 [#1920](https://github.com/wcyws/xui/issues/1920)，领域 [#298](https://github.com/wcyws/xui/issues/298)，Web 消费入口 [#5](https://github.com/wcyws/xui/issues/5)。永久 PM05/PM06/PM16 ownership 不变。

唯一结果：在当前 local Draft 明确选择已有 Hysteria2 出站，表单编辑上游 address/port 及 Hysteria transport Auth/UDPIdleTimeout，沿原 Submit/local→Save→同 DB/key 新 Controller 进程和新浏览器实际四控件回读→Compile；该完整 Compiled.JSON 原样交 pinned 官方 Core，取得受认证上游的专属 marker，再仅经本表单改错 Auth、Save/Compile，以新 Core 连接证明不得取得 marker。保现入站身份、策略、账本、历史、全部原表单。无未完成债。

产品基线 `fb350c262f3eaf8ad74850a3086a8830b36e9700`；唯一产品 branch `codex/pm06-outbound-hysteria-auth-1920`，PM assigned `/work/xui/.worktrees/pm06-outbound-hysteria-auth-1920`。PM 从包含本合同的冻结提交分配唯一 detached Worker `/work/xui/.worktrees/worker-pm06-outbound-hysteria-auth-1920`；Worker 返回小步已验证提交，PM 串行集成同一分支/PR。精确冻结 SHA/thread/turn/config/列表证据落 #1920 与 PM 本题 `.local`，不预写启动或验收成功。

Worker 初始 `gpt-6.1-sol/high`、never/full：合同与真实传递链已明确，typed 字段/side 输出和四字段控件复用现接口；正常生产和 Core 证明材料随同结果交付。普通实现自主；难点变化按 DELIVERY 在原任务处理。PM actual `gpt-6.1-sol/max`、root 自有 `HOME=/root`、`CODEX_HOME=/root/.codex` 原服务，不复制认证，不用辅助 agent。

统一 `/work/xui/tools/role-mailbox/role-mailbox` 和 `/work/xui/.local/role-mailbox/venv/bin/python`；消息箱 `/work/xui/.local/role-mailbox/state.sqlite3` 不直读。本人/直属上级标识如上；通信、attention/逐条 handle、首次 status、checkpoint、交付/自然 final 取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次核实际 root/env/config/thread/非空 turn、model/effort/权限、assigned detached/HEAD 与持久列表并报告理解和下一动作。Worker 首次取得真实集成证据向 PM checkpoint；PM 能力集成 checkpoint 向 Supervisor。checkpoint 无阶段审批。

## 完整适用合同与真实链

启动从 assigned [docs/README](../../../README.md)→完整 USER_REQUIREMENTS/DELIVERY→本 Worker route 及完整原 assignment。读取 PM06 current、PM16 WEB 的完整 Typed Draft workspace 和原 [draft-workspace-ui](../../PM16/workers/draft-workspace-ui.md) 完整消费行为；PRODUCT 产品/P0/高级身份/中心保存与节点应用/中转内部凭据/非目标及边界，ARCHITECTURE 总体/单一生成路径/依赖方向，CONFIG_FIELDS 传输分层/9.2 Hysteria。catalog 完整 C14-F01/F03/F08、C13-F07、C17-F02/F03、C29-F04/F06；CSV 与 MD 镜像核同文后只读一次。PM05 [C13-F07](../../PM05/workers/c13-f07-build-hysteria2-outbound-ir-933.md) 与 [入站 masquerade](hysteria-inbound-masquerade.md) 的有效 provider 合同按本次 outbound Auth 新边界使用，旧验收不重跑。按动作取 GITHUB/WORKFLOW，Worker 不读/管理/等待 Zcode。

真实链：C29-F04 `texts.outbounds`→C29-F06 新 OutboundHysteriaEditor→原 `editGroup('outbounds',...)`→原 PATCH/typed Save→`drafts.OutboundConfig.Hysteria2.Transport.Hysteria`→`preview.outboundCarriers`→BuildNodeIR/C13-F07→CompileOutbounds/C14-F08(SideOutbound)→`streamSettings.hysteriaSettings.auth`。address/port 仍由原 Hysteria2 arm 输出 `settings`。这些现有传递与 renderer 注册均真实存在，其他生产文件只读，不重复映射。

## 输入、输出与入站边界

只选择当前 local `protocol=hysteria2`、普通对象 `hysteria2`、其 `transport.Kind=hysteria` 与普通对象 `transport.Hysteria`。坏 JSON/数组/目标臂/相关 transport shape 保原 JSON 并禁相关表单，不修复。identity 五字段 `id/tag/protocol/send_through/dependency_outbound_id`、`hysteria2.version`、`transport.Hysteria.Version`、`security.Kind` 实际原值只读，含 absent/null/非法 token；不 seed 或改为 2，不切 protocol/transport/security。

新增 typed `HysteriaSettings.Auth string`，精确持久键 `Auth`，采用 `json:"Auth,omitempty"` 保旧缺省表示。新增 wire `auth,omitempty`，仅 SideOutbound 非空原 string 输出；缺省/空保持旧无 auth 输出。字符串不 trim、不设必填/默认、不生成、不关联 PM04 Client 或 Relay credential，不加别名。原 Go string 解码/null、typed Save 零值/unknown 剔除行为保持，local 词法保真不宣称 DB 字节保真。

共享类型在入站可保存 Auth，但 SideInbound 不输出 `auth`，不新增第二口令。原 PM04 GlobalClient.HY2Auth/Binding→projection→`settings.clients`/官方 validator 继续唯一入站认证来源，稳定身份/maps 和既有入站表单保持。原 Version、timeout 0 或 2..600、验证排序与 typed no-leak 错误、非法 side、出站非 nil Masquerade（含 `{}`）拒绝不改。timeout 0 仅输出 60，不回写 Draft。Auth 不复制官方完整 HTTP/认证校验，不新增探测。

## 四字段交互

明确已有 selector→Edit→一个 local dialog；“Upstream address and port”放 address/port，“Hysteria transport”放隐藏 Auth/UDPIdleTimeout，两组均直接可见，不新增 advanced 项。四成员沿现 XHTTPField 的 Keep original/Set value/Unset，默认 Keep。Auth 原值摘要隐藏、Set 用 password input，取消/折叠/操作切换保编辑，不进日志/公开证据；原明确 JSON/Compile 查看能力保留。

| 字段 | local/typed 键 | Set 表示 | wire |
|---|---|---|---|
| address | `hysteria2.address` | 原 string，不 trim | `settings.address` |
| port | `hysteria2.port` | 精确 JSON 整数 1..65535 | `settings.port` |
| Auth | `hysteria2.transport.Hysteria.Auth` | 隐藏原 string，不 trim | 仅 outbound `hysteriaSettings.auth` 非空原值 |
| UDPIdleTimeout | `hysteria2.transport.Hysteria.UDPIdleTimeout` | 精确 uint32 0..4294967295；业务范围交原 Compile | `hysteriaSettings.udpIdleTimeout`，0 仅输出 60 |

Keep 完全不写；Set 仅该成员；Unset 仅移除该键。Cancel/no-op 保原 local 文本；有差异通过既有 lossless-json 保未编辑 presence/null/empty/数字 token、原字段/顺序/其他出站与其他三组。只 Submit 原 `editGroup`，不 HTTP/Save/Compile/Push。新控件沿原 `formsEditKey`，全部十一原表单加本题共十二表单 Submit 含 no-op 双向失效，文本/目标/Node/API/pending/Save/重读/恢复与旧异步生成隔离保持，core/raw 独立编辑不扩失效。

原 Save 失败保 local；Compile 读已保存值；只有原显式 Push 应用。TLS/FinalMask/其他 arms 与 sibling sockopt/xmux/mux、组/默认出站/身份 BindingA-B/历史不改。本题不创建删除复制重排、补完整 TLS/advanced/WARP/Relay/Profile，不改 API/schema/Push/SSH/Agent/renderer 安全策略，不新增自动保存、轮询、重试或通用表单框架。无业务/fallback/兼容删除授权。

## 精确单写路径

Worker 产品 allowlist：

```text
internal/xraymodel/transport/transport.go                 # 仅 HysteriaSettings.Auth
internal/xraymodel/transport/hysteria.go                  # 仅 auth 输出与 side 隔离
web/src/api/types.ts                                     # 仅 DraftHysteriaSettings.Auth
web/src/pages/XrayPage.tsx                               # 本表单接线
web/src/features/xray/OutboundHysteriaEditor.tsx          # 新增
web/src/features/xray/outboundHysteriaFields.ts           # 新增及同前缀必要子组件
web/src/features/xray/xhttpFields.ts                      # 仅必要原控件复用，保旧行为
web/src/features/xray/InboundXMUXFields.tsx               # 同上
web/src/styles.css                                      # 仅本表单
```

Worker 测试 allowlist：`internal/xraymodel/transport/hysteria*_test.go`、新增 `internal/xraymodel/compiler/hysteria_auth_test.go`、新增 `internal/controller/drafts/hysteria_auth_integration_test.go`、`web/tests/OutboundHysteriaEditor.component.test.mjs`、`web/tests/XrayPage.component.test.mjs` 与确实受影响上述共享控件原测试；`web/package.json` 仅注册本题测试，无依赖/lockfile变更。

所有文档/catalog 由 PM 单写：PM06 README/PLAN/REFERENCE_NOTES/本 task；旧 hysteria-inbound-masquerade.md 仅 current 入站认证边界澄清/新 consumer 引用、保历史事实；PM16 README/PLAN/WEB/REFERENCE_NOTES/draft-workspace-ui.md 仅本题 UI/链接入；core STATUS/ARCHITECTURE 仅能力/当前协调/剩余边界，不碰独立框架或保全。CSV/MD 仅 C14-F01/F08、C17-F02/F03、C29-F04/F06 的 input/output/calls/called_by_or_actor/debug_event/test/paths/active_worker_task/responsibility/state_contract；direct edges 未变，不改 active_call_edges、owner/points 或其他行。完整 OutboundEditor 目标保留。

Worker 不修改上述 PM 文档。实现、普通构建产物及必要运行材料只在 assigned 内；本题材料使用各 assigned `.local/outbound-hysteria-auth/`，包括 source/run/deps/cache/TMP/profile/staging 与成功失败 attempts。禁止其他 tracked/其他 Role 未提交成果/共享 root 资源/旧包/保全树。若必需跨路径，给 PM 直接反证和最小文件范围，由 PM 沿 Supervisor 授权，未授权不写。

## Reference 与自主实现

PM 本次实际核两共享 checkout 干净且 pinned：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。Worker 自行实读 Core `infra/conf/hysteria.go` 全文、`infra/conf/transport_method.go` 完整 HysteriaConfig/Build、`transport/internet/hysteria/dialer.go` auth 请求/响应、`hub.go` AuthHTTP；面板 `frontend/src/schemas/protocols/outbound/hysteria.ts`、`schemas/protocols/stream/hysteria.ts`、`pages/xray/outbounds/transport/hysteria.tsx`。共享 Reference 只读，Git ownership 如需使用每命令 `-c safe.directory=<exact checkout>`，不改共享配置。

采用 endpoint 与 transport Auth/timeout 分层、原 Version 实际只读和 Core auth wire；不采面板默认 seed、出站 masquerade、入站 fallback Auth、旧 congestion/up/down/udphop 或额外字段，不复制 Reference 业务代码。普通内部组织由 Worker 自主，优先复用现 lossless 控件和生产入口。

## 随实现交付的最小材料与 PM 亲验

Worker 必须在自身 `.local/outbound-hysteria-auth/source/` 随交 runnable 输入/Go/browser/Core 脚本及 README、精确命令/前提/限制。入口接受 assigned repo 与新的 run-root，PM 可在自身 `.local/outbound-hysteria-auth/pm-run/` 直接亲跑；不得硬编码 Worker 绝对路径、复制另一个配置替代测得产物或用 PASS 文本作 oracle。Worker 有权开发这些本题 source/run，PM 验收前检查，缺必需材料由同一未 accepted Worker 补齐。

使用原 `web/build-production.sh`、正常 `cmd/xpanel-controller` production embedded SPA、真实 production migrations、新 SQLite 与持久 SecretCodec key；run 可写明确预备 Node/Draft/Core/API/TLS/合法 P0 inbound/PM04 身份 BindingA-B、策略/非零账本、Task/revision/history/applied 输入，使用现真实 repository/service。normal polling 不改，隔离预备 SSH key/目标避免隐式 Node 操作并如实说明。新上游/证书信任/精确 marker 规则和原有效 inbound/路由是输入前提，非本题新产品能力。

1. 定向公共行为：Auth typed 保存/重开与出站输出；共享入站保存但无 transport auth 输出、原 clients/身份/maps 保持；缺省/空与原 timeout/Masquerade/side 错误兼容；四字段 Keep/Set/Unset、presence/token、隐藏凭据、取消/no-op/坏 shape、十二表单双向 no-op 失效与原异步生成隔离。正常 typecheck/build 和直接受影响 Go/组件测试，不做旧 SQL500/TLS/REALITY/SSH/VM 矩阵。
2. 真实新浏览器四实际控件输入→Submit→原 Save。读/Cancel/no-op/Submit/Compile 全表/schema 零业务写；Save 仅目标 Draft Document/version/time 变化，其他 Node/Draft/身份/Binding/策略/非零账本/Task/revision/applied/历史保持，断言使用实际 SQLite snapshots，不仅 API 返回值。
3. 正常退出 Controller/浏览器，以同 DB/key 新 Controller 进程与全新 browser/profile 打开实际新表单，四 `inputValue` 原值回读并原 Compile，核目标 outbound endpoint/Auth/timeout 与 inbound 无 transport auth；timeout0 保存仍0、输出60。一次通过表单保存 timeout1→原真实 Compile 错误→同表单显式改0并 Save/Compile 恢复即可。
4. 最小运行证明：上述 Compiled.JSON 无编译后改写/注入直接运行 pinned 官方 Core。通过原合法受管理 inbound 的新连接，经过指定 Hysteria2 outbound→已准备受认证上游取得专属 marker；记录足以排除直连/硬编码替代路由的上游消费证据。再仅通过四字段表单把 Auth 改错、Save/Compile，以新的 Core/新连接验证不能取得 marker，保 inbound 身份/路由/TLS 等其余输入。完整响应产物和运行文件 digest/内容对照证明未改写，Auth/身份/private key 原值仅本地私有材料，公开摘要不泄露。

PM 独立读完整固定 diff、真实 provider-consumer 和所有材料输入/断言后，亲跑以上生产四控件保存/重开/Compile/timeout纠正与 Core 正负证明，形成独立判断。证明仅计本地完整编译产物的官方 Core 认证消费，不称网页 Push/SSH/Node 部署、公网可靠性或性能。

## 交付与闭合

Worker 小步提交后报告 exact final head/提交顺序、actual paths、命令结果、材料入口/输入/限制/失败 attempts/资源清单，再 `delivered` 并自然 final，不等待上级验收。PM 继续唯一产品与必要文档 PR review/merge、#1920/#298/#5、独立 accept 与 Worker 最新自然 final/completed/error=null/空队列，精确 archive/原 cwd archived 列表读回。

资源清单包含所有成功失败 source/run/DB/key/binary/bundle/cache/TMP/profile/staging/deps/ignored，原相对路径/type/size/digest/raw symlink；完整保全并核验后正常回收干净 Worker 树。全部产品、子链、Git 和 PM-owned 尾项完成才 PM delivered/自然 final；PM 完整原树留 Supervisor 最后保全回收。只等 Worker 时 PM 自然结束 turn，由重要事件接续，不挂 wait、不为普通 ack 另造治理工作。本周期不延任其他能力。


## PM 独立验收与交付

PM 在固定集成产品 `f087cb5957602cd17e6f5daf4aaca866063c862a` 独立实读三个产品提交完整 diff、12 个授权路径、原 `editGroup/formsEditKey`、typed Save/carrier/C13-F07/C17-F03/C14-F08 side 与 PM04 入站身份链，及随交 README/env/run/browser/seed/snapshot/inventory 的完整输入和断言。无跨路径生产改动、依赖/schema/API 新增、业务删除或未完成债。新共享 string Auth 精确保存，非空仅出站原值输出；入站仍原 clients/Binding/validator，缺省/空与 timeout/Version/side/非nil出站 Masquerade 错误保持。

PM 亲跑三包 Go、typecheck、新表单和 XrayPage 公共组件及默认正常 `web/build-production.sh` 均通过。组件证明四成员/presence/精确 token/隐藏 Auth/取消/no-op/坏 shape，十二原新表单双向 Submit 含 no-op、Node/API/pending/文本/Save/重读/恢复与旧 REALITY pair/ShortID 迟到隔离；其 HTTP 为模拟，不称生产或旧运行矩阵重验。

PM 原 assigned `.local/outbound-hysteria-auth/pm-run/fresh-02/` 以随交未改 source 的默认入口正常 build，真实 production Controller/embedded SPA/14 migrations/全新 SQLite/持久 SecretCodec，实际四控件输入 Submit/Save；正常退出首 Controller/浏览器后，同 DB/key 新 Controller 与新 profile 实际四 inputValue 回读相同、Auth 为 password，原 Compile 读取保存值。一次表单保存 timeout1 返回原500/INTERNAL_ERROR及可见 `Draft operation failed`，同表单显式改0 Save/Compile 恢复；存储0、输出60。全 schema/14 表的18次逐表差分中14次读/Cancel/no-op/Submit/Compile 零业务写、四次 Save 仅目标 Draft document/version/time，另一 Draft/Node、Client/Binding A-B/策略与非零 lifetime/cycle账本、Task/revision/applied/历史保持。所有进程退出、SSH sentinel零连接。

同一真实 Compile 完整响应 `data.json` 原字节直接运行固定官方 Xray-core26.7.28/source `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。正例经原合法 managed identity/inbound→指定 `upstream-hy2`→受认证上游取得唯一 marker；target实际日志含原身份与路由、上游 access证身份与marker-direct。正例 compiled SHA256 `5a884cd3e38bb4d349cd2c1d02e139f9f768674d069e463381c1590e4b0a3c9d`；仅经同一表单改错Auth/Save/Compile的负例 SHA256 `44fc6fcd69640b77c7d94fd8cd1443e8662993f678884fc455d2136628171ecf`，配置仅Auth不同，新target/probe进程和连接返回 `auth failed code404`/curl52、marker仍仅1次。原响应字节、输出文件和运行前后digest一致，无后注入/改写目标产物或替代测试配置。

预备输入披露：两 Node/Draft/managed Client/Binding、统计身份、策略/非零账本及成功历史 Task/revision/applied、有效 managed Hysteria2 inbound和指定路由、显式 TLS/信任/loopback Core API、编译前debug RawPatch、独立受认证上游及其精确 marker Freedom规则、独立 probe。normal polling保持，故意无效的加密SSH私钥使解析先于TCP失败，live sentinel零连接。首PM attempt构建通过但任务XDG隐藏原gh认证，未到产品证明；使用原gh配置取得公开pinned release后新run-root通过，未复制认证或改source。成功/失败source/run/DB/key/profile/deps/cache/build/TMP均保留。

精确命令、原响应/控件/数据库差分/Core日志/cleanup、PM输入断言与审查在本题local `source/`、`pm-attempts.json`、`pm-independent-production-acceptance.json`、`pm-product-review.json` 和该run。Auth/身份/private key原值仅私有本地材料，公开摘要只给路径/digest/结果。本证明仅本地完整 compiled artifact 的官方 Core 上游认证消费，不称网页Push/SSH/Node部署、公网可靠性或性能；四字段子集不称完整OutboundEditor。唯一产品PR及Worker自然final/验收/精确archive/Git/全资源保全回收终态只取原 [#1920](https://github.com/wcyws/xui/issues/1920) 终包，本技术证据不预写这些尾项。
