# HY2 GECKO 原生客户端完整能力 #2208

能力 tracking [#2208](https://github.com/wcyws/xui/issues/2208)，原总目标 [#1403](https://github.com/wcyws/xui/issues/1403)。integrating PM 为 PM15-2208，唯一直属上级 SUPERVISOR；唯一 Worker W15-2209，任务 [#2209](https://github.com/wcyws/xui/issues/2209)，唯一管理者 PM15-2208。唯一产品分支 codex/pm15-hy2-gecko-native-2208，不另建产品分支或 PR。起始基线 9ae2a096abbbb7c8d0c0bf006e1c55791f5f95c8。

完整能力授权只有 /work/xui/.local/supervisor-hy2-gecko-native-20261028/pm-assignment.md（SHA256 2c02e0fea8b9d9fda8af19e076d634b59b87f7609388219aea53c555b351df1f）及同目录 capability-decision.md。本页冻结这一内聚结果的行为、允许写路径、材料与独立验收，复用既有共享合同，不把本任区间缩成完整目标。当前为合同冻结：首固定 Core 表达接缝已过，正常产品完整集成、Worker 交付、PM 独立验收和 merge/收口均未完成。

## 本任工作区间与恢复判断

PM 创建者确定的精确三字段保持原值：

- scope：在原1403选定的GECKO HY2原生客户端完整能力内，冻结格式行为、同源依赖、精确写路径、Worker随交材料与PM不同独立输入；先核最不确定GECKO客户端表达接缝，管理唯一Worker实现/接线/正常完整集成，核首次完整集成证据并向SUP报告。
- end_condition：首次真实完整正常集成的能力checkpoint和剩余独立验收/收口事项交清时复议，或更早安全交回；不把Core配置接受/helper/开PR/材料准备当完整集成，不自动跨第二能力；扩段先获直属SUP明确决定。
- review_triggers：格式/资格或source反证、Core两端语义与假设不符、需要新增大改证明材料、合同/路径/运行控制冲突、授权依赖变化、多轮返修或上下文负担/理解偏移；无充分理由优先同任务交接。

执行以原创建 request/result 的三字段为准；首 status 已核其与用户指定区间一致。恢复反思：仍在原区间；下一步冻结和派遣直接依赖刚核的 Core 表达、生产 PreparedEndpoint 以及派前独立输入，立即换任会重复这组必要接口判断。实际 owner、原 URI/资格/source 边界与已验/未验事实均能对上原授权和源码，没有继承旧任务运行成功。此依据只续到首次完整正常集成的证据核对与向 SUP 交清剩余项；格式/source 反证、材料大改、控制或写路径冲突、多轮返修或理解不可靠提前失效。到点另给三个具体续任依据，扩到 PM 独立验收和收口先获 SUP 明确决定。

Worker 创建前确定并写入 request 的三字段：

- scope：在#2209同一GECKO HY2 native结果内，实读完整适用spec与Reference，完成允许路径内的实现、必要消费者接线、定向回归及最小可运行正常Save/重开/Compile/显式Push/Clients原Blob/Core双向载荷材料，报告首次完整集成并向PM15-2208交付。
- end_condition：完整产品改动、自己的独立input/expected与原始成功失败证据、PM可亲跑材料和准确限制全部交清后delivered并自然结束；不把纯Core配置接受、helper、准备材料或开PR当完成，不承接第二结果；更早无法可靠判断时同任务安全交回，后续必要返修由唯一PM按原任务安排。
- review_triggers：格式/source/资格或Core两端语义出现反证、需要额外路径或明显大改材料、运行单写者或保全冲突、关键依赖变化、反复返修或上下文负担/理解偏移；无充分依据优先同任务交接，不创建辅助agent或替代任务。

Worker assigned cwd 为 /work/xui/.worktrees/w15-gecko-native-2209，detached 于含本冻结任务的 PM 发布提交。实际thread 01a18086-bf86-7ac3-9fc1-c1bf1751467a、首turn 01a18086-bfd9-7720-a1bc-15726af662ca，创建者已核独立持久非fork、原生parent=null/ephemeral=false、cwd列表与消息箱直属parent、sol-high及实际never/full。本人首status已确认自有环境与真正fetch/read/integrate冻结052dcf91；完整点名产品/provider/catalog/Reference待补读后才实现。实际创建/live与首回执入口只取PM assigned .local/hy2-gecko-native/pm/worker-request.json、worker-result.json、worker-startup.json和Worker自己的startup.json，启动不证明产品集成。初始 Worker gpt-6.1-sol/high、never/full：有固定 provider 与已核 Core 接缝，普通有界格式适配和已有正常链材料，采用默认，不升档、无辅助 agent。

## Worker 启动、用户要求与完整适用 spec

从实际 assigned cwd 的 [docs/README](../../../README.md) → [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md) 全文 → [DELIVERY](../../../core/DELIVERY.md) 适用正文 → 本任务作为 Worker route。DELIVERY 取读取范围、责任矩阵、Role/lifecycle/防漂移、PM-Worker、任务决策、检查点、文档与等待；按动作读 [GITHUB](../../../core/GITHUB.md) 全文及 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 连接、回执报告、管理通信，交付/恢复再补适用章节。核自有 HOME/CODEX_HOME、原 socket 当前 live 版本（PM 已核 0.165.0）、独立持久非空 turn/cwd 列表、parent=PM15-2208、实际 model/effort/never-full、detached HEAD/允许路径和 fresh Git/GitHub/Role。首业务动作前 status 诚实确认三字段与已核/未核，不按旧 0.164.0 降级或重启 daemon。

用户要求摘要：最短路径完成明确完整能力，普通技术先理解 Reference/真实 provider 后直接复用；不让用户逐字段设计，不造抽象、配置、cache、第二来源或兜底。不删除业务、兼容或 fallback；确需删除按原链说明作用/原因/影响并取得授权。实现、必要接线与可运行材料属同一结果，不能把材料拆给 PM 开发。source、身份、Binding/B/A/运行限制、端点与原结果保持；保原 input/expected/seal/失败成功记录，不暗补输入或从输出反算预期。Worker 只受 PM15-2208 管理，问题给 PM；Supervisor 不越级管理。

完整适用产品正文：PRODUCT 的产品/Controller 部署、P0、身份、中心保存与节点应用、两层流量限制、TLS映射、非目标与不可违反边界；CONFIG_FIELDS 的 C16.2、两 P0/HY2 完整输入输出；ARCHITECTURE 的总体、单一生成/静态导出和依赖方向。

完整共享领域合同：[static-links](static-links.md) 的 source/身份/限制/最终参数/URI/错误及零副作用；[xray-client-json](xray-client-json.md) 的完整 wire/native/TLS/同文件行为；[all-clients-export](all-clients-export.md) 的逐 Client source/同次 artifact/零 partial；[hostname-binding](../../PM12/workers/hostname-binding.md) 的同 Frozen.Draft+Compiled、显式公开端点/原 TLS 限制。旧 accepted 证明只定位有效结论，不读其 Worker 私料或重跑旧全矩阵。

catalog 用当前 CSV 正常解析，完整读 C24-F01/F03/F04/F06/F07/F08/F09、C02-F55、C29-F15 和 C22-F08 的源行/同文镜像/API/真实 edges；同文读一次，差异定向处理。直接 provider 合同为 PM17 workers/c10-f06-frozen-compilation.md、PM04 workers/c01-f12-f18-tx-read.md、PM10 workers/c09-f07-client-node-view.md 与 c23-f12-client-eligibility.md、PM09 workers/c22-f03-parse-node-snapshot.md 和 node-health-probe.md 的受影响 export 接缝。不递归读取全部 PM 历史。

## 冻结输入、格式行为与输出

原 ExportRequest/wire 保持：format=xray_json、恰一个 selection、显式 1..65535 JSON 整数 local_socks_port；manual/hostname_binding 的公开 port 均显式。所有 typed/validation/HTTP 错误、mandatory provider 错误 cause 和零结果、optional observation safe unknown 沿原合同，不新增 decoder 或错误包。

新增仅 HY2 version=2/network=hysteria/TLS/h3、最终同级 finalmask 的 udp 恰一个 type=salamander：settings 只含原 password 与有效正 packetSize。password 完整 UTF8、原最少4字节边界，不 trim。固定 Core 接受 1..2048 正整数或合法数字/范围字符串；范围左右均正且不大于2048，可倒序，其 min/max 按 Core 排序；输出保原数字或字符串，不改成排序后的新值。无 mask/标准 Salamander 与全部原已支持 VLESS native 保原结果；不放宽标准 URI。负数、零字符串、其它 setting/mask、多 UDP、TCP mask、非空 quicParams、UDP Hop/custom ALPN/额外 TLS/ECH 等仍按精确 final 字段 unsupported，不扩大为全部 Core 能力。

一次 F01 的 PreparedEndpoint 保留所选 Frozen.Compiled final/member、同 Frozen.Draft 元数据和原 Row。GECKO native 的认证来自选定历史 final member，mask 来自最终 compiled stream；metadata 仅同 Frozen.Draft，applied 不重读当前 Draft、Profile 或 Node.Host。原 source/identity_changed/current Binding/B/A/runtime 决策原样生效；任何已知业务 blocked 不得变 exportable。不得先拿 F04 的 GECKO URI unsupported 再清理由放行，也不得以 reason 字符串作为分支资格。

F06 的原 VLESS 和可表达标准 HY2 保原 F04→URI→native 结果；GECKO 从同次私有 PreparedEndpoint 经必要 HY2/TLS 共用参数读取直接构建 native。普通包内 helper 组织由 Worker 自主，不新建 Function、全格式框架或 external Core 依赖。native row 表达所请求 native 格式的能力：合法且资格允许时 status=exportable、uri=null，保全部 source/身份/资格诊断，追加准确 packetSize path 的 standard_uri_unavailable 说明；不生成假标准 URI。native 格式不能完整表示时原 unsupported/null，业务 blocked 原 blocked/null。raw/base64 GECKO 仍 unsupported/null artifact，原 unsupported_parameter packetSize path 不变。

成功 native artifact 仍 xui-xray-client.json/application/json、UTF8 JSON、两空格缩进、一个末 LF、无 BOM。唯一 127.0.0.1 SOCKS inbound（noauth/udp、显式本地端口）与一个 proxy hysteria outbound；settings.version=2/address/port，streamSettings.network=hysteria、hysteriaSettings.version=2/auth、security=tls 与原 serverName/h3/可选 leaf pin；finalmask.udp 的原 password/packetSize 完整保真。不复制 server clients、证书/私钥路径、masquerade、allowInsecure=true、routing/DNS/direct/备用出口。固定 native leaf pin 命中先于 CA/SNI，无 pin 保正常 CA/SNI。

C24-F09 dispatch/F08 原 artifact、HTTP common envelope、正常 Clients 的同次预览和直接 Blob、F07 ZIP 的同次内层字节闭合。URI 可空不阻止 native 文件/ZIP；F07 每 Client 独立 source、任一无 artifact 全部 ZIP=null、无 partial 保持。页面仅必要清晰 native-only 说明，保持原选择/端口/请求 token/失效及类型。app productionProbeSource 已从 F09 applied native 直接消费 artifact，不要求 URI；只核受影响接缝，不新增监测 Task/scheduler/存储/成功声明。

## 实际复用与首 Core 接缝

固定只读 shared checkout：Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c 的 infra/conf/transport_finalmask.go Salamander 声明/Build、common.go Int32Range、transport/internet/finalmask/salamander 的 config.go/conn.go 完整相关构造与两端 wrapper；3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e 的 internal/sub/json_service.go 完整 streamData/genHy。实际绝对 checkout 在 /work/xui/reference_projects/，只读，不在 assigned 空 reference 目录伪造版本。

直接采用 Xray 正 packetSize 构建 GeckoConfig 的真实 min/max 与 auth/transport/TLS 层次；3x-ui 仅采用完整 native 客户端及层次，不采服务端 masquerade/全局 mask 合并/listen 猜地址。直接复用 XUI F01/source/身份/资格/TLS、F06 封装、F09/F07/HTTP/Blob、原 Save/Compile/Push；必要差异只有 GECKO 不经过不可表达它的标准 URI。材料理解复用 tracked tools/static-links-proof 的正常生产/proot/service bridge 部分，不改旧原件或引 v2rayN/.NET/全协议矩阵。Worker 自己实读并在下节记精确方法和实际采用/必要适配，不能冒用 PM 阅读回执。

SUP 的两版本比较在原 authority 目录 reference/comparison.json：latest Xray1576e795 的 Salamander.Build/conn 与固定版不变，wrapper 接口演进；3xui c621ba90 加 UDP Hop/服务端 mask 筛除，没有本单 GECKO 新表达要求，不升 Core 或复制新规则。

PM 首接缝在自己的 .local/hy2-gecko-native/pm/seam/run-1/result.json：官方 Xray26.7.28 发行 zip SHA256 8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40；两端原倒序范围、完整 UTF8 auth/PSK，config-test 与首双向载荷成功；仅客户端 PSK 改错后没有新 marker 请求，恢复原文件再次成功；明确 PID/端口已退出。整数表达另做 config-test。此证据只证明固定 Core 表达，未经过正常产品 Save/Push/Clients，也不是 PM 亲验能力通过。

## 精确允许写路径与单写者

Worker 仅可写下列实际必要子集；未使用的文件不创建，不默认全部修改或测试：

- internal/controller/export/xray_client.go、xray_client_test.go、static.go、static_integration_test.go、hysteria2.go；必要新 hysteria2_native.go/hysteria2_native_test.go。hysteria2.go 仅必要共用参数整理，raw 边界不变。
- internal/controller/export/all_clients_test.go；internal/controller/httpapi/export/static_test.go、all_clients_test.go；必要新 internal/controller/app/production_probe_test.go。
- web/src/features/export/SubscriptionExportDialog.tsx、SubscriptionExportDialog.test.tsx、AllClientsExportDialog.tsx、AllClientsExportDialog.test.tsx。
- 新 tools/hy2-gecko-proof/ 最小可运行材料；Worker 自己 assigned .local/hy2-gecko-native/ 新私有输入、key、证书、成功失败证据。
- 本页仅“Worker 实现与材料”完整章节。PM 写其他章节及领域/global/catalog；发布到 Worker 的 PM-only 提交实际 fetch/read/integrate 后回执，Worker 不混入自身产品提交。

HTTP/root/telemetry、API/types、Node/Compiler/身份/Deployments 生产实现及 migrations/go.mod/旧工具只读。额外路径、删除或运行控制冲突先给 PM 具体 source 反证与最小调整，只停冲突部分。PM 的领域/global/catalog 授权严格取原 assignment，永久 ownership 不变；同产品 PR 原位更新现有 native 必须 URI 的失效合同，不靠备注绕过正文。

本题资源只用新隔离本地上下文。Worker 端口33108/33109/33110/33111/33112/33113分别SSH/Controller/API/HY2-UDP/SOCKS/marker；PM 用33208..33213同序，开前再核无占用，精确 PID/端口退出。proot/service-command bridge 只证明正常产品配置/SSH/SFTP/Agent/Core链，不冒宿主 systemd/Bootstrap。新 run root 要保持 AF_UNIX 路径足够短。只有自身新配置/进程可写，未知已执行请求沿原ID核。

2204/2201 全树/旧DB-key/input/expected/seals/失败成功run/ref、accepted Role/Worker 私料、c002/PM17六refs/旧CF-DD/old-stack.bundle/指定heads与原正常Agent/Core全部原址保全，不恢复旧任务、不清理或复制旧库/key。原 custody 只按需取3100/acceptance3101.md和2201 resources-final.json结论/必要路径。本题全部原件、PM树/分支最后交稳定SUP，未获解除不删。

## 随交材料、独立输入与最小完成证据

Worker 在自身树先写并封存不同 Cedar 业务 input/expected：完整合法 HY2 Document，显式 protocol_config.version=2 与 Hysteria.Version=2、正常 Tag、同源 identity、X/Y 不同 mask/元数据；建议 X 正整数768、Y范围640-1152，使用自己的身份/PSK/新 DB-key/证书与331xx端口，不复用PM或旧输入/预期/数据库。完整 input/expected 来自spec/source，随机 key/新证书 pin 的规则派前确定；运行前保存 leaf DER SHA256，仅按该外部事实替换 pin token，不能从 exporter actual 倒填。

PM 已在 Worker 创建前独立封存 Bamboo 完整输入和两份完整 native literal：自己的倒序范围1536-960，Y正整数1184、独立历史身份/完整特殊字符PSK与X/Y不同公开地址/SNI、新key及332xx端口。PM assigned .local/hy2-gecko-native/pm/independent/input-v2.json SHA256 99c900a0c4c9ea2a0ce8a83965a97557c7d37891bb112cd822d68ef66ab58f33；expected.json SHA256 98ab986b540941d59872df1527289023c6baf6aafdecfcebad7e188cb87c4a5a；seal-v2.json为派前作者与来源。原 input.json/seal.json 保留：在任何正常运行/Worker消费前按真实 trafficpolicy.NodeUsageModeSumInOut 把唯一错误字面 sum 改为 sum_in_out，expected未改，不改产品默认或暗补版本/Tag。

随交 tools/hy2-gecko-proof 的最小入口直接接收独立 input、expected 和全新 run root，给出依赖准备与精确运行命令；默认不借旧 private deps/DB/key。仅为本题声明 loopback TCP marker 端口的原 Freedom finalRules allow，保原客户端/管理 identities，不改产品默认出口。输入的完整 protocol version、Tag、端点和来源不得在 runner 补齐。跑错时保原命令/exit/input/expected/seal/原 stderr 与实际输出；改材料先指出真实错误及影响。

必须由同一正常产品链证明：

1. 新 DB-key/正常 Controller 嵌入 SPA，完整 HY2 X 保存；同 DB/key 新 Controller/browser 重开回读原版本，原 Compile 和明确 Push 到自身新隔离 Node/正常 Agent/Core，核 Task/revision 与实际源。保存不当编译、编译不当Push、SSH接受不当运行。
2. 正常 Clients 明确 native/单 selection/显式端口，在 hostname_binding 模式核同 Frozen.Draft 的公开地址/SNI（manual原接缝定向保留）；原响应/完整预览/下载 Blob 字节完全相同。固定官方 Xray config-test/run 都直接指向该未修改原文件，经 SOCKS 形成新连接和真实双向有效载荷。
3. 只改客户端 GECKO PSK 的负控不形成新 marker 请求；恢复原原文件再次完成有效载荷。原文件前后 hash 相同，保真实运行日志/PID与端口释放。
4. Push X 后只 Save Y：applied 仍 X 的认证/mask/元数据，saved_draft 为完整 Y 并明确 unapplied；不以当前 Draft 填 applied。当前 Binding disabled 的真实反证仍 blocked/null，恢复自身 Binding 不借清理由放行。
5. raw/base64 GECKO 仍精准 unsupported/null；正常多 Client ZIP 从同次各项 native artifact 获取原字节，null URI不拒绝，任一无 artifact全部ZIP=null。只测受影响 consumer；旧 VLESS/标准 HY2 用原定向回归，不重跑全历史/全库全协议/全部限制故障。

Worker 首次拿到以上真实完整正常集成后 checkpoint 给 PM 原 source/用户链/原件和尚未独立验收项；继续本任完整结果，不等新增审批。完整实现与材料交清后 delivered/自然 final。PM 首次核其完整正常集成并向 SUP 报告时到本任复议点；PM 不把 Worker PASS 当亲验，不提前 accept/merge，下一段按 SUP 明确决定接续。最终仍由 PM 审完整spec/diff/provider-consumer/输入断言和必要文档、亲跑自己的不同输入、产品PR/merge、Worker与资源收口；SUP不代终验或合并。

## Worker 实现与材料

尚未创建/实施。Worker 只在本节原位记录本人实读的发布commit/完整适用spec/实际Reference采用差异、原HEAD与允许路径、产品提交/调用链、材料入口与精确命令、自己的派前input/expected/seal、首完整集成证据、失败修订和准确限制。生命周期事实取原消息箱，GitHub/运行/资源各自取证，不凭 idle/completed/helper/PR 推定 accepted。
