# SOCKS5 / HTTP / WireGuard 同级 Sockopt 完整正常消费 #2105

## 冻结合同 v1

唯一 integrating `PM06-2105`，直属稳定 `SUPERVISOR`。唯一目标 [#2105](https://github.com/wcyws/xui/issues/2105)，领域 [#298](https://github.com/wcyws/xui/issues/298)、Web [#5](https://github.com/wcyws/xui/issues/5)，派前具体周期 [#1403 原公开指派](https://github.com/wcyws/xui/issues/1403#issuecomment-6245091084)。原只读 assignment `/work/xui/.local/supervisor-dialing-sockopt-20261018/assignment.md` SHA256 `3eaa67f9b63054b88716e07eaeb26a78b36da28dc3ef85c1f6a12b33ed44fae0` 与 Issue 全 body 同文。

产品起点 `3b0e26908e230323a1eb78ff36aea17d46fbdde5`，唯一产品分支 `codex/pm06-dialing-sockopt`，PM assigned `/work/xui/.worktrees/pm06-dialing-sockopt`。PM 从本冻结提交创建唯一正式 `WORKER-PM06-2105`，assigned `/work/xui/.worktrees/worker-pm06-dialing-sockopt`，新 detached 树只返回提交，不建第二分支/PR。PM 单写合同/current/catalog，Worker 只写下方产品 allowlist 与本人证据节。旧 #2103/#2101/#2099/#2097 accepted 角色与资源不恢复，未变结果按版本复用。

本届结果：三个现有拨号协议都能从同一原 OutboundSockopt selector/dialog 的全部正常控件编辑，经原 Submit → Save → 同 DB-key 新 Controller PID、全新 browser profile 实际控件回读 → 原完整十二字段 Compile，编译输出唯一原 RenderSockopt 的完整结果。必须同时补 UI consumer 和 C17-F03 renderer consumer，不能只交可保存但被编译略过的表单。PM 亲审 spec/diff/provider-consumer/随交材料，用派前不同输入和完整 literal 正常生产亲跑、独立判断，再 review/merge 唯一 PR 与收口。

## 唯一启动与适用来源

Worker 按 assigned [docs/README](../../../README.md) → [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md) → 完整适用 [DELIVERY](../../../core/DELIVERY.md) → 本新任务 route；正式创建、连接/报告/管理/自然结束/收口取 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)，Git/同步取 [GITHUB](../../../core/GITHUB.md)。先实核 capi 自有 HOME=`/home/capi`、CODEX_HOME=`/home/capi/.codex`、assigned cwd/冻结 HEAD、非空真实 thread/turn、model-effort、never/full、持久列表；在本人 `.local/dialing-sockopt/startup/` 写真实理解回执，缺项如实列出后继续，首次 `report --kind status` 给直接 PM。

PM 已亲读并核当前版本，Worker 必须亲读本题完整适用语义，不能以上级摘要替代：

