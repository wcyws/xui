# 已有两 P0 入站 FinalMask / QUIC 表单 — #1900

## 结果与职责

合同 v1。用户在当前 Xray 工作区明确选择已有 VLESS/Hysteria2，编辑同级 `inbounds[].final_mask` 的 TCP/UDP 有序 mask 列表（type 与 opaque settings JSON）及现有完整 QUIC typed 参数，沿原 Submit/local → Save → 同 SQLite 新 Controller 进程、新浏览器页面实际控件回读 → Compile。settings 内部仍是原始 JSON，不交专用字段表单；编译输出不证明 mask、QUIC 或 UDP hop 的实际网络效果。

integrating `PM16-1900`，直接上级稳定 `SUPERVISOR`；唯一全新 Worker `WORKER-PM16-1900`，直接上级 `PM16-1900`。任务 [#1900](https://github.com/wcyws/xui/issues/1900)，tracking [#5](https://github.com/wcyws/xui/issues/5)。唯一产品 branch `codex/pm16-inbound-finalmask-form-1900`，产品源基线 `5d365b66b1d262237a9fd3f2285f4d6454cb8ec0`。唯一 Supervisor 指派为 `/work/xui/.local/supervisor-finalmask-form-20261007/assignment.md`，与 Issue 同文；周期见同目录 cycle.md。

PM assigned `/work/xui/.worktrees/pm16-inbound-finalmask-form-1900`；Worker assigned `/work/xui/.worktrees/worker-pm16-inbound-finalmask-form-1900`，由 PM 从含本合同的精确提交分配 detached 树，返回连续小步 commits，无第二产品分支/PR。Worker 初始 `gpt-6.1-sol/high`、never/full：provider、同类 lossless/presence UI 已成熟，冻结后是有界 consumer 与随交材料，用默认配置；实际新难点按 DELIVERY 在原会话自然新 turn 决定升档。PM 为 `gpt-6.1-sol/max`，root 自有 HOME/CODEX_HOME/原 socket/认证；不得复制 capi 认证。

首次本人/Worker真实 thread、非空 turn、config、assigned HEAD 与独立持久列表核验落 `.local/inbound-finalmask-form/` 和原 Issue 启动回执。通信只用 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；RPC 用项目 venv/root 原服务。无辅助 agent、直接消息箱 DB 或另建验证台账权限。重要事件先 attention，逐条 handle；独立验收后 accept。冻结及首次真实能力集成报告 checkpoint，无阻塞继续。只等下级时自然结束 turn。

## 启动与真实调用链

沿 [docs/README](../../../README.md) 唯一链完整 USER_REQUIREMENTS/DELIVERY → 本任务；取 PM16 README 当前本题与 WEB 的 Typed Draft workspace/Production executable。完整读 PRODUCT 的 P0、高级配置与用户身份、中心保存与节点应用、Core 扩展边界/非目标/不可违反边界；ARCHITECTURE 的总体框架、单一生成路径、依赖方向；CONFIG_FIELDS C16.2；完整 C29-F04/F07、C16-F05/F06 与保存编译适用合同。Role 创建/通信/收口取 CODEX_ROLE_WORKFLOW，Git/文档同步取 GITHUB。Worker 不读/管理/等待 Zcode，不展开旧能力证据或历史矩阵。

完整 provider 合同：[C16-F05](../../PM06/workers/C16-F05.md)、[C16-F06](../../PM06/workers/C16-F06.md)；原保存编译消费：[Draft workspace](draft-workspace-ui.md#完整消费行为)，catalog C02-F17/F18/F19/F20、C10-F02/F06、C01-F22。CSV 源与 FUNCTION_CONTRACTS 镜像已核同文。

生产链：C29-F04 `XrayPage` 当前 `texts.inbounds` → C29-F07 `InboundFinalMaskEditor` → 原 `editGroup` → 原 `patchDraft`/C02-F18/C10-F02/C01-F22 → 同库 `drafts.InboundConfig.FinalMask` → C10-F06 `CompileFrozen`/preview carrier → BuildNodeIR → 两 P0 typed inbound → CompileInbounds/C16-F06 RenderFinalMask（先 C16-F05）→ 后端 final JSON。Web 不直接调用 renderer、不拼最终 Xray JSON；所有 API、DB、validator、renderer、Core、Push 保持原合同。

必须实际读当前 `web/src/pages/XrayPage.tsx`，`features/xray/{xhttpFields.ts,InboundXMUXFields.tsx,sockoptFields.ts,InboundSockoptEditor.tsx}`，`api/types.ts` FinalMask DTO，以及只读 provider `internal/controller/drafts/{types.go,preview.go,patch.go}`、`internal/xraymodel/advanced/{finalmask.go,finalmask_render.go}` 与 compiler/inbounds.go 的相关路径。复用现整数/field 控件与 remount/pending/Node/API guard；不造泛化表单框架或第二配置源。

## 完整表单合同

1. 只明确选择 local 已有 `protocol=vless/hysteria2` 目标。id/tag/protocol/transport/security/身份只读，不新增删除复制重排入站或切协议。TCP/UDP/QUIC 对两 P0 均可编辑，不发明 transport 组合禁用矩阵。
2. `final_mask`、`quicParams`、`udpHop`、`ports`、`interval` 使用现 Keep / Use-edit / Unset：默认 Keep 不写；Use 复用原对象，absent/null 仅明确 Use 才建空对象；Unset 只删除所选键。TCP/UDP/ports.range 同样 Keep / Use-list / Unset，Use 保原列表或明确建立 []。不存在的 QUIC 不自动实例化。
3. mask 与 range 条目有稳定局部 row key；Add 仅追加空对象，不 seed type/settings/端点，Remove 仅移除所选条目。保空列表、重复、顺序；不 trim/split/dedup 或隐式排序。条目各字段使用 Keep / Set / Unset，保所有未编辑字段和 unknown 成员。
4. mask `type` 是 string，提供已知值提示但保未知原值，业务支持性由原 validator 判断。TCP：fragment/sudoku/header-custom/xmc。UDP：salamander/mkcp-legacy/header-custom/xdns/xicmp/noise/sudoku/realm。不加新版 udphop 类型。
5. mask `settings` 是可选 `*json.RawMessage`，用多行原始 JSON 控件，仅校验 JSON 表示。Set 接受任意合法 JSON 值（object/array/string/number/boolean/null），不限定 object、解释内部含义、迁移、删除 unknown 或 seed。用原 lossless parse/stringify 保精确数值 token、false/0/null/空；更改 type、对象操作或折叠不清 settings 或其他编辑。原始 JSON 指它仍为 opaque 原值，不承诺保 DB 所有空白/字节。
6. QUIC 完整 14 成员和真实 tags 如下。标量 Keep / Set / Unset，string 原样保存，bool 明确 true/false，整数只检查 JSON 十进制表示及原 Go 类型范围，不实现第二套业务校验。

| QUIC 成员 | 输入表示 |
|---|---|
| congestion | string；提示 reno/bbr/brutal/force-brutal，空/未知交原 validator |
| debug | boolean |
| bbrProfile | string；提示 conservative/standard/aggressive |
| brutalUp / brutalDown | 原样 bandwidth string，不解析单位或 trim |
| udpHop | nested typed object，见下表 |
| initStreamReceiveWindow / maxStreamReceiveWindow | 精确 uint64，0..18446744073709551615 |
| initConnectionReceiveWindow / maxConnectionReceiveWindow | 精确 uint64，同上 |
| maxIdleTimeout / keepAlivePeriod / maxIncomingStreams | 精确 signed int64，-9223372036854775808..9223372036854775807 |
| disablePathMTUDiscovery | boolean |

| UDP Hop 路径 | 输入表示 |
|---|---|
| udpHop.ports.range | 有序 `{from,to}` 对象列表；不是 range string |
| udpHop.ports.range[].from / to | 精确 uint32，0..4294967295 |
| udpHop.interval.from / to | signed int32，-2147483648..2147483647 |

7. 四 window 与三个 int64 使用 BigInt/LosslessNumber，不经过 JS Number 舍入。整数不接受小数/指数/空白或越界表示；业务 congestion/profile/bandwidth/window/timeout/interval/streams 范围继续由原 C16-F05/F06 判断，错误沿原 Compile 显示。ports 业务范围/顺序不新加规则。QUIC 分常用、UDP Hop 与折叠 tuning 组，切选项/折叠/动作不丢输入或清非当前值。
8. matching FinalMask/nested object、列表或条目坏 shape 保原 JSON，说明不能编辑，不静默修复。raw settings 可为任意 JSON，不能因它不是 object 报 shape 错。未编辑的 scalar/unknown/presence/false/0/空/原数值 token 保留；不因为打开、取消或 no-op 改 local。
9. Submit 只将所选同级 FinalMask 的明确局部差异回原 editGroup，清旧 validation/preview/Diff，无 HTTP/Save/Apply。no-op 返回原文本，仍沿父层提交失效其他旧表单。相关 local 文本、目标/Node/API、pending、任一表单 Submit（含 no-op）、Save/re-read/restore 沿原 guard 关闭旧编辑；迟到状态不能覆盖新目标。原 JSON/基础/transport/TLS/REALITY/XMUX/Sockopt/HE/history/restore/Diff 保持。
10. local 词法保真与原 typed 保存边界分开：Go struct 保存时非 pointer 标量缺省/null归零、unknown struct 成员剔除；FinalMask tcp/udp 保 null/[]，quicParams nil 为 null；settings 缺省/null经 pointer 合同归 nil，opaque 非 null 内容的未知成员及精确数字保持。renderer 省略空 TCP/UDP 和 nil QUIC；不在 Web 补原 typed 零值或承诺全部 JSON 字节保真。

## 精确写入路径

Worker 产品：

- `web/src/pages/XrayPage.tsx`。
- 新 `web/src/features/xray/InboundFinalMaskEditor.tsx`、`finalMaskFields.ts`；需要拆本题 UI 时仅 `InboundFinalMaskLists.tsx`、`InboundFinalMaskQUICFields.tsx`，不引通用机制。
- `web/src/features/xray/{xhttpFields.ts,sockoptFields.ts,InboundSockoptEditor.tsx}` 仅必要复用，原行为保持。`InboundXMUXFields.tsx` 只读复用。
- `web/src/styles.css` 仅本表单；`web/tests/{InboundFinalMaskEditor.component.test.mjs,XrayPage.component.test.mjs}`，必要时受影响原 `InboundXHTTPEditor.component.test.mjs`/`InboundSockoptEditor.component.test.mjs`。
- `web/package.json` 仅注册本测试，无 dependency/lockfile 变更。
- Worker 自己 assigned 树 `.local/inbound-finalmask-form/` 的本题输入/脚本/命令/全部成功失败/cache/ignored 材料。正常 build-production.sh 的既有 ignored 输出是运行材料，保路径，不改 provider tracked 代码。

其他代码只读。需扩路径先交 PM 直接反证；无 backend/API/schema/DB/renderer/Core/Node/SSH/Push/身份/Binding/A-B/账本业务写入，无业务/fallback/兼容删除授权。

PM 单写本任务与 PM16 README/PLAN/WEB/REFERENCE_NOTES、draft-workspace-ui 的直接 consumer；PM06 README/C16-F06 仅本 provider 消费与证明入口；STATUS/ARCHITECTURE 仅本题能力/剩余项/当前协调；catalog C29-F04/F07 精确 input/output/calls/callers/test/paths/task/responsibility/state 与现 C29-F04→F07 边消费事实，C16-F06 仅 UI 证据入口，永久 owner 与其他行不变。Worker 不修改 PM 文档/catalog；证据给 PM 集成。独立 #1871/#1872/#1856/#1821/#1840/#1842/#1882 与 STATUS 保全不接管。

## Reference 取舍

PM 已亲读固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_finalmask.go` loader、完整 Mask.Build、QuicParamsConfig/FinalMask；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整 `frontend/src/lib/xray/forms/fields/FinalMaskField.tsx`、`frontend/src/schemas/protocols/stream/finalmask.ts`（实际路径）与 `lib/xray/forms/transport/FinalMaskForm.tsx` 列表/默认/组织/QUIC 适用部分。共享 `/work/xui/reference_projects/` 只读，文件 digest 取 PM `.local/inbound-finalmask-form/reference-read.json`；Worker 自己实际读同部分。

采用列表 Add/Remove/稳定行与 QUIC 分组；拒绝新版 udphop/extra flags、JS number 四窗口、string UDP Hop、default seed、mount 迁移、换 type 清 settings、transport 隐藏矩阵、settings 内部专用结构及新依赖。现 XUI provider/JSON tags 是输入输出依据；UI 普通组织不需用户再设计。

## 随实现交付的可运行材料与 PM 亲验

Worker 必须随本结果交 `.local/inbound-finalmask-form/README.md`、独立 `run-production.mjs` 入口及必要 seed/snapshot 输入/脚本。入口从实际 repo/cwd 工作，不引用旧 Role fixture/运行树、不改 backend。README 给出精确命令、浏览器工具/版本/路径、build 前提、预备输入、真实 run 和限制。PM 在自身树复制原相对材料并先读输入/断言，再亲跑新的 `pm-run`；不得 accept 后开发遗漏证明。

入口使用现 `web/build-production.sh` 的正常 embedded SPA executable、正常生产 migrations、新 SQLite 和持久 SecretCodec key；normal polling 明示保持，不替换 app/router/provider 或关闭生产入口。可预备合法 Node/两个已有 P0 入站/Draft/Core/PM04身份及 Binding、独立 A/B/策略账本历史/applied/revision/Task sentinel；明确哪些是预备而不是网页新能力。用本题不可用 SSH key/隔离目标证明不发连接时说明前提，不冒称有真实节点应用效果。

最小完成证据：

1. 公共组件交互证明完整 TCP4/UDP8 type 提示、settings 任意 JSON/精确数字、QUIC14/nested range 的表达；Keep/Use/Unset/Add/Remove、稳定行空/重复/顺序、cancel/no-op、坏 shape/JSON 与代表整数越界/非法表示、动作/选项/折叠不清值。父 consumer 的 local/目标/Node/API/pending/任一原表单 no-op Submit 失效与 preview/Diff 清除；仅跑受影响原组件、typecheck/正常生产 build，不扩枚举或历史矩阵。
2. 正常 embedded 生产页面对 VLESS/Hysteria2 都从实际新表单改 TCP/UDP 多项（含 repeated type）、opaque settings（精确超 JS 安全整数、空/false/null/unknown）、全部 QUIC14 与多个 ports.range 端点/interval → 原 Submit → 原 Save。四 window 选至少一个合法超 JS 安全整数，timeouts/streams 用原 validator 合法代表值，不追加极端穷举。
3. 停原 Controller/浏览器，同一 SQLite/同 key 启新正常进程和全新页面，明确选两 P0、打开新表单、实际各输入控件回读（不是只截图 raw JSON/响应或原值摘要），确认全部列表/QUIC/nested 大整数。原 Compile 最终 `streamSettings.finalmask` 确实含保存的列表/settings/QUIC，其他原 transport/security/Sockopt/XMUX/身份映射保持；只声明保存与编译消费。
4. DB 全表逻辑快照/受控请求证明 cancel/no-op/Submit/Compile 零持久写，Save 只改 Draft Document/version/time，原 identity/Binding/A-B/策略账本历史/Task/revision/applied 保持，无隐式应用。原其他三组文本/入站与原字段保持；一次原 validator 真实 Compile 失败及明确修正恢复足够，不重跑 SQL500/TLS/REALITY/身份/全 SSH/VM。

每次验证完成小步 commit；首次真实集成取得时 Worker 向 PM checkpoint，无阻塞继续实现/材料。合同全部完成后 Worker report delivered（exact head、commit 顺序、真实验证/材料命令及边界）并自然 final，不长期等待。PM 独立 diff/真实 provider-consumer/材料断言/亲验后 same-PR 必要 current/catalog、能力 checkpoint、exact-head review/merge、Issue/tracking、Worker natural final→accept→精确 archive 原 cwd/root 服务列表读回，资源保全后回收干净 Worker 树。

所有新 source/run/DB/binary/bundle/成功失败/cache/ignored/raw symlink 均列完整资源清单，保原相对路径、size/digest；不漏 ignored 产物，不解包旧大归档。Worker 在交付前提供自身材料 manifest/完整保全入口，PM 收口保全自身/Worker 全树及 Git bundle。PM 全能力/必要尾项后 delivered/自然 final，assigned 树留 Supervisor 保全回收；不追加出站/Profile/settings typed 化等非紧密目标。

Zcode：本轮 fresh 四公开队列空；nested presence/lossless/真实页面链是同一内聚结果，没有准备/验收更便宜且可独立接入的冻结包，不拆 mock/fixture/文档填队列。生命周期、成果/资源尾项只落原 Issue 和本题包，不另建验证台账。

## PM 独立验收与交付

Worker 在冻结树返回连续 `c86ad900` / `88e1812e`，产品仅八个授权 Web 路径；后者给原 Basic/XHTTP/Transport 补同一 `inboundsEditKey`，使 FinalMask no-op Submit 也失效全部原会话，无业务删除。PM 集成为 `a3aff4a5` / `ec83f33f`，独立完整读 diff、原 typed InboundConfig/FinalMaskConfig、Draft patch/CompileFrozen、BuildNodeIR/C17-F02/C16-F06 和 lossless UI consumer，确认 C29-F04 直接组织 C29-F07，而 Web 不直接调用 backend renderer/HTTP Function 或构造最终 JSON。Worker 已 delivered，原 root 服务核自然 final `completed/error=null`、无在途执行；accept/精确 archive、唯一产品 PR/Issue/Git/资源终态取 [#1900](https://github.com/wcyws/xui/issues/1900)和 [#5](https://github.com/wcyws/xui/issues/5)，本节不替代真实收口回执。

PM 独立执行新 FinalMask、原 XrayPage、受影响 XHTTP/Sockopt 公共组件和 typecheck，正常 `bash web/build-production.sh` 通过；最终补共享失效 key 后重跑 XrayPage 与正常 build，产品源码与 Worker 最终 head 相同。HTTP 模拟的公共组件证明列表稳定行、全部 JSON value kind/数字 token/unknown/presence、Go integer 输入表示/边界、取消/no-op/非法 nested shape、折叠/动作保编辑及原目标/text/Node/API/pending/Save/重读/恢复相互失效，生产证明由以下本人 run 承担。

PM 完整读 `.local/inbound-finalmask-form/README.md`、`run-production.mjs`、`seed-snapshot.py`、`seed-input.json`、`form-input.json` 的真实输入和断言，再原相对路径复制材料与独立浏览器工具，于自身集成树执行 `node .local/inbound-finalmask-form/run-production.mjs pm-run`，结果 PASS，source head `ec83f33ff9171bc30452f4d31b732d6758f8887f`。入口取自身 cwd/正常 `web/xpanel-controller` 嵌入 SPA，14 个生产 migrations 创建新 SQLite；SecretCodec key 持久且两个进程相同，Chrome 两个独立 profile，正常生产 router/polling，无替换 provider/前端 HTTP 拦截/旧 Role fixture。输入预备原 Node/Draft/Core/API、原 TLS carrier 文件、GlobalClient/stat/Binding、A/B/账本历史、Task/revision/applied；原 PATCH `{}` 的 typed 规范化在观察 baseline 之前，不计新表单能力。

两 P0 均从实际 DOM 控件填全部 TCP/UDP 有序/重复 mask、opaque settings object/array/string/number/false/0/空/null/unknown 与精确大数、QUIC14、四 uint64 window（含最大值）、大 signed int64 streams、uint32 range 多行/重复和 int32 interval → 原 Submit/Save。停止首 Controller/浏览器，使用同 DB 同 key 新 Controller/新 profile/page，明确重新选两目标并读取全部实际 input/select/textarea；`actual-control-readbacks.json`、截图与 traces 记录结果，全部精确一致。原 Compile 回包与页面预览一致，按原 compiler 的 tag（不依赖 ID 排序后的数组位置）比对最终 `streamSettings.finalmask`；原 transport/security/Sockopt/XMUX/clients、其他 inbound/outbound 及身份 maps 与 baseline 相同。Compile 字段不代表 mask/QUIC/UDP Hop 运行效果。

全 14 表/columns/blob/schema 逻辑快照证明 Cancel/no-op/Submit/新控件回读/Compile/正常 shutdown 零写，四次 Save 只改 node_drafts 的 document/draft_version/updated_at；created_at、身份/stat/Binding、A/B/历史/Task/revision/applied 与所有其他表不变，其他三组 local 文本和第三 inbound 保持。新表单保存 `unsupported-proof-value` congestion 后原 Compile 真实 HTTP500 `INTERNAL_ERROR` 且无预览，当前 HTTP 层隐藏私有 domain message 的合同保持；同一表单只纠正 congestion 并 Save 后 Compile 恢复成功，失败/成功快照和回包全保留。browser mutation 仅四次原 PATCH Save 与四次原 POST Compile，没有隐式 Push/Apply。

正常 polling 保留；预备 encrypted 不可用 SSH private-key string 由原 dialer 在解析阶段报 `SSH_AUTH/no key found`，Node loopback TCP sentinel 零连接。该前提只限定没有 Node TCP，不证明 SSH 成功/应用，也不重跑旧 SQL500/TLS/REALITY/全 SSH/VM矩阵。所有本人 source/run/DB/binary/正常 ignored SPA/tool/cache/bundle 与 Worker 的成功/失败/ignored/raw symlink 原路径资源取 `.local/inbound-finalmask-form/` 和原 Issue 完整保全包；PM 自然 final 后自身 assigned 树留 Supervisor 保全回收。
