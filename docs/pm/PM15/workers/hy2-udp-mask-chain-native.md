# HY2 有序 UDP mask 原生导出与真实消费｜#2228

## 原任务与区间

Integrating PM15-2228，直属稳定 SUPERVISOR（本次任命绑定 `01a1af88-4703-7742-b3b6-24630eb5d129`）。Assigned `/work/xui/.worktrees/pm15-hy2-udp-mask-chain-2228`，唯一分支 `codex/pm15-hy2-udp-mask-chain-2228`，基线 `a8b35c401c8a3ff07619c16fd46636ad452fdeef`。原创建请求、结果、两份任命原文在 `/work/xui/.local/supervisor-hy2-udp-mask-chain-20261106/`。当前任务及完整生命周期落 [Issue #2228](https://github.com/wcyws/xui/issues/2228)。

首业务动作前实核请求、结果和实际首输入两段。附加的 `scope`、`end_condition`、`review_triggers` 逐字一致。本机 root 自有 `/root`、`/root/.codex`、当前 `gh` 认证。原生 `thread/list` 按 cwd 找到独立持久非 ephemeral 的 `01a1af94-1886-7a30-a4df-ff29dd0eca69`，本会话元数据 fork 来源为空。非空首 turn `01a1af94-18d8-7b12-8da6-e44b01fc340c` 实际 `gpt-6.1-sol/max`、`never/danger-full-access`。启动时工作树干净，HEAD 和 fresh origin/main 同基线，#2228 open，#2227 已合并，#2226 已收口。本段首 status 及运行原件入口见[下文](#原件和保管)。

首段的 Core 实调用与反证记录保留于 `b4072c96`。稳定 SUP 已处理消息 3853，并在同一 PM 线程以 Sol/max、never/full 启动续任 turn `01a1afab-79ce-77e2-af04-832971adcf2b`。指令 `sup3853-scope-correction-and-continuation` 与精确三区间取原任命目录 `sup3853-decision.md`、`sup3853-pm-interval.json`。PM 原 assigned、分支、#2228 和完整结果继续使用。

SUP3856 接续上级岗位，PM 区间仍以 SUP3853 为准，回执 3858。首正常集成及 PM 初审以 3868 交上级后，SUP3868 在原线程实际授予同能力收口段，范围为同 r3 尾段、PM 独立终验、唯一 PR/main、文档、原 W 验收归档及 VM23 原物恢复。三区间与接续依据取原任命目录 `sup3868-decision.md` 和 `sup3868-pm-interval.json`，PM 的实际续任 turn 为 `01a1afdf-13ca-7660-ac01-e8f7fe8f4da4`，回执 3870。

## 本人固定 Core 实调用

以下数组按配置中的原顺序书写，右侧成员更靠近原始 UDP socket。两端按原数组从末到首构造 wrapper。相邻标准 Salamander 的 `HeaderConn` 由 manager 成组，遇普通 wrapper 时结组。GECKO、UDP header-custom 的 prefix 和 standalone 以及 Sudoku 均为普通 wrapper。标准 Salamander 成组与 header-custom 的 prefix 模式分别处理。固定版的 Sudoku 只接受原数组末位，因而至多一个。来源、许可、固定与最新差异见 [Reference 采用记录](../REFERENCE_NOTES.md#hy2-有序-udp-mask-组合-2228)。

固定官方 Xray `26.7.28/5ca6f4b` 新取官方 linux/amd64 ZIP，校验发布摘要及 binary SHA256。用新网络 namespace 的 loopback 跑一对实际 HY2/TLS/h3 Core，客户端仅走其 SOCKS，服务端 Freedom 仅为测试 marker 开指定本地 TCP 目的端口。各正例以事前给定的上传字节到达 marker 且客户端收到预定的不同回复字节为准。此处证明 UDP 上的 HY2 双向载荷及本次 3 秒窗口。

| 本次输入或对照 | 官方 Core 观察 |
|---|---|
| `[S1,S2,S1,prefix,GECKO,S3,Sudoku]` 两端同序同值 | curl 0，marker 1，完整上传与回复相等。包括重复的 S1、显式 `packetSize:0`、未给 `packetSize`、倒序 GECKO 范围串、`mode:null`、UDP `le64` 的 uint64 最大值及 Sudoku alias/null |
| 仅客户端把 prefix 移到首位，成员和值全同 | curl 28，marker 0，服务端日志显示 header mismatch |
| 仅客户端把 Sudoku 移到倒数第二位，再以原文件恢复 | 错位两端语法测试均为 0。客户端实拨 curl 56、marker 0，底层报 Sudoku 位置错误；用同路径同 SHA256 原文件恢复，curl 0、marker 1、双向原字节。错位服务端实际启动另测退出 255，同一位置错误 |
| `[S1,standalone,GECKO]` 同序，与服务端保持此数组时另测 `[S1,GECKO]` 客户端 | 两次分别 curl 0、marker 1、双向原字节。单层 standalone 客户端等待匹配回复，服务端对其他包透传，HY2 自身认证照常 |
| 两个 standalone，请求 `op2228-A?` / `op2228-B?`，各自回复 A! / B! | 两端同序同值，curl 0、marker 1、双向原字节 |
| 两个 standalone，保持顺序和回复，仅把靠网络一层请求改为相同的 `op2228-A?` | 两端同序同值、语法测试 0、Core 均启动。curl 28、marker 0。pcap 中两次相同的 9 字节请求均收到 B!，没有 A! |

最后一组中，靠原 UDP 的 standalone 先读到请求。它的服务端匹配后应答并继续读，靠 QUIC 的一层收不到该请求。外层客户端等待的回复与内层给出的回复不同。这是固定 Core 的运行语义。相同原数组在两端可构造，三秒内的真实结果仍是超时和零 marker。格式资格沿原单项静态类型、测长和纯 uint64 事实。保留两份原配置和四个真实 UDP 报文，按本次精确版本复用。

首次 `seam-r1` 把无效的 `be` 写成字节打包 op，且 readiness 匹配了 logger started，错误地进入请求。服务端实际启动退出 255，客户端 curl 56，原日志保留。新封的 `seam-r2` 改用固定版已有 `le64`、等待真实 Core 启动标志，并用现有标准 Salamander 支持的缺省 `packetSize` 形状替代 r1 的显式 null。r2 为新输入及新执行根，未修改 r1。r2 的 12 份配置语法测试均为 0，实际结果以上表为准。

## 稳定产品合同与真实复用链

启动取 [docs/README](../../../README.md) → [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md) → [DELIVERY](../../../core/DELIVERY.md) → [PM route](../../../routes/PM_INDEX.md) 和 PM15 current。适用 [PRODUCT](../../../core/PRODUCT.md) 正文为产品定义、Controller 交付、P0、高级配置/身份、保存/应用、两层限制、Core、TLS 映射、非目标和硬边界。另取 [CONFIG_FIELDS](../../../core/CONFIG_FIELDS.md) 的 C16.2/HY2 和 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 的总体、单一生成、静态导出、依赖方向。格式和来源以 [静态共享合同](static-links.md)、[native wire 和信任](xray-client-json.md)、[多 Client ZIP](all-clients-export.md) 的完整相关正文为准。单项现行为 [GECKO](hy2-gecko-native.md)、[Sudoku](hy2-sudoku-native.md)、[UDP header-custom](hy2-udp-header-custom-native.md)，原正常证明按版复用。

1. `InboundFinalMaskLists` 的行顺序和重复通过 `finalMaskFields.ts` 的 lossless JSON 进入 `XrayPage` 本地 Submit。显式 Save 经原 REST `patchDraft`、`PatchService.PatchDraft` 与真实 SQLite DraftRepo。原 `CompileFrozen` 冻结同次 Draft/Binding/Client，再经 `BuildNodeIR`、`CompileNode`、`RenderFinalMask` 和现有 raw patch 守卫产生所选 final。有序值的权威是该 final。内层 JSON 字段保 null、缺省和数值，typed `Mask.Settings` 指针经现有保存/渲染时，未给 settings 与 null 已同样输出为 `settings:null`。若所选 final 成员经现有 patch 保留缺省，则 native 也保该缺省。
2. 同一 Controller root 注入真实 Client/Node/Binding/B/A 读者、`ReadAppliedExportSource`、`CompileFrozen` 及薄 Node/SSH 观察。applied 读 LastAppliedRevision 的 immutable Frozen，saved_draft 读一次当前已保存 CompileFrozen 并标 unapplied。F01 以 `UseNumber` 解同次 final，经 tag/stat 关联历史成员。manual 的公开地址/SNI 来自显式输入，hostname_binding 取同次 Frozen.Draft 对应 ID 的原值，公开端口都明确。认证为 final member 完整 auth，当前身份只比较。当前 Binding/B/A 和独立 runtime 已知阻断继续阻断，unknown 保真实来源诊断。
3. F09 一次 F01 → F06 → F08。F06 的多 UDP native 分支直接消费这一私有 PreparedEndpoint。标准 URI 仍拒绝多 UDP。复用 `hysteria2Query` 的 HY2/TLS/h3 守卫、`validateSudokuSettings`、`validateUDPHeaderCustom`、原 Salamander/GECKO 值判断、`xrayClientParameters` 和 `encodeXrayClient`。保留零/单项的现有分派。新增行为仅在多 UDP 的 native 分支，使用实际 final protocol=hysteria、两处 version=2、network=hysteria。有效 TCP/QUIC/Hop 及原不支持的 TLS/其他 mask 仍沿准确字段拒绝。
4. 正常 Clients 经原两个 POST、REST 和 Blob。合法组合用原显式一 selection/整数 `local_socks_port` 1..65535。输出完整 `xui-xray-client.json`、`application/json`、UTF8 两空格和一个末 LF，唯一 127.0.0.1 SOCKS 与唯一 hysteria proxy。保同次历史 auth、公开地址/端口、TLS serverName/h3/可选叶 pin 和完整原序 UDP 数组。固定 Core 有 pin 时叶摘要命中先于 CA/SNI，无 pin 时正常 CA/SNI。成功 URI 为 null，`standard_uri_unavailable` 指向原 `finalmask.udp`；raw/Base64 仍 `unsupported_parameter`、artifact=null。
5. F07 按输入顺序逐 Client 原 F09 一次，逐 entry 保本次原 `artifact.content` 字节。各 Client 独立 source，任一缺文件整 ZIP=null 且保各自原结果。mandatory failure 保 cause 和零整体结果，optional observation 沿原 safe unknown。C22-F08 原 `productionProbeSource` 直接读 applied native artifact，缺 artifact 沿原诊断，无需改 GET、选择、调度或另造监测成功。

成员边界只覆盖原三类合法叶。标准 Salamander 的原完整 UTF8 口令最少四字节，packetSize 缺省或数值零。GECKO 用现有正整数或数字/范围串 1..2048 的判断，保原拼写。Sudoku 十字段/alias/null/uint32 保原，沿实际消费的 ASCII/custom pattern 校验。UDP header-custom 两单数组和七字段、原 17 表达、匹配长度及 uint64 原值沿既有叶，实际选中的递归 metadata 仍在其实际路径 unsupported。组合判断只用于资格，成功文件直接携带所选 final 的完整原数组。遇不支持成员全文件为空，给实际 `compiled.inbounds[i].streamSettings.finalmask.udp[j]` 下的字段路径。Sudoku 非末位精准定位该项的 `.type`，不能移动或丢掉其他项。known blocked 保原状态和原因。

已用 CSV 正常解析并对照完整 MD 镜像及直接调用边。范围为 C24-F01/F03/F04/F05/F06/F07/F08/F09、C02-F55、C29-F15 与直接来源 C01-F12、C09-F07、C10-F06、C23-F12/F01/F10、C22-F03，原消费者 C22-F08。F08 的空 calls 在 MD 显示为 `—`。实际配置/身份读链和调用不由 catalog 计数代证。现有调用方向和 ownership 可直接使用。[Catalog 导航](../../../catalog/README.md)

## 唯一结果与格式资格

目标是正常 HY2 有序组合从原 FinalMask 控件保存、同 DB/key 新 Controller/browser 完整回读、完整 Compile、一次显式 Push 成功，到 Clients 原 Blob 与两 Client 同次 ZIP 原文件的固定 Core 双向消费。唯一 `W15-2228` 交完整实现、生产接线和最小可运行材料。Integrating PM 负责独立验收、唯一产品 PR 合并/main 读回、原 Issue 与 Worker 验收归档、现场退出和保管交清。

**SUP3853 冻结的格式资格。** 支持原三类叶通过现有校验和固定 Core 构造守卫的有序数组，包含重复和多层 standalone。全值按原序送入固定 Core。相同请求/不同回复的重叠配置在满足原表达与构造资格、来源及限制时同样返回原数组。保碰撞实证的有限窗口，按用例证明运行消费。沿原 `exportable` 的格式及来源资格含义。Sudoku 非末位是固定构造拒绝，返回实际 `.udp[j].type` unsupported，artifact=null。复用既有 UDP metadata 等叶守卫，原数据保真。动态匹配解释、运行进程作资格探测、自动改序/剪枝、Core 升级及附加上限均超出本题。

公共 seam 在 `static_integration_test.go` 以原真实 SQLite/冻结 provider 核完整有序数组，含双 standalone、重复和精确原值，及 Sudoku 非末位的精准失败。重点断言公开输出与失败，不为原未变分支另建矩阵。原 known blocked、source、raw/Base64 和 mixed ZIP null 由同一次正常链及既有守卫覆盖。HTTP、REST、Web、Compiler、Node、DB、监测沿现有生产接线。

最小可运行材料复用 tracked `tools/hy2-udp-header-custom-proof` 的真实 typed seed、锁定构建、嵌入 SPA、Playwright 控件、真实 Push/系统回执及原 Blob 执行单元。新 runner 的差异是多行列表控件、按不同数组输入的完整 oracle、一个能区分真实顺序的失败/恢复、以及本次 VM 保全前置。保留独立 input、完整 Compile/native literals、上/下载 payload、源与二进制 SHA256、实际命令和退出。真实浏览器录下 X 的 Save、新进程同库回读和完整 Compile、一个 applied Task/运行 readback、单项 Blob 双向、同次两 Client ZIP 条目等于各自响应内 content 且直接消费第二原文件。代表正例用两个请求可区分的 standalone，并含其他原掩码和重复。只 Save Y 后核 saved Y/applied X 与历史 auth，必要 blocked、raw/Base64 和 mixed 整 ZIP=null 走同次链。网络错序对照只调换副本两项，保其他字段和 Sudoku 末位，用不变原 Blob 恢复。有限对照保原退出、请求窗口和 marker。

沿 tracked runner 的参数协议使用 `build|run INPUT EXPECTED NEW_ROOT RESOURCE`，新 schemas 为 `xui-hy2-udp-mask-chain-proof/v1`、`xui-hy2-udp-mask-chain-oracle/v1` 和 `xui-hy2-udp-mask-chain-resource/v1`。原输入字段形状复用，增加明确 `wrong_order_swap` 两个下标。预期继续三份 native literals `applied_x/zip_x/saved_y` 和完整十四字段 `compile.x/y`。只按预声明 token 解析证书路径和叶 pin。资源文件由 PM 提供，本题脚本只用严格 pin 的专用 SSH 入口。首正常 checkpoint 必须含真实 ZIP 和第二原文件消费，旧 runner 在首单 Blob 提前结束的 checkpoint 分支不满足本题。

PM 已在 Worker 派前封存独立 Garnet 输入、完整 Compile/native/ZIP literals 和二进制 payload。完整输入只给 PM 后续亲验，Worker 自行先封不同数组、端点、身份和 key。PM 审核 spec、provider 和脚本输入断言，在新 DB/key 及浏览器 profile 上自构建亲验。固定 Core 接缝和生产链分别记录。[PM 独立验收](#pm-独立验收与交付)

## Worker 启动与本任区间

Worker assigned `/work/xui/.worktrees/w15-hy2-udp-mask-chain-2228`，以 PM 推送的本冻结版本 detached，parent PM15-2228，沿原 #2228。初始 `gpt-6.1-sol/xhigh`、never/full、root 自有环境、独立持久非 fork。产品代码改动有界，首真实 Debian/systemd、浏览器、多行保存和同次 ZIP 证据需同一个 Worker 可靠串起，因此在默认 high 上升一档。启动实读本合同与适用完整正文，fresh 核请求/result/非空实际 turn/model/effort/权限/列表/cwd/HEAD、允许路径及 VM 写权，再显式首 status。

- scope 为在精确路径内交原 F06 的完整实现、公共行为回归及自建真实生产材料，完成自己独立新输入的正常 Save/重开/Compile/Push/Blob/同次 ZIP、最小对照和 source/限制证明。
- end_condition 为给 PM 首个正常集成 checkpoint、精确候选与最小复跑入口，记录真实退出和交清 VM 执行权。完整 Worker 结果满足时再用 delivered 和自然 final，未完成按原事实与区间交回。
- review_triggers 为需要修改既定范围、生产新接缝、业务删除、材料显著增长、实际运行反证、保全单写不清、unknown 或上下文失准。停受影响动作，保原请求、失败和证据给 PM。

## 精确授权路径和字段

SUP3853 授权范围固定于 `b4072c96` 对应清单，以下逐文件执行。Worker：

```text
internal/controller/export/xray_client.go
internal/controller/export/hysteria2_mask_chain_native.go
internal/controller/export/hysteria2_native.go
internal/controller/export/static_integration_test.go
tools/hy2-udp-mask-chain-proof/prepare.go
tools/hy2-udp-mask-chain-proof/run.mjs
tools/hy2-udp-mask-chain-proof/normal-native.mjs
tools/hy2-udp-mask-chain-proof/README.md
docs/pm/PM15/workers/hy2-udp-mask-chain-native.md
```

`hysteria2_native.go` 只在确需提取共用 Salamander 检查时动私有单元，原 GECKO 行为保留。本任务在 PM 冻结后交 Worker 记录本人取版、采用、实现及证明，产品唯一分支由 PM 写，Worker detached 提交。PM 与 Worker 不同时写任务正文。若需要超范围路径或删除业务，按原链先给作用、原因、影响。

PM 同唯一产品 PR 的文档范围：

```text
docs/pm/PM15/README.md
docs/pm/PM15/PLAN.md
docs/pm/PM15/REFERENCE_NOTES.md
docs/pm/PM15/workers/hy2-udp-mask-chain-native.md
docs/pm/PM15/workers/static-links.md
docs/pm/PM15/workers/xray-client-json.md
docs/pm/PM15/workers/all-clients-export.md
docs/pm/PM16/README.md
docs/pm/PM09/workers/node-health-probe.md
docs/core/STATUS.md
docs/core/ARCHITECTURE.md
docs/core/REFERENCES.md
docs/catalog/API_COMMANDS.md
docs/catalog/active_function_ownership.csv
docs/catalog/FUNCTION_CONTRACTS.md
docs/catalog/reference_manifest.yaml
```

PM16 只更新原 Clients consumer，PM09 只更新已用 exporter 的支持说明。ARCHITECTURE 限静态导出单元，STATUS 限实际能力及本题资源交清，REFERENCES 限本题真实采用。API_COMMANDS 限 C02-F55 的原静态导出语义单元。CSV/MD 只更新 F06 的 `input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract`，以及 F09/F07/F08/C02-F55/C29-F15 的 `output/test/active_worker_task/state_contract`。只写实际变化和实证。F01 与所有 provider 行只读，永久 owner、ID、kind、points 和调用边保持。Manifest 仅 `xray-core` 增本题来源小节，字段为 `document/reviewed_at/commit/latest_compared_commit/license/files/units_read/adopted/rejected/comparison/proof_boundary/code_copied`。固定 pin 保持。已用的其他面板结构取既有采用记录。

## 原件和保管

本人受限包在 assigned `.local/hy2-udp-mask-chain/`。首 status 原回执为 `startup-status-receipt.json`。原请求/结果的 SHA、实际启动核验、接缝结果和退出核对取 `checkpoint.json`。源文件对象 ID 及差异取 `reference/source-blobs.tsv` 和 `reference/diff/`。官方 ZIP、release 摘要、二进制 hash/version 在 `core/`。保全两场完整配置、脚本、预封输入/预期、stdout/stderr、原双向 marker、`seam-r2/nested-collision.pcap` 及可读摘要。文件摘要见 `SHA256SUMS`。测试凭据仅用于该隔离环境，原件留本地受限目录。两场进程已收束，r2 中用于实拨的 12 个正常 Core 进程和 1 个 tcpdump 均退出 0，预期失败的 server 另记 255，marker 已关闭。

SUP3853 将 VM23 本题唯一执行控制交 PM15-2228，SUP 持续跨任务保管。PM 于 07:06 UTC 以现有可信 host pin 核 machine/boot、systemd、两 unit enabled/inactive/MainPID=0、SSH、UDS、端口、路径、容量。历史 06:09 观察保持原边界。旧 Alder、Rowan 成功失败根及受保全原件留原处。VM22 仍未分配，NAS/154 按当前资源规则。

PM 于 07:09 UTC 在同一 VM 将九组原 canonical 原子移至 `/opt/xui-pm15-2228-custody-3853/original/`，23 个文件、目录、链接的字节摘要和元数据复核一致。原 unit 及 enable 链接在保全内，daemon-reload 后实际 not-found/inactive、PID 0。旧 run 只核顶层元数据，SSH 进程保持。仅附加本题专用公钥并已用严格 pin/key 实际读回保全 manifest。原 authorized_keys 保存于同一受限 custody，原 bytes/hash 保留。具体受限原件在本题 `continuation-3853/vm23-fresh.json`、`vm23-stage-result.json` 和本次 root 的 before/prepared。该安排是由 PM 核明并准备的 canonical 窗口。

唯一 Worker 使用本题运行根、本题 canonical 正常安装/应用和专用端口。首场 `/opt/xui-pm15-2228-worker-3853` 因 runner 把合法 SSH 200 错判为必须 409，止于 Save/Push 前。PM 接回，保原根，另封其 19 个 canonical 对象后授权原 W 在 `/opt/xui-pm15-2228-worker-3853-r3` 运行。Lichen 本机原超时和预期空数组错误保留。下一版只按固定 Core 补测试 marker 的明确 Freedom allow 及对应 Compile literal，并按原源码校正空 findings。固定 Core 同序短预检成功后才开始 r3，实际 machine/boot、保全 manifest 和新根/端口记录见本题受限包。

Worker 以 3865、3866 交回停止的 r3，PM 核 DB、Core/Agent 配置和固定 Core SHA 与原退出包相同。SUP3868 后 PM fresh 核同机同 boot、同一原 revision、原 Controller DB/key 与 Blob 摘要，按原 W 一次尾段窗口串行移交。W 以 3873 交回后，PM 核清状态并保全 Lichen 尾段停止态的九组、23 个对象，再为 Garnet 准备独立根 `/opt/xui-pm15-2228-pm-3853`。本题 r2、r3、r3-tail 与 Garnet 运行根和归档保留，原 #2226、Alder/Rowan 的现场原件沿原保管入口留存。

2026-11-06 08:17 UTC，PM 保全 Garnet 停止态九组、23 个对象，恢复原九组的 23 个文件、目录和链接及原 authorized_keys。使用原合法入口重新连接，读回原 bytes、权限、链接、machine/boot、SSH PID 332、原监听和两 unit enabled/inactive/PID 0。恢复和独立读回回执在 `continuation-3868/garnet-transition-plan-restore-original-receipt.json` 和 `garnet-transition-plan-readback-receipt.json`。VM23 执行权交回取本题最终 role-mailbox 回执；保管方案取[当前用户要求](../../../user/USER_REQUIREMENTS.md#测试资源与宿主边界)。

## 接续决定

SUP3853 的冻结和首正常集成以 3856、3868 交付上级，PM 初审提交 `1bb17315`。SUP3868 由同一 PM 接续，依据是可逐项复用 r3 的原 Push、确切原文件、退出现场和派前独立预封。区间止于本题完整交清或原 revision、写权、原件、合同或上下文的实质反证。原 Worker 在同一 turn 通过 3871、3872 回执尾段权限及重启后实时确认的边界，以 3873 交回。最终 GitHub 和 Role 终态见原 Issue 及消息箱。

## Lichen 正常链与同 revision 尾段

W15-2228 在 `d71225fa` 加入 F06 组合分派、共用 Salamander 检查和真实 SQLite 公共回归。冻结版 RED 为整 UDP 数组拒绝，修后完整数组逐值相等，Sudoku 非末位定位实际 `udp[3].type`。现有 HTTP、Controller 注入、Compiler、Node、浏览器和 F07/F08 直接消费接线。最小 [runner 入口](../../../../tools/hy2-udp-mask-chain-proof/README.md) 复用 typed seed、嵌入 SPA、SSH/CLI/systemd 与原 artifact。Worker 完整 detached 候选与 Task 为 `04c5e338e076106018c50b8b6e78224a01bc75d5`，其可执行路径与 PM 集成、独立构建的 `7374b0df` 逐字节相等。

Lichen 的首场 r2 真实 SSH 已成功，runner 误限定 409 提前停止，未发 Save/Compile/Push。另封 r3 只按原源码修正空 findings，并用 typed Freedom 为 marker 显式允许单个 loopback TCP 端口。原无显式 allow 的 Core 本地拨号 8 秒内 curl 28、marker 0；补规则同序预检双向通过。原输入、oracle 差异和失败分别保留。正常 r3 在 `600a3717` 以八行控件保存 X、同 DB/key 重开和十四字段 Compile，原 Push Task `21a9d81231e992b7144dd2487d0886ab` 的 revision `dd7bc0cbed51697aacb19b6fed9ce489` 已 applied 并获实时确认。原单 Blob 与同次 ZIP 第二原文件各双向逐字节相等，两个 ZIP 条目均等于同次响应各自 artifact。首错序副本仅换下标 2、3，curl 56 且无 marker，runner 误限 28 提前停止。原失败及隔离库初次尾部观察保持。

同一 r3 的新尾段经原 systemd 服务入口恢复，用原关闭的 Controller DB/key 逐字节副本作活动库。新 Core boot `42642:6101756` 的实进程、配置 SHA、running_config 与 generation-checked xray_online 指向同一 revision。此时真实确认是 `confirmed=false/window_invalid`，正常恢复窗口与原持续 Apply 的正向确认分开记。现场只换副本 2、3，curl 56、服务端 header mismatch、marker 0，未改原 Blob 恢复后 curl 0、marker 1、双向原 bytes 全等。Y 仅 Save，同活动库/key 新 Controller/browser 完整回读及十四字段 Compile，历史 X 仍为原 revision 和 auth，saved Y 标 unapplied。manual、Binding 禁用及恢复、raw/Base64、mixed ZIP-null 均通过，Controller、浏览器、marker、消费者、Agent/Core 退出，端口和 UDS 释放。

Worker 原件在其 assigned `.local/hy2-udp-mask-chain/lichen-r3/`、`lichen-r3-tail/` 及各原封与失败根。PM 初审 `continuation-3853/pm-first-normal-review.json`，尾段复核 `continuation-3868/pm-lichen-tail-review.json`，VM 停止和保全分别取同目录 inspect/worker archive 回执。

## PM 独立验收与交付

原 Garnet 派前封存和另封 r2 的四文件摘要分别复核。r2 只依据 `ValidateGraph` 与 Freedom renderer 更正空 findings 为 `[]`，并在两个 Compile 的 config/json 中补原默认出站 sockopt。输入、payload、native 预期及原封原件照原。两套用例的数组顺序、身份、端点、密钥和上/下载字节独立。

PM 自构建 `7374b0dfb1e648300ea36d6c79433514b059fa5f`，用真实 Controller/嵌入 SPA、全新 DB/key、三个 Controller 进程及新浏览器 profile 运行 Garnet r2。X/Y 分别回读七行/两行控件和完整十四字段 Compile。唯一 Push Task `6a38e587010170804981263b93442e35` 六阶段 applied，revision `3f37835c756a592f5a27472a0c844b62` 与连续 Core boot `44145:6141518` 在 Push、Save-only Y 后及末次原观察均确认。applied X 保历史 auth 与 revision，saved Y 用当前已保存完整源，manual、Binding、raw/Base64 和 mixed 整 ZIP-null 原资格均通过。

固定 Core 消费单原 Blob、同次 ZIP 的第二原文件及恢复时的原 Blob，三次实际 curl 0，上传、回复和每次 marker 逐字节通过。仅错序副本交换下标 0、1，config-test 0，实际 curl 56、服务端 header mismatch、约 5.1 秒内无新增 marker，原文件恢复成功。两 ZIP 条目分别等于该次响应各自 content。亲验本地根为 `garnet-r2-independent/`，命令、原输入/预期、整套请求响应、DB/key、进程退出、原归档及摘要保留，复核索引 `continuation-3868/garnet-review.json`，上级检查点 3875。

Go export 与 HTTP export 包、真实 probe consumer 定向用例、TypeScript 与嵌入 SPA 构建通过。共同事实限于这两组实际固定 Core 输入、显式叶 pin 与有限网络窗口。运行失败的同请求双 standalone 仍属固定 Core 动态匹配语义，格式资格保如实表达。唯一 PR/main、验收归档及资源控制交回的实际回执见 [Issue #2228](https://github.com/wcyws/xui/issues/2228)。