- [PRODUCT](../../../core/PRODUCT.md) 产品定义/P0/高级身份/保存应用/非目标/不可违反边界；[CONFIG_FIELDS](../../../core/CONFIG_FIELDS.md) 分层/C16.1/9.2 三协议；[ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体/单一生成路径/依赖方向。
- PM06 [C16-F01](C16-F01.md)、[F02](C16-F02.md)、[F03](C16-F03.md)、[F04](C16-F04.md)、[C17-F03](C17-F03.md) 有效完整合同与 [Freedom #2103](freedom-sockopt.md) 的现 helper 消费/原证明边界。
- PM05 [WireGuard C13-F08](../../PM05/workers/c13-f08-build-wireguard-outbound-ir-939.md)、[SOCKS C13-F09](../../PM05/workers/c13-f09-build-socks-outbound-ir-942.md)、[HTTP C13-F10](../../PM05/workers/c13-f10-build-http-outbound-ir-945.md) 有效 builder 合同。
- PM17 [F22 Save](../../PM17/workers/c01-f22-save-draft.md)、[F02 Patch](../../PM17/workers/c10-f02-patch-draft.md)、[F06 Frozen](../../PM17/workers/c10-f06-frozen-compilation.md)，[API_COMMANDS F18/F20](../../../catalog/API_COMMANDS.md)；PM16 [WEB](../../PM16/WEB.md) Typed Draft common/Sockopt/Production executable、[draft-workspace-ui](../../PM16/workers/draft-workspace-ui.md) 完整消费与 sibling Sockopt、[outbound-sockopt-form](../../PM16/workers/outbound-sockopt-form.md) 完整字段/动作。
- Catalog source 与 mirror 本题 C17-F03/C29-F04/C29-F06/C16-F03 核同文后读一次；原 owner/calls/edges 不变。不要递归全部历史/旧大矩阵/旧 Role 路径或停令。

普通技术完整读 Reference 后自主择优，关键业务/未授权删除沿 PM → Supervisor。冻结与集成 checkpoint 是纠偏证据，不是申请许可；没有真实 gating 就继续。PM 默认 `gpt-6.1-sol/max`，Worker 默认 `gpt-6.1-sol/high`，均 never/full，无辅助 agent。确需升档只按 DELIVERY 在原 thread 下一自然 turn，不能用 steer 伪升档或换会话。

## 固定 Reference 与技术取舍

只读 `/work/xui/reference_projects/Xray-core` 固定 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：完整 `infra/conf/transport_sockopt.go` 的20/HE4/Build、`infra/conf/xray.go` outbound sender stream Build；`proxy/socks/client.go`、`proxy/http/client.go` 经 `app/proxyman/outbound/handler.go` 原 dialer/stream；`proxy/wireguard/client.go` 外层 UDP 的 `DialSystem(...SocketSettings)`；`proxy/blackhole/blackhole.go` 只响应/丢弃无拨号。采用同级 stream shape 与已有 typed helper，拒绝复制 Core retry、平台逻辑、外层 HE 默认对象或第二默认/校验器。

只读 `/work/xui/reference_projects/MHSanaei__3x-ui` 固定 `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/lib/xray/outbound-form-adapter.ts` 原 raw/form 完整读写，非 stream 协议仅 `{sockopt}`；`frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` 正常 open/onOk/Sockopt 分组。采用原字段和完整表单，不复制 seed、trim/normalize、Kind 合成、协议联清、面板 validator。

真实唯一链：`DraftOutboundConfig.sockopt` → `OutboundSockoptEditor` / `texts.outbounds` → 原 `editGroup/formsEditKey` → PATCH/PatchDraft/F22 Save → 同库 CompileFrozen/preview.outboundCarriers → BuildNodeIR/C13-F08/F09/F10 → C17-F03 → 原 C16-F03（F01/F02、F01 内 F04）→ 原 C02-F20 完整十二字段 HTTP Compile。当前前三段与 carrier 已完整，C17-F03 default 略过三个协议，selector/wrapper 只含 Freedom/VLESS/HY2。最小实现是同一编译分支与同一现 selector/wrapper，不引入 API/schema/typed 字段。

## 完整结果与不变量

1. 每一个 SOCKS/HTTP/WireGuard，包括旧保存值与零值，经 `advanced.RenderSockopt(input.Sockopt)` 输出 `streamSettings`，仅有 `sockopt`。不合成 `network/security/finalmask`，不修改协议 arm/settings/mux/tag/sendThrough/身份/路由。Freedom/VLESS/HY2 原消费者保持，Blackhole 不新增 stream 或 Sockopt 表单。
2. 原完整20字段与类型如下，全部实际控件可编辑/回读：

| 字段 | 原 typed/动作 |
|---|---|
| mark; tcpKeepAliveInterval; tcpKeepAliveIdle; tcpWindowClamp; tcpMaxSeg; tcpUserTimeout | int32，Keep/Set/Unset，显式0/负值保持 |
| tcpFastOpen | bool 或合法 finite JSON number；类型/精确 number token 沿原控件，原 Go float64 decoder/helper 规则 |
| tproxy; domainStrategy; dialerProxy; tcpCongestion; interface; addressPortStrategy | string，空格/空串/大小写不 trim 或默认 |
| acceptProxyProtocol; penetrate; v6only; tcpMptcp | bool，显式 false 保持 |
| happyEyeballs | Keep/Use/Unset；prioritizeIPv6 bool、tryDelayMs uint64、interleave/maxConcurrentTry uint32 各 Keep/Set/Unset |
| customSockopt | Keep/Use/Unset；每条 system/network/level/opt/value/type 六原 string，稳定 key Add `{}`/Remove，有序不清洗 |
| trustedXForwardedFor | Keep/Set/Unset，有序 string 列表，空串/空格/重复均保留 |

3. `HE absent/null` 输出 null；present-zero 只在 renderer 输出 `interleave=1/maxConcurrentTry=4`，不反写保存值。TFO 只消费原 helper 支持的 nil/bool/finite float64 number，不增加整数或下限限制。Custom/XFF nil/[] 与次序沿原 typed/helper，不过滤/去重/默认列表。leaf Unset、parent/list Keep/Use/Unset、父 Keep/Unset 暂存编辑恢复、Cancel/no-op 与当前原语义均保持。
4. 过去三个协议略过的非法 saved Sockopt 必须进入原 helper 错误：原 compiler `outbound_id`/cause，整个列表 nil、先成功后失败也无 partial。Save 仍不作业务 validator；同原表单明确合法值 → Submit/Save 恢复。HTTP 仍原500 `INTERNAL_ERROR`、request_id、无 data；默认日志不暴露私有 cause，沿同一非法 DB 原 CompileFrozen 纯读核私有码/path/validation_code 与零 FrozenCompilation，不改 API/log。
5. 仅所选 sibling sockopt 的明确差异回原 lossless 文本。未改字段/presence/token、其他协议 arm/其他 outbounds 与三文本/identity 保持。Cancel/no-op 原字节相同；Submit 含 no-op 走原 shared key 的双向失效。target/text/Node/API/pending/Save/reload/restore 隔离、两 REALITY guard、失败 Save 保 local 沿原实实现。
6. 入站 gate 仍仅 VLESS/HY2，原 download/Freedom/VLESS/HY2 consumer 保持。不显示三新增协议不存在的 transport/security Kind。清楚说明保存/编译不保证所有 socket 选项在每个平台或 UDP 隧道生效，HTTP 仍 TCP。WG `wireguard.Interface/Workers` 原中性仅存，不是 `sockopt.interface`，不映射/删除。
7. 无新 API/schema/migration/依赖/typed 字段/business validator/身份源/第二生成器；无 Core/OS socket/HE竞速/网络/VM/SSH/Push/applied 证明；无 WARP/Relay/Profile/其他协议完整安全/Transport/FinalMask 扩展或业务/fallback/历史兼容删除。

## 精确 allowlist 与单写者

Worker tracked 产品仅：

- `internal/xraymodel/compiler/outbounds.go`、`outbounds_test.go`；确需新增 `dialing_sockopt_test.go`；`freedom_sockopt_test.go` 仅调整本题已失效的三个旧负断言，保完整 Freedom 已交证明。
- `web/src/features/xray/OutboundSockoptEditor.tsx`、`outboundSockoptFields.ts`；`SockoptFields.tsx`、`sockoptFields.ts` 仅确需原纯值控件接入，保入站 gate。
- `web/tests/OutboundSockoptEditor.component.test.mjs`、`InboundSockoptEditor.component.test.mjs`、`OutboundVLESSXHTTPEditor.component.test.mjs`、`XrayPage.component.test.mjs` 仅本consumer/实际 shared controls/原key/两guard/Save失败最小证明。
- 本文件下方“Worker 实现与材料证据”节，禁止改冻结合同/PM证明节。

其余 tracked 全只读，尤其 PM05/PM17、advanced Go、API/types、XrayPage production、styles、package/lock 和治理。各自 assigned `.local/dialing-sockopt/` 的必要源码/input/oracle/result/cache 与正常 ignored build 可写；原包/固定 Reference/旧 #2103 材料只读。必要超名单路径必须先给 PM 真实依赖与最小原因，由 PM 向 Supervisor 取准确授权；不继承旧任务 allowlist。

PM 单写与产品同一 PR 的必要 current：PM06 README/PLAN/REFERENCE_NOTES、本任务/C17-F03、C16-F03 仅间接consumer证明；PM16 README/PLAN/WEB/REFERENCE_NOTES/outbound-sockopt-form/draft-workspace-ui 仅本题消费与原仅三协议/余项；STATUS 当前协调/Sockopt能力余项、ARCHITECTURE 唯一生成链本题语义。保 #1926/#2103 原独立实证、永久 ownership 与其他能力。

Catalog source/mirror C17-F03/C29-F04/C29-F06 仅 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract 八字段；C29-F06 可在 called_by_or_actor 原 Sockopt consumer 添三协议，C16-F03 仅 test 间接证明。保其余全部行/字段/calls/owners/edges，不改 active_call_edges，不新增直接 Function 边。

## 最小证明与可运行材料

Worker 承担产品实现与必要正常 production runner 材料开发，优先从只读 `/work/xui/.local/freedom-sockopt/2103/PATH_MAP.md` 取指向五份最新轻量源码 `README.md/setup.sh/prepare.go/audit.py/run.py`；只适配三目标/参数/本边界，不复制旧 DB/key/PASS 或大归档。材料放本人 `.local/dialing-sockopt/materials/`，交源码/provenance/input格式/实际命令/原结果/限制；PM 从自己 receiving module 亲跑，不在 Worker accepted 后长做缺失入口。

Worker 自己独立 authored 三目标 input 与 baseline/edited/presence 全部十二字段 literal，先核原合法前提，再保 seal 与失败原件。PM 输入/预期独立，不得根据 Worker actual 更新 oracle。runner 必须接受 caller 三目标/完整预期目录，开始 build/prepare/Compile 前复制原字节并核 hash；不产生、补全或改写 expected。

关键正常场景：原 `web/build-production.sh` 新 embedded SPA → fresh SQLite/key/原 migrations → baseline 含三个目标的旧保存 Sockopt 与零值 → 原正常 selector/dialog 三目标全部20/HE4/custom6/XFF控件编辑/Submit → 未 Save Compile 完整旧 baseline → 原 Save → 同 DB-key 新 Controller PID/全新 browser profile 全部实际 input/select/textarea 回读 → 完整十二字段 Compile 全等。精确 >2^53 uint64、TFO number/bool、有序 distinct custom/XFF、另一 present-zero HE 必须真实覆盖；再 HE 原明确 Unset、已核非法 domainStrategy Save 后 Compile 真失败、同原 form 合法恢复足够。

十二字段 `node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/warnings/validation/trace` 全部 literal 包含所有出站对象，不能只比选中 fragment。完整 typed Document 每个 Save 核对；whole SQLite sqlite_master/schema/全部表列行/BLOB 快照核纯动作/Compile/reopen零业务写；每 Save 仅目标 document/draft_version/updated_at、version+1，完整未改 Document/other Node/Client/Binding/非零 A-B/ledger/watermark/history/revision/applied/Task 保持。原 invalid-key-before-TCP/sentinel 如沿用只作 preparation 隔离，不冒健康/SSH/网络。

Go 小表覆盖三个 full/zero、原 helper 真失败与成功后失败零结果、输入/输出独立、Blackhole 等原产物保持。相关 Web 验证仅本consumer/实际 shared controls/原 key/no-op 双向失效/两 guard/失败 Save local 保持、typecheck/normal build；旧固定30表单矩阵和旧Core/VM测试不是本新 DoD。必要验证过后不无因扩大。

原件保留 startup、输入/literal/seal、source/material manifests、正常 build/prepare/Controller logs、各实际 HTTP body/status、完整 local texts/typed Documents/DB snapshots、实际控件、截图/Chromium trace、原 helper 错误、PID/profile/cleanup/result。数据库/key 是0600本地 fixture，不提交/上传/打印 key。可重建 venv/browsers/cache/tmp/prepare/profile/build 的回收归 integrating PM，必要证据定向保全，旧指定资源不可动。

## PM 派前独立预封与职责尾项

PM 已核真实非空原 turn、Sol/max、never/full、assigned clean baseline 与 cwd 过滤持久列表；理解回执在 PM `.local/dialing-sockopt/startup/receipt.md`。派前独立 Cypress/Sycamore/Willow 三协议 input 与三份完整 literal 在 PM `.local/dialing-sockopt/pm/`，不是旧 #2103 输入。HTTP 基线零值，SOCKS/WG 基线已保存非零值；SOCKS 精确 `tryDelayMs=9007199254741237` 与两条六 string custom/有序空格空串重复 XFF，HTTP explicit-zero/false/空列表与 present-zero HE，WG 两 peer/中性 Interface-Workers 与独立 sockopt.interface 保存隔离。

派前 seal `.local/dialing-sockopt/pm/seal.json` SHA256 `5cfac6ace503f502463d79fd19f7d26538f41bb9a3ca5a27e4a08cdcb10dc1c1`；文件均只读封存，seal 形成时 Worker 尚未创建。随后已从冻结 commit `571b4f75` 创建原唯一正式 Worker；下表及只读 seal 保留派前事实：

| 完整 literal | SHA256 |
|---|---|
| expected-baseline-response.json | 4b3365ff376adf9d66e24a72a69814456d354d5fe6cb4007c81754cc6d8bd814 |
| expected-edited-response.json | 2be4c97898a2d1b544b8e8dbd06308f65be0b48268770c00d3b328ffdf9001f6 |
| expected-presence-response.json | 667bd7050f5c797ce9d4b6a02504d924d0cdc55f95b99977aa456f0fb3bb925b |

独立原链合法 probe 已通过22原 migrations/真实两 Node、codec/Client/Binding/非零历史 preparation，原 CompileFrozen 完整12字段与单独旧分支 literal 全等、三目标 baseline/edited 完整原 helper literal 全等，typed full Document保持；非法 domainStrategy 原 helper真实 path/code/零结果。原配置格式、RawMessage空白/完整TLS中性值、Freedom finalRules port scalar表示在封存前按源码修正，失败与 correction 原件在 `pm/legal/`。这是派前合法前提，不是新consumer生产验收。production DB 尚不存在、key restricted、loopback port已核；最终 PM 必须用新真实 DB-key 正常生产亲跑。

Worker 全结果/材料齐全后 `report --kind delivered` 给 PM，证据是 exact commit/可运行源码/原结果/未完和资源，不以测试 PASS/草稿 PR自称产品 acceptance。PM 独占返修、最终 source/diff/spec/输入断言审查、独立 production亲验、产品 review/merge、必要 current/catalog 与 #2105/#298/#5 收口、Worker close/自然终态/资源保全回收。全部 PM-owned 尾项交清才整个目标 delivered/natural final，PM 树/唯一分支由 Supervisor 最后回收。只剩下级依赖且无独立工作时登记原事件/接续条件自然结束，不轮询或新建 checker；归档机械尾项独立不挡可执行职责。

## Worker 实现与材料证据

唯一正式 `WORKER-PM06-2105` 直属 PM06-2105，assigned 原 detached 树，无新分支/PR/辅助 agent/降档。startup 双冻结 hash、capi HOME/CODEX_HOME、真实 thread/cwd 持久列表、原 Sol/high/never/danger-full-access `turn_context` 均已实核，原件 `.local/dialing-sockopt/startup/`。原首次 turn `rateLimitExceeded/systemError` 保留为额度运行失败；恢复同 thread `01a14d1d-2a29-76b3-8922-9f8516e2cc68` / turn `01a14d29-807d-7fa1-bac2-2afa36f1d036` active/high/error=null，非项目 RED/自然完成。Task 修复 source `7783820224c13c2742ff6322ac6385d640d004d1` → 实际 `72f0e544fbd27a21ad235e48c7032d512987b42e`；current/catalog source `782092fb45ce2aee5dbfd28c8294213b5e692ade` → 实际 `9ba4b5403434d2db002724419018a29bd84237c2`，均亲读适用完整语义、原 instruction handled 回执。启动链、点名 provider/consumer、原完整 Sockopt/Draft 合同及 API F18/F20 按版本读取复用，未继承旧 accepted Role/矩阵/停令。

产品提交 `632fd376cbdd413b75796e12bb90fabd0952eac4`：C17-F03 原 Freedom `advanced.RenderSockopt` 同分支增加 SOCKS/HTTP/WireGuard；原完整 selector/wrapper 接三协议，仍仅 sibling Sockopt 与 `{sockopt}` stream。原 helper/typed/API/schema/deps/Save 不变；Blackhole 无入口/stream，入站 gate 保持，三新协议无伪造 Kind，WG 中性 Interface/Workers 保持存储且不映射，HTTP TCP/平台与 UDP 选项限制有原入口说明。Go 小表覆盖三 full/zero/present-zero、全20及精确 uint64/custom/XFF、输入输出隔离、原错误/cause/outbound_id 与先成功后失败整体 nil；只改 Freedom 测试失效的三个负断言。Web 仅加本入口三协议实际同控件/lossless/Keep-Use-Unset及一互逆基础编辑器、两原 REALITY async guard、目标/text/Node/API/pending/Save/reload/restore/失败 Save local 的短检查。

Reference 亲核固定 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 和 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：完整 Sockopt/HE/Build、outbound sender stream、SOCKS/HTTP dialer、WG UDP DialSystem SocketSettings 与 Blackhole 无拨号，面板 adapter 完整读写/modal open-onOk。采用同级仅 sockopt 与现 helper/原纯值控件；不复制 default/normalize/trim/Kind/validator/retry/平台机制。五份正常 source 仅从只读 PATH_MAP 指向 `.local/freedom-sockopt/2103/worker/materials` 复用，实际源路径/hash 在本人 `materials/source-origin.json`，未借旧 DB/key/PASS 或大归档。

可运行入口/输入格式/完整命令/准备限制在 `.local/dialing-sockopt/materials/README.md`，五份 `README.md/setup.sh/prepare.go/audit.py/run.py` 全齐，`material-final-manifest.json` 保存现 hash。runner 接 caller 三目标完整 typed Document/独立完整 oracle 目录；原输入/literal byte copy+hash 在每轮正常 build/prepare/Compile 前，精确 Python integer 比较，expected 从不写回 actual。本人独立 authorship 在 `materials/author-worker-input.py`；首次任何 Go build/Compile 前 v1 seal 原件保留于 `worker/sealed`。首次 production 前读原 BuildNodeIR/NormalizeDraft canonical `(tag,id)` 修正 authorship 顺序另封 v2（原 v1 不覆盖）；run01 baseline 全量失败于作者遗漏四条原 unreachable warning，所有原失败/HTTP/DB/trace/cleanup 保留。亲读原 ValidateGraph 后只修本人准备输入为合法无环 dependency 可达链及新 DB 路径，v3 三份 oracle 与 v2 原字节/hash 完全不变，先 seal 再 run02。无 PM 预封 input/oracle 读取，未以 actual 填补预期。

有效 input/seal：`worker/sealed-v3/input.json` SHA256 `0c7f76d8591c3aedf2746ea980fbf54e679a1e3c4f26434eda32e1e171c7ac89`；三 complete12 字段 literal baseline `1d140361cce98d00622210f4616fc9446d60312ca323683be71708c94ea2fe5e`、edited `f251aaa448e1f6e75c36cb0c92308f6df656d62a65bcbf8aa49842ef5dc581db`、presence `0850f22b624115ebefd86bb646244625b03ea4b541b9c9f8dff147958f7f4544`。所有原 seals 最后重新核 byte hash 全等，文件0444。SOCKS full/TFO number/HE >2^53/custom两条六string与空白重复XFF；HTTP zero/TFO false/HE present-zero/空数组，WG两peer/独立全字段/TFO bool与中性字段隔离；完整七出站/API/routing/stats/maps/trace/validation/warnings全部 literal 比较。

实际命令（receiving caller 须提供自己新 DB/key/free port/新 run 目录和独立三 literal；prepare.go 放其原 module 内）：

```sh
bash .local/dialing-sockopt/materials/setup.sh
PLAYWRIGHT_BROWSERS_PATH="$PWD/.local/dialing-sockopt/materials/browsers" \
 .local/dialing-sockopt/materials/venv/bin/python .local/dialing-sockopt/materials/run.py \
 --repo "$PWD" --input "$PWD/.local/dialing-sockopt/worker/sealed-v3/input.json" \
 --run "$PWD/.local/dialing-sockopt/worker/run02" --go /usr/local/go/bin/go \
 --oracle-dir "$PWD/.local/dialing-sockopt/worker/sealed-v3"
```

Worker 原结果 `worker/run02/result.json`/checks/commands：正常 `web/build-production.sh`（npm ci/TS/Vite/新embedded Controller）通过；原 migrations/新 DB-key、三个 full20/HE4/custom6/XFF 实控件 Submit、未 Save 旧 baseline、原 Save、新 Controller PID `1067729`→`1067846`/新 first→second profile 全 actual 控件回读、七次完整12字段成功 Compile 全等；HE Unset/只输出默认、原非法 domainStrategy Save 成功随后 HTTP500 INTERNAL_ERROR/request_id/无data，通过同非法 DB-key只读原 CompileFrozen 补 compiler/helper code/path/validation_code/cause/outbound_id 并证 zero_frozen=true；同原表单合法恢复后完整 presence 全等。19 pure 记录（含8次 Compile其中1次预期失败），4 Save只目标 document/version/time且每次+1；全46 schema对象/22表42行3 BLOB/whole Document/另一Node/Client-Binding/独立非零A-B/ledger/watermark/history/revision/applied/Task均保全。

必要 Go/compiler+advanced（count=1）、完整 outbound Sockopt、三目标 scoped Page、原 InboundSockopt 与 OutboundVLESSXHTTP、TS 均通过，日志 `checks/summary.json`。Page 第一次 fixture Number/LosslessNumber 不一致、两个组件在正常 npm ci 重装时读依赖失败，原日志保留，前提修正/重装完成后通过；Vite并发旧HMR端口提示与正常build现chunk advisory保留，未改依赖配置。原 rate-limit 失败/run01 literal失败不冒成功。未发现需要名单外产品依赖，无业务删除。

资源/限制：两正常 Controller 退出0、59583端口释放、sentinel零连接，`run02/cleanup.json`；run01失败进程也正常清理。DB/key实际0600仅本地 fixture，不打印/提交/上传。材料、源provenance、独立seal/input/authorship、完整HTTP/Document/DB/controls/截图/trace/logs/manifest/checks/startup及原失败为必要保全；venv/browser/cache/tmp/prepare/profile/正常ignored build为可重建资源，最终回收由 integrating PM。准备历史 applied 指针不代表本轮应用；invalid-key-before-TCP仅polling隔离，未作Core/VM/网络/SSH/Push/applied/OS setsockopt/HE性能证明。Worker产品与材料必要项已齐，无未完实现；PM独立亲审/不同caller亲跑/验收/review-merge/资源及子链收口尚归直属PM。本节为Worker证据，不自称PM验收。

## PM 独立验收与产品收口

PM 已完整亲读原 spec、固定 Reference、最终产品 diff/原 helper/typed Save/CompileFrozen/provider-consumer/shared key/两guard，以及 Worker 五份可运行源码、独立输入/literal与断言。产品 `632fd376cbdd413b75796e12bb90fabd0952eac4` → PM `55b5fe52`，Worker证据 `ffd6140f11c0807404ecf6da8e2a9c116ff33223` → PM `cc69e57f`；全部7产品文件与 Worker正常run02 manifest和PM receiving源码hash全等。API修复 `77838202` → Worker `72f0e544`、current `782092fb` → Worker `9ba4b540` 实际亲读集成均由回执/Git同文核闭合。材料 README 的旧来源错字已由原Worker修复并精确复制，README hash `ed95452fc52153b5f85a0bfd2cc8a2f9b8056ba11fac687ed7efae96505fc38d`、finalmanifest `a130f21d16d46c604dadf0273237bbd7753ce60914ab4af321ec3f81724a08ab`，四份runtime source/provenance/所有seal保持，不再重跑已通过产品矩阵。

PM 用创建Worker前封存的不同 Cypress/Sycamore/Willow input与三份完整literal，新DB/key，亲跑 receiving module 正常 `web/build-production.sh` 新embedded SPA（正常npm ci/TS/Vite/Controller）、22原migrations/两Node/codec/Client-Binding/非零历史准备，通过全部三个原正常selector/dialog的20/HE4/custom6/XFF控件Submit/原Save、同DB-key新Controller PID `1079437`→`1079611`/全新first→second Chromium profile全部实控件回读：SOCKS37/HTTP21/WG36，共94个value控件与独立完整edited值/type全等。精确HE uint64 `9007199254741237`、负小数TFO、HTTP false/explicit-zero/空列表/present-zero HE、WG两peer/中性Interface-Workers与独立sockopt.interface保存隔离均核。

七次完整十二字段Compile（整个七出站config/json、identities/maps/trace和五条原不可达warning）与派前literal逐值/类型全等：baseline/unsaved-baseline/edited-saved/edited-reopened/unsaved-edited/presence-saved/recovered-saved；HE明确Unset保持typed-null/wire-null，present-zero默认1/4仅renderer输出。非法domainStrategy同原form Submit/Save成功，随后真实HTTP500 `INTERNAL_ERROR`/request_id/无data；同一非法DB-key原CompileFrozen私有纯读返回compiler/helper code/path/validation_code/cause/outbound_id与zero Frozen，原表单明确合法值Submit/Save后完整presence恢复。四Save仅目标document/draft_version/updated_at且每次+1，完整Document只明确sockopt/HE/domain差异；19 pure动作/Compile、重开与shutdown全库零写，全46schema/22表42行3BLOB、另Node/身份Binding/独立非零A-B/ledger-watermark-history/revision/applied/Task保持。

PM亲跑Go/compiler与原完整Sockopt组件、三目标Page最小shared-key双向no-op/两REALITY guard/失败Save-local及原lifetimes通过；正常production含TS/build，原入站/XHTTP/advanced未变验证按随交版本复用，不重跑旧固定大矩阵。两正常Controller退出0、18405端口释放/sentinel零连接，DB/key均0600且不输出/提交/上传key。派前九原件/seal逐项重新核hash不变，未依actual改expected。PM正常production无失败；Worker原run01 literal合法前提遗漏失败、v1/v2 canonical/v3准备依赖修正、rate-limit/组件fixture/npm race及PM派前准备失败原件保留；亲核v3只改合法无环dependency准备输入/newDB，三份v2/v3oracle字节不变。保存/typed/wire不推Core/OS socket/HE竞速/UDP隧道实效，invalid-key-before-TCP仅准备隔离，历史applied只作保全前提。

实际可运行命令与完整独立判断在PM assigned `.local/dialing-sockopt/pm/acceptance.md`，原source review/input/seal与strict JSON/wholeDocument再核在 `pm/source-review.json`、`pm/independent-verification.json`，生产原件 `pm/run01/`（build/prepare/Controller/HTTP/typedDocument/全库快照/实控件/截图/trace/cleanup/result）。实际命令：

```sh
bash .local/dialing-sockopt/materials/setup.sh
PLAYWRIGHT_BROWSERS_PATH="$PWD/.local/dialing-sockopt/materials/browsers" \
 .local/dialing-sockopt/materials/venv/bin/python .local/dialing-sockopt/materials/run.py \
 --repo "$PWD" --input "$PWD/.local/dialing-sockopt/pm/inputs/input.json" \
 --run "$PWD/.local/dialing-sockopt/pm/run01" --go /usr/local/go/bin/go \
 --oracle-dir "$PWD/.local/dialing-sockopt/pm/oracle"
```

必要PM06/PM16/current/catalog本题语义和source-mirror与产品同唯一 [PR #2106](https://github.com/wcyws/xui/pull/2106)。PM判定产品与必要材料合格，无本题实现/证明债；保Blackhole不扩、原consumer/入站gate/身份/key/两guard、WG中性字段/HTTP TCP，不增API/schema/deps/validator或业务删除。准确review-merge、#2105/#298/#5、Worker正式close/自然终态/归档与必要资源保全回收结果继续落原Issue/消息箱和PM `.local/dialing-sockopt/`终包，未发生终态不由此推算；全部PM职责尾项交清才delivered，PM树/唯一local分支留Supervisor最后回收。

PM独立判断后原Worker delivery1740已由正式 `close` 验收为accepted，原thread精确归档complete，原失败终态保持；实际归档路径与工具原回执在PM `control/worker-close.json`。必要Worker五源/provenance/authorship、三版封存input/literal、startup/checks、正常生产HTTP/全库快照/实控件/trace/截图及失败原件229文件约29.6MB已定向保全于PM `preserved-worker/`，逐项hash/mode一致，未复制可重建venv/browser/cache/profile/prepare或完整项目/Git树。原clean detached工作树正常无force/prune回收，Git登记已核不存在；PM可重建资源回收后443份必要证据hash仍一致，DB/key0600本地fixture保留交Supervisor随PM树最后处理。PM清理首遇Go模块目录只读失败，真实原件留 `control/cleanup-attempt01-error.log`；仅本题cache补owner写权限后正常回收，结果 `control/resources-cleaned.json`，旧指定资源不动。
