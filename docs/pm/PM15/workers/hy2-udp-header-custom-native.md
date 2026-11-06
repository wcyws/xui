# HY2 单 UDP header-custom 原生导出与真实消费 — #2226

## 当前结果、职责与区间

唯一 integrating PM15-2226，直属稳定 SUPERVISOR `01a1af50-f403-7e60-b7b5-31555fbb8513`，assigned `/work/xui/.worktrees/pm15-hy2-udp-header-custom-2226`，唯一产品分支 `codex/pm15-hy2-udp-header-custom-2226`，起点 `fc1bfb2a17b0d26775f9b0951de5f6639c19850a`。本任 `01a1aed6-9449-7a42-a5a1-1ef35c21f4fc`，root 自有环境、独立持久非 fork、Astra/medium、never/full、无 helper。11-06 经稳定 SUP 的实际 `pm3804-review.md` READY 后，fresh 核旧任最新 `01a1aed4` completed/null 与完整空队列，沿唯一 `pm3804-result.json` 完成换绑，paused=0；旧任独立归档已核。回执取 authority `pm3804-native/finish-handoff.json` 与 assigned `.local/hy2-udp-header-custom/pm3804-v3/archive-list.json`。

完整目标是正常管理员配置 HY2 单 UDP header-custom→Save→同 DB/key 新 Controller/browser 全文回读→完整 Compile→显式 Push→Clients 同次原 Blob/ZIP→固定官方 Core 双向真实消费，以及 source/身份/资格边界、PM 不同输入亲验、唯一产品 PR/main、Worker/PM/资源闭环。[Issue2226](https://github.com/wcyws/xui/issues/2226)与同 authority 目录 `pm-assignment.md`、`capability-decision.md` 是指派来源。

当前依据为 authority `sup3846-final-delivery-decision.md`、`sup3846-pm-final-interval.json`及指令 `sup3846-takeover-final-delivery`。稳定SUP沿唯一sup3844-result换绑；原PM/W保持。本人已亲审固定产品/provider/四材料并用独立Rowan完整亲验，刚完成002788d3精确集成；最终review/PR及原件保管交清直接承接本人证据映射。现无产品/输入变更或在途unknown，原续任依据有效；只到本能力完整交付或首重要反证，不延伸下一能力。

- scope：原PM15-2226沿原assigned、唯一分支和#2226，以002788d3987d56f89e353d4b899e5f2be38753db首可审候选及未变f10dbe52产品/四材料、3832独审focused和Alder/Rowan完整normal原证据，完成最终产品review、必要current原位整理、唯一PR/merge-main、原W正式验收归档及题内运行资源退出和原件保管交清，交完整能力终包；原PM/W保持。
- end_condition：整个#2226已有可核的最终产品exact head/唯一PR/main、原W验收与归档分项结果、文档及资源保管/执行权闭环，并向SUP delivered自然final；或首实质产品/授权冲突、unknown、上下文不能可靠承担时以精确decision及可交清控制交SUP。到点不接下一能力，PM自身验收归档及其工作区资源由SUP处理；归档机械pending单列而不冒完成。
- review_triggers：实际候选或main/provider出现实质变化使原证据失效、需改产品/四材料/输入/预期或扩大路径、原件/恢复/单写者不明、unknown或合同冲突、本人上下文判断可靠性下降时先停受影响动作并沿原链交回，不以正常成功自动扩段。

当前产品八文件已以 `c06d4379` 精确集成 `f10dbe5298a40003902791abb65d78321493fe28`，产品/spec/provider及四材料独审、Worker Alder与PM不同预封Rowan的完整正常链均已完成。三份完整native与X/Y各14字段Compile对照原独立预期；最终exact-head review、唯一PR/main、W验收归档与资源交清由PM按本段完成，实际结果取原Issue及`pm3846-final/`终包，不以normal成功代替生命周期。完整成功、失败及换绑来源见末节证据索引，不再将旧阶段当当前执行指令。

## 启动与完整适用合同

从实际 assigned [docs/README](../../../README.md) 唯一启动，按 [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)、[DELIVERY](../../../core/DELIVERY.md) 与 [PM route](../../../routes/PM_INDEX.md)读取范围进入本题；通信/启动/收口按 WORKFLOW 对应完整章节，提交/发布前读 GITHUB。共享规则不在本题另立副本。

- PRODUCT：产品定义、Controller 运行交付、P0、高级配置身份、中心保存/节点应用、两层限制、Core 扩展、TLS allowInsecure 映射、非目标及不可违反边界；CONFIG_FIELDS 的 C16.2 与 HY2；ARCHITECTURE 的单一配置生成/静态导出及依赖方向。
- [static-links](static-links.md)：入口/一次生成、source/身份/current Binding/B/A/runtime、显式端点/TLS、最终参数、错误/零 partial 与页面；[xray-client-json](xray-client-json.md)：完整 wire、同文件、HY2 native 层次与信任；[all-clients-export](all-clients-export.md)：完整集合/同次 ZIP、失败和页面。
- [HY2 GECKO](hy2-gecko-native.md)和[HY2 Sudoku](hy2-sudoku-native.md)只复用当前 HY2 参数/真实调用/原文件合同；[TCP header-custom](vless-tcp-header-custom-native.md)只复用共享表达/有限类型长度及纯 uint64 单元，不继承 TCP 模式、数组、delay/errors 或 metadata/NAT 理由。
- [PM09 probe](../../PM09/workers/node-health-probe.md)与 PM16 当前导出合同仅核原消费者，不新增监测执行。API_COMMANDS 的 C02-F55 与 active CSV/MD 的 C24-F06/F09/F07/F08、C02-F55、C29-F15 为完整结果索引；本次六行十个镜像语义字段已核同文，永久 owner、535 Functions、实际调用边保持。

## 实际 provider-consumer

1. 原 `InboundFinalMaskEditor`/`InboundFinalMaskLists`/`finalMaskFields.ts` 用 lossless JSON 保存完整 settings；Submit→`XrayPage.editGroup` 只改 local，Save→`patchDraft`→`PatchService.PatchDraft`→原 repository 保存完整 typed Document。保存不是应用，未知 opaque 业务值不由 Web 解释。
2. `CompileFrozen` 在原短事务冻结 Draft/Bindings/完整 Clients，随后 `BuildNodeIR`→`CompileNode`/`compileInbound`→`RenderFinalMask`，保完整 settings 并在 patch 后取得 final/member/maps。applied 经 `ReadAppliedExportSource` get-only 读原 LastApplied 指针/不可变 revision；不编当前 Draft、不初始化、不写 revision。
3. root 同 DB/repos/共享 SSH 构造同一个 exporter；F09 一次 F01 读当前 Client/完整 Binding/B/A/可选观察，从所选 Frozen 的 final tag/stat/member 取历史认证，同 Frozen.Draft 取明确 hostname_binding 地址/SNI。当前新身份只作变化提示，任何 known blocked 保持。
4. 当前 F06 的 HY2 单 UDP header-custom 分支从同次 PreparedEndpoint 直接构建 native；标准 URI 仍由 F04→`RenderHysteria2` 判 unsupported。实现直接复用 `hysteria2Query`、`xrayClientParameters`、`encodeXrayClient` 及共享有限校验，保持原 HY2 version/network/TLS/h3/trust 守卫。GECKO 实际文件名为 `hysteria2_native.go`。
5. HTTP/common→正常 Clients 的同次完整预览/原 Blob；F07 按序逐 Client 原 F09 一次，只复制同次 artifact.content 字节，任一缺 artifact 整 ZIP=null，mandatory 保 cause/零整体结果。`productionProbeSource` 已直接取 artifact、不要求 URI；本题不改其选择、调度、GET 或宣称新监测成功。

## 支持、文件及失败合同

原 ExportRequest/DTO/路由不变：`source=applied|saved_draft`，native `format=xray_json`、恰一 selection、显式整数 local_socks_port 1..65535；manual/hostname_binding 的公开端口均显式，SNI/leaf pin 沿共享合同。认证只取同次历史 final member 的完整 auth，不以 UUID/stat/transport auth 代替。

新增范围仅 final protocol=hysteria/settings.version=2、network=hysteria/hysteriaSettings.version=2、TLS/h3、同级 finalmask.udp 恰一个 type=`header-custom`。原 nonempty TCP、多 UDP、有效 QUIC/Hop、其他 mask、custom ALPN、额外不可表达 TLS/ECH/握手参数继续按实际 compiled path unsupported；不放宽原标准 URI。原可用标准/VLESS/GECKO/Sudoku 保原分支。

成功仍是 `xui-xray-client.json`/`application/json`、UTF8、两空格缩进和一个末 LF：一个 127.0.0.1 SOCKS/noauth/udp=true 入站与唯一 hysteria proxy；settings.version/address/port、hysteriaSettings.version/完整 auth、TLS serverName/h3/可选 leaf pin，以及**原完整 UDP mask/settings/有序数组**。原值、大小写、编码、null/presence、精确数字和顺序保持，不输出服务端证书/key/masquerade，不增加 direct/block/routing/DNS/mux/备用连接。native leaf pin 命中先于 CA/SNI，无 pin 正常 CA/SNI；不造 allowInsecure=true。

合法且原资格允许时 row=exportable、uri=null，追加 `standard_uri_unavailable` 指向 `compiled.inbounds[i].streamSettings.finalmask.udp[0].type`；raw/Base64 仍 `unsupported_parameter`/artifact=null。known blocked 与原原因保持，不能通过 native 提升。无法完整表达的输入返回安全 `unsupported_parameter`/准确字段或下标/artifact=null，不删字段拼成功。

原 malformed/typed JSON→API_BAD_JSON400、shape/选择/端口→INVALID_ARGUMENT400（provider 前）、真缺 Client/Node→404、mandatory cause→503/500 且零结果、源/限制/不支持→200 rows/artifact=null、optional observation→safe unknown 全部保持。F06 不再 F01/DB/Compile/SSH；导出零持久写，正常 polling 独立事实不混作导出写入。

正常身份前置沿现真实provider：`ClientCreator.CreateClient`原值传repo；`store/clients/repository.go:141-158`要求ID/name/email/vless_uuid/hy2_auth/stat六文本均非空且 `strings.TrimSpace(value)==value`。正常Y更新只四身份字段，`clients/update_client.go`和`store/clients/update.go:39`同样拒绝首尾空白。内部空格/Unicode/标点不因 v1 失败扩大拒绝；原封存输入、仓储和生产规则沿原合同。v2 身份已经新隔离库真实 Create/Update 验前置，正常链另用新运行根与新 DB。

## HeaderCustomUDP 与共享表达的准确边界

依据固定 `5ca6f4b7` 的完整 Build、udp.go/evaluator.go/state.go/config.go 和真实 HY2 包裹入口；[Reference 采用](../REFERENCE_NOTES.md#hy2-单-udp-header-custom-2226)记录版本、实读/比较、采用与排除。只对原值作固定来源的类型/长度与纯 uint64 事实判断，不生成动态 bytes 或第二解释器。

| 单元 | 本题完整输入及优先级 |
|---|---|
| settings/mode | 缺省/null 按 Mask.Build 的空对象；mode 是 Go string 的原缺省/null/空语义，空或精确 `prefix` 走 UDPConfig，精确 `standalone` 走 UDPStandaloneConfig，其他大小写/值不接受；输出保原 authored 值 |
| client/server | 两个各自有序的一维 UDPItem 数组，缺省/null/空列表保 Core 语义，null item 按 Go struct 零值；没有 clients/servers 二维序列、delay 或 errors。未知字段/坏 shape 返回实际路径，不裁剪 opaque 输入 |
| UDPItem | 七字段 `rand/randRange/capture/type/reuse/transform/packet`。rand 为 int32，正值才选择随机 kind；randRange 缺省/null 内部 0..255，显式整数/范围串按 Int32Range 真实解析/排序并核有效 0..255，输出不排序。capture/reuse 空或原变量名规则 |
| packet/type 与 kind | type 按 Core lower-case 的空/array、str、hex、base64；array 是 Go []byte JSON（字节数组或标准 Base64 string）。packet 的显式存在（包括 null）参与 kind 计数；rand>0/reuse 非空/transform 非null 也各算一个，不能多 kind；无 kind 时非空 capture 不合法。即使别的 kind 生效，Build 仍先解析 packet/type/range，不能跳过其错误 |
| transform/arg | op/args 按原非空/shape；arg 为 bytes/u64/reuse/metadata/递归 transform 的精确一种有效值。bytes 也沿同 type；u64 是 0..18446744073709551615 完整整数，null 不当已给 u64。空/null string 不冒非空 reuse/metadata；完整原字段保留 |
| 类型/测长 | 17 op 为 concat/slice、xor16/xor32、be16/be32/le16/le32/le64、pad/truncate、add/sub/and/or/shl/shr。按原 arity、bytes/u64、pack 宽度、纯 uint64 溢出/下溢/shift 事实与 literal 测长校验；slice 第三、pad/truncate 第二测长参数须直接 u64 literal，常量子树也不能替换原值。item transform 最终须为可测长 bytes |
| UDP capture/reuse 顺序 | client 从空长度上下文顺序测长；server 从 Core `collectSavedUDPSizes(client)` 的已 capture 长度 fallback 开始再顺序测长。不能沿 TCP 交错序列或从 server 回填首个 client 的缺变量。长度已知不等于已模拟随机内容/状态；原字节和 Core 自身逐包/握手状态语义保持 |

**metadata 以实际 kind 和执行优先级判断。** 固定 Build 先核 item/arg kind，再构建递归树；运行发送 `evaluateItem` 依次选择正 rand、非空 packet、非空 reuse、expr。合法且实际选到的 expr 会递归求值全部 args。UDP 接收 `matchUDPItems` 只 `newEvalContext()` 加入 vars，没有端点 metadata；发送才 `newEvalContextWithAddrs`。两端复制同源 client/server 程序时，实际 metadata arg 在接收侧不能求值；它不是 TCP/NAT 对应问题。

固定已知 metadata 名为 `local_port/remote_port/src_port_u16/dst_port_u16/local_ip4_u32/remote_ip4_u32/src_ip4_u32/dst_ip4_u32`；对于两数组中**实际选为非空 metadata kind** 的递归 arg，给准确 `.client[j].transform.args[k]...metadata` 或 `.server[j]...metadata` unsupported。嵌套也按实际路径；未知名或坏类型各自定位。metadata:null/空串仅为未选择该 kind，若 arg 的另一个合法值成立，应按原解析保留，不能只见字段名就拒绝。Build 已拒绝的多 kind 不能假定运行会忽略其 metadata。其余表达仍按已核类型/测长/常量事实处理；若需要新动态 bytes/符号推导才可判断，保最小原件交 PM/SUP，不默缩合法 mode 或造运行保证。

可直接复用包内 `headerFields/headerString/headerPacket/headerRange/headerExpr/headerArg` 与适用 item 校验；UDP 专用壳必须先限七字段、按上述两个数组及真实 fallback 遍历，不能调用整套 TCP `validateHeaderCustom` 或接受 delay/errors。是否提取小 helper 由 Worker 自主，但新文件/范围变化先给精确理由；原固定来源/MPL 标注保持。

## 两模式真实语义与本段原件

prefix（含空 mode）：每个发送 datagram 加所选方向原 pattern，接收匹配并去掉相应长度，错误在该层被丢弃。standalone：客户端尚无状态时发送独立请求并等匹配响应，成功后直接发送原 HY2/QUIC；服务端只消费等长且匹配的握手包，其余及未匹配包交下层，发送原样。固定 stateStore 五秒 TTL 是 Core 行为，不新增 XUI 会话状态/认证/缓存。**standalone 不是强制 header 认证，不承诺任意错误或无 mask 均拒绝。**

原首冻结 PM 的 `.local/pm15-2226-first-freeze/`，该段未读旧私料、未占 VM/NAS：

- `core/provenance.json`：新官方发行 ZIP 与 binary 摘要/实际 version；源码固定 clean、fresh 定向比较和原 diff 在 `reference/`。
- `seam.py`、`seam-r1/`：相同丰富原值的 prefix/standalone 各 correct/wrong-client/wrong-server/restore，curl 0/28/28/0、marker 增量 1/0/0/1；四正例完整上传和 reply 原字节相等。mask 含两完整数组、UTF8/编码、rand/capture/reuse、嵌套 transform、uint64 最大结果和 null。每次实际双端 HY2/QUIC/TLS，单客户端新进程。
- `boundaries.py`、`boundary-r1/`：client 数组新增 be16(remote_port) 的双方 -test 均0，实际四秒 curl28/marker0；还原后0/1。standalone 服务端配去掉客户端 mask 的原 HY2 实际双向0/1。它们与 matcher 空 metadata/服务端透传源码一致。
- 两 `cleanup.json`：16 个本题 Core 子进程全部退出0、marker 关闭；只用新 loopback 端口。`seam-checkpoint.md`/消息3784与 authority `sup3784-decision.md` 是高层核定入口。

两向错 header 只证明本例客户端等待/四秒观察窗内 curl28 且 marker 未到，恢复原文件后成功；不写永久拒绝或任意程序保证。源码读取、-test、Core-only 均不代正常产品链和 PM 独立终验；上述接缝已完成，不为本题冻结重跑。

## 唯一 Worker 的实现与四材料

原W15-2226/01a1ac27保持，Sol/high、never/full、独立持久非fork，实际验收/归档状态取原Issue与消息箱。产品起始候选3dca9916；f10dbe52仅在四材料中的normal-native删两项无消费者cgroup诊断及对应读取（148字节），其他守卫不变。PM已审此精确版并集成，Worker事实commit5f8d5dc4不是accept。四材料的输入/真实provider/断言已独立读核，完整build/run结果及失败保全见末节。

同一结果包含：本 F06 native 分支/UDP适配、公共 seam 的完整文件及精准失败证明、正常生产所需材料；不能只交 packet demo 或让 PM 开发缺失 runner。固定四材料：`tools/hy2-udp-header-custom-proof/{prepare.go,run.mjs,normal-native.mjs,README.md}`，引用本题新 INPUT/EXPECTED/RESOURCE、全新 run root。实现直接复用 tracked `vless-tcp-header-custom-proof` 的 SecretCodec/typed Document/正常 Save-reopen-Compile-Push/原 Blob/两 Client ZIP/二进制载荷/进程回执，必要差异仅 HY2 协议与 transport 两个显式 version 字段、UDP模式与单数组、有限负控、VM provider；不运行旧容器 provider 或加载旧私料/已验 run。

材料的可检查完成条件：

1. 独立完整 INPUT、EXPECTED 与 upload/download bytes 在任何产品输出前封存。INPUT 沿已理解的明确字段 `fixture_id/node_id/node_alias/client/zip_client/identity_y/ports/sources.x/sources.y/secret_key_base64/manual_endpoint/runtime_rule`；两个 Client 用 `id/name/email/vless_uuid/hy2_auth/stat`，不加便捷别名。EXPECTED 恰 `native.applied_x/zip_x/saved_y` 三完整 literal，payloads 记录原 upload/download 文件的 bytes/sha256，使用现 lossless JSON，不从 response 反造。显式 typed HY2 protocol_config.version=2、transport version=2、Tag、auth/stat、A/B、公开端点/SNI/端口与本地 SOCKS port；新证书文件/DER pin 只按已声明 token 在导出前解析并封存，不补业务值。
2. 自构建正常生产 Controller/嵌入 SPA、原同库服务和原显式 SSH/SFTP→CLI/UDS→Agent→真实 systemd/Core。已有完整合法 Draft 的 FinalMask 从合法空 settings 起，原控件填入封存目标→Submit local→原 Save；同 DB/key 新 Controller PID/新 browser 读完整 Document并打开原控件核值，完整 Compile 对照原输入/固定完整预期，不只比较 mask。
3. 正常 Deployments 显式 Push，保真实 Task succeeded、revision、receipt/运行确认及当前限制；正常 Clients 一次 native response→完整 preview→同次下载 Blob 字节一致，固定官方26.7.28原文件实际双向 upload/download 与派前 byte-count/hash 全等。错误文件只改一处已声明非空 literal：client 发送 pattern、客户端 server 预期各一例；各以有限请求窗口、marker 原件、原 Blob 恢复表达结论，不把错误测试变认证声明。
4. Push X 后仅 Save Y（含不同合法 mode/settings 与明确新身份），applied 仍历史 X/auth，saved_draft 为完整 Y/unapplied；重开同库仍一致。manual/hostname_binding 保原明确来源，原 Binding、B/A、可信 runtime/source 限制和 unknown 不被 native 绕过；只取本增量必要负例及恢复，原已验矩阵按版复用。
5. 正常同页面两 Client 原 ZIP，每 entry 与同次对应 artifact.content/独立 literal 字节相等；原 ZIP 解出的第二 Client 文件直接固定 Core 真实双向。raw/Base64 及 mixed 任一缺 artifact 整 ZIP=null，mandatory 零整体结果/原 cause；不另 POST 或重建内层文件。
6. 保存每个必要请求/响应、完整 Compile、Task/运行、原 Blob/ZIP/载荷、真实命令 exit、失败与 cleanup。释放自己运行控制/进程/端口，保全原输入/预期/密钥与成功失败证据；未知现场写入只核原请求，不盲重放。材料明显增长或资源前提不符时交 PM 重核，不加通用框架。

## PM 独立预封输入与验证

Worker Alder-v3的X=`prefix`、Y=`standalone`，PM Rowan-v3的X=`standalone`、Y=空mode的prefix；两组各自完整source/端点/TLS/mask/A-B/载荷与三份native及X/Y完整14字段Compile预期独立配对，均在产品输出前封存。Node A分别用合法sum_in_out/max_in_out，六身份文本经过真实Create/Update/提交重开；typed Document补null按原合同保留。本人已核两组完整prepare/init和提交重开，随后W Alder与PM Rowan分别以全新DB/运行根完成完整normal；不从Compiler/exporter造oracle、不读旧accepted私料。v1/v2失败输入、失败DB/key/sidecars及所有seals全保留，精确版本取末节。

公共 F06/F09 行为证明同时覆盖两 mode/空默认、完整原数组值、null/presence/uint64/有限动态长度、精确 unknown/坏 type/multi-kind/不可测长/实际 metadata 路径、原 blocked/零 partial。用真实 provider 的现有 SQLite 集成接缝核 applied/saved/auth/current资格及同次 ZIP/只读；不加 private-helper/call-count 镜像测试。实现前取得本缺口的 RED，GREEN 后跑实际改动所需 Go/正常构建与 smoke，未变 UI 不另造测试矩阵。

PM 亲读最终 diff/完整适用合同、实际复用和所有执行材料的输入/断言，先判断其能证明用户结果，再以自己的 Rowan/新 DB-key/自构建正常生产亲跑上述关键链；Worker 的 prefix 正常结果与 PM 的 standalone 正常结果分别取证，首 Core 两模式证据按版复用。验收不能只认 PASS 或 config-test，最终产品 review/merge/main/Worker 接受归档/资源交清归 PM，整个能力合格后才向 SUP delivered，由 SUP 管理 PM 收口。

## 精确授权路径与单写者

**SUP3787以固定f3f9d5d6落实下列精确授权，SUP3846沿同一范围完成最终产品与Role/资源交付，不扩路径/语义。** 原W已交回Task/VM23，本段执行writer仍PM15-2226；原W只补本人最终交付报告，不改文件或重跑。共享文档同轮进唯一产品分支，不另开文档PR。

原 Worker 产品/证明固定逐文件范围：

```text
internal/controller/export/xray_client.go
internal/controller/export/hysteria2_header_custom_native.go (new)
internal/controller/export/hysteria2_header_custom_native_test.go (new)
internal/controller/export/static_integration_test.go
tools/hy2-udp-header-custom-proof/prepare.go (new)
tools/hy2-udp-header-custom-proof/run.mjs (new)
tools/hy2-udp-header-custom-proof/normal-native.mjs (new)
tools/hy2-udp-header-custom-proof/README.md (new)
docs/pm/PM15/workers/hy2-udp-header-custom-native.md (Worker交付事实段，派工后单写交回)
```

已有 `vless_header_custom_native.go` helper 可直接调用，预期无需修改；如确需最小共享提取，先给该文件及新路径的具体 diff 理由，由有权 owner 明确后再写。HTTP/F07/Web/root 沿原接缝无需产品改动，证据相反时给精确依赖。无 DB/API/provider/identity/format/Core依赖升级，不改 Compiler/Node/telemetry/部署生产逻辑。删除业务/fallback 仍须原链取得用户确认。

同唯一产品 PR 的 PM 单写 current/catalog 授权：

```text
docs/pm/PM15/README.md
docs/pm/PM15/PLAN.md
docs/pm/PM15/REFERENCE_NOTES.md
docs/pm/PM15/workers/hy2-udp-header-custom-native.md
docs/pm/PM15/workers/static-links.md
docs/pm/PM15/workers/xray-client-json.md
docs/pm/PM15/workers/all-clients-export.md
docs/pm/PM09/workers/node-health-probe.md (仅既有export消费者边界)
docs/pm/PM16/README.md (仅既有export消费)
docs/core/STATUS.md (本能力事实/资源交清)
docs/core/ARCHITECTURE.md (唯一配置生成/静态导出单元)
docs/core/REFERENCES.md (本题Reference入口)
docs/catalog/API_COMMANDS.md (C02-F55完整语义单元)
docs/catalog/active_function_ownership.csv
docs/catalog/FUNCTION_CONTRACTS.md
docs/catalog/reference_manifest.yaml
```

catalog 仅六行对应镜像：F06 的 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract；F09/F07/F08/C02-F55/C29-F15 的 output/test/active_worker_task/state_contract。只写本题增量和准确证明边界；永久 pm/active_pm、ID/kind/points、owner、Function数与calls/callers/edges不变。manifest 只在 xray-core、3x-ui 原条目加本题 `hy2_udp_header_custom_native_2226_reference`（document/reviewed_at/commit/latest_compared_commit/license/files/units_read/adopted/rejected/comparison/proof_boundary，3x-ui另 code_copied=false）；共享 pin不改。固定范围已由 SUP3787 明确，范围外给精确理由沿直属链处理；PM/Worker不并发写共享文件。

## 当前资源与剩余交付

权限取[USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md#测试资源与宿主边界)。VM23本段执行writer为PM15-2226；终包交回后由稳定SUPERVISOR承担持续保管协调，原件仍在原PM同Role受限入口，不靠旧会话活动维持责任。后续执行须由稳定SUP明确唯一writer并fresh核现场；保全用途解除前不删。2026-11-06 06:09 UTC本人只读复核：Alder停止canonical已原路径恢复，140对象hash/uid/gid/mode/links/owner/services全等；两unit enabled/inactive/MainPID0，无本题进程/端口冲突，inflight/unknown为空。Rowan九对象23成员及DB/inbox/bundles/marker/units/enable链接完整保管在 `/opt/xui-pm15-2226-custody-3837/rowan-result/files`，远端与同Role本机完整归档均已核；Alder原归档留3834 custody。两成功远端根保持原位，本题并非cold，未来使用须fresh并获适用处置授权。

VM22既有Agent/Core活动服务未动；本题未用NAS，NAS不用即回收、仅中心UI/Controller Docker、禁privileged/等价扩权和额外宿主影响；154过期不碰。所有失败/成功根、DB-key/sidecars、输入/expected/seals、树/refs/bundles及专用SSH保管入口保持，私料不进Git/GitHub/SUP正文。#1403/文档连接器原未Submit不重发，2224/2225闭合、旧accepted链不唤醒。

本段完成最终review/唯一PR/merge-main、原W验收归档及停止运行控制与原件交清；PM自身验收归档由稳定SUP负责。精确head/PR/main/验收与归档分项、资源交回均取原Issue及`pm3846-final/`终包，不为补最终SHA另开文档PR，不重跑已完成normal。

## 精确验证与保全索引

以下为同题PM本机 `.local/hy2-udp-header-custom/` 下直接入口；早期首冻结另在 `.local/pm15-2226-first-freeze/`。完整阶段原文固定保留于 [e61455d1 Task](https://github.com/wcyws/xui/blob/e61455d1b9ccdfc73de7f765b7cc3455001d018d/docs/pm/PM15/workers/hy2-udp-header-custom-native.md)，不倒填失败或旧ready判断。当前不按历史段重新派工。

| 已验结果或保留事实 | 直接原件与版本 |
|---|---|
| 原PM3804实际READY、fresh旧任/唯一换绑、独立归档；旧任只补来源 | authority `pm3804-review.md`、`pm3804-native/finish-handoff.json`；`pm3800-normal-resume/pm3803-handoff.md`完整补充；`pm3804-v3/archive-list.json` |
| v1真实Client首尾空白拒绝；v2身份合法但Node A=proxy被拒绝；v3两组全部provider准备/提交重开成功 | `pm3804-v3/checkpoint.md`、`prepare-result-public.json`；原v1/v2/失败DB与key、WAL/SHM、seals/logs保持原入口。v3三native与两14字段Compile独立预封、两新库build0/init0及X/Y更新重开读回 |
| W首次normal因两无消费者cgroup读取失败；授权仅删两项148字节到f10dbe52 | `pm3811-normal/`首反证；`pm3817-normal/material-verified.json`、`normal-gate.json`；不将旧失败冒build seal或成功 |
| W Alder完整normal与交回 | `pm3817-normal/checkpoint-3824.md`、`pm-result-readback-3824.json`、`control-return-3824.json`，SUP3826核定；W原件只沿该包精确新根，不读未提交diff |
| VM22活动服务与cold不适用；候选完整独审及最小focused0 | `pm3826-independent/checkpoint-resource-dependency.md`；`pm3832-review/checkpoint.md`、`review-public.json`、`focused-result.json`/`focused.log`、19项`remaining-provider-versions.json`。审查和normal分别成立 |
| PM3834依赖复制解引用tsc导致首次build/typecheck1，无DB/bootstrap/normal；Alder恢复全等 | `pm3834-independent/checkpoint.md`、`result-public.json`、`dependency-cause.json`及原坏deps/失败根；没有回填或在旧根重跑 |
| PM Rowan固定f10dbe52新源码/locked deps/完整build/init/run均0，原输入/预期未改 | `pm3837-independent/checkpoint.md`、`build-verified.json`、`result-readback-public.json`；1487源码和全部二进制seal核验；两次untracked辅助检查误判如实保存于`seal-check-diagnostic-note.json`，不冒产品反证 |
| Rowan原控件X/Y Save、同DB/key三个Controller/新browser完整回读、两14字段Compile、单Push六阶段、三原Blob/两Client同次ZIP及第二原entry固定Core消费 | Task `d1f32b004624ec5ddc813ae769621ac9`、revision `165419893b480a603eaf43c6babdc1a6`；source Y-only/历史X、身份/Binding/raw/Base64/mixed-null原件取3837独立run根 |
| Rowan五正例15份原bytes全等，两单literal负控curl28/marker0与恢复，七Core/三Controller退出0 | 3837 `result-readback-public.json`及其原响应/文件/进程回执；仅本例standalone窗口，不称强制认证或新增PM09监测证明 |
| Rowan保管、Alder140对象恢复/停止控制及原件 | 3837 `control-return-public.json`、`rowan-archive-verified.json`、`vm23-restored.json`、`collect-restore.*`；所有原请求/退出码保留，本题资源未最终销毁 |
| 首可审产品集成 | `pm3840-integration/`公开包；八文件与f10dbe52逐字相等，原base fc1bfb2a；只复用已验focused与normal，不复跑旧accepted矩阵。最终head/检查取该包与原分支 |

最终交付与现场fresh入口为 `pm3846-final/`；其终包记录唯一PR/main、W实际验收归档、停止控制与稳定SUP接续保管、Issue/branch/tree状态，不回填任何旧原件。
