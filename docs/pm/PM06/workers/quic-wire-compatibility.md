# QUIC UDP-hop 固定 Core wire — 冻结合同 v1

## 可验收结果与 owner

[#2097](https://github.com/wcyws/xui/issues/2097) / [PM tracking #298](https://github.com/wcyws/xui/issues/298) / [Supervisor cycle #1403](https://github.com/wcyws/xui/issues/1403)。Integrating `PM06-2097` 直属 `SUPERVISOR`；唯一正式 `WORKER-PM06-2097` 直属本 PM。原 #2095 已 accepted，不恢复原 PM/Worker。

正常保存的 typed FinalMask 经原完整 Compiler 生成的原 JSON，包含入站、普通出站及一层 nested XHTTP download 的 UDP-hop，能够由固定官方 Xray `26.7.28/5ca6f4b` 配置解析。唯一产品改动在 C16-F06 renderer；持久 Draft、表单端点形状和 C16-F05 不变。配置解析只证明配置被该 Core 接受；QUIC 网络跳跃、Push、Node applied 和全部 mask 效果不在本结果内。

用户要求/提醒取 [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)及 [原 assignment](/work/xui/.local/supervisor-quic-interval-20261018/assignment.md)，SHA256 `6c4576b3c56ec0fd3420bb232db66138ee2d2fabce2800f548e59861f3f264b1`。最短路径、普通技术先真实 Reference 自择、无新默认/校验/迁移/第二生成器；未知业务删除沿 Worker→PM→Supervisor 列作用/原因/影响后处理。原身份、internal service_uuid gate、Binding、独立 A/B、历史、Save/Compile/Push 含义保持；不接管旧独立文档链、Relay、#2056 或指定保全资源。

PM assigned `/work/xui/.worktrees/pm06-quic-wire-2097`，唯一分支 `codex/pm06-quic-wire-2097`，产品起点 `721d7a0193b6de019a38208e9e56924399685195`。PM 提交本冻结文件后，以该精确提交分配 detached `/work/xui/.worktrees/worker-pm06-quic-wire-2097`；实际冻结提交、Worker thread/turn/配置/回执入口落 #2097/#298 和消息箱。Worker 使用 capi 自有 HOME/CODEX_HOME，默认 `gpt-6.1-sol/high`、never/full；这是源码已核清的有界映射与最小证明任务，无辅助 agent。

## 完整适用 spec 与直接调用链

启动只走 `docs/README.md` → `USER_REQUIREMENTS` → DELIVERY 完整适用规则 → 本任务文件；按下一动作取 WORKFLOW/GITHUB，不递归读历史。实际正文必须读：PRODUCT「产品定义、P0 功能、高级配置与用户身份、中心保存与节点应用、Core 扩展边界、非目标、不可违反的产品边界」；ARCHITECTURE「总体框架、4. Xray 配置有单一生成路径、依赖方向」；CONFIG_FIELDS「C16.2」；PM06 README 当前能力/领域合同、[C16-F05](C16-F05.md)、[C16-F06](C16-F06.md)、[C17-F01](c17-f01-compile-node.md)、[C17-F02](c17-f02-stable-identities.md)、[C17-F03](C17-F03.md)及 catalog 对应完整行/正文。CSV/MD 同文核一次，不读全部 catalog。

provider 是原 `advanced.FinalMaskConfig` / `QuicParamsConfig` / `UdpHop`，输入保留 `ports:{range:[{from,to}]}` 与 `interval:{from,to}`。`RenderFinalMask` 先直接 C16-F05，再由 `compiler/inbounds.go:renderStreamSettings`、`compiler/outbounds.go:renderOutboundStreamSettings` 和 `compiler/xhttp_download.go:renderXHTTPDownload` 三处直接消费。后两处均属原 C17-F03，不新增 calls/edges 或 helper 旁路。生产 consumer 沿原 Draft PATCH→同库重开→CompileFrozen→BuildNodeIR→CompileNode；父普通 VLESS auth 与入口 GlobalClient/Binding 各自原来源，下载对象不含第二账号。

## 冻结 wire 行为

只改变最终 JSON 的两个叶；普通 Go 实现方法由 Worker 自择，不能在共享持久类型上实现会改变 Save 的 MarshalJSON。

| typed 输入 | final wire |
|---|---|
| interval `from == to` | 十进制字符串，如 `{0,0}`→`"0"`、`{17,17}`→`"17"` |
| interval `from != to` | 原端点顺序的十进制 `"from-to"`，如 `{0,7}`→`"0-7"`、`{29,11}`→`"29-11"` |
| ports nil 或 empty range | `""` |
| 单个相等端点 range | 十进制字符串，如 `{41071,41071}`→`"41071"`；端口 0 输出 `"0"`，避免 Core 将数值 0 当空列表 |
| 单个不等端点或多个 range | 每项相等用点字符串、不等用 `"from-to"`，按原顺序以逗号连接；保重复项，不排序/合并/截断/补端口 |

字符串均为 Core 接受的 scalar；不把 persisted endpoint 对象改为 wire 字符串。合法 interval 0/相等/反向全部保原表达；Core 自己在解析时规范其内部 From/To，XUI 不反向写回。port 字段原 validator 不校验，renderer 不新增业务判定或修正；本任务的 Core 成功证据采用该版本实际可解析输入，不承诺所有原可保存 port 值都运行可用。

保留 validator-first、`FinalMaskJSON{}` 零产物及 `xray.advanced.final_mask_invalid`、op/path/validation_code、原 finding 顺序；编译聚合失败不留前面成功项或完整产物。空 TCP/UDP arrays 与 nil QUIC 原省略、mask type/opaque settings 顺序及 presence、其余全部 QUIC 字段/零值/原大小写保持。输入、mutable mask settings、结果与重复结果深拷贝隔离，确定性保持。不得新增 udphop mask/flags、defaults、版本升级、迁移、UI 或 validator 改动。

## Reference 实读与采用

权威实际 checkout `/work/xui/reference_projects/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/common.go` 的 PortRange/PortList String、UnmarshalJSON 与 Int32Range String/UnmarshalJSON/ensureOrder（约 130–374）；`transport_method.go:742` UdpHop；`transport_finalmask.go:930` QUIC 全字段；`transport_internet.go:219–303` Build 的原范围与 port/interval 消费；`common/net/port.go` 的 PortList.Ports。采用 scalar/range-list 解析、端点及列表顺序；不复制 Core 源码、Build defaults/lowercase/debug 副作用到 XUI。

`/work/xui/reference_projects/MHSanaei__3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/schemas/protocols/stream/finalmask.ts` 与 `frontend/src/test/golden/fixtures/finalmask/quic-params.json` 实读确认字符串呈现；该 schema 已含 26.9.9 migration、新 mask/flags/default，仅参考呈现，全部新版行为不采用。

固定官方 binary 只读 `/work/xui/.local/raw-transport-fields/2093/pm/core/xray`，SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；使用前亲核 hash/version。旧包 `/work/xui/.local/xhttp-download-settings/2095/PATH_MAP.md` 与其 `pm/materials/` 可按需只读复用，旧 failure/输入/JSON/hash 不改；本题新材料与运行各自独立路径，不复跑原 TLS/浏览器/网络矩阵。

## 精确单写范围

Worker 产品仅：`internal/xraymodel/advanced/finalmask_render.go`、原 `internal/xraymodel/advanced/finalmask_render_test.go`、新 `internal/xraymodel/compiler/finalmask_wire_test.go`。选择这两个必要测试入口，生产保存证明由下方可运行材料完成，不要求另建 controller 测试。运行材料/输入/log/原 JSON 只写本人 `.local/quic-wire/`；已有 production build 的 ignored 产物可由原命令产生，不改任何额外 tracked 源码。缺必需入口或新路径先报 PM，不能通配扩权。

PM 单写本 task、PM06 README、C16-F06.md 及 xhttp-download-settings.md 的旧缺口段；全局仅 STATUS 当前协调/配置缺口和 ARCHITECTURE 独立下载旧缺口句；catalog 只改 `active_function_ownership.csv` / `FUNCTION_CONTRACTS.md` 的 C16-F06 output/responsibility/test/paths 与 C17-F03 test 内旧缺口引用。永久 ownership/calls/edges、其他字段/文件不变。Worker 不编辑这些文档，给 PM 精确结果材料与修正建议；产品/授权 current 同一唯一 PR，PM 集成/review/merge。

## 最小材料、Worker 证明与 PM 独立验收

Worker 交付 `.local/quic-wire/materials/README.md` 与最少可运行准备/驱动入口：接受 caller 提供的独立 typed 三组 FinalMask 与 literal expected wire，创建本人新 run/SQLite/SecretCodec key；使用真实 production migrations/repositories 预备最少 Node/Client/Binding/已有 Draft，然后由原 `cmd/xpanel-controller` 的 production HTTP PATCH Save、结束后同 DB/key 新 Controller PID GET 回读、POST compile。配置和运行使用原生产装配；不使用假 provider/手组总配置、不改最终 JSON。无需浏览器/TLS/网络 fixture；不改生产层以方便证明。允许复用旧准备源码中的必要部分，保持旧原件只读。

最小证据：renderer 的 interval 0/相等/合法反向、ports 空/单点/多范围含顺序重复和 0 点；原错误零产物及完整字段/隔离；真实三 caller 经 BuildNodeIR→完整 CompileNode 的 final 叶与必要原失败零产物；生产 PATCH Save→同库新进程 GET typed 端点保持→完整原 Compile HTTP response/JSON→固定官方 `xray run -test -c` 退出 0 / Configuration OK。保全部输入 before/after、实际 commands/source/version/hash、response、原 JSON/hash、Core log、PID/DB-key 同源、Save 仅目标 Draft 与 GET/Compile 纯读、原身份/其他持久状态保持及进程 cleanup。必要材料须在 Worker delivered 前完成，不能先 accept 再由 PM 补实现。

PM 派工前在本人 `.local/quic-wire/pm/preselected-input.json` 封不同输入与整个 FinalMask literal oracle：入站 interval `{0,7}`、ports 空；普通出站 `{17,17}`、ports `{41071,41071}`；nested download `{29,11}`、ports `44241–44243,44317,44241–44243,0`。预期分别 `"0-7"/""`、`"17"/"41071"`、`"29-11"/"44241-44243,44317,44241-44243,0"`。Worker 自己三组运行采用不同端点/ports，不消费 PM 的实际结果当 oracle。

PM 独立对照完整 spec/diff、实际 provider/consumer、材料输入/断言与结果边界，亲跑已封不同输入的原 Save/同库重开/完整 Compile 原 JSON→固定 Core；核各层 input 保持与零副作用，必要 focused tests/编译与 diff-check。证据足够即收口，不重做旧 #2095 矩阵。材料缺失/必要大改仍返原未 accepted Worker；PM 不代替 Worker 编写产品或长期开发证明入口。

## 通信与结束

只用 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，标识 Worker `WORKER-PM06-2097` / parent `PM06-2097`，PM / parent `SUPERVISOR`。完整动作取 WORKFLOW「回执与报告、管理者指令与事项处理、收口」，异常才定向核原会话。Worker 首次实核非空 turn、实际 model/effort/never/full、自有环境、detached cwd/HEAD/合同版本/持久列表，保存本人 startup 并 report status；收到指令 ack 精确所读/实际集成版本。

冻结后 PM checkpoint 自动继续；Worker 首次真实集成证据 checkpoint 后继续；完整结果、材料与代码交清才 Worker delivered/final。PM 亲验、唯一 PR/current 合并并业务 close Worker，机械归档 pending 单独留原待办不假称完成。PM 整个 #2097 能力及必要子链责任完成才 delivered/final，证据及本人树/分支留 Supervisor 处置；无本题未完成债，不新增非紧密目标或继任。只有真实下一动作缺必需结果/控制权/授权或显式暂停才记录 gating 并自然结束，其余可执行工作持续推进。
