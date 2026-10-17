# 普通 VLESS XHTTP/gRPC 客户端 REALITY 五字段表单 #2089

合同 v1，2026-10-17。唯一 integrating `PM16-2089` 直属 `SUPERVISOR`；唯一正式 `WORKER-PM16-2089` 直属 PM。任务 [#2089](https://github.com/wcyws/xui/issues/2089)，领域 [#5](https://github.com/wcyws/xui/issues/5)，能力源 [#1403](https://github.com/wcyws/xui/issues/1403)，[首派前周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6231220127)。唯一能力指派为 `/work/xui/.local/supervisor-vless-reality-form-20261017/assignment.md`，用户原文见同目录 `user-direction.md`，随本 PR 无损保存一次并登记 archive 索引。

PM assigned `/work/xui/.worktrees/pm16-vless-reality-form-2089`，唯一产品 branch `codex/pm16-vless-reality-form-2089`，产品基线 `d135bafa1e8b26989e141fe8357a41adc0b24d11`。Worker assigned `/work/xui/.worktrees/worker-pm16-vless-reality-form-2089`，从包含本合同的冻结提交分配 detached 树，返回提交，由 PM 串行集成；不建第二产品分支/PR。精确冻结提交、原生创建/首核和取版回执保存在原 Issue/消息箱及 PM assigned `.local/vless-reality-form/pm/`。

## 可验收结果与用户摘要

一个结果：正常 Xray 页已有普通 VLESS 的 XHTTP+REALITY 和 gRPC+REALITY 共同消费五客户端安全字段；真实控件→原 Submit/local→Save→正常退出→同 DB/key 新 Controller、新 browser 全部实际控件回读→原完整 Compile。PM 负责独立亲验/review/merge、必要领域/current/catalog 同 PR 与 Worker/资源收口，整个目标完成才 delivered。Supervisor 不实现、不产品终验/合并或越级 Worker。

最短路径，普通技术实读 Reference 自主择优；不加默认、探测、理论业务校验、通用 editor/schema/失效框架、重试或第二状态源。不删业务/fallback/兼容流程；如确需删除，先向 PM 说明作用/原因/影响沿原链裁决。capi 自有 HOME/CODEX_HOME/认证、never/full；无辅助 agent。PM `gpt-6.1-sol/max`；Worker 初始 `gpt-6.1-sol/high`，已有 provider/helper 与有界 consumer 明确，采用 current 默认。额度沿原 thread/原配置 push，不替代或无限重试，新显式停令优先。checkpoint 供纠偏，无实际 gating 自动继续。

RAW 五客户端字段已有 #1936；#2081 provider/Core、#2083 六连接、#2085 WS5/gRPC8、#2087 TLS13 与已验 Reviewer 比较按未变版本复用。普通上游 id、入口 GlobalClient、内部 service_uuid 彼此独立。旧内部 RAW+REALITY gate/canonical UUID、身份与 WS+REALITY 拒绝保持。RAW/XHTTP 传输字段/DownloadSettings、Kind 或组合切换、完整 Relay/Copy 仍原 owner 后继；不缩减总需求，无获准未完成债，不重跑旧 Core/VM/Push/网络矩阵。

## 启动与完整适用来源

从 assigned cwd 按 [docs/README 唯一启动链](../../../README.md)完整读 USER_REQUIREMENTS、DELIVERY，再以本合同为 Worker route；PM 按 PM_INDEX/PM16 README current。不得以本摘要代替 spec/实际源码。适用正文：

- PRODUCT：产品定义、P0、高级配置与用户身份、中心保存与节点应用、中转入口身份与内部凭据、非目标、不可违反边界；CONFIG_FIELDS：传输安全分层及 9.2 VLESS；ARCHITECTURE：总体框架、单一生成路径、依赖方向。
- catalog 按其 README 导航读取 C29-F04/F06 完整本结果与原 local/保存/失效语义，C13-F06/F12、C15-F02/F04、C17-F03；CSV/MD 同文只读一次。旧流水按需，不展开其他 PM。
- PM16 `workers/draft-workspace-ui.md` 的原保存/读取/错误及普通 consumer；`outbound-vless-upstream-form.md` 普通来源/六连接；`outbound-vless-connection-form.md` 真实输入输出与完整交互状态（其旧 RAW 范围和历史验收不改）；PM06 `workers/C15-F04.md`、PM05 `workers/vless-upstream-draft.md` 的适用合同。
- WORKFLOW 按连接/回执报告/管理者/创建/收口动作读取；提交发布收口取 GITHUB。指派/消息箱不产生第二套产品合同。

## 输入、输出、保留行为

1. 唯一输入是当前 `texts.outbounds`。用户明确选择已有 `protocol=vless`、普通 `vless` 对象，复用 #2083 普通 reader。`service_uuid` absent/null/空串沿原空来源；非空内部/双来源/非 string 不转换。普通 `id` absent/null/空仍可沿原六字段明确恢复，不加认证必填 gate。`transport.Kind` 仅 xhttp/grpc 且 matching XHTTP/GRPC 普通对象存在；`security.Kind=reality` 且 Reality 普通对象。身份/实际 Kind 只读；不 seed/补 shape、切组合、选择 Client 或生成凭据。旧 RAW reader/入口保持。
2. 仅五个原 string 键：`outbounds[].vless.security.Reality.{Fingerprint,ServerName,PublicKey,ShortID,SpiderX}`。SideOutbound 原非空输出 `realitySettings.{fingerprint,serverName,publicKey,shortId,spiderX}`。ShortID 是单 string，服务端 ShortIDs 是列表；不加生成/配对按钮、password/ML-DSA 或别名，不在 Web 生成最终 JSON。
3. 默认 Keep 不写；Set 只写明确原 string；Unset 只删目标键。空串/空白原样，不 trim、默认 chrome 或斜杠、不检查 Core 运行值或静默修复。Cancel/no-op 返回原文逐字不变；未改 unknown/presence/null/empty/false/0、精确数字 token 与对象数组顺序保留。相关坏 JSON/shape 保 local 并禁本编辑；不扫描修复无关 arm。
4. 服务端 `Target/ServerNames/PrivateKey/ShortIDs` 只保留、不编辑/新增显示，原 renderer 按 SideOutbound 过滤；其他 carrier、协议/身份、TLS、FinalMask/Sockopt/XMUX/Mux、其他对象和另三组保持。PublicKey/ShortID 是明确原 string，不调用入站生成 API。现原 JSON/Compile 的显式查看不变。
5. 复用 `editGroup/formsEditKey`；受影响全部新旧 Submit 含 no-op 双向失效，保两 REALITY 生成 guard。text/target/Node/API/pending/Save/重读/恢复及失败保 local 沿原机制，不新建失效机制。Submit 零 HTTP/持久，Save 才持久，未保存 Compile 仍读已保存值；Compile 成败纯读，显式 Push 才应用。
6. local 词法保真、typed DB 规范化/unknown 剔除/string 零值、renderer omitempty 与 Core 网络含义分列。typed 保存可把 absent/null string 归零，空值不自动回填；编译成功不证明公钥/指纹或 carrier 网络生效。原六字段空 encryption 可 Submit/Save，原 Compile 真失败且无完整产物，只有用户显式修复才恢复，不新增 Web validator 或错误码。

## 真实 provider/consumer 与 Reference

`C29-F06 新控件 → C29-F04 texts.outbounds/editGroup/formsEditKey → 原 PATCH typed Document/PatchService/F22 → 同 DB/key Get → CompileFrozen 同次冻结 Draft/Binding/Client → preview 原 VLESS carrier → BuildNodeIR/C13-F06/F12 → C17-F03/原 C15-F04 SideOutbound → 原完整十二字段 Compile 回应/config/json/maps/trace`。表单无 HTTP/DB/Compile/Push，provider 已存在不等于 consumer 完成。

执行者实际读 `XrayPage.tsx`、`outboundVLESSUpstreamFields.ts`、`outboundVLESSConnectionFields.ts`、`xhttpFields.ts` 与现 TLS editor/helper 的复用 seam；后端只读 `drafts/{types,preview,patch,frozen_compilation}.go`、`store/drafts/save.go`、`outbound/vless.go`、`security/{security,reality,validation}.go`、`compiler/outbounds.go` 及真实调用。PM 已核普通来源 reader 不要求 id 非空、旧 RAW reader 独立；五字段定义和原 renderer 可直接复用，无 backend 改动需要。

固定 Reference：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go` REALITYConfig/Build，3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/security/reality.tsx`。共享 checkout 只读，可 git show。采用明确五客户端控件/单 shortId；拒绝默认、whole-wire 重建、password/ML-DSA 与额外 runtime 校验。PM/Worker 各自实读取舍；现 XUI 原五 string/SideOutbound 是本题合同，不照搬 Reference 全量能力。

## 精确单写允许路径

Worker 产品需要才改：

- `web/src/features/xray/OutboundVLESSRealityEditor.tsx`、`outboundVLESSRealityFields.ts`（新）；
- `web/src/features/xray/outboundVLESSConnectionFields.ts` 仅必要五字段定义复用、旧 RAW reader 行为不改；
- `web/src/features/xray/outboundVLESSUpstreamFields.ts`、`xhttpFields.ts`、`InboundXMUXFields.tsx` 仅必要现 helper/控件；
- `web/src/pages/XrayPage.tsx`、`web/src/styles.css` 仅本表单；
- `web/tests/OutboundVLESSRealityEditor.component.test.mjs`（新）、`XrayPage.component.test.mjs`；旧 Connection/Upstream 两组件测试仅实际受影响才改。

无 Go/backend/API/types/package/lockfile 或旧内部 editor 改动。确需跨路径给 PM 实际反证与必要性；普通同目录命名由 PM 原位明确。Worker 不写 tracked 文档，提供交付材料由 PM 单写本合同及领域/current/catalog。PM 精确文档 allowlist 取唯一 assignment，不委托共享文件单写权。

运行 source/input/oracle/DB/key/log/cache 只在各自 assigned `.local/vless-reality-form/`，另允许正常 ignored build outputs。只读复用 `/work/xui/.local/vless-tls-form/2087/PATH_MAP.md` 指向的最小五源（README/setup/prepare/audit/run），新输入/DB/key/run 适配本题并位于本 Go module。禁止复制旧结果冒证、备份全树/依赖/Git、改旧原件或输出/提交秘密。本人证明进程完成关闭，必要原始成功/失败证据保留。c002/PM17 refs-bundles/旧 Relay/#2056 树/共享 Reference/根保全，不动独立文档 Supervisor 或 accepted Role。

## Worker 随交材料与 PM 独立关键路径

Worker 随实现交可运行五源/准确命令/前提/输入/断言/原始响应及结果与限制。两条普通 XHTTP+REALITY、gRPC+REALITY 在同一次正常 production `web/build-production.sh` embedded SPA/Controller/生产 migrations/新 SQLite-key 运行：

1. 原 JSON Save 建立已有普通 targets；两 carrier 五实际控件 Keep/Cancel/no-op、Set→原 Submit（零 HTTP/DB）；未 Save 完整 Compile 等于 baseline。
2. 原 Save 保存两目标五值，完整 Compile 逐项符合完整 literal oracle；正常退出后同 DB/key 新 Controller PID、新 browser/profile 打开全部实际 action/value 控件回读（不以 JSON/假 UI 代替）。重新完整 Compile 与保存值一致。
3. 经原六连接控件把一个目标 encryption 显式置空，原 Save 后完整 Compile 真 HTTP500/原 envelope/零完整产物与零 DB 写；同原控件明确恢复后完整结果恢复。五 REALITY 成员及另一 carrier 保持，不建错误矩阵。
4. 用现快照入口发现实际 schema/全表/列/行/BLOB。纯读/Cancel/no-op/Submit/Compile/两次启动退出零写；Save 仅目标 Draft document/version/time 原规则 +1，Document 允许差量仅本题明确原 JSON 建立/五字段/一次 encryption 空及修复。全部其他配置、服务端 Reality、身份/Binding、独立非零 A-B/水位贡献历史、其他 Draft/applied/revision/Task 保持。normal polling 不关闭，明确真实准备前提，不伪造健康 Node。
5. 定向新五字段组件 + 受影响原入口/所有新旧 Submit 含 no-op 双向失效/两 REALITY guard 与原 Save 错误/失效 seam；typecheck/正常 production build 足够。未改 backend/#2081 Core/#1936 renderer 按版本复用，不跑旧网络矩阵。

PM 在 Worker 结果前独立选 Redwood XHTTP 与 Cedar gRPC 两目标，输入和完整输出 literal oracle 封存于本人 assigned `.local/vless-reality-form/pm/`（Worker 不读/运行）。五字段均明确 Set，一个 target 的 SpiderX 明确空串，另一个保原空白字符串，验证 renderer omitempty 与原值；baseline 与保存值不同，保服务端四成员和完整 transport/高级流。精确 input/oracle SHA 与封存来源落 PM 证据。Worker 使用不同独立输入。

PM 亲读完整相关 spec、diff、真实 provider、五份 source 和实际输入/断言，再以自己的新 DB/key/input/full literal oracle 亲跑上述关键路径，不导入产品/Worker oracle 生成期望，不以 PASS 文本代替判断。材料不足交原未 accepted Worker 补；不自建长期探针/验证专项。最低必要 Keep/Set/Unset/空值/presence 保全由定向组件加真实主链覆盖，不扩错误穷举。

## 报告与自然收口

消息箱 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`；本人/上级标识见首段。Worker 首核真实 env/来源/持久非空 turn/model-effort/权限/列表/cwd/detached/HEAD/允许路径/fresh GitHub/消息后报 status，首次真实集成报 checkpoint；完成实现、材料、本人资源关闭后 delivered 并自然 final，PM 再独立验收/merge/accept/精确归档/必要干净树回收。PM 自身树/分支和必要原件留 Supervisor。

仅缺必要下级结果且无独立工作时，持久登记原 Role/thread、具体依赖、解除条件与接续动作后自然结束，由重要事件续跑；归档 pending 独立待办不阻塞已交清职责后的推进。整个目标及 PM 必要收口完成才向 SUPERVISOR delivered。关键业务/未授权删除/跨目标或 ownership 冲突沿 Worker→PM→SUPERVISOR。

## PM 独立审查与生产亲验

Worker 返回 `a0affffc8f5e583a2335230309ba43fb5d79c6bd`，PM 串行集成为 `a1ff8fdd`。产品仅新增 Reality editor/helper/组件测试并接入原 XrayPage 与其定向测试，共五个允许 Web 文件；无 backend/API/types/依赖或旧 RAW helper 修改。PM 独立阅读完整相关合同、固定 Reference、全部产品 diff、原普通来源/五字段/lossless helper、保存/冻结编译与 SideOutbound 调用，以及五份实际运行源和输入/断言。采用原五 string 定义、普通 reader、XHTTPField、editGroup/formsEditKey；未发现产品或合同缺口。

派工前本人独立封存 Redwood XHTTP/Cedar gRPC 双目标及完整 literal oracle：input SHA256 `6f00aac4f4a9fd1c9896c9703611e0f69371fbe040f43b31e2afa12e80e74b39`，oracle `90f0e85042bf35d1d0d870d56042852fb3c4f93e82493c9d59def46c3597e973`。与 Worker 的 Aspen/Maple 输入不同；PM checker 不导入产品或 Worker oracle。原 key、DB、HTTP、控件/截图/trace、预期与完整回应只在受限本地材料，不提交或输出秘密。

PM 在本人 Go module 以最终五源、新 input/DB/key/run 亲跑一次正常 `web/build-production.sh` 的 embedded SPA/Controller、生产 migrations 和正常 polling。准确 setup/run 命令、输入接口、实际 source/hash、日志及原始结果由本题稳定入口 `/work/xui/.local/vless-reality-form/2089/PATH_MAP.md` 定位。PM 原始 run 位于 assigned `.local/vless-reality-form/pm/run-01/`，独立 checker/封存 hash 位于同级 PM 目录，`pm-independent-check.json` 是本题本人逐项断言的结果。

- 两 carrier 共十个实际 action/value 控件 Keep/Cancel/no-op 与明确 Set→原 Submit/local→原 Save；未保存完整 Compile 等于 baseline。正常退出后同 DB/key 第二 Controller PID、新 browser/profile 中十实际控件全部回读，完整 Compile 等于保存值。五阶段原完整十二字段回应的 config/json、三 identity maps、warnings、精确 validation finding 与 trace 均逐项符合独立完整 literal oracle；baseline=unsaved，saved=reopened=recovered。
- XHTTP SpiderX 明确空串由原 renderer omitempty；gRPC 字符串保原空白。服务端 Reality 四成员、完整 transport/高级参数、显式 XHTTP false/0、旧内部身份与独立配置保持。原六连接控件 Set encryption 空、Save 后原 HTTP500/INTERNAL_ERROR/request_id 且无 data/完整产物；同一原控件明确恢复后完整结果恢复。Compile 不自动修值。
- 46 schema 对象/22 表/42 行及全部列/BLOB 全量对照通过；纯读/Cancel/no-op/Submit/Compile、两次启动退出零写。四次 Save 仅目标 Draft document/version/time、各 version+1；完整 Document 仅建立两个普通目标/五字段/一次 encryption 空与修复。其他 Draft、应用/revision/Task、身份/Binding、独立非零 A-B/水位/贡献历史及其余表保持。
- 新五字段组件、27 旧入口双向 Submit 含 no-op、两 REALITY generation guard、原 Save 失败保 local 与 text/target/pending/重读/恢复/Node/API 失效、旧 RAW Connection/普通 Upstream 组件、受共享 fixture 影响的 TLS/transport 页面分支、typecheck 和正常 production build 均通过。页面 HTTP 模拟与上述真实生产证明分列。

材料 intake 时 PM 发现 audit 缺少本人预先选择的已有 XHTTP `XPaddingObfsMode=false` 与 `ScMinPostsIntervalMs=0` wire 映射，沿原指令交未 accepted Worker 补；仅 audit 两项精确映射和 README 改变，原 `is not None` 保 false/0，setup/prepare/run 和产品不变。Worker 原 run/manifest 原件保留，未冒称运行修订 audit；PM 阅读并实际运行最终五源，五个 hash 与最终 Worker manifest/本次 executed manifest 全等。PM 独立 checker 首次执行通过，未改 input/oracle 或产品来迎合断言。

真实准备使用原合法 Node/Draft/身份/独立非零历史；normal polling 保启用，故意无效 SSH key 在原 SSH_AUTH 前置隔离，sentinel 零连接，不能作为外部 Node 健康证明。两 Controller exit0、browser 关闭/端口释放已核。local 词法保真、typed DB 规范化/unknown 剔除/零值、SideOutbound 过滤/omitempty、Core 网络含义分开；本题只交真实表单/保存/重开/完整生成，不新证 Core 取值、网络、VM、Push 或完整 Relay/Copy。

必要 current/catalog 与产品同一 PR，catalog 仅 C29-F04/F06 六个授权字段，其他行/calls/edges/ownership/points/state 不变；用户原文逐字保存一次并登记索引。精确 PR head/review/merge、Issue/领域回执、Worker 原交付业务验收/原生归档及干净树回收、必要材料保全由原 #2089/消息箱及上述本题入口记录，不在本提交预写未来生命周期事实。PM 自身树/分支与必要原件留 Supervisor。
