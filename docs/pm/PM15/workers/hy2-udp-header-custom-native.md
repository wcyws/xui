# HY2 单 UDP header-custom 原生导出与真实消费 — #2226

## 当前结果、职责与区间

首冻结 v1；唯一 integrating PM15-2226，parent=稳定 SUPERVISOR，assigned `/work/xui/.worktrees/pm15-hy2-udp-header-custom-2226`，唯一产品分支 `codex/pm15-hy2-udp-header-custom-2226`，起点 `fc1bfb2a17b0d26775f9b0951de5f6639c19850a`。PM 是 root 自有环境、独立持久非 fork、Sol/max、never/full、无 helper；原请求/结果在 `/work/xui/.local/supervisor-hy2-udp-header-custom-20261105/pm-request.json`、`pm-result.json`，实际启动核验在 assigned `.local/pm15-2226-first-freeze/startup.json`。

完整目标是正常管理员配置 HY2 单 UDP header-custom→Save→同 DB/key 新 Controller/browser 全文回读→完整 Compile→显式 Push→Clients 同次原 Blob/ZIP→固定官方 Core 双向真实消费，以及 source/身份/资格边界、PM 不同输入亲验、唯一产品 PR/main、Worker/PM/资源闭环。[Issue2226](https://github.com/wcyws/xui/issues/2226)与同 authority 目录 `pm-assignment.md`、`capability-decision.md` 是指派来源。

**当前只授首冻结，不建 Worker、不改产品或开 PR。** 创建者原三字段逐字保存在 assignment/request/result 与首次 status，仍是本任依据：scope 为完整适用合同、真实 provider-consumer、两模式固定 Core 关键接缝、完整结果/最小材料/精确路径/PM 验证/单写者方案；end_condition 为首冻结或重要反证交 SUP，并由 SUP 落实下一有限区间或同任务继任；review_triggers 为模式/表达/metadata 反证、缺新业务来源或取舍、资源/保全/NAS 冲突、材料增长、业务删除/accepted 重跑或反复重建上下文。首次报告与 checkpoint3784 已保存，SUP 的 `sup3784-decision.md` 已明确继续原四文档首冻结，不能据此自扩实施。

本轮用户要求在北京时间 **2026-11-06 00:00 前收口，由用户手动交接 SUP**。23:30 起不新增实施段，最迟 23:40 安全停新增并交清成果、已发动作、控制、依赖与下一步。原文及解释唯一在 authority 的 `user-deadline-20261105.md`；本题适用该截止，时间上限不授产品/Worker扩段。更早出现实际风险照 DELIVERY 沿直属链交回。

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
4. 当前 F06 有 VLESS TCP header-custom/Sudoku、HY2 Sudoku/GECKO 分派，HY2 UDP header-custom 仍落 F04→`RenderHysteria2` 的标准 URI unsupported。新增同次 PreparedEndpoint 分支即可；优先直接复用 `hysteria2Query`、`xrayClientParameters`、`encodeXrayClient` 及共享有限校验，保持原 HY2 version/network/TLS/h3/trust 守卫。GECKO 实际文件名为 `hysteria2_native.go`。
5. HTTP/common→正常 Clients 的同次完整预览/原 Blob；F07 按序逐 Client 原 F09 一次，只复制同次 artifact.content 字节，任一缺 artifact 整 ZIP=null，mandatory 保 cause/零整体结果。`productionProbeSource` 已直接取 artifact、不要求 URI；本题不改其选择、调度、GET 或宣称新监测成功。

## 支持、文件及失败合同

原 ExportRequest/DTO/路由不变：`source=applied|saved_draft`，native `format=xray_json`、恰一 selection、显式整数 local_socks_port 1..65535；manual/hostname_binding 的公开端口均显式，SNI/leaf pin 沿共享合同。认证只取同次历史 final member 的完整 auth，不以 UUID/stat/transport auth 代替。

新增范围仅 final protocol=hysteria/settings.version=2、network=hysteria/hysteriaSettings.version=2、TLS/h3、同级 finalmask.udp 恰一个 type=`header-custom`。原 nonempty TCP、多 UDP、有效 QUIC/Hop、其他 mask、custom ALPN、额外不可表达 TLS/ECH/握手参数继续按实际 compiled path unsupported；不放宽原标准 URI。原可用标准/VLESS/GECKO/Sudoku 保原分支。

成功仍是 `xui-xray-client.json`/`application/json`、UTF8、两空格缩进和一个末 LF：一个 127.0.0.1 SOCKS/noauth/udp=true 入站与唯一 hysteria proxy；settings.version/address/port、hysteriaSettings.version/完整 auth、TLS serverName/h3/可选 leaf pin，以及**原完整 UDP mask/settings/有序数组**。原值、大小写、编码、null/presence、精确数字和顺序保持，不输出服务端证书/key/masquerade，不增加 direct/block/routing/DNS/mux/备用连接。native leaf pin 命中先于 CA/SNI，无 pin 正常 CA/SNI；不造 allowInsecure=true。

合法且原资格允许时 row=exportable、uri=null，追加 `standard_uri_unavailable` 指向 `compiled.inbounds[i].streamSettings.finalmask.udp[0].type`；raw/Base64 仍 `unsupported_parameter`/artifact=null。known blocked 与原原因保持，不能通过 native 提升。无法完整表达的输入返回安全 `unsupported_parameter`/准确字段或下标/artifact=null，不删字段拼成功。

原 malformed/typed JSON→API_BAD_JSON400、shape/选择/端口→INVALID_ARGUMENT400（provider 前）、真缺 Client/Node→404、mandatory cause→503/500 且零结果、源/限制/不支持→200 rows/artifact=null、optional observation→safe unknown 全部保持。F06 不再 F01/DB/Compile/SSH；导出零持久写，正常 polling 独立事实不混作导出写入。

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

本人新 `.local/pm15-2226-first-freeze/`，未读旧私料、未占 VM/NAS：

- `core/provenance.json`：新官方发行 ZIP 与 binary 摘要/实际 version；源码固定 clean、fresh 定向比较和原 diff 在 `reference/`。
- `seam.py`、`seam-r1/`：相同丰富原值的 prefix/standalone 各 correct/wrong-client/wrong-server/restore，curl 0/28/28/0、marker 增量 1/0/0/1；四正例完整上传和 reply 原字节相等。mask 含两完整数组、UTF8/编码、rand/capture/reuse、嵌套 transform、uint64 最大结果和 null。每次实际双端 HY2/QUIC/TLS，单客户端新进程。
- `boundaries.py`、`boundary-r1/`：client 数组新增 be16(remote_port) 的双方 -test 均0，实际四秒 curl28/marker0；还原后0/1。standalone 服务端配去掉客户端 mask 的原 HY2 实际双向0/1。它们与 matcher 空 metadata/服务端透传源码一致。
- 两 `cleanup.json`：16 个本题 Core 子进程全部退出0、marker 关闭；只用新 loopback 端口。`seam-checkpoint.md`/消息3784与 authority `sup3784-decision.md` 是高层核定入口。

两向错 header 只证明本例客户端等待/四秒观察窗内 curl28 且 marker 未到，恢复原文件后成功；不写永久拒绝或任意程序保证。源码读取、-test、Core-only 均不代正常产品链和 PM 独立终验；上述接缝已完成，不为本题冻结重跑。

## 未来唯一 Worker 的完整结果与最小材料

尚未创建 Worker、没有实施授权。后续由 PM 在 SUP 明确区间/路径内创建唯一独立持久正式 Worker，直属 PM15-2226，默认 Sol/high、never/full、无 helper；同一产品分支/PR，可 detached 于含本冻结的指定提交返回小步 commits。创建前另在本题落实实际 cwd/HEAD、三字段和真实启动回执；当前建议不是创建事实。

同一结果包含：本 F06 native 分支/UDP适配、公共 seam 的完整文件及精准失败证明、正常生产所需材料；不能只交 packet demo 或让 PM 开发缺失 runner。最小材料建议四文件：`tools/hy2-udp-header-custom-proof/{prepare.go,run.mjs,normal-native.mjs,README.md}`，引用本题新 INPUT/EXPECTED/RESOURCE、全新 run root。理解后直接复用 tracked `vless-tcp-header-custom-proof` 的 SecretCodec/typed Document/正常 Save-reopen-Compile-Push/原 Blob/两 Client ZIP/二进制载荷/进程回执，必要差异仅 HY2 协议与 transport 两个显式 version 字段、UDP模式与单数组、有限负控、VM provider；不运行旧容器 provider 或加载旧私料/已验 run。

材料的可检查完成条件：

1. 独立完整 INPUT、EXPECTED 与 upload/download bytes 在任何产品输出前封存。INPUT 沿已理解的明确字段 `fixture_id/node_id/node_alias/client/zip_client/identity_y/ports/sources.x/sources.y/secret_key_base64/manual_endpoint/runtime_rule`；两个 Client 用 `id/name/email/vless_uuid/hy2_auth/stat`，不加便捷别名。EXPECTED 恰 `native.applied_x/zip_x/saved_y` 三完整 literal，payloads 记录原 upload/download 文件的 bytes/sha256，使用现 lossless JSON，不从 response 反造。显式 typed HY2 protocol_config.version=2、transport version=2、Tag、auth/stat、A/B、公开端点/SNI/端口与本地 SOCKS port；新证书文件/DER pin 只按已声明 token 在导出前解析并封存，不补业务值。
2. 自构建正常生产 Controller/嵌入 SPA、原同库服务和原显式 SSH/SFTP→CLI/UDS→Agent→真实 systemd/Core。已有完整合法 Draft 的 FinalMask 从合法空 settings 起，原控件填入封存目标→Submit local→原 Save；同 DB/key 新 Controller PID/新 browser 读完整 Document并打开原控件核值，完整 Compile 对照原输入/固定完整预期，不只比较 mask。
3. 正常 Deployments 显式 Push，保真实 Task succeeded、revision、receipt/运行确认及当前限制；正常 Clients 一次 native response→完整 preview→同次下载 Blob 字节一致，固定官方26.7.28原文件实际双向 upload/download 与派前 byte-count/hash 全等。错误文件只改一处已声明非空 literal：client 发送 pattern、客户端 server 预期各一例；各以有限请求窗口、marker 原件、原 Blob 恢复表达结论，不把错误测试变认证声明。
4. Push X 后仅 Save Y（含不同合法 mode/settings 与明确新身份），applied 仍历史 X/auth，saved_draft 为完整 Y/unapplied；重开同库仍一致。manual/hostname_binding 保原明确来源，原 Binding、B/A、可信 runtime/source 限制和 unknown 不被 native 绕过；只取本增量必要负例及恢复，原已验矩阵按版复用。
5. 正常同页面两 Client 原 ZIP，每 entry 与同次对应 artifact.content/独立 literal 字节相等；原 ZIP 解出的第二 Client 文件直接固定 Core 真实双向。raw/Base64 及 mixed 任一缺 artifact 整 ZIP=null，mandatory 零整体结果/原 cause；不另 POST 或重建内层文件。
6. 保存每个必要请求/响应、完整 Compile、Task/运行、原 Blob/ZIP/载荷、真实命令 exit、失败与 cleanup。释放自己运行控制/进程/端口，保全原输入/预期/密钥与成功失败证据；未知现场写入只核原请求，不盲重放。材料明显增长或资源前提不符时交 PM 重核，不加通用框架。

## PM 派前不同输入与独立验收计划

Worker 新 `Alder-2226`：X=`prefix`、Y=`standalone`；PM 新 `Rowan-2226`：X=`standalone`、Y=空 mode 的 prefix。两组独立 Client/ZIP Client 的 ID/UUID/完整 HY2Auth/stat、DB-key、证书/SNI/公开与本地端口、mask 字节/变量名/有序数组/表达常量、A/B 与 upload/download payload 均不同；无旧 fixture 输入复用。PM 在派工前亲写/封存完整 typed Document 与三完整 native literal 和载荷摘要，独立计划原件不向 Worker 暴露私有 oracle。当前只有此计划，尚未伪称完整输入已封存或产品运行。

公共 F06/F09 行为证明同时覆盖两 mode/空默认、完整原数组值、null/presence/uint64/有限动态长度、精确 unknown/坏 type/multi-kind/不可测长/实际 metadata 路径、原 blocked/零 partial。用真实 provider 的现有 SQLite 集成接缝核 applied/saved/auth/current资格及同次 ZIP/只读；不加 private-helper/call-count 镜像测试。实现前取得本缺口的 RED，GREEN 后跑实际改动所需 Go/正常构建与 smoke，未变 UI 不另造测试矩阵。

PM 亲读最终 diff/完整适用合同、实际复用和所有执行材料的输入/断言，先判断其能证明用户结果，再以自己的 Rowan/新 DB-key/自构建正常生产亲跑上述关键链；Worker 的 prefix 正常结果与 PM 的 standalone 正常结果分别取证，首 Core 两模式证据按版复用。验收不能只认 PASS 或 config-test，最终产品 review/merge/main/Worker 接受归档/资源交清归 PM，整个能力合格后才向 SUP delivered，由 SUP 管理 PM 收口。

## 精确路径建议与单写者

**本段实际写权限只有** assigned `docs/pm/PM15/README.md`、`PLAN.md`、`REFERENCE_NOTES.md`、本文件和本人新 `.local`。下列是供 SUP 审核的下一段授权建议，尚不能据此写产品或派工。

未来 Worker 产品/证明最小逐文件建议：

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

同唯一产品 PR 的 PM 单写 current/catalog 建议：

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

catalog 仅六行对应镜像：F06 的 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract；F09/F07/F08/C02-F55/C29-F15 的 output/test/active_worker_task/state_contract。只写本题增量和准确证明边界；永久 pm/active_pm、ID/kind/points、owner、Function数与calls/callers/edges不变。manifest 只在 xray-core、3x-ui 原条目加本题 `hy2_udp_header_custom_native_2226_reference`（document/reviewed_at/commit/latest_compared_commit/license/files/units_read/adopted/rejected/comparison/proof_boundary，3x-ui另 code_copied=false）；共享 pin不改。上述授权先由 SUP 逐文件确认，PM/Worker不并发写共享文件。

## 资源、保全与后继依赖

权限唯一取 USER_REQUIREMENTS 最新 NAS/双 VM 规范。首段只用了本机新 loopback/.local，全部运行已退出，无现场写入/在途未知控制。后继建议先用 VM23（10.1.2.23）作正常 Node/systemd/Agent/Core；VM22（10.1.2.22）是可用授权备选，不因旧状态永久禁用，但也不据 STATUS 推定实际空闲。中心可直接 Linux 跑原 Controller/嵌入 SPA；不为本单能力重做已交 Docker 部署。

稳定 SUP 协调资源 owner，PM 在用前核实际用途、当前单写者、SSH/系统/canonical状态、待保全证据；本题受限新 RESOURCE 只记录本次目标/受控新根/显式端口/当前 owner、现授权的认证引用和前后观察。它不是旧 NAS namespace/container ID/memory.max provider。canonical 已有状态的处置先按当前 owner/spec决定，不把旧 runner 的“全部文件必须不存在”当 VM 事实；保全未知对象不按名字删除，凭据不入 Git/GitHub/公开交接。

执行单写者顺序为 PM 准备/核资源→明确交唯一 Worker 本次写入权→Worker 停止并交回原运行/资源证据→PM 接管独立新输入正常验证→PM 清自己对象/交回稳定 SUP custody。两者不并行控制同一 VM/canonical services；可在同 VM 顺序运行两套新 DB-key，第二 VM 仅实际必要才启用，不复制旧 DB/oracle/凭据。当前尚未占用/核定 VM 的实际状态，未声称 resource ready；正式使用前缺项由 PM 沿直属 SUP 解决，已有测试授权无需重复求用户批准。

NAS 本段无需；后继如确需中心部署，仅 Docker UI/Controller、自建 test 对象最小权限、禁 privileged/等价扩权/宿主额外影响，用完回收。154已过期不使用。旧 #2222/#2218/accepted Role不唤醒或重验；旧树/refs/bundles/DB-key/input/expected/seals与全部成功失败原件按原入口保全，旧私料/凭据不读不外传。#1403 与文档连接器原未 Submit 草稿不重发，2224/2225已闭合。

## 首冻结到界与下一接续点

首冻结可审 head/checkpoint交稳定 SUP 后，本任到界；正常产品全链尚未执行，不 delivered/accept。建议下一有限区间仅为：SUP 核定上述精确路径/单写者安排后，完成本题派前独立完整输入/预期与实际资源前置，创建唯一正式 Worker并核持久启动，推进到其首真实正常集成 checkpoint或首重要反证，随后再复议；材料/资源增长或截止进入收口则提前交回。该建议尚非续任授权。

续任连续性收益是刚核定的 UDP 壳/测长/空metadata/standalone语义能直接约束首派材料，避免复建 TCP 前提；本人的当前 owner/权限、已验 Core-only 与未验产品边界清楚，证据/代码版本已持久化。理由只适用于上述下一有限结果，不能沿目标未完无限滚动；一旦反复重建理解、关键来源/共享资源冲突或证明明显增长就失效，优先同任务交回。SUP 根据完整冻结实际落实同 PM 下一段、精确依赖或唯一同任务继任；本轮 SUP 自身按用户要求手动交接。
