# 普通 VLESS 复用现有完整出站 FinalMask 表单 — #2107

## 结果、角色与冻结版本

唯一正式 integrating `PM16-2107` 直属稳定 `SUPERVISOR`（当前 thread `01a14d54-8012-75a3-9a34-5cfb21378f49`）；唯一正式 `WORKER-PM16-2107` 直属本 PM，没有辅助 agent。能力 [#2107](https://github.com/wcyws/xui/issues/2107)、tracking [#5](https://github.com/wcyws/xui/issues/5)、[派前公开周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6245851165)。唯一产品 branch `codex/pm16-vless-finalmask`，PM assigned `/work/xui/.worktrees/pm16-vless-finalmask`，原基线 `0a0283bfedd5551d4913fd555a58dd7a9e00e4db`。合同 v1/r2（仅纠正原 nil settings 预期）；所读精确提交及 SHA 由本题 Issue/首次取得版本回执登记，不预写未来版本。

完整上级指派为 `/work/xui/.local/supervisor-vless-finalmask-20261018/assignment.md`，SHA256 `cf5a7e8624200b3e0128620f5d1573fdaa61f3b3914f821b4c2e892f7197b559`，与 #2107 正文同字节。PM 已完整读核，首核实际 thread `01a14d5d-ec1f-73a3-a47d-048fefb15b2b`、非空 turn `01a14d5d-ed04-7600-8264-0d81af618d9d`、Sol/max、never/full、capi UID/自有 HOME `/home/capi` 与 CODEX_HOME `/home/capi/.codex`、assigned clean branch/HEAD 与独立持久列表。原件在 PM `.local/vless-finalmask/identity/{pm-startup,reference-read}.json`。这是本次独立新周期；旧 accepted Role/证据和资源不恢复。

目标是原一个 Outbound FinalMask selector/dialog/Submit 让普通 VLESS RAW/XHTTP/WS/gRPC matching 组合使用全部原 TCP/UDP/QUIC/Hop 控件，经原 Save、同 DB/key 新 Controller PID/全新 browser profile 实际全控件回读、完整十二字段 Compile。旧内部 RAW+REALITY 与 HY2 保持。PM 管实现集成、独立输入/亲验、review/merge、唯一 Worker 和必要资源收口；整个目标完成才 PM delivered/final，checkpoint 无审批等待。归档待办独立登记，PM 原树留 Supervisor。

## 启动路线和真实消费者

Worker 在 PM 先分配的 `/work/xui/.worktrees/worker-pm16-vless-finalmask` detached 于本文件已发布冻结提交，不新建第二 branch/PR。实际 `gpt-6.1-sol/high`、never/full、capi 自有环境；有界同一 UI 消费路径复用成熟 typed provider，默认配置适用。先核自己的真实 thread/非空 turn、模型/effort/approval/sandbox、环境/cwd/detached HEAD/持久列表和所读版本，再报告 status，继续实现。

沿 `docs/README.md` → 完整 `USER_REQUIREMENTS` → 完整适用 `DELIVERY` → Worker route → 本文件。首次创建/回执/管理/收口按 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 对应完整章节，Git/发布与文档取得按 [GITHUB](../../../core/GITHUB.md)。只用 `/work/xui/tools/role-mailbox/role-mailbox` 与项目 `/work/xui/.local/role-mailbox/venv/bin/python` RPC，role `WORKER-PM16-2107`、parent `PM16-2107`，唯一 DB `/work/xui/.local/role-mailbox/state.sqlite3`；不直读消息箱/全量聊天。unknown 沿原请求核查，不重复创建。

完整读本题适用 `PRODUCT.md` 的 P0/身份、Save/Compile/Push与Controller部署边界；`ARCHITECTURE.md` 总体/唯一生成链/依赖方向；`CONFIG_FIELDS.md` VLESS/FinalMask/QUIC；[Draft 工作区完整消费行为](draft-workspace-ui.md#完整消费行为)。完整复用 [原 VLESS FinalMask 合同](outbound-vless-finalmask-form.md)、[原 HY2 FinalMask 合同](outbound-hysteria-finalmask-form.md)、[普通上游来源/matching](outbound-vless-upstream-form.md)、[组合与失效合同](outbound-combination-form.md)、[当前 QUIC scalar wire](../../PM06/workers/quic-wire-compatibility.md)、PM06 C16-F05/F06/C17-F03；旧合同角色/周期和历史已交范围不成为本次派工限制。

本题唯一变动是 C29-F06 的现有消费入口。派前基线 `readOutboundFinalMaskObjects` 对每个 VLESS 无条件用 `readVLESSObjects`；本题现已按来源复用两成熟 reader，原 `readVLESSUpstreamObjects` 已覆盖普通来源及 matching shape。原 `finalMaskFields.ts`/原列表与 QUIC 纯值控件 → 原 `editGroup/formsEditKey` → Page 原 Save/typed OutboundConfig → F21/F22 Document 持久/同库 Get → `PreviewService.CompileFrozen` 同 tx 冻结 Draft/Binding/完整 GlobalClient → `BuildNodeIR`/C13-F06 深副本 → C17-F03 → C16-F05/F06 → 原完整 HTTP Compile。实际 source 直接读 `outboundHysteriaFinalMaskFields.ts`、`OutboundHysteriaFinalMaskEditor.tsx`、普通 reader/原 reader、`finalMaskFields.ts`/`InboundFinalMaskLists.tsx`/`InboundFinalMaskQUICFields.tsx`、Page 原 Save/shared key/两生成 guard，以及 `internal/controller/drafts/{types,preview,frozen_compilation}.go`、`internal/xraymodel/outbound/vless.go`、compiler/outbounds.go、advanced/finalmask{,_render}.go、HTTP drafts/compile.go；不存在的辅助文件从实际目录定位，不仿造 provider。catalog 定向核 C29-F04/F06、C13-F06、C16-F05/F06、C17-F03 适用字段及同文 MD。

## 完整冻结语义

1. **来源与 matching**：普通来源沿 `readVLESSUpstreamObjects`：`service_uuid` absent/null/空串；非空、非 string 或冲突来源不借普通分支转换。支持已有 RAW/XHTTP/WS/gRPC 与 none/TLS/REALITY 的 plain matching transport/security 对象；原 WS+REALITY 业务拒绝保持。`id` absent/null/空保原六字段表单明确恢复，FinalMask 不生成/编辑账号。旧 `readVLESSObjects` RAW+REALITY 分支行为保留，不借普通入口放开内部其他组合。具体最小分支自主择优，不新造来源校验器。
2. **唯一写点**：仅选中 `vless.final_mask`；HY2 仍仅 `hysteria2.final_mask`。原 selector/dialog/Submit，id/tag/protocol/dependency/send_through/transport-security Kind 只读，service_uuid 不新增展示/编辑。其余三份 local text、全部未选目标/其他 protocol/advanced arms、上游六字段/原内部九字段，以及独立 `vless.download_settings` 与其自己的 FinalMask 完整保持。
3. **有序 masks**：TCP `fragment/sudoku/header-custom/xmc`；UDP `salamander/mkcp-legacy/header-custom/xdns/xicmp/noise/sudoku/realm`，原 type string 控件与任意 lossless opaque JSON settings（object/array/string/number/boolean/null）。不解释 settings keys，不加 object-only/业务校验/联清/默认，不 trim、去重、排序或 seed。原 Keep/Use/Unset 容器/列表、Keep/Set/Unset 叶、稳定 Add 空行/Remove、折叠与父动作暂存、原顺序/重复/空保持。
4. **QUIC14/Hop 全部**：`congestion/debug/bbrProfile/brutalUp/brutalDown/udpHop/initStreamReceiveWindow/maxStreamReceiveWindow/initConnectionReceiveWindow/maxConnectionReceiveWindow/maxIdleTimeout/keepAlivePeriod/disablePathMTUDiscovery/maxIncomingStreams`。四 window uint64、三 timeout/stream int64；Hop 有序 `ports.range` from/to uint32、interval from/to int32。Set 只原表示/Go范围检查，业务支持/limits 错误沿原 provider。#2097 scalar ports/interval 只属输出，持久端点不改。
5. **保真分层**：Cancel/no-op 返回 exact local bytes；未改 unknown/presence/null/false/0/精确 number token 保持。local 词法与 typed Go Save 的未知字段/零值/RawMessage 及 renderer 空/nil/omitempty 分开：显式 settings null 持久为 nil *RawMessage；原 json:"settings" 无 omitempty，Save 与 renderer 都保 own `settings:null`，重开 Set 实际 textarea 为字串 `null`；unset tcp 经 typed carrier 成 null，renderer 省略。不能把 typed 规范化说成 local 丢值，也不能把完整保存/Compile 说成 Core 接受或网络效果。
6. **唯一失效与持久**：复用原 editGroup/formsEditKey，全部受影响表单相互 Submit（含 no-op）失效与两原 REALITY generation guards；text/target/Node/API/pending/Save/reload/restore 生命周期保持。Cancel/no-op/Submit 零 HTTP、零业务写；Save失败保 local，未 Save Compile 用旧保存值。无 autoSave、联动 Push、探测、poll/retry/第二 truth 或新失效源。
7. **全库保全**：pure/Compile 全 Document/schema/各表行/BLOB 零写；每 Save 仅目标 `document/draft_version/updated_at`，version +1。内部服务身份、GlobalClient/Binding、独立非零 A/B/policies/ledger/watermark/history、immutable revision/applied/Task/另一 Node/Draft 保持。保原异常及显式恢复，没有新 Go/API/backend/schema/validator/compiler/Core/网络/SSH/VM/Push/applied 能力或业务代码删除。

## 精确 allowlist 与单写者

Worker 仅写以下产品路径；普通技术原位修正自行处理：

- `web/src/features/xray/OutboundHysteriaFinalMaskEditor.tsx`
- `web/src/features/xray/outboundHysteriaFinalMaskFields.ts`
- `web/src/pages/XrayPage.tsx` 仅原文案/接线确需时
- `web/tests/OutboundHysteriaFinalMaskEditor.component.test.mjs`
- `web/tests/XrayPage.component.test.mjs`
- 必要时新 `web/tests/OutboundVLESSFinalMaskEditor.component.test.mjs`
- `web/package.json` 仅必要测试登记；不改依赖/lockfile
- 自己 assigned `.local/vless-finalmask/` 与本文件下方 **Worker 交付证据** 一节；不修改 PM 合同/current/catalog 或其他证据。

共享 `outboundVLESSUpstreamFields.ts/outboundVLESSConnectionFields.ts/outboundProxyFields.ts/outboundHysteriaFields.ts/finalMaskFields.ts/InboundFinalMaskLists.tsx/InboundFinalMaskQUICFields.tsx/xhttpFields.ts` 默认只读。确需原题缺能力才先列精确 path/consumer 缺口，由 PM 沿原链报告 Supervisor，不能自行扩大 allowlist。删除业务代码/历史 fallback 先沿上级处理；常规替换调用/文案不引入删除流程。

PM 独占本文件其余部分；PM16 README/PLAN/WEB/REFERENCE_NOTES、`workers/draft-workspace-ui.md` current，原 VLESS/HY2 FinalMask 文件仅必要 current route（原 acceptance 正文保留）；STATUS 仅当前协调/config gap；ARCHITECTURE 仅唯一生成事实。catalog CSV 与 FUNCTION_CONTRACTS 同文 **仅 C29-F04/F06 八字段** `input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract` 原位维护；其他532行、owner/points/calls/called_by 与全部 edges 不变，永久 ownership 不变。上述必要文档与产品同唯一 PR。c002、PM17 refs/trees、old-stack.bundle、原封存包/指定资源/他人树保持，不写 governance/memory/其他 owner。

## 固定 Reference 和自主选择

PM 已亲核 checkout HEAD 及 pinned commit 同字节/hash，原件在 identity/reference-read.json。Worker 直接读完整 FinalMask 控件与相关 Stream/adapter wiring，不递归旧 evidence：

- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/transport_finalmask.go`（SHA256 `2d82e2cea9e6c621933590ff27b094cfc9d01571fb5b214db9fb2600b287e335`）与 `transport_internet.go` StreamConfig/FinalMask Build（SHA256 `b2f0b2285c794cdae97b1b508eccbe604321d4ea00c05e04cda35645c0ef56d1`），checkout `/work/xui/reference_projects/Xray-core`。
- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/lib/xray/forms/fields/FinalMaskField.tsx`（SHA256 `30e1f6f6513e0e9892449815c1963a58307bc24e162774aa4d24dd152de0a920`）、`frontend/src/pages/xray/outbounds/OutboundFormModal.tsx`（SHA256 `f409cf3a5972e75a206f8a0feb74d4d273f979ffc0745b15cdd5dec622a5bb83`）与 `frontend/src/lib/xray/outbound-form-adapter.ts`（SHA256 `1b3b2f32740cad9dca9c8f9dd80aae170fd1d600fc801fa2da39677782d5a58c`），checkout `/work/xui/reference_projects/MHSanaei__3x-ui`。

采用同一出站表单/Stream 独立处理 masks/QUIC，复用本项目成熟 provider 与 lossless 控件。Reference 的 empty seed、security/Kind 自动清理、默认值和 settings Core 解释不属于本题。只借结构/事实，不复制外部实现或扩边界。

## Worker 可运行材料与 PM 派前独立输入

Worker 随交最小 `materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`、source-origin/hash、自己的准确 input 与 **派前/执行前 authored 完整十二字段 literal**（baseline/edited/presence）。允许从 `/work/xui/.local/dialing-sockopt/2105/PATH_MAP.md` 定向只读取得 `pm-origin/materials/` 这五个轻量源，或原 FinalMask 保全轻量源；据原生产 build/real migrations/repositories/secretcodec/全库 snapshot 入口最小改为本题。禁止复制旧 PASS/input/oracle/DB/key/完整树/cache/node_modules/browser profile/allhistory；不得改原件。prepare.go 从 caller XUI module 内构建，正常 `web/build-production.sh`（不 skip/typecheck），真实 embedded SPA/新SQLite/正常持久新key；不替 API/mock成 production，不用 renderer/helper/actual Compile 生成 expected。

caller input 明确：node_id/alias、other_node_id/alias、client_id/name/email、entry_uuid/stat_identity/hy2_auth、inbound_id、完整 baseline_document、db_path、secret_key_file、controller_port；`targets` 四项包含 outbound_id/tag/transport/security/full_controls/完整 edited_final_mask；`presence_target_id` 和 `presence_action:{tcp:"unset"}`；invalid_target_id/invalid_congestion。runner 自分 sentinel_port，创建不可复用新DB/key，严格 padded-base64 32 bytes、0600，free loopback端口；仅准备非零保全状态/历史applied不操作 Node。Worker 用不同姓名/id/值/端口的自选输入，不读取 PM sealed 输入/预期。不得把 key/秘密带入 Git/GitHub/报告。

命令合同：`bash <materials>/setup.sh`；`PLAYWRIGHT_BROWSERS_PATH=<materials>/browsers <materials>/venv/bin/python <materials>/run.py --repo <caller-xui> --input <caller-input.json> --run <new-run-dir> --go /usr/local/go/bin/go --oracle-dir <caller-authored-full-response-dir>`。所有源可复制到 PM 自己 `.local/vless-finalmask/materials/` 后按相同命令亲跑；其内部 import/build path 从 caller root，不能依赖旧 Worker tree。输出保完整 local text/Document/HTTP12/schema/all-table/BLOB snapshots、commands/build/controller/browser logs、全实际回读值及screenshots/traces、错误原件、停止/cleanup。旧 runner transport-specific 控件与 audit 在原源最小更换，无另建审计专项。

PM 在创建 Worker **之前**于自己的 `.local/vless-finalmask/pm/preselected/` 已独立封存 Oak XHTTP+TLS 全字段、Ash RAW+none、Beech WS+TLS、Cedar gRPC+REALITY 精简不同值；六 outbound 包含原内部 RAW+REALITY/HY2、Oak 独立 download 与自身 mask。完整 literal baseline/edited/presence 的十二成员含 `config==json`、全部 maps/warnings/validation/trace。预期从只读真实 provider 手工 author，不从 actual Compile/helper/旧 oracle 获得。SHA256：

| 派前文件 | SHA256 |
|---|---|
| input.json | `24b76176f16a06cc3fe8feca75eea5c7986992c350c27bc5dc6e01e718f1ffff` |
| baseline-response.json | `13ad0d84cf90f94dd52b239e8a6fc7c90a480fc3d2604a34f37b5d40f0a6a0e8` |
| edited-response.json | `f547279ff4e4d076fc2279fe7e8e421b7be8c02a74459a90ea12b09fceea9e84` |
| presence-response.json | `d767ee294c92c5dfccac5febf6734eadd33c0dc7fe16ac4311dc0b7f86c213fc` |

原 v1 四文件和上述 hash **保持原封存**，其中 edited-response 两个 xmc row 省略 settings 的旧预期错误。经当前 `advanced/finalmask.go` Mask.Settings 的无 omitempty tag、store Save 的原 Marshal、renderer 原 clone 与 UI own-key/stringify 全链核对，以及 PM 一次只读 typed Marshal/RenderFinalMask 小观察（非新产品 actual Compile）确认：nil Settings 在保存与 wire 均输出 `settings:null`，原 Keep→Set 控件读 `null`。修订目录 PM `.local/vless-finalmask/pm/preselected-r2/` 只给完整 edited-response 的 `/config/outbounds/0/streamSettings/finalmask/tcp/3/settings` 和 `/json/outbounds/0/streamSettings/finalmask/tcp/3/settings` 补 JSON null；input/baseline/presence 字节不变。r2 edited SHA256 `2bd8cac5c3febdfb8c3db78bc2dfb9e86fe4eef89b9ff1fd8195bb710dab3a0f`。原错误前提、独立观察及逐 pointer 修订写 r2 manifest；后续 PM 亲验只读 r2。Worker 仅取得本语义/精确合同版本，不取得 PM 私有全输入/预期；产品/Go/tag/原控件不改。

Oak 包含 uint64 `9007199254741183`/`18446744073709550977`、opaque 大整数、false/0/null/有序 duplicate ranges；wire Hop ports `42111-42113,42317,42111-42113`、interval `17-23`。settings null 的 typed/renderer own null 和实际 textarea `null` 回读单独断言。PM 最小亲验按下一节相同四目标一次完整 run，不逐 transport 重复全部45值矩阵。PM 可在同结果内自主修正自己的探针，并记录已验证前提；真实缺材料在验收前返原 Worker。

## 足以完成的最小证明与交付门槛

1. 正常 baseline 完整 Compile；原完整 XHTTP+TLS 全 TCP4/UDP8 type/settings/QUIC14/typed Hop 实际控件填写→Submit，另外 RAW+none/WS+TLS/gRPC+REALITY 仅不同精简值同入口接入；原未 Save Compile 仍完整 baseline。所有 local 改动/Cancel/no-op 零 HTTP/全库零写。
2. 原 Save 四目标→同 DB/key 新 Controller PID/全新 browser profile，全部 authored control 的实际 `inputValue` 与 action/presence/有序行逐项回读后 Cancel；完整十二字段 edited Compile 对 caller 封存预期做逐值/**严格 JSON type**比较（bool 不能当 int）、`config==json`，不只选 tag/子树/token。
3. 同表单明确 TCP Unset，未Save仍完整edited Compile；原Save→新PID/profile实际 presence/value 回读→完整presence Compile，typed null 与 renderer 省略独立核。三精简transport只需本run共同Save/reopen/Compile证据，不扩大全字段矩阵。
4. 同表单 unsupported congestion→Save→原真实 Compile `HTTP500 INTERNAL_ERROR` 且无data/artifact；同已存非法DB/key原CompileFrozen read-only零完整结果/cause可由prepare源原入口保留。明确改回合法 congestion/Save→新PID/profile恢复回读/完整presence Compile。无自动修复/新错误码。
5. 每阶段完整 Document 和 sqlite_master/alltables/allrows/BLOB 精确核对；pure/Compile/restart零业务写，四能力Save各仅目标三列+1，内部VLESS/HY2/独立download及原身份/非零A-B/watermark/history/revision/applied/Task/另一Node全部保留。普通首尾输入、HTTP产物、断言源和 key权限作为可重复来源，正常 polling与准备历史另说明。
6. 受影响最小 component：普通来源/matching gate与坏shape、缺id可恢复、内部其他组合未放开、Cancel/no-op/opaque大数字/parentpresence，原 Page 全受影响 reciprocal Submit/no-op与两REALITY guards、原Save失败保local；typecheck+正常build。复用未变已验 checks，不加Go全套/Core/网络/Push矩阵。
7. Worker 返回 exact commit、allowlist diff、自身所读版本/Reference、可运行五源及准确 inputs/full literals/正常run原件/未决项，只写下一节后 report delivered/final。PM **独立**审完整spec/diff/provider/source输入断言，集成后以派前不同PM input/full expected、新DB/key在自己树正常亲跑，再独占唯一产品PR review/merge/current-catalog同步/Worker接受归档与必要资源收口。完整目标完成才 PM delivered/final；真实缺材料不先accept再由PM替Worker补开发。

## Worker 交付证据

唯一正式 `WORKER-PM16-2107` 本人交付产品 `3c9f44644189b52f3be6212676fa7e419c120006`：产品仅两个 FinalMask 文件，普通空来源复用 `readVLESSUpstreamObjects`、其他来源保原 `readVLESSObjects` RAW+REALITY gate；HY2/原控件/Page接线与所有Go/API/backend/tag不变。原冻结 `2ad7e4ca` 保留，r2/current docs 按指令依序取版 `ba06e8cc→34a7d073`、`06816bd4→c8a81fdb`；本人完整所读合同 SHA256 `5cbe4f9ed121be542f1c2e46e59a48e45ff63232c82b1d588f05f7363ddd0685`。本人thread/非空turn/Sol-high/never-full/capi自有环境/detached列表实际核验和固定Reference文件/hash/取舍在 assigned `.local/vless-finalmask/identity/`；原服务rate失败与同thread恢复事实保持，不改变角色/账号/模型。

最小五源 `materials/{README.md,setup.sh,prepare.go,audit.py,run.py}` 及 `source-origin.json` 随交，只复用获准#2105轻量源，原件不改，未复制旧PASS/input/oracle/DB/key/tree/cache/profile。可从caller module按本节上方命令运行，真实正常 `web/build-production.sh`、原 migrations/repositories/codec/embedded Controller；prepare源在caller run中构建，无旧Worker tree依赖。本人 Pine全XHTTP+TLS、Birch RAW+none、Elm WS+TLS、Fir gRPC+REALITY 的不同输入及执行前 authored 完整baseline/edited/presence十二字段literal在 `worker/sealed-r2/`。原封存及首失败保留：首次运行的 `/validation/findings` authored null 与真实原ValidateGraph必返空数组不符，经只读源码 `ir/validate.go:238-241`、原clone定位，只修三个literal该pointer为[]，新DB/key路径/端口；不是由actual/helper生成expected，不放宽strict type比较。原author组装失败、wire事实派前修订、Page按钮探针错误/修正日志保留，不将失败前置报成功；PM封存输入/预期未读取。

本人正常 `worker/run02/result.json` 已通过：完整TCP4/UDP8 type+任意opaque settings、QUIC14/typed Hop共45实际value控件；另外三精简目标在同run原Submit/Save、同DB-key新PID/profile全部实际 authored值/action/有序行回读/Cancel和完整Compile。六次成功HTTP Compile全部十二成员逐值/严格JSON type、`config==json` 对完整caller literal相等；未Save仍baseline/edited。TCP明确Unset保存重开后typed null、renderer省略；own `settings:null` Save/renderer均保null，实际Keep→Set textarea字串 `null`。原unsupported congestion同表单Save后真实HTTP500 `INTERNAL_ERROR`/无data，原同非法DB-key只读CompileFrozen零完整结果保 `CompileOutbounds→RenderFinalMask` cause/path/validation_code；显式原合法值Save、再新PID/profile回读后完整presence Compile恢复。各层词法/typed规范化/renderer省略分别记录，不计Core/settings运行有效。

22个记录pure动作/Compile及各次restart/shutdown全库零写；四Save仅目标 `document/draft_version/updated_at`、各+1，全Document/schema/22表42行3BLOB共46schema对象逐值保全。内部VLESS/HY2、独立download与自身mask、全部其他arms/组、原身份Binding及非零独立A-B/policy/ledger/watermark/history/revision/applied/Task/另一Node保持。`checks/typecheck.log`、`finalmask-component.log`、`page-component-final.log`（31原入口互逆Submit/no-op、两REALITY guards、原Save失败保local/lifecycle）及 `run02/production-build.log` 正常通过，原Vite chunk-size提示保留。四Controller PID `1117132/1117352/1117449/1117567` 正常exit0，四全新profile已关闭，port `36495`释放、sentinel零连接；正常polling保持，invalid codec-encrypted SSH key/sentinel和准备历史/applied仅隔离/保全前提，不冒部署/SSH/network/Push/applied证明。

完整source/输入literal/hash/命令/build/Controller-browser logs/全HTTP/实际controls/Document/全DB快照/screenshots-traces/原错误/cleanup及失败入口在 assigned `.local/vless-finalmask/DELIVERY.md` 与交付 manifest/archive。无Worker未完产品或材料项；PM独立审spec/diff/源输入断言、不同派前input/full expected亲验、唯一PR集成/合并/current-catalog、Worker accept/archive/必要资源收口仍由PM处理，自然final不等于PM接受。DB/key不入Git/GitHub或交付archive；原保全/他人树不动。

## PM 独立验收与产品收口

PM16-2107 已独立完整审上级 assignment/冻结 spec、Worker 最终产品 `3c9f44644189b52f3be6212676fa7e419c120006` 与本人证据 `71fa3a25332cdce0857776dc7d0eba921e4313e0` 全 diff、当前 provider/consumer、五源完整实现及真实输入/断言；仅两允许产品文件、两最小组件文件，Go/API/backend/shared controls/Page原接线与永久owner/edges保持。PM集成产品 `473367c511993289c6b704514830c78d341b302b` 和Worker证据后使用自己的派前 Oak/Ash/Beech/Cedar input 与 r2完整literal，未取Worker oracle。六份轻量源复制到PM自己的 `.local/vless-finalmask/materials/`，当前/原出处hash均核；运行只依caller module，真实原migrations/repositories/secretcodec/正常 `web/build-production.sh`、新SQLite/key和embedded SPA。

PM `.local/vless-finalmask/pm/run01/result.json` 与 `independent-production-review.json` 已通过：XHTTP+TLS 全TCP4/UDP8 type/settings、QUIC14/Hop共45实际value控件，RAW+none/WS+TLS/gRPC+REALITY仅不同精简值，同一次原Submit/Save、新PID/全新profile全部实际值/action/有序行回读后Cancel；六次成功HTTP Compile完整十二成员、config==json及maps/warnings/validation/trace逐值/严格JSONtype对独立预封literal全等，未Save保持baseline/edited。保存own settings:null与原Keep→Set textarea字串null均核；旧v1完整edited expected在/config与/json两个xmc settings pointer确实失败，r2只补该两null，其余原四封存hash及错误前提保持，没有actual Compile倒填预期。

TCP明确Unset经Save/新PID-profile回读为typed null、renderer省略；同原表单unsupported congestion/Save产生原HTTP500 INTERNAL_ERROR、无data/artifact。同已存非法DB/key原CompileFrozen read-only零完整结果，实际cause为 `compiler.CompileOutbounds → advanced.RenderFinalMask`、`config.quicParams.congestion`、`advanced.finalmask.congestion_unsupported`；原表单合法congestion/Save后再新PID/profile全剩余控件回读及完整presence Compile恢复。没有产品返修或新错误码/自动修复。

22个pure动作/Compile及各次startup/shutdown全库零业务写；四能力Save仅目标node_drafts document/draft_version/updated_at、各+1。全部46schema对象、22表42行3BLOB/fullDocument精确核，内部VLESS/HY2、独立download及其mask、其他arms/三组、原身份Binding与独立非零A-B/policies/usage/ledger-watermarks/history/immutable revision/applied/Task/另一Node保持。PM定向FinalMask与Page31原入口互逆Submit/no-op、两REALITY guards/Save失败local及正常production typecheck/build通过。四Controller PID `1123418/1123519/1123619/1123737` 正常exit0、四fresh profiles关闭、59317释放；key严格base6432byte/0600。PM唯一准备调整是删除从未使用的预创建key，让原runner在相同预封path自建新key，输入/预期字节及业务状态不变。

正常polling保留，原加密invalid SSH key与loopback sentinel零连接只是本地隔离；准备历史/applied/非零A-B是保全前提。opaque settings的UI/typed/wire完整不声明Core接受/平台/网络/SSH/VM/Push/applied效果。Worker原findings:null预期失败及源码定向[]修订、Page探针错误和原服务限流失败全部保留，最后原thread自然completed/error=null不抹旧失败；产品/材料无未交缺项。

两产品文件及必要current/catalog C29-F04/F06八字段同[唯一产品PR #2108](https://github.com/wcyws/xui/pull/2108)，PM独占review/merge/Worker业务接受/精确归档和必要资源收口。其它532行、owner/points/calls/called_by/全部edges与MD镜像按原baseline核；旧内部/HY2任务仅当前路由，原accepted正文不动。精确PR/Git/Issue、Worker delivery/accept/archive、source/输入/预期/原件的永久入口及资源保全/回收只取#2107、role-mailbox与 `/work/xui/.local/vless-finalmask/2107/PATH_MAP.md`；PM原树留Supervisor，原封存包/c002/PM17 refs与trees/old-stack.bundle/其他owner保持。
