# 普通 VLESS 出站传输 / 安全组合切换 — #2099，冻结合同 v1

## 结果、职责与用户要求

任务 [#2099](https://github.com/wcyws/xui/issues/2099)，领域 tracking [#5](https://github.com/wcyws/xui/issues/5)，上级 [本周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6242489250)。新正式 integrating **PM16-2099** 直属稳定 **SUPERVISOR**，唯一正式 **WORKER-PM16-2099** 直属本 PM；无辅助 agent。产品唯一分支 `codex/pm16-vless-outbound-combination-2099`，PM assigned `/work/xui/.worktrees/pm16-vless-outbound-combination-2099`，产品起点 `b93349160f06aa67444c5d8e000f7788fc74051f`。Worker 在冻结提交后分配 `/work/xui/.worktrees/worker-pm16-vless-outbound-combination-2099` detached 树，不另建分支或 PR。

管理员在原 Outbound Basic 的已有普通 VLESS 目标内明确选择 transport/security，与原 tag/send_through **同一次 Submit**，再用现 matching 参数表单补齐，原 Save → 同 DB/key 新 Controller PID / 新 browser profile 实际控件回读 → 原完整十二字段 Compile。未改侧、普通远端认证、内部身份及失败后的显式恢复闭合。PM 独立读完整 spec/diff/provider-consumer/随交 source 与断言，用派工前不同合法输入/literal oracle 亲跑；同一产品 PR 的必要 current/catalog、review/merge、Worker 责任及必要资源交清后才交付。

只用最短路径补普通组合操作，默认 PM `gpt-6.1-sol/max`、Worker `gpt-6.1-sol/high`：既有 provider、Reference 和有界 UI 行为明确，不需要升档。capi 自有 HOME/CODEX_HOME、never/full；原自动推进/无人值守授权保持。共用职责、模型、生命周期、通信和删除确认只取 current，不复制为本题新规则。原指派全文及精确授权唯一来源 `/work/xui/.local/supervisor-vless-outbound-combination-20261018/assignment.md`，SHA256 `428b3cb7017e5fae4b7a7951d4a6d0c956e0c90b446f26c9e8cc0ebf91a8a56e`，本题只读。#2081–#2097 已交代码/证明按未变版本复用，不恢复 accepted Role，不接管独立文档/Relay/历史资源。

## 启动与完整适用 spec

从本人 assigned `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → 完整适用 `docs/core/DELIVERY.md` → 本任务 route；PM16 README 当前本题与 PLAN。下列完整本题语义必须实际阅读，任务摘要不代替 spec：

- PRODUCT：产品定义、Controller 运行与交付裁决、P0、高级配置与用户身份、中心保存与节点应用、两层流量与限制/清零保全、中转入口身份与内部凭据、TLS allowInsecure/pinned 映射、非目标、不可违反的产品边界。
- ARCHITECTURE：总体框架、代码组织的“Xray 配置有单一生成路径”、依赖方向；CONFIG_FIELDS：传输与安全分层、VLESS Outbound、下载聚合现约束。WEB：完整 Typed Draft workspace、Production executable。
- catalog 源 `docs/catalog/active_function_ownership.csv` 与镜像 `docs/catalog/FUNCTION_CONTRACTS.md`：C29-F04/F06 完整本题共同 Basic、普通来源/匹配表单/保存编译/失效语义；C13-F06/F12、C14-F03、C15-F02、C17-F03 输入/输出/错误与直接约束。源镜像先比较，等同字段读一次；C29-F04 已核只有 Paths/Worker task 两格滞后，本 PR 同步，不改变其他字段/calls/edges/owner。
- `workers/outbound-basic-form.md` 的完整表单行为、`workers/inbound-combination-form.md` 的完整组合行为、`workers/outbound-vless-upstream-form.md` 的六字段/选择与真实来源合同；`workers/draft-workspace-ui.md` 的完整消费行为。旧任务中的会话、暂停、备份/模型与验收流水不当本轮指令。
- PM05 `workers/vless-upstream-draft.md`：冻结输入输出/错误/真实 provider-consumer；PM06 `workers/xhttp-download-settings.md`：Typed 与唯一编译链、正常表单和父 XHTTP 限制。旧字段/Core 网络证据不重做。

通信完整读取 WORKFLOW 的连接、回执与报告；PM 管理者操作、分配/创建/启动、收口对应章节。消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`，项目 Python `/work/xui/.local/role-mailbox/venv/bin/python`；本人 role 如上、PM parent SUPERVISOR、Worker parent PM16-2099。首次实核本人非空 thread/turn、actual config/never-full、自有环境、assigned detached/branch/HEAD、持久列表、合同版本和原消息箱，保存实质启动回执及未核项并 report status。checkpoint 是纠偏证据，无 gating 就继续。

## 完整行为合同

1. **原入口、普通来源。** 在原 OutboundBasicEditor 的目标/打开/Cancel/Submit 内增普通 VLESS 两轴分组，无第二目标 selector、不换 protocol。其余六类 Basic 和原 tag Keep/Set（无 Unset）、send_through Keep/Set/Unset 原 string/空白/presence 语义保持。id/protocol/dependency 只读；内部 service_uuid 不新增显示/编辑/生成/Client 入口。只有 `protocol=vless`、普通 `vless` 对象及两组支持 Kind 可编辑：raw/xhttp/ws/grpc 与 none/tls/reality。`service_uuid` absent/null/空字符串按原空来源；非空内部/双来源/非字符串不转换。id absent/null/空仍可在既有六字段表单明确修复，组合动作不生成/更改 id 或 service_uuid。
2. **只判断本组合形状。** transport/security 必须普通对象，Kind 必须已有支持值。非对象/缺 Kind/不支持值仅组合不可编辑，原共同 Basic 保原可用性及原文本，不补默认、不修 shape。组合读取不要求当前 matching arm 已完好；已知 arm null/坏形状可以通过真实类别改变明确替换，最终未改则原样留给现表单/后端，不扩大业务 validator。
3. **比较最终选择。** 两个选择相对打开值最终比较；一侧最终未变完全不动，包括切出去再切回原值，不建 stash/恢复真值。真正改变 transport 仅更新该组 Kind，移除 Raw/XHTTP/WS/GRPC/Hysteria 已知 arms，建立所选唯一空 `{}` matching arm。真正改变 security 仅更新该组 Kind，移除 TLS/Reality 已知 arms；tls/reality 建唯一空 `{}`，none 无 active arm。该组 unknown 成员保留；未改侧/所有协议参数、其他 arm、presence 和精确数值 token 保持。
4. **明确提示与纠正。** Submit 前仅显示实际改变类别的旧→新、旧该类别参数将清除、需现匹配表单补齐、尚未保存；不显示私钥/证书/原敏感参数，不增加审批。仅本次实际改变组合且最终为 WS+REALITY 时禁 Submit，提示具体不兼容原因并保两个选择供管理员明确纠正，不自动改另一侧或降为 none。既有 WS+REALITY 未改时不新阻断原共同字段提交。空 TLS/REALITY 由现表单显式补齐，不自动生成账户、key、指纹、ShortID、SpiderX 或证书。
5. **聚合与高级值保全。** `vless.download_settings` 不在父 transport/security 组内，切换时不删除或重写。FinalMask/sockopt/XMUX/Mux/Profile/raw patch/其他协议 arm、未改成员/对象顺序/精确 number token、其他三个文本和所有身份保持；局部有差异沿原 lossless stringify 可改变排版。保留配置不兼容仍由原 backend 真失败，不自动清理或放宽验证。已有 DownloadSettings 要求父 matching XHTTP 且非 stream-one；原 Basic 提示其保留及原约束，离开 XHTTP 后如实说明可返回 XHTTP，用**现下载表单明确 Unset**，再切换，或由原 JSON 明确修改。保留不等于任意组合可编译。
6. **单次 local 写与原失效。** 打开/选择/Cancel 零 local 写；原 Submit 一次返回共同字段和最终实际组合差异，全部无差异返回原文本逐字。沿原 editGroup/formsEditKey，不新增 state 真值或失效框架；相关新旧 Submit 含 no-op 双向失效、两 REALITY 生成 guard、text/目标/Node/API/pending/Save/重读/恢复隔离保持。原 Save 失败保 local；未 Save Compile 仍原已保存值。成功/失败 Compile 都纯读，错误无完整产物；Save 仅目标 Draft document/version/updated_at 且 version+1，created/applied/其他 Draft、Binding/GlobalClient、普通认证/内部凭据、非零独立 A-B 账本历史、Task/revision/其他表与 schema 保全。
7. **三个边界。** local 未改 token/presence 保真、原 typed DB unknown/null/零值规范化、原 renderer 省略/方向过滤分开。原 canonical 排序、routing tag/identities/trace/fingerprint 随明确 tag/组合差异合法派生；按 stable ID/tag 对齐完整产物。Submit 不保存，Save 不应用，Compile 不证明所有 Core 取值/网络合法；本题无 VM/SSH/QUIC 网络/Push/applied 声明。已知 arm 配置替换不是删除业务代码授权；无业务/fallback/兼容代码删除、新 backend/provider/API/types/schema/migration/dependency、Copy/Relay/Profile/全协议转换。

## 实读真实 provider-consumer 与 Reference

`XrayPage.texts.outbounds → OutboundBasicEditor/outboundBasicFields（必要局部 helper）→ editGroup/formsEditKey → 原 Save/PATCH typed Document → PatchService/F22 Save → 同 DB/key GET/CompileFrozen → preview.buildInput 原 VLESS carrier → BuildNodeIR → C13-F06/C13-F12 → C17-F03/C17-F01 → 完整十二字段 HTTP config/json/maps/trace`。现普通 source reader `outboundVLESSUpstreamFields.ts`、typed `outbound/vless.go`、`outbound/outbound.go`、`outbound/xhttp_download.go`、`compiler/outbounds.go/xhttp_download.go` 与原 Draft/HTTP/store 必须直接读。保内部 RAW+REALITY/canonical UUID/source/level gates，不照读者摘要声称已读；普通读取与组合读取必要 matching-arm 条件不同，不重构旧 readers。

固定只读 Reference：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_internet.go` 完整 TransportProtocol.Build/StreamConfig.Build；REALITY 只 RAW/XHTTP/gRPC。3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` 安全/网络选择和 matching 表单，`outbound-form-helpers.ts` applyNetworkChange/newStreamSlice。采用明确分层选择与未改安全组保留；不采用 fallback none、运行默认参数/chrome、高级值清理、额外协议、最终 wire 重建。XUI #1955 原 helper/组件最终选择比较语义可复用，不改入站或造共享框架。PM 实读/hash/取舍在本人 `.local/outbound-combination-form/read-evidence.json` 及 REFERENCE_NOTES；Worker 保存本人实读证据。

## 精确单写路径

Worker 产品仅：

- `web/src/features/xray/OutboundBasicEditor.tsx`、`outboundBasicFields.ts`；确需新增 `outboundCombinationFields.ts` 只分本题局部逻辑。
- `web/src/pages/XrayPage.tsx` 仅必要原接线/失效，`web/src/styles.css` 仅必要本分组样式。
- `web/tests/OutboundBasicEditor.component.test.mjs`；`web/tests/XrayPage.component.test.mjs` 仅本次受影响证明。
- 本任务 **Worker 本人证据**节；本题正文、PM 证据及其他 docs/catalog 不写。
- 自己 assigned `.local/outbound-combination-form/` 必要五源/source、本人独立 fixture/原始输入输出/运行配置、实际结果和临时 cache；正常原 ignored build。其他树和 Supervisor 包只读，不复制旧全树/Gitadmin/完整 ignored 包；不得读取 PM 本人预封输入/oracle/key。

其他 editors/helpers、Go/API/types/schema/migrations/dependencies/lockfiles/package scripts 均只读。所有 required runner/source 必须由原未验收 Worker 随交，不以缺材料先 accept 再让 PM 开发。PM 单写授权 PM16 README/PLAN/WEB/REFERENCE_NOTES/本页正文，旧 outbound-basic/upstream/draft-workspace 只改本 consumer/Kind只读表述与剩余边界、旧验收不动；STATUS 只当前协调/配置编辑行/本题剩余，ARCHITECTURE 只唯一生成链本题事实。catalog C29-F04/F06 **仅** input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract 与对应镜像；C29-F04 Paths 补源已有 rawTransportFields.ts/RawTransportFields.tsx、Worker task 更新本题时同步。calls/callers/active_call_edges/永久 owner/points/其他行不改。必要 current 与产品同一 PR，不预写 merge/accept/archive。

## Worker 最小随交材料与 PM 独立亲验

复用现正常生产 runner 的 build/真实准备/同库重开/全表快照方法，只适配本题实际控件操作与断言。当前存在的只读源入口 `/work/xui/.local/vless-xhttp-form/2091/PATH_MAP.md` → `materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`；下载操作可定向读 `/work/xui/.local/xhttp-download-settings/2095/PATH_MAP.md` → `pm/materials/` 同五源。旧原路径已回收，按其映射解析，不称旧 worktree 仍存在。只取所需源码/方法，不复制旧 input/DB/key/结果、旧包或全部矩阵。

Worker 交本人 `.local/outbound-combination-form/materials/` 中少量可运行源、清楚 README/命令/前提与 source hash，推荐五源如上；参数化 `--repo --input --run --go`，Go prepare 物理路径在 assigned module，正常 `web/build-production.sh` 不 skip。caller supplied 新 SQLite、严格持久 32-byte Base64 key/port，新 run 不覆盖旧失败。输入沿原准备 keys（role、两 Node IDs/alias、GlobalClient/entry credential/stat、inbound ID/tag/listen/port、Core/version/APIAddress、preserved_internal_*、db_path/secret_key_file/controller_port/default_outbound_id）与一个 targets item；target 支持 outbound_id/outbound_tag/edited_tag/send_through/edited_send_through、fields 六连接、原 transport/security/sockopt/final_mask/xmux/mux/download_settings、edited_xhttp_fields/edited_grpc_fields/edited_tls_fields/edited_reality_fields。输入是明确既有目标准备，不通过手写 textarea/DB 代替本题切换和补齐。

PM 派 Worker 前已独立预选 **Maple** 输入，封存于本人 `.local/outbound-combination-form/pm/{preselected-input.json,preselected-oracle.json,preselection-hashes.json}`；完整四阶段十二字段 literal 与失败 path/code 在创建前封存，Worker 不读或复用。Worker 自选不同合法名称/数值/参数 fixture，runner 同一参数合同支持 PM 的新输入。独立期望不调用本题新 UI helper 或从实际最终 JSON 反推。

最小正常生产路径：

1. 正常 embedded Controller/当前 migrations/新 DB-key，真实准备一个已有普通 VLESS/XHTTP+none 和一层合法 download；保内部 VLESS、真实 GlobalClient/Enabled Binding、另一 Node/Draft、非零独立 A/B/水位贡献/history、原 Task/revision/applied。normal polling 保持；沿原加密 invalid SSH key 在 TCP 前失败和零连接 sentinel 隔离。准备不冒 Bootstrap/外部 Node 应用。
2. 原 Basic 实际选择 gRPC+TLS，并同时明确 tag/send_through；现 gRPC/TLS 表单补少量本次明确参数。未 Save Compile 完整等于 baseline；原 Save 后下载对象仍完整保留，原 Compile 真实失败（`outbound.download_parent_transport_invalid` / `vless.download_settings` 的原 cause/path；HTTP 可只公开 generic INTERNAL_ERROR，无完整 data），没有产品静默修复。
3. 原 Basic 仅返回 XHTTP，整 TLS 不动；原 XHTTP 表单补明确 Host/Path/Mode，现下载表单明确 Unset。原 Save 后完整 Compile 成功；同 DB/key 新 Controller PID/新 browser profile，实际 Basic Kind/共同字段、matching XHTTP/TLS 控件和下载缺席回读。返回动作不声称恢复已清旧 XHTTP 参数，是现表单重新明确补齐。
4. 再原 Basic 仅 transport 改 gRPC，整 TLS/协议/高级组保持，现 gRPC 表单补齐；未 Save Compile 仍上阶段完整保存值；原 Save/完整 Compile 成功。再仅 security 改 REALITY，整 gRPC 保持，现 REALITY 表单明确客户端参数；Save 后同 DB/key 再新 Controller/browser，实际 Kind/gRPC/REALITY 控件回读，完整 Compile 成功。两个不同 transport、TLS/REALITY 与单侧变化由此覆盖，无逐字段旧矩阵。
5. 全文 typed Document 的仅允许差异：目标明确 tag/send_through、实际改变两组 Kind/已知 arms 与现补齐字段，以及第3步明确 download Unset；其他对象/fields/order/三组/身份保持。每个 Compile 核十二个字段及完整 config/json/三 identities maps/warnings/validation/trace；按原 sorting/明确tag/reference合法派生，其他业务内容不变，纯读零写。每 Save 全 schema/每表所有行/BLOB 比较，只目标 document/version/time 且+1；所有纯打开/选择/取消/no-op/Submit/GET/Compile/回读/正常启停全表零写。留实际 input/HTTP response/local text/Document、actual-control-readbacks、全库快照/断言、build/process/cleanup/失败原件与限制。

组件仅证明明确核心行为：四 transport/三 security 单 arm、取消/最终原值 no-op、单侧保真/unknown/numeric token/DownloadSettings、高级与普通参数保持，普通 id absent/null/空可转换、内部/双来源/坏组隔离而原共同 Basic 可用，同 Submit 两字段、WS+REALITY 明确纠正/未改不阻断、原 shared key/no-op/两 guard、原 Save 失败保 local。只跑受影响 Basic/Page、typecheck/正常 build 及上述生产链；旧未改字段/网络证明复用，不加新故障矩阵/实验框架。HTTP 组件模拟与真实生产证明分列。

PM 本人审完整 spec/diff/实际 provider/consumer 和随交每份 source/实际输入/断言后，在本人 assigned 用预封新输入亲跑。例如五源 setup 后：

```sh
PLAYWRIGHT_BROWSERS_PATH="$PWD/.local/outbound-combination-form/materials/browsers" \
  .local/outbound-combination-form/materials/venv/bin/python \
  .local/outbound-combination-form/materials/run.py --repo "$PWD" \
  --input "$PWD/.local/outbound-combination-form/pm/preselected-input.json" \
  --run "$PWD/.local/outbound-combination-form/pm/run-01" --go /usr/local/go/bin/go
```

输入/schema的普通适配由未验收 Worker原位完成；PM自己的独立观察探针误差由本人更正并保原封存/原因，不从运行结果重写 expected。证据满足即收口，不等 Supervisor 终验或新 Reviewer。

## 交付与唯一保全入口

PM 实质启动回执 `.local/outbound-combination-form/startup-receipt.json` 已保存；actual turn/config/env/assigned Git/同一服务持久列表和原 assignment/#2099全文相等已亲核，缺项在原回执准确记录。Worker 首次回执与精确创建结果落本题 Issue/README入口，不拿排队或 active 当完成。

本题全部成果/原始输入输出/必要资源唯一解析入口是 PM assigned `.local/outbound-combination-form/PATH_MAP.md`。Worker 在交付包列原source/input/results/必要资源，PM 按原映射保留一次，回收前核原自然终态、无队列写入、clean树及已集成提交；旧源path只能通过原任务映射只读。不可再生原输入输出/DB-key等必要资源保留本地权限，公开证据不含秘密；normal ignored build/cache/browser profile 可重建，不打完整树包。PM tree/本地唯一 branch 留 Supervisor。

Worker 完整实现及必要材料交清后 delivered/简短 natural final；PM 完成独立验收、产品与必要 current/catalog 同 PR review/merge、原 Issue/#5 更新，实际 Worker close/原对象归档及必要资源交回后，整个目标才 delivered/自然 final。业务 accepted 与机械 archive 分别取证；已交清职责后仅原工具 archive pending 准确登记，不阻有权推进，不重启 accepted Role。无获准未完成产品债。

## Worker 本人证据

唯一 WORKER-PM16-2099 本人在 assigned detached 树实现原 Outbound Basic 普通 VLESS 两轴，与 tag/send_through 同 Submit；仅最终真正改变的类别替换已知 arms，unknown/未改组/ordinary id/internal service_uuid/DownloadSettings 与高级组保留。坏 matching arm 不额外限制组合资格；实际改变最终 WS+REALITY 才禁 Submit。沿原 editGroup/formsEditKey，无新接线或失效机制；下载说明明确 Save 保留 typed 值、Compile 才报告不兼容。

本人启动原 HEAD `ffefc7e9b7ab420b45a9cbcf6a719d3655a12822`、冻结 v1 SHA256 `721ed52a32d19c08937c4a8eb7b4c95fe2f424fde7669bd51ceec64124178009` 与原 assignment SHA 已核；actual thread/turn、capi 自有 HOME/CODEX_HOME、Sol/high/never-full、同服务持久列表见本人 `.local/outbound-combination-form/startup-receipt.json`。PM 纯 docs `6d5022202025202d4272183ff6eaabe2c6e074e4` fetch/cherry-pick 到本人 detached `ee50ed1630f64860faa9e81da6af510127a7fca8`，本题 current 实读后 handled 回执；没有扩大 Worker 写权。完整适用 spec、直接 provider/consumer、源镜像比较和固定 Reference 本人实读版本/hash/取舍见 `read-evidence.json`。采用分层明确选择、最终值比较与未改安全保留；不采用面板自动降级 none、默认参数/chrome、整 stream/wire 重建或高级值联清。

受影响 Basic、完整 Page、定向组合 Page 与 typecheck 通过。组件 HTTP 模拟核四 transport/三 security、Cancel/最终原值/no-op、坏组/内部隔离与普通缺 id、单侧/unknown/精确数值 token/下载保全、共同字段同 Submit、WS+REALITY 纠正；30 个原入口与组合 Submit/no-op 双向失效、两 REALITY guard、Save 失败保 local、text/pending/重读/恢复/Node/API 生命周期通过。准确命令/原日志及测试环境一次 build npm-ci 重装期间组件启动失败、随后原位重跑成功均保留于 `validation.json` 和原日志。

本人独立 Rowan/Larch fixture，未读取 PM 预封 Maple input/oracle/key。最终 `worker-input-05.json` / 新 `worker-db-05.sqlite3` / 新持久 key，正常 `web/build-production.sh` 无 skip 的 embedded SPA → 原 Basic gRPC+TLS/tag/send_through → 现 matching 表单 → 未 Save Compile 完整旧值 → Save 保下载/原 Compile 500 无 data → 仅返回 XHTTP/保 TLS、现表单补齐及现下载明确 Unset → Save/新 PID-profile 实际 Basic/XHTTP/TLS/下载缺席回读 → 仅 transport gRPC/保 TLS → 仅 security REALITY/保 gRPC → Save/再新 PID-profile 实际 Basic/gRPC/REALITY 回读闭合。原 read-only CompileFrozen cause 实核 `outbound.download_parent_transport_invalid` / `vless.download_settings`，没有产品静默修复。

最终 `run-05/`：8 次成功完整十二字段 config/json/三 identities maps/warnings/validation/trace 与四个运行前封存 literal 全等，1 次真实失败；23 个纯动作及启动/关闭跨度全 schema/每表每行/BLOB 零写。5 次 Save（含准备已有 ordinary 的一次）仅目标 Document/version/updated_at，version 每次 +1，全文 Document 仅合同允许差异；46 schema objects、22 表、42 行、3 BLOB 及独立非零 A/B/贡献水位历史、GlobalClient/Binding/internal、另一 Node/Draft、Task/revision/applied 保全。Controller PID `948052/948156/948268` 和三 browser profiles，全部 exit 0，端口已释放，正常 polling 的 invalid-key-before-TCP sentinel 零连接。

全部 required 五源在本人 `.local/outbound-combination-form/materials/{README.md,setup.sh,prepare.go,audit.py,run.py}`，支持合同 `--repo --input --run --go` 与不同新输入。最终五源稳定 hash 见 `run-05/material-manifest.json`；`validation.json`、`final-package.md`、`manifest.json` 列本人全部 inputs/outputs/DB-key/source、确切命令与限制，失败原件保留。只定向取旧现存 PATH_MAP 指向的五源方法，没有复制旧 inputs/DB/key/结果/包；实际资源路径交 PM 维护唯一 PATH_MAP。

证明只到原 UI/Save/同库新 Controller-browser 控件/完整 Compile：普通 fixture 通过原 textarea 仅在切换前建立；历史计量/applied/Task 为明确准备，正常 polling 隔离，不证明 Bootstrap、所有 Core 取值或 VM/网络/Push/应用。没有业务/fallback/兼容代码删除或 Go/API/types/schema/migrations/deps/lockfiles/scripts 修改。桌面侧栏不可见，已用同服务持久列表实核；PM 独立审查/亲跑、产品 review-merge 与生命周期收口由 PM 按原职责继续，此节不声称其验收完成。

## PM 独立验收与交付

PM16-2099 本人完整读适用 spec/实际 provider-consumer/固定 Reference，亲审完整最终产品 diff、两 affected 组件和五份 required source/输入/每份断言及原失败材料。最终 Worker `42c89c4821f9f737fa0c954615fbd56dae8f6a75` 已集成为 `b16fba34daf29a426248e380a18d6ab980b0ef26`；四 Web 文件与 Worker 最终 run-05 的 source hash 全等，没有后端或其他 editor 修改。Task/body/current/catalog 单写边界已核，精确八字段源镜像差异检查通过。

派工前独立 Maple input SHA256 `4f2446ccebe1005b3a86ab26a07c05c7e1f6852500a35d4f549c1d0f7fe8867d`、完整四阶段 literal oracle SHA256 `92552b0bbd5a3b9dc9c1e79862a4acf34fec2b2e86ddc8481002623d8cc255c9` 全程不变；没有读取产品输出反推期望。Worker Rowan/Larch 与 PM 值不同，PM gRPC 八字段/TLS六字段/REALITY五字段与原XHTTP三字段由 caller 参数通过原控件真实操作。本人 assigned `.local/outbound-combination-form/pm/run-01/` 正常 build/新DB/新持久key生产亲跑通过：原Basic gRPC+TLS和tag/send_through同Submit，现表单补齐，未Save完整Compile旧值；Save聚合download完整保留且真实HTTP500无data，原只读cause准确 `outbound.download_parent_transport_invalid` / `vless.download_settings`；仅返回XHTTP保TLS，现XHTTP补齐/现下载明确Unset后成功；再仅transport gRPC保TLS、仅security REALITY保整gRPC。

同DB/key三个Controller PID `953725/953830/953928`、三个新browser profiles，全实际Basic Kind/共同值、XHTTP/TLS/下载缺席及gRPC/REALITY控件回读通过，8次成功完整十二字段回应逐个等于派前PM四literal，含config/json/三identities maps/warnings/精确validation/trace。明确tag改变导致原canonical排序/trace指针合法变化；普通认证id/level、内部凭据/入口stat及全部其他内容保留。23个正常纯动作和启停跨度全表零写，PM另对25对原snapshot亲自比较；全46schema objects/22表42行3BLOB及非零独立A-B/watermarks/history、GlobalClient/Binding/internal、另一Node/Draft、Task/revision/applied保持。4次能力Save及1次原准备Save仅目标Document/version/updated_at且每次+1；全文Document、每表每行/BLOB允许差异已独立审核。

本人独立Basic组件、定向组合Page（30旧入口Submit/no-op双向失效/两REALITY guard）、完整Page、typecheck和正常production build全部exit0；HTTP模拟与生产证据分列。命令/原日志、preselection哈希、最终five-source/hash与binary、HTTP/local/Document/actual-control-readbacks、全库快照及只读独立核对在唯一PATH_MAP所指 `pm/{prerun-review.json,component-validation.json,independent-review.py,independent-proof.json,run-01/}`。本人cause观察脚本首次把含启动日志文件当纯JSON发生解析错误，按原JSON行/Context key-value更正，原件与错误说明保留于 `probe-corrections.md`，原input/oracle不改、未对失败观察冒PASS，不重跑已成功未变链。

产品及所有必要current/catalog在唯一[PR2100](https://github.com/wcyws/xui/pull/2100)，本轮代码/合同独立审查符合最小边界，无未完产品或required材料债；exact-head review/merge和Worker业务close/原archive结果只取原Issue/#5/消息箱的实际记录，本节记录独立产品判断，不预写未来终态。全部Worker必要765原文件（含失败、输入/输出/DB-key/metadata）已按hash精确保留一次，五源复用PM已审同一份、无第二拷贝；唯一入口 `.local/outbound-combination-form/PATH_MAP.md`，每文件原→现与排除可重建cache/profile/venv/build理由在其所指manifest。Worker原树的真实close/回收与保全后当前路径只取PATH_MAP及原工具记录；回收依据为已集成产品/材料、无执行用途及clean树。PM原树/本地branch留Supervisor。

证明止于普通UI/Save/同库新Controller-browser控件/完整Compile，原textarea仅切换前建立已有ordinary fixture，真实迁移/repositories与非零history/applied为明确准备；normal polling的invalid-key-before-TCP sentinel零连接，三个Controller正常exit0/端口59391已释放。无Bootstrap、所有Core取值/VM/网络/Push/applied声明，不扩旧字段矩阵、内部Relay或其他owner。
