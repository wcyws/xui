# HY2 有序 UDP mask 原生导出与真实消费｜#2228

## 当前区间与到界结论

唯一新 integrating PM15-2228，直属稳定 SUPERVISOR（本次任命绑定 `01a1af88-4703-7742-b3b6-24630eb5d129`）。Assigned `/work/xui/.worktrees/pm15-hy2-udp-mask-chain-2228`，唯一分支 `codex/pm15-hy2-udp-mask-chain-2228`，基线 `a8b35c401c8a3ff07619c16fd46636ad452fdeef`。原创建请求、结果、两份任命原文在 `/work/xui/.local/supervisor-hy2-udp-mask-chain-20261106/`。当前任务及完整生命周期落 [Issue #2228](https://github.com/wcyws/xui/issues/2228)。

首业务动作前实核请求、结果和实际首输入两段。附加的 `scope`、`end_condition`、`review_triggers` 逐字一致。本机 root 自有 `/root`、`/root/.codex`、当前 `gh` 认证。原生 `thread/list` 按 cwd 找到独立持久非 ephemeral 的 `01a1af94-1886-7a30-a4df-ff29dd0eca69`，本会话元数据 fork 来源为空。非空首 turn `01a1af94-18d8-7b12-8da6-e44b01fc340c` 实际 `gpt-6.1-sol/max`、`never/danger-full-access`。启动时工作树干净，HEAD 和 fresh origin/main 同基线，#2228 open，#2227 已合并，#2226 已收口。本段首 status 及运行原件入口见[下文](#原件和保管)。

本段范围是完整适用合同、真实 provider/consumer、固定及最新 Reference 对照和本人新本机 Core 实调用。结束条件是首完整冻结或首实质反证交直属 SUP。组合语义反证、合法范围缩减、关键产品取舍、新 API/schema/生成器或业务删除、单写不清、unknown、材料增长或可靠性下降提前交回。首段仅这四份 PM15 文档及本人新 `.local/hy2-udp-mask-chain/` 有写权。

**已达到首实质反证。** 现有单项校验加 Sudoku 末位判断不足以承诺同序多层 standalone 的文件可消费。先交 SUP 确定产品支持边界。下面的稳定合同、证据和实施安排供该决定使用。产品实现、正常生产链、Worker 交付和 PM 独验均待进行。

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

最后一组中，靠原 UDP 的 standalone 先读到请求。它的服务端匹配后应答并继续读，靠 QUIC 的一层收不到该请求。外层客户端等待的回复与内层给出的回复不同。只按 type、位置或每项静态类型/测长检查无法区分表中两个嵌套结果。对含 capture、随机或表达式的通用匹配重叠推导超出已有静态检查。保留两份原配置和四个真实 UDP 报文。

首次 `seam-r1` 把无效的 `be` 写成字节打包 op，且 readiness 匹配了 logger started，错误地进入请求。服务端实际启动退出 255，客户端 curl 56，原日志保留。新封的 `seam-r2` 改用固定版已有 `le64`、等待真实 Core 启动标志，并用现有标准 Salamander 支持的缺省 `packetSize` 形状替代 r1 的显式 null。r2 为新输入及新执行根，未修改 r1。r2 的 12 份配置语法测试均为 0，实际结果以上表为准。

## 稳定产品合同与真实复用链

启动取 [docs/README](../../../README.md) → [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md) → [DELIVERY](../../../core/DELIVERY.md) → [PM route](../../../routes/PM_INDEX.md) 和 PM15 current。适用 [PRODUCT](../../../core/PRODUCT.md) 正文为产品定义、Controller 交付、P0、高级配置/身份、保存/应用、两层限制、Core、TLS 映射、非目标和硬边界。另取 [CONFIG_FIELDS](../../../core/CONFIG_FIELDS.md) 的 C16.2/HY2 和 [ARCHITECTURE](../../../core/ARCHITECTURE.md) 的总体、单一生成、静态导出、依赖方向。格式和来源以 [静态共享合同](static-links.md)、[native wire 和信任](xray-client-json.md)、[多 Client ZIP](all-clients-export.md) 的完整相关正文为准。单项现行为 [GECKO](hy2-gecko-native.md)、[Sudoku](hy2-sudoku-native.md)、[UDP header-custom](hy2-udp-header-custom-native.md)，原正常证明按版复用。

1. `InboundFinalMaskLists` 的行顺序和重复通过 `finalMaskFields.ts` 的 lossless JSON 进入 `XrayPage` 本地 Submit。显式 Save 经原 REST `patchDraft`、`PatchService.PatchDraft` 与真实 SQLite DraftRepo。原 `CompileFrozen` 冻结同次 Draft/Binding/Client，再经 `BuildNodeIR`、`CompileNode`、`RenderFinalMask` 和现有 raw patch 守卫产生所选 final。有序值的权威是该 final。内层 JSON 字段保 null、缺省和数值，typed `Mask.Settings` 指针经现有保存/渲染时，未给 settings 与 null 已同样输出为 `settings:null`。若所选 final 成员经现有 patch 保留缺省，则 native 也保该缺省。
2. 同一 Controller root 注入真实 Client/Node/Binding/B/A 读者、`ReadAppliedExportSource`、`CompileFrozen` 及薄 Node/SSH 观察。applied 读 LastAppliedRevision 的 immutable Frozen，saved_draft 读一次当前已保存 CompileFrozen 并标 unapplied。F01 以 `UseNumber` 解同次 final，经 tag/stat 关联历史成员。manual 的公开地址/SNI 来自显式输入，hostname_binding 取同次 Frozen.Draft 对应 ID 的原值，公开端口都明确。认证为 final member 完整 auth，当前身份只比较。当前 Binding/B/A 和独立 runtime 已知阻断继续阻断，unknown 保真实来源诊断。
3. F09 一次 F01 → F06 → F08。当前 F06 的单项分派和 F03 标准 URI 都拒绝多 UDP。后续组合分支可直接消费这一私有 PreparedEndpoint。复用 `hysteria2Query` 的 HY2/TLS/h3 守卫、`validateSudokuSettings`、`validateUDPHeaderCustom`、原 Salamander/GECKO 值判断、`xrayClientParameters` 和 `encodeXrayClient`。保留零/单项的现有分派。新增行为仅在多 UDP 的 native 分支，使用实际 final protocol=hysteria、两处 version=2、network=hysteria。有效 TCP/QUIC/Hop 及原不支持的 TLS/其他 mask 仍沿准确字段拒绝。
4. 正常 Clients 经原两个 POST、REST 和 Blob。合法组合用原显式一 selection/整数 `local_socks_port` 1..65535。输出完整 `xui-xray-client.json`、`application/json`、UTF8 两空格和一个末 LF，唯一 127.0.0.1 SOCKS 与唯一 hysteria proxy。保同次历史 auth、公开地址/端口、TLS serverName/h3/可选叶 pin 和完整原序 UDP 数组。固定 Core 有 pin 时叶摘要命中先于 CA/SNI，无 pin 时正常 CA/SNI。成功 URI 为 null，`standard_uri_unavailable` 指向原 `finalmask.udp`；raw/Base64 仍 `unsupported_parameter`、artifact=null。
5. F07 按输入顺序逐 Client 原 F09 一次，逐 entry 保本次原 `artifact.content` 字节。各 Client 独立 source，任一缺文件整 ZIP=null 且保各自原结果。mandatory failure 保 cause 和零整体结果，optional observation 沿原 safe unknown。C22-F08 原 `productionProbeSource` 直接读 applied native artifact，缺 artifact 沿原诊断，无需改 GET、选择、调度或另造监测成功。

成员边界只覆盖原三类合法叶。标准 Salamander 的原完整 UTF8 口令最少四字节，packetSize 缺省或数值零。GECKO 用现有正整数或数字/范围串 1..2048 的判断，保原拼写。Sudoku 十字段/alias/null/uint32 保原，沿实际消费的 ASCII/custom pattern 校验。UDP header-custom 两单数组和七字段、原 17 表达、匹配长度及 uint64 原值沿既有叶，实际选中的递归 metadata 仍在其实际路径 unsupported。组合判断只用于资格，成功文件直接携带所选 final 的完整原数组。遇不支持成员全文件为空，给实际 `compiled.inbounds[i].streamSettings.finalmask.udp[j]` 下的字段路径。Sudoku 非末位精准定位该项的 `.type`，不能移动或丢掉其他项。known blocked 保原状态和原因。

已用 CSV 正常解析并对照完整 MD 镜像及直接调用边。范围为 C24-F01/F03/F04/F05/F06/F07/F08/F09、C02-F55、C29-F15 与直接来源 C01-F12、C09-F07、C10-F06、C23-F12/F01/F10、C22-F03，原消费者 C22-F08。F08 的空 calls 在 MD 显示为 `—`。实际配置/身份读链和调用不由 catalog 计数代证。现有调用方向和 ownership 可直接使用。[Catalog 导航](../../../catalog/README.md)

## 唯一结果与实施前裁决

目标仍是正常 HY2 有序组合从原 FinalMask 控件保存、同 DB/key 新 Controller/browser 完整回读、完整 Compile、一次显式 Push 成功，到 Clients 原 Blob 与两 Client 同次 ZIP 原文件的固定 Core 双向消费。一个 Worker 交完整实现、生产接线和下述最小可运行材料， integrating PM 负责独立验收、唯一产品 PR 合并/main 读回、原 Issue 与 Worker 验收归档、现场退出和保管交清。

**待 SUP 的具体产品选择。** 建议在固定版多 UDP 的 native 支持范围内允许一个 standalone，第二个在 `.udp[j].settings.mode` 给明确 unsupported。该规则会排除实证可用的双 standalone 不同请求例，须明确裁决后才能冻结。若要求保留可用的多层 standalone，先明确以何种可验证条件承诺消费并处理反例。仅承诺能生成同序配置会改变本任务用户结果。一般匹配解释器、运行子进程作生产资格判断、Core 升级和裁剪原配置均不在授权内。正常保存/应用的业务和旧单项行为沿各自原合同。

待裁决后，公共 seam 在 `TestStaticExportRealProvidersSourcesLimitsAndReadOnly` 以真实 SQLite/冻结 provider 做一条有序混合正例与精确失败路径回归。断言整个数组顺序、重复、精确原 settings、URI/null artifact、源隔离及原同次 ZIP 内层。保一条 known blocked 与 mixed ZIP null 的相关守卫，原标准/单叶测试复用。没有改动 HTTP、REST、Web、Compiler、Node、DB、监测或 exporter 以外的生产接线需求。

最小可运行材料复用 tracked `tools/hy2-udp-header-custom-proof` 的真实 typed seed、锁定构建、嵌入 SPA、Playwright 控件、真实 Push/系统回执及原 Blob 执行单元。新 runner 的差异是多行列表控件、按不同数组输入的完整 oracle、一个能区分真实顺序的失败/恢复、以及本次新资源前提。保留独立 `input`、完整 `compile` 和 native literals、上/下载 payload、原 SHA256、实际命令/退出及源/进程身份。新 root 以真实浏览器录下 X 的 Save、新进程同库回读和完整 Compile、一个 applied Task/运行 readback、单项 Blob 双向、同次两 Client ZIP 条目等于各自响应内 content 且直接消费第二原文件。只 Save Y 后核 saved Y/applied X 与历史 auth，必要 blocked、raw/Base64 和 mixed 整 ZIP=null 走同次链。网络错序对照只改变新测试副本的顺序，用不变原 Blob 恢复。负控按已裁定范围选取，保原窗口和结果。

PM 派前另用本人新输入、独立完整 Compile/native/ZIP literals 和 payload 预封。输入选择不同的 mask 次序、值、端点和两个不同 Client auth，覆盖已裁定的 standalone 边界并用不同 DB/key 和浏览器 profile。预期来自已决 source/固定 wire 与明确变量，先封后运行。PM 自建 exact 候选，先审 spec/provider/脚本输入断言，亲跑上述关键生产链与一个相关失败恢复。原老矩阵及原已验材料不重新采集。首 Core 接缝的合成输入和结果不作为该正常生产 oracle。

## 待 SUP 授权的精确路径和字段

以下为可裁定后的候选范围。本段写权仍仅 README、PLAN、REFERENCE_NOTES、本任务及本人新本地包。

Worker 候选逐文件范围：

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

`hysteria2_native.go` 只在确需提取共用 Salamander 检查时动私有单元，原 GECKO 行为保留。本任务仅在 PM 冻结并交写权后允许 Worker 记本人取版、采用、实现及证明。实际授权仍由 SUP 确认，产品唯一分支由 PM 写，Worker detached 提交。PM 与 Worker 不同时写任务正文。若需要超范围路径或删除业务，按原链先给作用、原因、影响。

PM 同唯一产品 PR 的候选文档范围：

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

当前 VM writer 未移交。稳定 SUP 保管 VM23，06:09 UTC 是 #2226 历史观测。原 Alder 九对象/140 清单、Rowan 全件、成功/失败根及全部 DB-key/input/expected/seals/trees/refs/bundles 原址保全。VM22 有历史活动服务，实际用途和 writer 待 fresh。当前证据不足以把任一机当作 cold。旧 tracked runner 的 reserve 需要无既存 canonical，不能把旧 gate 用于这两台历史现场直接启动。

后续先由 SUP 指定一台 VM 与 PM 唯一控制权，PM 实核 host pin、machine/boot ID、服务/PID、canonical/UDS、端口、磁盘和已占用路径，核保护清单和本次无冲突的新根。须有可证的独立运行或明确 canonical 处置，才能让 Worker 在唯一写窗口用真实 Debian/systemd/Agent/Core 和普通 SSH/Push。Worker 自己的运行根、唯一端口、签封证据与受限连接资料各自持有。Worker 先止并精确交清，再由 PM 接回并 fresh 核同样前置，用自己的新根与输入运行。只停本题验证过归属的进程和服务，保存原 Task/receipt、失败、DB/key 与远端 root 的本地保全，核监听和原件后交回 SUP。任何 remote unknown 保原命令和对象交单写者核验。双 VM 权限、NAS 官方 Docker 中心 UI 限定与用完回收取 [用户资源规则](../../../user/USER_REQUIREMENTS.md#测试资源与宿主边界)。

## 接续决定

本任到界依据是已实证的多层 standalone 请求重叠。下一动作归稳定 SUP，在原 #2228 裁定支持边界、精确路径及 VM 单写方案，并落实有限续任或唯一同任务交接。若保留当前 PM，建议下一段仅从裁决取版开始，到完成最终合同、派前 PM 输入预封、确认资源前置并实际启动唯一正式 Worker 或交回首个新前置反证。Worker 承接同一完整产品结果。首个正常集成 checkpoint 后再核下一段。

连续性收益是本人能把同一组对照的两个原数组、真实报文和末位规则直接映射到精确拒绝路径及派工断言，避免把语法测试、运行消费和原 Blob 验收混为一谈。可继续的依据是 request/turn、授权路径、两版 Core、原件与前后进程退出均能独立定位，失败实验和正常证据分别保全，原 Task 和资源职责清楚。若决定要求通用匹配解释、缩减/改写其他已决合法范围、需新增生产接缝、资源 writer/旧原件无法确定、出现 unknown 或无法保持上下文可靠，下一段理由失效并立即沿原链交回。到界后先等 SUP 的实际区间决定。
